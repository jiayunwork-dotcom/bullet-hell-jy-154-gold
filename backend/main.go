package main

import (
	"bullet-hell/config"
	"bullet-hell/server"
	"bullet-hell/storage"
	"log"
	"net/http"
)

func main() {
	cfg := config.Load()

	store, err := storage.NewRedisStore(cfg.RedisAddr)
	if err != nil {
		log.Printf("Warning: Could not connect to Redis: %v", err)
		log.Println("Running without Redis - leaderboard will not persist")
	} else {
		defer store.Close()
		log.Println("Connected to Redis successfully")
	}

	srv := server.NewServer(cfg, store)

	http.HandleFunc("/ws", srv.HandleWebSocket)
	http.HandleFunc("/leaderboard", srv.HandleLeaderboard)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	log.Printf("Server starting on port %s...", cfg.ServerPort)
	log.Printf("Game tick rate: %d Hz", cfg.GameTickRate)
	log.Printf("Screen size: %.0fx%.0f", cfg.ScreenWidth, cfg.ScreenHeight)

	if err := http.ListenAndServe(":"+cfg.ServerPort, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
