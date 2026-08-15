package server

import (
	"bullet-hell/config"
	"bullet-hell/game"
	"bullet-hell/models"
	"bullet-hell/storage"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"log"
	"net/http"
	"sync"
	"time"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type MessageType string

const (
	MsgTypeJoin        MessageType = "join"
	MsgTypeLeave       MessageType = "leave"
	MsgTypeStart       MessageType = "start"
	MsgTypeInput       MessageType = "input"
	MsgTypeState       MessageType = "state"
	MsgTypeLeaderboard MessageType = "leaderboard"
	MsgTypeChat        MessageType = "chat"
)

type Message struct {
	Type    MessageType     `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type JoinPayload struct {
	PlayerName string `json:"playerName"`
	RoomID     string `json:"roomId,omitempty"`
}

type InputPayload struct {
	PlayerID string              `json:"playerId"`
	Input    models.PlayerInput  `json:"input"`
}

type Client struct {
	conn     *websocket.Conn
	playerID string
	room     *Room
	send     chan []byte
}

type Room struct {
	ID         string
	Game       *models.Game
	Engine     *game.GameEngine
	Clients    map[string]*Client
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan []byte
	ticker     *time.Ticker
	config     *config.Config
	store      *storage.RedisStore
	mu         sync.Mutex
}

type Server struct {
	rooms  map[string]*Room
	config *config.Config
	store  *storage.RedisStore
	mu     sync.Mutex
}

func NewServer(cfg *config.Config, store *storage.RedisStore) *Server {
	return &Server{
		rooms:  make(map[string]*Room),
		config: cfg,
		store:  store,
	}
}

func (s *Server) GetOrCreateRoom(roomID string, isSingleMode bool) *Room {
	s.mu.Lock()
	defer s.mu.Unlock()

	if roomID == "" {
		roomID = uuid.New().String()
	}

	room, exists := s.rooms[roomID]
	if !exists {
		capacity := 4
		if isSingleMode {
			capacity = 1
		}
		gameModel := models.NewGame(capacity, isSingleMode)
		room = &Room{
			ID:         roomID,
			Game:       gameModel,
			Engine:     game.NewGameEngine(gameModel, s.config),
			Clients:    make(map[string]*Client),
			Register:   make(chan *Client),
			Unregister: make(chan *Client),
			Broadcast:  make(chan []byte, 256),
			config:     s.config,
			store:      s.store,
		}
		s.rooms[roomID] = room
		go room.run()
	}

	return room
}

func (r *Room) run() {
	tickInterval := time.Second / time.Duration(r.config.GameTickRate)
	r.ticker = time.NewTicker(tickInterval)
	defer r.ticker.Stop()

	for {
		select {
		case client := <-r.Register:
			r.Clients[client.playerID] = client

		case client := <-r.Unregister:
			if _, ok := r.Clients[client.playerID]; ok {
				delete(r.Clients, client.playerID)
				close(client.send)
				if player, exists := r.Game.Players[client.playerID]; exists {
					player.IsAlive = false
				}
			}

		case message := <-r.Broadcast:
			r.mu.Lock()
			for _, client := range r.Clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(r.Clients, client.playerID)
				}
			}
			r.mu.Unlock()

		case <-r.ticker.C:
			if r.Game.State == models.StatePlaying {
				r.Engine.Update(1.0 / float64(r.config.GameTickRate))

				if r.Game.State == models.StateVictory || r.Game.State == models.StateGameOver {
					r.SaveGameResults()
				}
			}

			r.BroadcastState()
		}
	}
}

func (r *Room) BroadcastState() {
	stateMsg := Message{
		Type: MsgTypeState,
	}

	stateData, err := json.Marshal(r.Game)
	if err != nil {
		log.Printf("Error marshaling game state: %v", err)
		return
	}

	stateMsg.Payload = stateData
	msgBytes, err := json.Marshal(stateMsg)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	r.mu.Lock()
	for _, client := range r.Clients {
		select {
		case client.send <- msgBytes:
		default:
		}
	}
	r.mu.Unlock()
}

func (r *Room) SaveGameResults() {
	if r.store == nil {
		return
	}
	for _, player := range r.Game.Players {
		stats := &models.GameStats{
			PlayerID:   player.ID,
			PlayerName: player.Name,
			Score:      player.Score,
			MaxCombo:   player.MaxCombo,
			Cleared:    r.Game.State == models.StateVictory,
		}
		if err := r.store.UpdateHighScore(stats); err != nil {
			log.Printf("Error saving stats for %s: %v", player.Name, err)
		}
	}
}

func (c *Client) readPump() {
	defer func() {
		c.room.Unregister <- c
		c.conn.Close()
	}()

	for {
		_, msgBytes, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var msg Message
		if err := json.Unmarshal(msgBytes, &msg); err != nil {
			log.Printf("Error parsing message: %v", err)
			continue
		}

		c.handleMessage(msg)
	}
}

func (c *Client) writePump() {
	defer c.conn.Close()

	for msg := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Printf("Error writing message: %v", err)
			break
		}
	}
}

func (c *Client) handleMessage(msg Message) {
	switch msg.Type {
	case MsgTypeInput:
		var input InputPayload
		if err := json.Unmarshal(msg.Payload, &input); err != nil {
			return
		}
		if player, exists := c.room.Game.Players[input.PlayerID]; exists {
			player.Input = input.Input
		}

	case MsgTypeStart:
		if c.room.Game.State == models.StateWaiting {
			minPlayers := 2
			if c.room.Game.IsSingleMode {
				minPlayers = 1
			}
			if len(c.room.Game.Players) >= minPlayers {
				c.room.Engine.StartGame()
			}
		}
	}
}

func (s *Server) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	roomID := r.URL.Query().Get("roomId")
	isSingleMode := r.URL.Query().Get("singleMode") == "true"
	room := s.GetOrCreateRoom(roomID, isSingleMode)

	playerID := uuid.New().String()
	playerName := r.URL.Query().Get("name")
	if playerName == "" {
		playerName = "Player" + playerID[:4]
	}

	colors := []string{"#4ecdc4", "#ffe66d", "#ff6b6b", "#95e1d3"}
	colorIndex := len(room.Game.Players) % len(colors)
	player := models.NewPlayer(playerID, playerName, colors[colorIndex])
	player.Position = models.Vector{X: 100, Y: 100 + float64(len(room.Game.Players))*120}
	room.Game.Players[playerID] = player

	client := &Client{
		conn:     conn,
		playerID: playerID,
		room:     room,
		send:     make(chan []byte, 256),
	}

	room.Register <- client

	joinMsg := Message{
		Type: MsgTypeJoin,
	}
	joinPayload, _ := json.Marshal(map[string]interface{}{
		"playerId":   playerID,
		"playerName": playerName,
		"roomId":     room.ID,
		"color":      player.Color,
	})
	joinMsg.Payload = joinPayload
	joinBytes, _ := json.Marshal(joinMsg)
	client.send <- joinBytes

	if room.Game.IsSingleMode {
		go func() {
			time.Sleep(500 * time.Millisecond)
			if room.Game.State == models.StateWaiting {
				room.Engine.StartGame()
			}
		}()
	}

	go client.writePump()
	client.readPump()
}

func (s *Server) HandleLeaderboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	if s.store == nil {
		json.NewEncoder(w).Encode([]*models.GameStats{})
		return
	}

	leaderboard, err := s.store.GetLeaderboard(10)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(leaderboard)
}
