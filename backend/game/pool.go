package game

import (
	"bullet-hell/models"
	"github.com/google/uuid"
	"sync"
)

type ObjectPool struct {
	bullets    []*models.Bullet
	bulletPool sync.Pool
	lasers     []*models.Laser
	laserPool  sync.Pool
	powerUps   []*models.PowerUp
	powerUpPool sync.Pool
}

func NewObjectPool() *ObjectPool {
	return &ObjectPool{
		bulletPool: sync.Pool{
			New: func() interface{} {
				return &models.Bullet{}
			},
		},
		laserPool: sync.Pool{
			New: func() interface{} {
				return &models.Laser{}
			},
		},
		powerUpPool: sync.Pool{
			New: func() interface{} {
				return &models.PowerUp{}
			},
		},
	}
}

func (p *ObjectPool) GetBullet(pos, vel models.Vector, damage, radius float64, pattern models.BulletPattern, isPlayer bool, color string) *models.Bullet {
	b := p.bulletPool.Get().(*models.Bullet)
	b.ID = generateID()
	b.Position = pos
	b.Velocity = vel
	b.Damage = damage
	b.Radius = radius
	b.Pattern = pattern
	b.IsPlayer = isPlayer
	b.Color = color
	b.LifeTime = 0
	b.MaxLife = 10
	b.HomingTarget = ""
	b.TurnRate = 0
	return b
}

func (p *ObjectPool) ReturnBullet(b *models.Bullet) {
	p.bulletPool.Put(b)
}

func (p *ObjectPool) GetLaser(startPos, direction models.Vector, width, damage float64, warningTime, duration float64) *models.Laser {
	l := p.laserPool.Get().(*models.Laser)
	l.ID = generateID()
	l.StartPos = startPos
	l.Direction = direction.Normalize()
	l.Width = width
	l.Damage = damage
	l.WarningTime = warningTime
	l.Duration = duration
	l.Elapsed = 0
	l.IsWarning = true
	return l
}

func (p *ObjectPool) ReturnLaser(l *models.Laser) {
	p.laserPool.Put(l)
}

func (p *ObjectPool) GetPowerUp(typ models.PowerUpType, pos models.Vector) *models.PowerUp {
	pu := p.powerUpPool.Get().(*models.PowerUp)
	pu.ID = generateID()
	pu.Type = typ
	pu.Position = pos
	pu.Velocity = models.Vector{X: 0, Y: 0.5}
	pu.Radius = 12
	pu.LifeTime = 8
	pu.MaxLife = 8
	return pu
}

func (p *ObjectPool) ReturnPowerUp(pu *models.PowerUp) {
	p.powerUpPool.Put(pu)
}

func generateID() string {
	return uuid.New().String()
}
