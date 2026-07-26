package game

import "testing"

func TestApplyXPLevelUps(t *testing.T) {
	level, xp := ApplyXP(1, 900, 500)
	if level != 2 || xp != 400 {
		t.Fatalf("expected level 2 / 400 xp, got %d / %d", level, xp)
	}
}

func TestApplyXPMultiLevel(t *testing.T) {
	level, xp := ApplyXP(1, 0, 2500)
	if level != 3 || xp != 500 {
		t.Fatalf("expected level 3 / 500 xp, got %d / %d", level, xp)
	}
}

func TestApplyXPMaxLevelCap(t *testing.T) {
	level, xp := ApplyXP(100, 999, 5000)
	if level != 100 || xp != 999 {
		t.Fatalf("expected capped at level 100 / 999 xp, got %d / %d", level, xp)
	}
}
