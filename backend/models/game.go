package models

import (
	"github.com/google/uuid"
	"math"
	"sync"
)

type Vector struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func (v Vector) Add(o Vector) Vector {
	return Vector{X: v.X + o.X, Y: v.Y + o.Y}
}

func (v Vector) Sub(o Vector) Vector {
	return Vector{X: v.X - o.X, Y: v.Y - o.Y}
}

func (v Vector) Mul(s float64) Vector {
	return Vector{X: v.X * s, Y: v.Y * s}
}

func (v Vector) Length() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func (v Vector) Normalize() Vector {
	l := v.Length()
	if l == 0 {
		return Vector{X: 0, Y: 0}
	}
	return Vector{X: v.X / l, Y: v.Y / l}
}

func (v Vector) Distance(o Vector) float64 {
	return v.Sub(o).Length()
}

func (v Vector) Dot(o Vector) float64 {
	return v.X*o.X + v.Y*o.Y
}

type BulletPattern string

const (
	PatternFan       BulletPattern = "fan"
	PatternSpiral    BulletPattern = "spiral"
	PatternRandom    BulletPattern = "random"
	PatternHoming    BulletPattern = "homing"
	PatternLaser     BulletPattern = "laser"
)

type Bullet struct {
	ID        string        `json:"id"`
	Position  Vector        `json:"position"`
	Velocity  Vector        `json:"velocity"`
	Damage    float64       `json:"damage"`
	Radius    float64       `json:"radius"`
	Pattern   BulletPattern `json:"pattern"`
	IsPlayer  bool          `json:"isPlayer"`
	Color     string        `json:"color"`
	LifeTime  float64       `json:"-"`
	MaxLife   float64       `json:"-"`
	HomingTarget string     `json:"homingTarget,omitempty"`
	TurnRate  float64       `json:"-"`
}

type Laser struct {
	ID         string  `json:"id"`
	StartPos   Vector  `json:"startPos"`
	Direction  Vector  `json:"direction"`
	Width      float64 `json:"width"`
	Damage     float64 `json:"damage"`
	WarningTime float64 `json:"warningTime"`
	Duration   float64 `json:"duration"`
	Elapsed    float64 `json:"elapsed"`
	IsWarning  bool    `json:"isWarning"`
}

type Player struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Position      Vector  `json:"position"`
	Velocity      Vector  `json:"velocity"`
	Radius        float64 `json:"radius"`
	HitboxRadius  float64 `json:"hitboxRadius"`
	Lives         int     `json:"lives"`
	Score         int     `json:"score"`
	Combo         int     `json:"combo"`
	MaxCombo      int     `json:"comboMax"`
	ComboMultiplier float64 `json:"comboMultiplier"`
	LastHitTime   float64 `json:"-"`
	IsInvincible  bool    `json:"isInvincible"`
	InvincibleTimer float64 `json:"-"`
	IsCharging    bool    `json:"isCharging"`
	ChargeTime    float64 `json:"chargeTime"`
	FireRate      float64 `json:"-"`
	FireCooldown  float64 `json:"-"`
	PowerUpTimer  float64 `json:"powerUpTimer"`
	HasShield     bool    `json:"hasShield"`
	MagnetTimer   float64 `json:"magnetTimer"`
	Color         string  `json:"color"`
	IsAlive       bool    `json:"isAlive"`
	Input         PlayerInput `json:"-"`
}

type PlayerInput struct {
	Up       bool `json:"up"`
	Down     bool `json:"down"`
	Left     bool `json:"left"`
	Right    bool `json:"right"`
	Shoot    bool `json:"shoot"`
	Charge   bool `json:"charge"`
	Bomb     bool `json:"bomb"`
}

type BossPhase struct {
	HealthThreshold float64       `json:"healthThreshold"`
	Patterns        []BossPattern `json:"patterns"`
	ShieldCount     int           `json:"shieldCount"`
	AttackSpeed     float64       `json:"attackSpeed"`
}

type BossPattern struct {
	Pattern      BulletPattern `json:"pattern"`
	Interval     float64       `json:"interval"`
	BulletCount  int           `json:"bulletCount"`
	FanAngle     float64       `json:"fanAngle,omitempty"`
	SpiralSpeed  float64       `json:"spiralSpeed,omitempty"`
	RandomSpread float64       `json:"randomSpread,omitempty"`
	HomingTurnRate float64     `json:"homingTurnRate,omitempty"`
	LaserDuration float64      `json:"laserDuration,omitempty"`
	Color        string        `json:"color"`
}

type ShieldGenerator struct {
	ID       string `json:"id"`
	Position Vector `json:"position"`
	Health   float64 `json:"health"`
	MaxHealth float64 `json:"maxHealth"`
	Radius   float64 `json:"radius"`
	Destroyed bool `json:"destroyed"`
	FireCooldown float64 `json:"-"`
}

type Boss struct {
	ID             string           `json:"id"`
	Name           string           `json:"name"`
	Position       Vector           `json:"position"`
	Velocity       Vector           `json:"velocity"`
	Health         float64          `json:"health"`
	MaxHealth      float64          `json:"maxHealth"`
	Radius         float64          `json:"radius"`
	CurrentPhase   int              `json:"currentPhase"`
	Phases         []BossPhase      `json:"phases"`
	Shields        []*ShieldGenerator `json:"shields"`
	IsEnraged      bool             `json:"isEnraged"`
	PhaseTimer     float64          `json:"phaseTimer"`
	PatternTimers  map[string]float64 `json:"-"`
	SpiralAngle    float64          `json:"-"`
	Color          string           `json:"color"`
}

type PowerUpType string

const (
	PowerUpFire     PowerUpType = "fire"
	PowerUpShield   PowerUpType = "shield"
	PowerUpBomb     PowerUpType = "bomb"
	PowerUpMagnet   PowerUpType = "magnet"
	PowerUpHealth   PowerUpType = "health"
)

type PowerUp struct {
	ID       string      `json:"id"`
	Type     PowerUpType `json:"type"`
	Position Vector      `json:"position"`
	Velocity Vector      `json:"velocity"`
	Radius   float64     `json:"radius"`
	LifeTime float64     `json:"lifeTime"`
	MaxLife  float64     `json:"-"`
}

type GameState string

const (
	StateWaiting   GameState = "waiting"
	StatePlaying   GameState = "playing"
	StateGameOver  GameState = "gameover"
	StateVictory   GameState = "victory"
)

type Game struct {
	ID           string           `json:"id"`
	State        GameState        `json:"state"`
	Players      map[string]*Player `json:"players"`
	Boss         *Boss            `json:"boss"`
	Bullets      []*Bullet        `json:"bullets"`
	Lasers       []*Laser         `json:"lasers"`
	PowerUps     []*PowerUp       `json:"powerUps"`
	Time         float64          `json:"time"`
	PlayerCapacity int            `json:"playerCapacity"`
	BombCount    int              `json:"bombCount"`
	IsSingleMode bool             `json:"isSingleMode"`
	mu           sync.Mutex       `json:"-"`
}

type GameStats struct {
	PlayerID    string `json:"playerId"`
	PlayerName  string `json:"playerName"`
	Score       int    `json:"score"`
	MaxCombo    int    `json:"maxCombo"`
	Cleared     bool   `json:"cleared"`
	Timestamp   int64  `json:"timestamp"`
}

func NewPlayer(id, name, color string) *Player {
	return &Player{
		ID:            id,
		Name:          name,
		Position:      Vector{X: 100, Y: 300},
		Velocity:      Vector{X: 0, Y: 0},
		Radius:        20,
		HitboxRadius:  4,
		Lives:         3,
		Score:         0,
		Combo:         0,
		MaxCombo:      0,
		ComboMultiplier: 1,
		IsInvincible:  false,
		InvincibleTimer: 0,
		IsCharging:    false,
		ChargeTime:    0,
		FireRate:      0.1,
		FireCooldown:  0,
		PowerUpTimer:  0,
		HasShield:     false,
		MagnetTimer:   0,
		Color:         color,
		IsAlive:       true,
	}
}

func NewBullet(pos, vel Vector, damage, radius float64, pattern BulletPattern, isPlayer bool, color string) *Bullet {
	return &Bullet{
		ID:       uuid.New().String(),
		Position: pos,
		Velocity: vel,
		Damage:   damage,
		Radius:   radius,
		Pattern:  pattern,
		IsPlayer: isPlayer,
		Color:    color,
		LifeTime: 0,
		MaxLife:  10,
	}
}

func NewLaser(startPos, direction Vector, width, damage float64, warningTime, duration float64) *Laser {
	return &Laser{
		ID:         uuid.New().String(),
		StartPos:   startPos,
		Direction:  direction.Normalize(),
		Width:      width,
		Damage:     damage,
		WarningTime: warningTime,
		Duration:   duration,
		Elapsed:    0,
		IsWarning:  true,
	}
}

func NewBoss(name string, maxHealth float64, phases []BossPhase) *Boss {
	return &Boss{
		ID:            uuid.New().String(),
		Name:          name,
		Position:      Vector{X: 600, Y: 300},
		Velocity:      Vector{X: 0, Y: 0},
		Health:        maxHealth,
		MaxHealth:     maxHealth,
		Radius:        50,
		CurrentPhase:  0,
		Phases:        phases,
		Shields:       []*ShieldGenerator{},
		IsEnraged:     false,
		PhaseTimer:    0,
		PatternTimers: make(map[string]float64),
		SpiralAngle:   0,
		Color:         "#ff4444",
	}
}

func NewShieldGenerator(pos Vector) *ShieldGenerator {
	return &ShieldGenerator{
		ID:        uuid.New().String(),
		Position:  pos,
		Health:    50,
		MaxHealth: 50,
		Radius:    20,
		Destroyed: false,
		FireCooldown: 1,
	}
}

func NewPowerUp(typ PowerUpType, pos Vector) *PowerUp {
	return &PowerUp{
		ID:       uuid.New().String(),
		Type:     typ,
		Position: pos,
		Velocity: Vector{X: 0, Y: 0.5},
		Radius:   12,
		LifeTime: 8,
		MaxLife:  8,
	}
}

func NewGame(playerCapacity int, isSingleMode bool) *Game {
	return &Game{
		ID:             uuid.New().String(),
		State:          StateWaiting,
		Players:        make(map[string]*Player),
		Boss:           nil,
		Bullets:        []*Bullet{},
		Lasers:         []*Laser{},
		PowerUps:       []*PowerUp{},
		Time:           0,
		PlayerCapacity: playerCapacity,
		BombCount:      3,
		IsSingleMode:   isSingleMode,
	}
}

func CloneIDs(ids []string) []string {
	return ids
}

func ParseBulletPattern(s string) (BulletPattern, error) {
	switch BulletPattern(s) {
	case PatternFan, PatternSpiral, PatternRandom, PatternHoming, PatternLaser:
		return BulletPattern(s), nil
	default:
		return BulletPattern(s), nil
	}
}

func PlayerIsAlive(p *Player) bool {
	return p.IsAlive
}
