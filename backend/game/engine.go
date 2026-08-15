package game

import (
	"bullet-hell/config"
	"bullet-hell/models"
	"math"
	"math/rand"
	"time"
)

type GameEngine struct {
	game         *models.Game
	config       *config.Config
	pool         *ObjectPool
	patterns     *PatternGenerator
	quadTree     *QuadTree
	rand         *rand.Rand
	screenWidth  float64
	screenHeight float64
}

func NewGameEngine(game *models.Game, cfg *config.Config) *GameEngine {
	pool := NewObjectPool()
	return &GameEngine{
		game:         game,
		config:       cfg,
		pool:         pool,
		patterns:     NewPatternGenerator(pool),
		rand:         rand.New(rand.NewSource(time.Now().UnixNano())),
		screenWidth:  cfg.ScreenWidth,
		screenHeight: cfg.ScreenHeight,
	}
}

func (e *GameEngine) StartGame() {
	e.game.State = models.StatePlaying
	e.game.Time = 0
	e.SpawnBoss()
	e.PositionPlayers()
}

func (e *GameEngine) PositionPlayers() {
	i := 0
	for _, p := range e.game.Players {
		p.Position = models.Vector{X: 100, Y: 100 + float64(i)*120}
		i++
	}
}

func (e *GameEngine) SpawnBoss() {
	attackIntervalMult := 1.0
	if e.game.IsSingleMode {
		attackIntervalMult = 1.7
	}

	phases := []models.BossPhase{
		{
			HealthThreshold: 1.0,
			ShieldCount:     0,
			AttackSpeed:     1.0,
			Patterns: []models.BossPattern{
				{Pattern: models.PatternFan, Interval: 1.5 * attackIntervalMult, BulletCount: 7, FanAngle: math.Pi / 2, Color: "#ff6b6b"},
				{Pattern: models.PatternRandom, Interval: 2.0 * attackIntervalMult, BulletCount: 5, RandomSpread: math.Pi, Color: "#4ecdc4"},
			},
		},
		{
			HealthThreshold: 0.7,
			ShieldCount:     2,
			AttackSpeed:     1.2,
			Patterns: []models.BossPattern{
				{Pattern: models.PatternSpiral, Interval: 0.3 * attackIntervalMult, BulletCount: 3, SpiralSpeed: 3.0, Color: "#ffe66d"},
				{Pattern: models.PatternFan, Interval: 2.0 * attackIntervalMult, BulletCount: 12, FanAngle: math.Pi, Color: "#ff6b6b"},
			},
		},
		{
			HealthThreshold: 0.4,
			ShieldCount:     4,
			AttackSpeed:     1.5,
			Patterns: []models.BossPattern{
				{Pattern: models.PatternSpiral, Interval: 0.2 * attackIntervalMult, BulletCount: 4, SpiralSpeed: 4.0, Color: "#ffe66d"},
				{Pattern: models.PatternHoming, Interval: 3.0 * attackIntervalMult, BulletCount: 2, HomingTurnRate: 2.0, Color: "#95e1d3"},
				{Pattern: models.PatternLaser, Interval: 5.0 * attackIntervalMult, BulletCount: 1, LaserDuration: 3.0, Color: "#ff0000"},
			},
		},
	}

	maxHealth := 1000.0
	if e.game.IsSingleMode {
		maxHealth = 600
	}

	e.game.Boss = models.NewBoss("Dragon Lord", maxHealth, phases)
	e.EnterPhase(0)
}

func (e *GameEngine) EnterPhase(phaseIndex int) {
	if e.game.Boss == nil || phaseIndex >= len(e.game.Boss.Phases) {
		return
	}

	e.game.Boss.CurrentPhase = phaseIndex
	e.game.Boss.PhaseTimer = 0
	e.game.Boss.PatternTimers = make(map[string]float64)
	e.game.Boss.IsEnraged = false

	phase := e.game.Boss.Phases[phaseIndex]
	if phase.ShieldCount > 0 {
		e.SpawnShields(phase.ShieldCount)
	}
}

func (e *GameEngine) SpawnShields(count int) {
	e.game.Boss.Shields = []*models.ShieldGenerator{}
	positions := []models.Vector{
		{X: e.screenWidth - 50, Y: 100},
		{X: e.screenWidth - 50, Y: e.screenHeight - 100},
		{X: 50, Y: 100},
		{X: 50, Y: e.screenHeight - 100},
	}

	for i := 0; i < count && i < len(positions); i++ {
		e.game.Boss.Shields = append(e.game.Boss.Shields, models.NewShieldGenerator(positions[i]))
	}
}

func (e *GameEngine) Update(dt float64) {
	if e.game.State != models.StatePlaying {
		return
	}

	e.game.Time += dt
	e.game.Boss.PhaseTimer += dt

	if e.game.Boss.PhaseTimer > 60 && !e.game.Boss.IsEnraged {
		e.game.Boss.IsEnraged = true
	}

	e.UpdatePlayers(dt)
	e.UpdateBoss(dt)
	e.UpdateBullets(dt)
	e.UpdateLasers(dt)
	e.UpdatePowerUps(dt)
	e.CheckCollisions()
	e.CheckGameState()
}

func (e *GameEngine) UpdatePlayers(dt float64) {
	speed := 250.0

	for _, p := range e.game.Players {
		if !p.IsAlive {
			continue
		}

		if p.IsInvincible {
			p.InvincibleTimer -= dt
			if p.InvincibleTimer <= 0 {
				p.IsInvincible = false
			}
		}

		if p.PowerUpTimer > 0 {
			p.PowerUpTimer -= dt
			if p.PowerUpTimer <= 0 {
				p.PowerUpTimer = 0
			}
		}

		if p.MagnetTimer > 0 {
			p.MagnetTimer -= dt
			if p.MagnetTimer <= 0 {
				p.MagnetTimer = 0
			}
		}

		if p.LastHitTime > 0 {
			p.LastHitTime -= dt
			if p.LastHitTime <= 0 {
				p.Combo = 0
				p.ComboMultiplier = 1
				p.LastHitTime = 0
			}
		}

		moveX, moveY := 0.0, 0.0
		if p.Input.Up {
			moveY -= 1
		}
		if p.Input.Down {
			moveY += 1
		}
		if p.Input.Left {
			moveX -= 1
		}
		if p.Input.Right {
			moveX += 1
		}

		if moveX != 0 || moveY != 0 {
			length := math.Sqrt(moveX*moveX + moveY*moveY)
			moveX /= length
			moveY /= length
		}

		p.Velocity = models.Vector{X: moveX * speed, Y: moveY * speed}
		p.Position = p.Position.Add(p.Velocity.Mul(dt))

		p.Position.X = math.Max(p.Radius, math.Min(e.screenWidth-p.Radius, p.Position.X))
		p.Position.Y = math.Max(p.Radius, math.Min(e.screenHeight-p.Radius, p.Position.Y))

		p.FireCooldown -= dt
		if p.Input.Shoot && p.FireCooldown <= 0 {
			e.PlayerShoot(p)
			fireRate := p.FireRate
			if p.PowerUpTimer > 0 {
				fireRate *= 0.8
			}
			p.FireCooldown = fireRate
		}

		if p.Input.Charge {
			p.IsCharging = true
			p.ChargeTime += dt
		} else if p.IsCharging && p.ChargeTime > 0.5 {
			e.PlayerChargeShoot(p)
			p.IsCharging = false
			p.ChargeTime = 0
		} else {
			p.IsCharging = false
			p.ChargeTime = 0
		}

		if p.Input.Bomb && e.game.BombCount > 0 {
			e.UseBomb(p)
			p.Input.Bomb = false
		}
	}
}

func (e *GameEngine) PlayerShoot(p *models.Player) {
	if p.PowerUpTimer > 0 {
		angles := []float64{-0.15, 0, 0.15}
		for _, angle := range angles {
			dir := models.Vector{X: math.Cos(angle), Y: math.Sin(angle)}
			vel := dir.Mul(500)
			bullet := e.pool.GetBullet(p.Position.Add(dir.Mul(20)), vel, 5, 4, models.PatternFan, true, p.Color)
			e.game.Bullets = append(e.game.Bullets, bullet)
		}
	} else {
		dir := models.Vector{X: 1, Y: 0}
		vel := dir.Mul(500)
		bullet := e.pool.GetBullet(p.Position.Add(dir.Mul(20)), vel, 10, 5, models.PatternFan, true, p.Color)
		e.game.Bullets = append(e.game.Bullets, bullet)
	}
}

func (e *GameEngine) PlayerChargeShoot(p *models.Player) {
	damage := 50 + p.ChargeTime*100
	dir := models.Vector{X: 1, Y: 0}
	vel := dir.Mul(600)
	bullet := e.pool.GetBullet(p.Position.Add(dir.Mul(20)), vel, damage, 12, models.PatternFan, true, p.Color)
	e.game.Bullets = append(e.game.Bullets, bullet)
}

func (e *GameEngine) UseBomb(p *models.Player) {
	e.game.BombCount--

	for i := len(e.game.Bullets) - 1; i >= 0; i-- {
		if !e.game.Bullets[i].IsPlayer {
			e.pool.ReturnBullet(e.game.Bullets[i])
			e.game.Bullets = append(e.game.Bullets[:i], e.game.Bullets[i+1:]...)
		}
	}

	for i := len(e.game.Lasers) - 1; i >= 0; i-- {
		e.pool.ReturnLaser(e.game.Lasers[i])
		e.game.Lasers = append(e.game.Lasers[:i], e.game.Lasers[i+1:]...)
	}

	if e.game.Boss != nil {
		e.game.Boss.Health -= 100
	}

	for _, shield := range e.game.Boss.Shields {
		if !shield.Destroyed {
			shield.Health -= 50
			if shield.Health <= 0 {
				shield.Destroyed = true
			}
		}
	}
}

func (e *GameEngine) UpdateBoss(dt float64) {
	if e.game.Boss == nil {
		return
	}

	boss := e.game.Boss
	phase := boss.Phases[boss.CurrentPhase]

	targetY := e.screenHeight/2 + math.Sin(e.game.Time*0.5)*100
	boss.Velocity.Y = (targetY - boss.Position.Y) * 2
	boss.Position = boss.Position.Add(boss.Velocity.Mul(dt))

	boss.SpiralAngle += dt * 2

	speedMult := 1.0
	if boss.IsEnraged {
		speedMult = 1.5
	}

	for i, pattern := range phase.Patterns {
		key := string(pattern.Pattern) + string(rune(i))
		if _, exists := boss.PatternTimers[key]; !exists {
			boss.PatternTimers[key] = 0
		}

		boss.PatternTimers[key] += dt * phase.AttackSpeed * speedMult
		interval := pattern.Interval
		if boss.IsEnraged {
			interval *= 0.5
		}

		if boss.PatternTimers[key] >= interval {
			boss.PatternTimers[key] = 0
			e.FireBossPattern(pattern)
		}
	}

	for _, shield := range boss.Shields {
		if shield.Destroyed {
			continue
		}

		shield.FireCooldown -= dt
		if shield.FireCooldown <= 0 {
			shield.FireCooldown = 2
			dir := e.FindNearestPlayerDirection(shield.Position)
			bullets := e.patterns.GenerateFan(shield.Position, dir, math.Pi/4, 3, 150, 8, "#ff9f43")
			e.game.Bullets = append(e.game.Bullets, bullets...)
		}
	}
}

func (e *GameEngine) FindNearestPlayerDirection(pos models.Vector) models.Vector {
	var nearest *models.Player
	minDist := math.MaxFloat64

	for _, p := range e.game.Players {
		if !p.IsAlive {
			continue
		}
		dist := pos.Distance(p.Position)
		if dist < minDist {
			minDist = dist
			nearest = p
		}
	}

	if nearest == nil {
		return models.Vector{X: -1, Y: 0}
	}

	return nearest.Position.Sub(pos).Normalize()
}

func (e *GameEngine) FindNearestPlayer(pos models.Vector) *models.Player {
	var nearest *models.Player
	minDist := math.MaxFloat64

	for _, p := range e.game.Players {
		if !p.IsAlive {
			continue
		}
		dist := pos.Distance(p.Position)
		if dist < minDist {
			minDist = dist
			nearest = p
		}
	}

	return nearest
}

func (e *GameEngine) FireBossPattern(pattern models.BossPattern) {
	boss := e.game.Boss
	playerDir := e.FindNearestPlayerDirection(boss.Position)

	switch pattern.Pattern {
	case models.PatternFan:
		bullets := e.patterns.GenerateFan(boss.Position, playerDir, pattern.FanAngle, pattern.BulletCount, 200, 10, pattern.Color)
		e.game.Bullets = append(e.game.Bullets, bullets...)

	case models.PatternSpiral:
		bullets := e.patterns.GenerateSpiral(boss.Position, boss.SpiralAngle, pattern.BulletCount, 180, 10, pattern.Color)
		e.game.Bullets = append(e.game.Bullets, bullets...)

	case models.PatternRandom:
		bullets := e.patterns.GenerateRandom(boss.Position, playerDir, pattern.RandomSpread, pattern.BulletCount, 180, 10, pattern.Color)
		e.game.Bullets = append(e.game.Bullets, bullets...)

	case models.PatternHoming:
		target := e.FindNearestPlayer(boss.Position)
		if target != nil {
			for i := 0; i < pattern.BulletCount; i++ {
				offset := models.Vector{X: 0, Y: float64(i-1) * 30}
				bullet := e.patterns.GenerateHoming(
					boss.Position.Add(offset),
					target.Position,
					150,
					pattern.HomingTurnRate,
					15,
					target.ID,
					pattern.Color,
				)
				e.game.Bullets = append(e.game.Bullets, bullet)
			}
		}

	case models.PatternLaser:
		laser := e.patterns.GenerateLaser(boss.Position, playerDir, 30, 30, 1, pattern.LaserDuration)
		e.game.Lasers = append(e.game.Lasers, laser)
	}
}

func (e *GameEngine) UpdateBullets(dt float64) {
	for i := len(e.game.Bullets) - 1; i >= 0; i-- {
		b := e.game.Bullets[i]

		if b.Pattern == models.PatternHoming && b.HomingTarget != "" {
			if target, exists := e.game.Players[b.HomingTarget]; exists && target.IsAlive {
				UpdateHomingBullet(b, target.Position, dt)
			}
		}

		b.Position = b.Position.Add(b.Velocity.Mul(dt))
		b.LifeTime += dt

		if b.Position.X < -50 || b.Position.X > e.screenWidth+50 ||
			b.Position.Y < -50 || b.Position.Y > e.screenHeight+50 ||
			b.LifeTime > b.MaxLife {
			e.pool.ReturnBullet(b)
			e.game.Bullets = append(e.game.Bullets[:i], e.game.Bullets[i+1:]...)
		}
	}
}

func (e *GameEngine) UpdateLasers(dt float64) {
	for i := len(e.game.Lasers) - 1; i >= 0; i-- {
		l := e.game.Lasers[i]
		l.Elapsed += dt

		if l.IsWarning && l.Elapsed >= l.WarningTime {
			l.IsWarning = false
			l.Elapsed = 0
		}

		if !l.IsWarning && l.Elapsed >= l.Duration {
			e.pool.ReturnLaser(l)
			e.game.Lasers = append(e.game.Lasers[:i], e.game.Lasers[i+1:]...)
		}
	}
}

func (e *GameEngine) UpdatePowerUps(dt float64) {
	for i := len(e.game.PowerUps) - 1; i >= 0; i-- {
		pu := e.game.PowerUps[i]
		pu.Position = pu.Position.Add(pu.Velocity.Mul(dt))
		pu.LifeTime -= dt

		for _, p := range e.game.Players {
			if !p.IsAlive {
				continue
			}

			magnetRange := 30.0
			if p.MagnetTimer > 0 {
				magnetRange = 150.0
			}

			dist := pu.Position.Distance(p.Position)
			if dist < magnetRange {
				dir := p.Position.Sub(pu.Position).Normalize()
				speed := 200.0
				if p.MagnetTimer > 0 {
					speed = 400.0
				}
				pu.Velocity = dir.Mul(speed)
			}
		}

		if pu.LifeTime <= 0 ||
			pu.Position.Y > e.screenHeight+50 ||
			pu.Position.Y < -50 ||
			pu.Position.X < -50 ||
			pu.Position.X > e.screenWidth+50 {
			e.pool.ReturnPowerUp(pu)
			e.game.PowerUps = append(e.game.PowerUps[:i], e.game.PowerUps[i+1:]...)
		}
	}
}

func (e *GameEngine) CheckCollisions() {
	e.quadTree = NewQuadTree(0, Rectangle{0, 0, e.screenWidth, e.screenHeight}, 10, 5)
	e.quadTree.Clear()

	for _, b := range e.game.Bullets {
		e.quadTree.Insert(QuadObject{
			Object: b,
			Bounds: Circle{b.Position.X, b.Position.Y, b.Radius},
		})
	}

	for _, p := range e.game.Players {
		if !p.IsAlive || p.IsInvincible {
			continue
		}

		nearby := []QuadObject{}
		e.quadTree.Retrieve(&nearby, Circle{p.Position.X, p.Position.Y, p.Radius})

		for _, obj := range nearby {
			b, ok := obj.Object.(*models.Bullet)
			if !ok || b.IsPlayer {
				continue
			}

			if CircleCollisionWithPos(b.Position, b.Radius, p.Position, p.HitboxRadius) {
				e.PlayerHit(p, b.Damage)
				b.LifeTime = b.MaxLife
				break
			}
		}

		for _, l := range e.game.Lasers {
			if l.IsWarning {
				continue
			}

			dist := PointToLineDistance(p.Position, l.StartPos, l.Direction)
			if dist < l.Width/2+p.HitboxRadius {
				e.PlayerHit(p, l.Damage*0.016)
			}
		}
	}

	for i := len(e.game.Bullets) - 1; i >= 0; i-- {
		b := e.game.Bullets[i]
		if !b.IsPlayer {
			continue
		}

		if e.game.Boss != nil {
			allShieldsDestroyed := true
			for _, shield := range e.game.Boss.Shields {
				if !shield.Destroyed {
					allShieldsDestroyed = false
					break
				}
			}

			if allShieldsDestroyed {
				if CircleCollisionWithPos(b.Position, b.Radius, e.game.Boss.Position, e.game.Boss.Radius) {
					e.BossHit(b.Damage)
					e.pool.ReturnBullet(b)
					e.game.Bullets = append(e.game.Bullets[:i], e.game.Bullets[i+1:]...)
					continue
				}
			}

			for _, shield := range e.game.Boss.Shields {
				if shield.Destroyed {
					continue
				}
				if CircleCollisionWithPos(b.Position, b.Radius, shield.Position, shield.Radius) {
					shield.Health -= b.Damage
					if shield.Health <= 0 {
						shield.Destroyed = true
						e.MaybeDropPowerUp(shield.Position)
					}
					e.pool.ReturnBullet(b)
					e.game.Bullets = append(e.game.Bullets[:i], e.game.Bullets[i+1:]...)
					break
				}
			}
		}
	}

	for i := len(e.game.PowerUps) - 1; i >= 0; i-- {
		pu := e.game.PowerUps[i]
		for _, p := range e.game.Players {
			if !p.IsAlive {
				continue
			}
			if CircleCollisionWithPos(pu.Position, pu.Radius, p.Position, p.Radius) {
				e.CollectPowerUp(p, pu)
				e.pool.ReturnPowerUp(pu)
				e.game.PowerUps = append(e.game.PowerUps[:i], e.game.PowerUps[i+1:]...)
				break
			}
		}
	}
}

func (e *GameEngine) PlayerHit(p *models.Player, damage float64) {
	if p.HasShield {
		p.HasShield = false
		p.IsInvincible = true
		p.InvincibleTimer = 1
		return
	}

	p.Lives--
	p.IsInvincible = true
	p.InvincibleTimer = 2
	p.Combo = 0
	p.ComboMultiplier = 1
	p.LastHitTime = 0

	if p.Lives <= 0 {
		p.IsAlive = false
	}
}

func (e *GameEngine) BossHit(damage float64) {
	e.game.Boss.Health -= damage

	for _, p := range e.game.Players {
		if !p.IsAlive {
			continue
		}
		p.Score += int(damage * p.ComboMultiplier)
		p.Combo++
		if p.Combo > p.MaxCombo {
			p.MaxCombo = p.Combo
		}
		if p.Combo%10 == 0 {
			p.ComboMultiplier = math.Min(5, p.ComboMultiplier+0.5)
		}
		p.LastHitTime = 1
	}

	healthPercent := e.game.Boss.Health / e.game.Boss.MaxHealth
	for i := len(e.game.Boss.Phases) - 1; i >= 0; i-- {
		if healthPercent <= e.game.Boss.Phases[i].HealthThreshold && i > e.game.Boss.CurrentPhase {
			e.EnterPhase(i)
			e.MaybeDropPowerUp(e.game.Boss.Position)
			break
		}
	}
}

func (e *GameEngine) CollectPowerUp(p *models.Player, pu *models.PowerUp) {
	switch pu.Type {
	case models.PowerUpFire:
		p.PowerUpTimer = 15
	case models.PowerUpShield:
		p.HasShield = true
	case models.PowerUpBomb:
		e.game.BombCount = int(math.Min(5, float64(e.game.BombCount+1)))
	case models.PowerUpMagnet:
		p.MagnetTimer = 10
	case models.PowerUpHealth:
		if p.Lives < 3 {
			p.Lives++
		}
	}

	p.Score += 100
}

func (e *GameEngine) MaybeDropPowerUp(pos models.Vector) {
	if e.rand.Float64() > 0.5 {
		types := []models.PowerUpType{
			models.PowerUpFire,
			models.PowerUpShield,
			models.PowerUpBomb,
			models.PowerUpMagnet,
			models.PowerUpHealth,
		}
		typ := types[e.rand.Intn(len(types))]
		pu := e.pool.GetPowerUp(typ, pos)
		e.game.PowerUps = append(e.game.PowerUps, pu)
	}
}

func (e *GameEngine) CheckGameState() {
	if e.game.Boss != nil && e.game.Boss.Health <= 0 {
		e.game.State = models.StateVictory
		return
	}

	allDead := true
	for _, p := range e.game.Players {
		if p.IsAlive {
			allDead = false
			break
		}
	}

	if allDead && len(e.game.Players) > 0 {
		e.game.State = models.StateGameOver
	}
}
