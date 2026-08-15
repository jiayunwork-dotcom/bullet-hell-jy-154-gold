package game

import (
	"math"
	"testing"

	"bullet-hell/models"
)

func TestCircleCollision_UsesEuclideanDistance(t *testing.T) {
	a := Circle{X: 0, Y: 0, Radius: 1}
	b := Circle{X: 1.5, Y: 0, Radius: 1}
	if !CircleCollision(a, b) {
		t.Fatal("circles 1.5 apart with r=1+1 should collide")
	}
}

func TestGenerateFan_FirstAndLastSpanFullAngle(t *testing.T) {
	pg := NewPatternGenerator(NewObjectPool())
	bullets := pg.GenerateFan(
		models.Vector{X: 0, Y: 0},
		models.Vector{X: 1, Y: 0},
		math.Pi,
		3,
		10,
		1,
		"#fff",
	)
	if len(bullets) != 3 {
		t.Fatalf("len=%d, want 3", len(bullets))
	}
	a0 := math.Atan2(bullets[0].Velocity.Y, bullets[0].Velocity.X)
	a2 := math.Atan2(bullets[2].Velocity.Y, bullets[2].Velocity.X)
	span := a2 - a0
	if span < 0 {
		span = -span
	}
	if span < 3.0 || span > 3.3 {
		t.Fatalf("fan span=%v, want π≈3.14", span)
	}
}
