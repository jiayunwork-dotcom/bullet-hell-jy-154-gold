package game

import (
	"bullet-hell/models"
	"math"
	"math/rand"
)

type PatternGenerator struct {
	pool *ObjectPool
	rand *rand.Rand
}

func NewPatternGenerator(pool *ObjectPool) *PatternGenerator {
	return &PatternGenerator{
		pool: pool,
		rand: rand.New(rand.NewSource(42)),
	}
}

func (pg *PatternGenerator) GenerateFan(
	origin models.Vector,
	baseDirection models.Vector,
	fanAngle float64,
	bulletCount int,
	speed float64,
	damage float64,
	color string,
) []*models.Bullet {
	bullets := make([]*models.Bullet, bulletCount)
	
	if bulletCount == 1 {
		vel := baseDirection.Normalize().Mul(speed)
		bullets[0] = pg.pool.GetBullet(origin, vel, damage, 5, models.PatternFan, false, color)
		return bullets
	}
	
	startAngle := math.Atan2(baseDirection.Y, baseDirection.X) - fanAngle/2
	angleStep := fanAngle / float64(bulletCount)
	
	for i := 0; i < bulletCount; i++ {
		angle := startAngle + angleStep*float64(i)
		vel := models.Vector{
			X: math.Cos(angle) * speed,
			Y: math.Sin(angle) * speed,
		}
		bullets[i] = pg.pool.GetBullet(origin, vel, damage, 5, models.PatternFan, false, color)
	}
	
	return bullets
}

func (pg *PatternGenerator) GenerateSpiral(
	origin models.Vector,
	currentAngle float64,
	bulletCount int,
	speed float64,
	damage float64,
	color string,
) []*models.Bullet {
	bullets := make([]*models.Bullet, bulletCount)
	angleStep := 2 * math.Pi / float64(bulletCount)
	
	for i := 0; i < bulletCount; i++ {
		angle := currentAngle + angleStep*float64(i)
		vel := models.Vector{
			X: math.Cos(angle) * speed,
			Y: math.Sin(angle) * speed,
		}
		bullets[i] = pg.pool.GetBullet(origin, vel, damage, 6, models.PatternSpiral, false, color)
	}
	
	return bullets
}

func (pg *PatternGenerator) GenerateRandom(
	origin models.Vector,
	baseDirection models.Vector,
	spreadAngle float64,
	bulletCount int,
	speed float64,
	damage float64,
	color string,
) []*models.Bullet {
	bullets := make([]*models.Bullet, bulletCount)
	baseAngle := math.Atan2(baseDirection.Y, baseDirection.X)
	
	for i := 0; i < bulletCount; i++ {
		angle := baseAngle + (pg.rand.Float64()-0.5)*spreadAngle
		speedVariation := speed * (0.8 + pg.rand.Float64()*0.4)
		vel := models.Vector{
			X: math.Cos(angle) * speedVariation,
			Y: math.Sin(angle) * speedVariation,
		}
		bullets[i] = pg.pool.GetBullet(origin, vel, damage, 4, models.PatternRandom, false, color)
	}
	
	return bullets
}

func (pg *PatternGenerator) GenerateHoming(
	origin models.Vector,
	targetPos models.Vector,
	speed float64,
	turnRate float64,
	damage float64,
	targetID string,
	color string,
) *models.Bullet {
	direction := targetPos.Sub(origin).Normalize()
	vel := direction.Mul(speed)
	bullet := pg.pool.GetBullet(origin, vel, damage, 8, models.PatternHoming, false, color)
	bullet.HomingTarget = targetID
	bullet.TurnRate = turnRate
	return bullet
}

func (pg *PatternGenerator) GenerateLaser(
	origin models.Vector,
	direction models.Vector,
	width float64,
	damage float64,
	warningTime float64,
	duration float64,
) *models.Laser {
	return pg.pool.GetLaser(origin, direction, width, damage, warningTime, duration)
}

func UpdateHomingBullet(bullet *models.Bullet, targetPos models.Vector, dt float64) {
	if bullet.HomingTarget == "" {
		return
	}
	
	desiredDir := targetPos.Sub(bullet.Position).Normalize()
	currentDir := bullet.Velocity.Normalize()
	
	dot := currentDir.Dot(desiredDir)
	if dot < 0.999 {
		cross := currentDir.X*desiredDir.Y - currentDir.Y*desiredDir.X
		rotateDir := 1.0
		if cross < 0 {
			rotateDir = -1.0
		}
		
		rotateAmount := bullet.TurnRate * dt
		currentAngle := math.Atan2(currentDir.Y, currentDir.X)
		newAngle := currentAngle + rotateAmount*rotateDir
		
		speed := bullet.Velocity.Length()
		bullet.Velocity = models.Vector{
			X: math.Cos(newAngle) * speed,
			Y: math.Sin(newAngle) * speed,
		}
	}
}
