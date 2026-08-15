package models

import "testing"

func TestCloneIDs_DoesNotShareBackingArray(t *testing.T) {
	orig := []string{"p1", "p2"}
	cloned := CloneIDs(orig)
	cloned[0] = "x"
	if orig[0] != "p1" {
		t.Fatalf("orig[0]=%q, want p1", orig[0])
	}
}

func TestParseBulletPattern_UnknownErrors(t *testing.T) {
	_, err := ParseBulletPattern("zigzag")
	if err == nil {
		t.Fatal("unknown pattern should return error")
	}
}

func TestPlayerIsAlive_NilIsDead(t *testing.T) {
	if PlayerIsAlive(nil) {
		t.Fatal("nil player should not be alive")
	}
}
