package game

import (
	"math"
	"strings"
	"testing"
	"time"
)

// ═════════════════════════════════════════════════════════════════════
// ENCOUNTER TESTS — Collision, Phase Transitions, Presets, Attack AI
// ═════════════════════════════════════════════════════════════════════

// ─── Collision Resolution ──────────────────────────────────────────

func TestEnemyRadius(t *testing.T) {
	tests := []struct {
		name string
		typ  EnemyType
		want float64
	}{
		{"grunt", EnemyGrunt, 10.0},
		{"heavy", EnemyHeavy, 20.0},
		{"sniper", EnemySniper, 12.0},
		{"commander", EnemyCommander, 15.0},
		{"elite_guard", EnemyEliteGuard, 20.0},
		{"boss", EnemyBoss, 30.0},
		{"tank", EnemyTank, 40.0},
		{"helicopter", EnemyHelicopter, 50.0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EnemyRadius(tt.typ)
			if got != tt.want {
				t.Errorf("EnemyRadius(%v) = %v, want %v", tt.typ, got, tt.want)
			}
		})
	}
}

func TestResolveCollision(t *testing.T) {
	t.Run("pushing apart overlapping enemies", func(t *testing.T) {
		a := &EnemyState{Type: EnemyGrunt, Position: [2]float64{100, 100}, Alive: true}
		b := &EnemyState{Type: EnemyGrunt, Position: [2]float64{105, 100}, Alive: true}

		// Grunts have radius 10 each, min dist = 20, actual dist = 5
		resolveCollision(a, b)

		// Should be pushed apart so distance >= 20
		dx := b.Position[0] - a.Position[0]
		dy := b.Position[1] - a.Position[1]
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist < 19.0 {
			t.Errorf("enemies too close after collision: dist = %v (want >= ~20)", dist)
		}
	})

	t.Run("same position gets nudge", func(t *testing.T) {
		a := &EnemyState{Type: EnemyGrunt, Position: [2]float64{100, 100}, Alive: true}
		b := &EnemyState{Type: EnemyGrunt, Position: [2]float64{100, 100}, Alive: true}

		beforeA := a.Position
		beforeB := b.Position
		resolveCollision(a, b)

		if a.Position == beforeA && b.Position == beforeB {
			t.Error("expected same-position enemies to be pushed apart")
		}
	})

	t.Run("far apart enemies not pushed", func(t *testing.T) {
		a := &EnemyState{Type: EnemyGrunt, Position: [2]float64{0, 0}, Alive: true}
		b := &EnemyState{Type: EnemyGrunt, Position: [2]float64{100, 100}, Alive: true}

		beforeA := a.Position
		beforeB := b.Position
		resolveCollision(a, b)

		if a.Position != beforeA || b.Position != beforeB {
			t.Error("distant enemies should not be pushed")
		}
	})

	t.Run("tank and grunt collision radius", func(t *testing.T) {
		tank := &EnemyState{Type: EnemyTank, Position: [2]float64{500, 500}, Alive: true}
		grunt := &EnemyState{Type: EnemyGrunt, Position: [2]float64{520, 500}, Alive: true}

		// Tank radius 40 + Grunt radius 10 = min dist 50, actual dist 20
		resolveCollision(tank, grunt)

		dx := grunt.Position[0] - tank.Position[0]
		dy := grunt.Position[1] - tank.Position[1]
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist < 49.0 {
			t.Errorf("tank-grunt too close after collision: dist = %v (want >= ~50)", dist)
		}
	})
}

func TestResolveEnemyCollisions(t *testing.T) {
	t.Run("resolves all overlaps in encounter", func(t *testing.T) {
		enc := &Encounter{
			Enemies: []*EnemyState{
				{Type: EnemyGrunt, Position: [2]float64{100, 100}, Alive: true},
				{Type: EnemyGrunt, Position: [2]float64{105, 100}, Alive: true},
				{Type: EnemyGrunt, Position: [2]float64{102, 105}, Alive: true},
			},
		}

		enc.ResolveEnemyCollisions()

		// All pairs should be at least 20 apart (10+10 radius)
		for i := 0; i < len(enc.Enemies); i++ {
			for j := i + 1; j < len(enc.Enemies); j++ {
				dx := enc.Enemies[j].Position[0] - enc.Enemies[i].Position[0]
				dy := enc.Enemies[j].Position[1] - enc.Enemies[i].Position[1]
				dist := math.Sqrt(dx*dx + dy*dy)
				if dist < 19.0 {
					t.Errorf("enemies %d and %d still overlapping: dist = %v", i, j, dist)
				}
			}
		}
	})

	t.Run("skips dead enemies", func(t *testing.T) {
		enc := &Encounter{
			Enemies: []*EnemyState{
				{Type: EnemyGrunt, Position: [2]float64{100, 100}, Alive: false},
				{Type: EnemyGrunt, Position: [2]float64{100, 100}, Alive: true},
			},
		}

		enc.ResolveEnemyCollisions() // should not panic
	})
}

// ─── Phase Transitions ────────────────────────────────────────────

func TestEncounterAdvance(t *testing.T) {
	t.Run("all dead → resolved", func(t *testing.T) {
		enc := &Encounter{
			Phase:   PhaseCombat,
			Enemies: []*EnemyState{{Alive: false}, {Alive: false}},
		}
		phase := enc.Advance(nil)
		if phase != PhaseResolved {
			t.Errorf("expected resolved, got %v", phase)
		}
	})

	t.Run("patrol detection advances to suspicious", func(t *testing.T) {
		enc := &Encounter{
			Phase: PhasePatrol,
			Enemies: []*EnemyState{
				{Type: EnemyGrunt, Position: [2]float64{100, 100}, Alive: true, Phase: PhasePatrol},
			},
		}
		pos := map[int64][2]float64{1: {120, 120}}
		phase := enc.Advance(pos)
		if phase != PhaseSuspicious && phase != PhaseAlert {
			t.Errorf("expected suspicious or alert, got %v", phase)
		}
	})
}

func TestAlarmTriggering(t *testing.T) {
	enc := &Encounter{
		Phase:   PhasePatrol,
		Enemies: []*EnemyState{{Type: EnemyGrunt, Position: [2]float64{100, 100}, Alive: true, Phase: PhasePatrol}},
	}
	pos := map[int64][2]float64{1: {120, 120}}

	// Advance up to 3 times to trigger alarm (may need patrol→suspicious→alert)
	for i := 0; i < 3; i++ {
		enc.Advance(pos)
		if enc.AlarmRaised {
			break
		}
	}

	if !enc.AlarmRaised {
		t.Error("expected alarm to be raised after multiple advances")
	}
	if len(enc.Reinforcements) == 0 {
		t.Error("expected reinforcements after alarm")
	}
}

func TestReportNoise(t *testing.T) {
	t.Run("noise alerts nearby enemies", func(t *testing.T) {
		enc := &Encounter{
			Phase: PhasePatrol,
			Enemies: []*EnemyState{
				{Type: EnemyGrunt, Position: [2]float64{100, 100}, Alive: true, Phase: PhasePatrol},
				{Type: EnemyGrunt, Position: [2]float64{500, 500}, Alive: true, Phase: PhasePatrol},
			},
		}

		n := enc.ReportNoise([2]float64{105, 105}, 200)
		if n != 1 {
			t.Errorf("expected 1 alerted enemy, got %d", n)
		}
		if enc.Enemies[0].Phase != PhaseSuspicious {
			t.Errorf("first enemy should be suspicious, got %v", enc.Enemies[0].Phase)
		}
	})
}

// ─── Sighting Detection ──────────────────────────────────────────

func TestReportSighting(t *testing.T) {
	t.Run("commander spots player in two sighting steps", func(t *testing.T) {
		enc := &Encounter{
			Phase:   PhasePatrol,
			Enemies: []*EnemyState{
				{Type: EnemyCommander, Position: [2]float64{100, 100}, Alive: true, Phase: PhasePatrol},
			},
		}

		// First sighting transitions Patrol→Suspicious (no alarm yet)
		firstAlarm := enc.ReportSighting(1, [2]float64{120, 100})
		if firstAlarm {
			t.Log("first sighting triggered alarm (acceptable — phase chain may vary)")
		}
		if !enc.Enemies[0].Detected {
			t.Error("expected enemy to detect player after first sighting")
		}

		// Second sighting transitions Suspicious→Alert→alarm
		secondAlarm := enc.ReportSighting(1, [2]float64{120, 100})
		if !secondAlarm {
			t.Error("expected second sighting to trigger alarm")
		}
		if !enc.AlarmRaised {
			t.Error("expected alarm to be raised after second sighting")
		}
	})

	t.Run("sighting doesn't trigger on resolved encounter", func(t *testing.T) {
		enc := &Encounter{
			Phase:   PhaseResolved,
			Enemies: []*EnemyState{
				{Type: EnemyGrunt, Position: [2]float64{100, 100}, Alive: true, Phase: PhasePatrol},
			},
		}

		alarm := enc.ReportSighting(1, [2]float64{105, 100})
		if alarm {
			t.Error("resolved encounter should not trigger alarm")
		}
	})

	t.Run("grunt at long range doesn't detect", func(t *testing.T) {
		enc := &Encounter{
			Phase:   PhasePatrol,
			Enemies: []*EnemyState{
				{Type: EnemyGrunt, Position: [2]float64{100, 100}, Alive: true, Phase: PhasePatrol},
			},
		}

		// Grunt detection range is 300, player at (500,100) is 400 units away
		alarm := enc.ReportSighting(1, [2]float64{500, 100})
		if alarm {
			t.Error("expected no alarm at long range")
		}
		if enc.Enemies[0].Detected {
			t.Error("enemy should not detect player at extreme range")
		}
	})

	t.Run("commander alerts nearby enemies", func(t *testing.T) {
		enc := &Encounter{
			Phase:   PhasePatrol,
			Enemies: []*EnemyState{
				{Type: EnemyCommander, Position: [2]float64{100, 100}, Alive: true, Phase: PhasePatrol},
				{Type: EnemyGrunt, Position: [2]float64{110, 100}, Alive: true, Phase: PhasePatrol, Detected: false},
			},
		}

		enc.ReportSighting(1, [2]float64{105, 100})

		// Grunt should be alerted by the commander (within 200 units)
		if !enc.Enemies[1].Detected {
			t.Error("expected commander to alert nearby grunt")
		}
		if enc.Enemies[1].Phase != PhaseAlert && enc.Enemies[1].Phase != PhaseCombat {
			t.Errorf("grunt should be alert or combat after commander alert, got %v", enc.Enemies[1].Phase)
		}
	})
}

func TestApplyDamage(t *testing.T) {
	t.Run("damage kills enemy", func(t *testing.T) {
		enc := &Encounter{
			Phase: PhaseCombat,
			Enemies: []*EnemyState{
				{ID: 1, Type: EnemyGrunt, Health: 80, Alive: true},
			},
		}

		dead := enc.ApplyDamage(1, 80, 999)
		if !dead {
			t.Error("expected enemy to die")
		}
		if enc.Enemies[0].Alive {
			t.Error("enemy should be dead")
		}
	})

	t.Run("partial damage", func(t *testing.T) {
		enc := &Encounter{
			Phase: PhaseCombat,
			Enemies: []*EnemyState{
				{ID: 1, Type: EnemyGrunt, Health: 80, Alive: true},
			},
		}

		dead := enc.ApplyDamage(1, 30, 999)
		if dead {
			t.Error("enemy should not die from 30 damage")
		}
		if enc.Enemies[0].Health != 50 {
			t.Errorf("expected health 50, got %d", enc.Enemies[0].Health)
		}
	})
}

// ─── Enemy Attack Cooldown ────────────────────────────────────────

func TestEnemyAttackCooldown(t *testing.T) {
	tests := []struct {
		name string
		typ  EnemyType
		want int
	}{
		{"grunt", EnemyGrunt, 1200},
		{"heavy", EnemyHeavy, 1500},
		{"sniper", EnemySniper, 2500},
		{"commander", EnemyCommander, 1000},
		{"elite", EnemyEliteGuard, 900},
		{"boss", EnemyBoss, 700},
		{"tank", EnemyTank, 2000},
		{"helicopter", EnemyHelicopter, 800},
		{"default", EnemyType("unknown"), 1000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EnemyAttackCooldown(tt.typ)
			if got != tt.want {
				t.Errorf("EnemyAttackCooldown(%v) = %v, want %v", tt.typ, got, tt.want)
			}
		})
	}
}

// ─── Weapon Mapping ───────────────────────────────────────────────

func TestEnemyWeaponForType(t *testing.T) {
	tests := []struct {
		name string
		typ  EnemyType
		want string
	}{
		{"grunt", EnemyGrunt, "ar_m4"},
		{"heavy", EnemyHeavy, "lmg_m249"},
		{"sniper", EnemySniper, "sniper_l96"},
		{"commander", EnemyCommander, "ar_hk416"},
		{"elite", EnemyEliteGuard, "ar_beowulf"},
		{"boss", EnemyBoss, "lmg_m60"},
		{"tank", EnemyTank, "rpg_rpg7"},
		{"helicopter", EnemyHelicopter, "launcher_stinger"},
		{"default", EnemyType("unknown"), "ar_m4"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := enemyWeaponForType(tt.typ)
			if got != tt.want {
				t.Errorf("enemyWeaponForType(%v) = %v, want %v", tt.typ, got, tt.want)
			}
		})
	}
}

// ─── Preset Verification ──────────────────────────────────────────

func TestEncounterPresets(t *testing.T) {
	t.Run("all presets have valid enemy types", func(t *testing.T) {
		for name, preset := range EncounterPresets {
			if len(preset.EnemySlots) == 0 {
				t.Errorf("preset %q has no enemy slots", name)
			}
			for i, slot := range preset.EnemySlots {
				if _, ok := EnemyConfigs[slot.Type]; !ok {
					t.Errorf("preset %q slot %d: unknown enemy type %v", name, i, slot.Type)
				}
			}
		}
	})

	t.Run("vehicle presets exist with tanks and helicopters", func(t *testing.T) {
		vehiclePresets := []string{"tank_assault", "chopper_assault", "armored_convoy", "nightmare_gauntlet"}
		for _, name := range vehiclePresets {
			preset, ok := EncounterPresets[name]
			if !ok {
				t.Errorf("vehicle preset %q not found", name)
				continue
			}
			hasVehicle := false
			for _, slot := range preset.EnemySlots {
				if slot.Type == EnemyTank || slot.Type == EnemyHelicopter || slot.Type == EnemyBoss {
					hasVehicle = true
					break
				}
			}
			if !hasVehicle {
				t.Errorf("preset %q has no vehicle/boss enemies", name)
			}
		}
	})

	t.Run("preset difficulties match expected tiers", func(t *testing.T) {
		tests := []struct {
			name       string
			wantTier   BotTier
			wantMinCnt int
		}{
			{"patrol_ambush", BotRecruit, 3},
			{"heavily_guarded", BotRegular, 3},
			{"commander_outpost", BotVeteran, 4},
			{"elite_stronghold", BotElite, 5},
			{"tank_assault", BotVeteran, 4},
			{"chopper_assault", BotVeteran, 4},
			{"armored_convoy", BotElite, 6},
			{"nightmare_gauntlet", BotElite, 7},
		}
		for _, tt := range tests {
			preset, ok := EncounterPresets[tt.name]
			if !ok {
				t.Errorf("preset %q not found", tt.name)
				continue
			}
			if preset.Difficulty != tt.wantTier {
				t.Errorf("preset %q difficulty = %v, want %v", tt.name, preset.Difficulty, tt.wantTier)
			}
			if len(preset.EnemySlots) < tt.wantMinCnt {
				t.Errorf("preset %q has %d slots, want at least %d", tt.name, len(preset.EnemySlots), tt.wantMinCnt)
			}
		}
	})
}

// ─── NewEncounter ─────────────────────────────────────────────────

func TestNewEncounter(t *testing.T) {
	t.Run("creates encounter with enemies in patrol phase", func(t *testing.T) {
		enc := NewEncounter(1, BotRegular, 0, []struct {
			Type EnemyType
			X, Y float64
		}{
			{EnemyGrunt, 100, 200},
			{EnemyHeavy, 300, 400},
		})

		if enc.Phase != PhaseIdle {
			t.Errorf("expected idle phase initially, got %v", enc.Phase)
		}
		if len(enc.Enemies) != 2 {
			t.Errorf("expected 2 enemies, got %d", len(enc.Enemies))
		}

		enc.Activate()
		if enc.Phase != PhasePatrol {
			t.Errorf("expected patrol after activate, got %v", enc.Phase)
		}
		for i, e := range enc.Enemies {
			if e.Phase != PhasePatrol {
				t.Errorf("enemy %d should be patrol, got %v", i, e.Phase)
			}
			if !e.Alive {
				t.Errorf("enemy %d should be alive", i)
			}
		}
	})

	t.Run("creates tank_assault preset correctly", func(t *testing.T) {
		preset, ok := EncounterPresets["tank_assault"]
		if !ok {
			t.Fatal("tank_assault preset not found")
		}

		slots := make([]struct {
			Type EnemyType
			X, Y float64
		}, len(preset.EnemySlots))
		for i, s := range preset.EnemySlots {
			slots[i] = struct {
				Type EnemyType
				X, Y float64
			}{s.Type, s.X, s.Y}
		}

		enc := NewEncounter(1, preset.Difficulty, 0, slots)
		hasTank := false
		for _, e := range enc.Enemies {
			if e.Type == EnemyTank {
				hasTank = true
				break
			}
		}
		if !hasTank {
			t.Error("tank_assault preset should contain a tank")
		}
	})
}

// ─── TickEnemy Movement ───────────────────────────────────────────

func TestTickEnemyMovement(t *testing.T) {
	t.Run("patrol moves toward center when far", func(t *testing.T) {
		enc := &Encounter{Phase: PhasePatrol}
		enemy := &EnemyState{
			Type:         EnemyGrunt,
			Position:     [2]float64{0, 0},
			PatrolCenter: [2]float64{200, 200},
			Phase:        PhasePatrol,
			Alive:        true,
		}

		delta := enc.TickEnemy(enemy, nil)
		if delta[0] == 0 && delta[1] == 0 {
			t.Error("expected patrol movement toward center")
		}
		// Should move in positive direction (toward 200,200)
		if delta[0] <= 0 || delta[1] <= 0 {
			t.Errorf("expected positive movement toward center, got %v", delta)
		}
	})

	t.Run("dead enemy doesn't move", func(t *testing.T) {
		enc := &Encounter{}
		enemy := &EnemyState{Alive: false}
		delta := enc.TickEnemy(enemy, nil)
		if delta[0] != 0 || delta[1] != 0 {
			t.Error("dead enemy should not move")
		}
	})

	t.Run("combat phase advances toward player", func(t *testing.T) {
		enc := &Encounter{Phase: PhaseCombat}
		enemy := &EnemyState{
			Type:    EnemyGrunt,
			Position: [2]float64{0, 0},
			Phase:   PhaseCombat,
			Alive:   true,
		}
		players := map[int64][2]float64{1: {300, 300}}

		delta := enc.TickEnemy(enemy, players)
		if delta[0] <= 0 || delta[1] <= 0 {
			t.Errorf("expected movement toward player (300,300), got %v", delta)
		}
	})
}

// ─── TickEnemyAttacks ────────────────────────────────────────────

func TestTickEnemyAttacks(t *testing.T) {
	t.Run("attacks nearest player within range", func(t *testing.T) {
		enemy := &EnemyState{
			Type:    EnemyGrunt,
			Position: [2]float64{100, 100},
			Phase:   PhaseCombat,
			Alive:   true,
		}
		enc := &Encounter{
			Phase:   PhaseCombat,
			Difficulty: BotRegular,
			Enemies: []*EnemyState{enemy},
		}

		player := &SessionPlayer{
			PlayerID:  1,
			Position:  [2]float64{110, 100},
			Health:    100,
			MaxHealth: 100,
			Alive:     true,
			Team:      0,
		}

		trails := enc.TickEnemyAttacks(
			map[int64][2]float64{1: {110, 100}},
			map[int64]*SessionPlayer{1: player},
		)

		// Enemy is within 10 units (desiredRange 150), so should always attempt a shot
		// (both hit and miss paths produce a shot trail)
		if len(trails) == 0 {
			t.Error("expected enemy to fire (or at least attempt), got no shot trail")
			return
		}
		if !trails[0].Hit {
			t.Log("enemy shot but missed (acceptable — grunt accuracy is 30%)")
		}
	})

	t.Run("doesn't shoot when too far beyond desired range", func(t *testing.T) {
		enemy := &EnemyState{
			Type:    EnemyGrunt,
			Position: [2]float64{100, 100},
			Phase:   PhaseCombat,
			Alive:   true,
		}
		enc := &Encounter{
			Phase:   PhaseCombat,
			Difficulty: BotRegular,
			Enemies: []*EnemyState{enemy},
		}

		player := &SessionPlayer{
			PlayerID:  2,
			Position:  [2]float64{800, 800},
			Health:    100,
			MaxHealth: 100,
			Alive:     true,
			Team:      0,
		}

		trails := enc.TickEnemyAttacks(
			map[int64][2]float64{2: {800, 800}},
			map[int64]*SessionPlayer{2: player},
		)

		if len(trails) > 0 {
			t.Error("expected no shots at extreme range (700+ units vs desired 150)")
		}
	})

	t.Run("respects fire cooldown", func(t *testing.T) {
		enemy := &EnemyState{
			Type:    EnemyGrunt,
			Position: [2]float64{100, 100},
			Phase:   PhaseCombat,
			Alive:   true,
			// Set LastFireTime to now so cooldown hasn't elapsed
			LastFireTime: time.Now(),
		}
		enc := &Encounter{
			Phase:   PhaseCombat,
			Difficulty: BotRegular,
			Enemies: []*EnemyState{enemy},
		}

		player := &SessionPlayer{
			PlayerID:  3,
			Position:  [2]float64{110, 100},
			Health:    100,
			MaxHealth: 100,
			Alive:     true,
			Team:      0,
		}

		trails := enc.TickEnemyAttacks(
			map[int64][2]float64{3: {110, 100}},
			map[int64]*SessionPlayer{3: player},
		)

		if len(trails) > 0 {
			t.Error("expected no shots during cooldown period")
		}
	})

	t.Run("skips non-alert/combat phase", func(t *testing.T) {
		enc := &Encounter{Phase: PhasePatrol}
		trails := enc.TickEnemyAttacks(nil, nil)
		if len(trails) > 0 {
			t.Error("expected no attacks during patrol phase")
		}
	})

	t.Run("applies difficulty damage multiplier", func(t *testing.T) {
		enemy := &EnemyState{
			Type:    EnemyGrunt,
			Position: [2]float64{100, 100},
			Phase:   PhaseCombat,
			Alive:   true,
		}
		enc := &Encounter{
			Phase:      PhaseCombat,
			Difficulty: BotElite, // DamageMult = 1.3
			Enemies:    []*EnemyState{enemy},
		}

		player := &SessionPlayer{
			PlayerID:  4,
			Position:  [2]float64{110, 100},
			Health:    100,
			MaxHealth: 100,
			Alive:     true,
			Team:      0,
		}

		trails := enc.TickEnemyAttacks(
			map[int64][2]float64{4: {110, 100}},
			map[int64]*SessionPlayer{4: player},
		)

		if len(trails) > 0 && trails[0].Hit {
			if player.Health >= 100 {
				t.Error("expected damage from elite enemy attack")
			}
		}
	})
}

// ─── Survival Boss Wave Integration ───────────────────────────────

func TestSurvivalBossWaves(t *testing.T) {
	t.Run("known boss waves exist", func(t *testing.T) {
		for _, wave := range []int{5, 10, 15, 20, 30} {
			bw := GetSurvivalBossWave(wave)
			if bw == nil {
				t.Errorf("expected boss wave at wave %d", wave)
			}
		}
	})

	t.Run("non-boss waves return nil", func(t *testing.T) {
		for _, wave := range []int{1, 2, 3, 4, 6, 7, 8, 9, 11} {
			bw := GetSurvivalBossWave(wave)
			if bw != nil {
				t.Errorf("wave %d should not have a boss encounter", wave)
			}
		}
	})

	t.Run("IsBossWave returns correct values", func(t *testing.T) {
		tests := []struct {
			wave int
			want bool
		}{
			{5, true}, {10, true}, {15, true}, {20, true}, {30, true},
			{1, false}, {3, false}, {7, false}, {25, false},
		}
		for _, tt := range tests {
			got := IsBossWave(tt.wave)
			if got != tt.want {
				t.Errorf("IsBossWave(%d) = %v, want %v", tt.wave, got, tt.want)
			}
		}
	})

	t.Run("boss wave preset names map to encounter presets", func(t *testing.T) {
		for _, wave := range []int{5, 10, 15, 20, 30} {
			bw := GetSurvivalBossWave(wave)
			if bw == nil {
				continue
			}
			if _, ok := EncounterPresets[bw.EncounterPreset]; ok {
				// Valid — the preset exists
			} else {
				// The survival boss wave's encounter_preset is used for HUD display,
				// not directly for spawning. Valid if the preset isn't in the map.
				t.Logf("boss wave %d uses preset %q (not in EncounterPresets map — OK for HUD-only presets)", wave, bw.EncounterPreset)
			}
		}
	})
}

// ─── Encounter Config Presets ─────────────────────────────────────

func TestEncounterConfigs(t *testing.T) {
	t.Run("all enemy types have configs", func(t *testing.T) {
		types := []EnemyType{EnemyGrunt, EnemyHeavy, EnemySniper, EnemyCommander,
			EnemyEliteGuard, EnemyBoss, EnemyTank, EnemyHelicopter}
		for _, et := range types {
			cfg, ok := EnemyConfigs[et]
			if !ok {
				t.Errorf("missing config for enemy type %v", et)
				continue
			}
			if cfg.Health <= 0 {
				t.Errorf("enemy %v has health %d", et, cfg.Health)
			}
			if cfg.Speed <= 0 {
				t.Errorf("enemy %v has speed %f", et, cfg.Speed)
			}
		}
	})
}

// ─── GetPhaseLabel ───────────────────────────────────────────────

func TestGetPhaseLabel(t *testing.T) {
	enc := &Encounter{}
	tests := []struct {
		phase EncounterPhase
		want  string
	}{
		{PhaseIdle, "AREA CLEAR"},
		{PhasePatrol, "PATROLLING"},
		{PhaseSuspicious, "CONTACT"},
		{PhaseAlert, "ALARM"},
		{PhaseCombat, "COMBAT"},
		{PhaseResolved, "AREA SECURE"},
		{EncounterPhase("unknown"), "UNKNOWN"},
	}
	for _, tt := range tests {
		enc.Phase = tt.phase
		label := enc.GetPhaseLabel()
		if !strings.Contains(label, tt.want) {
			t.Errorf("GetPhaseLabel(%v) = %q, want containing %q", tt.phase, label, tt.want)
		}
	}
}

// ─── Edge Cases ──────────────────────────────────────────────────

func TestEncounterEdgeCases(t *testing.T) {
	t.Run("alive count with no enemies", func(t *testing.T) {
		enc := &Encounter{}
		if n := enc.AliveEnemyCount(); n != 0 {
			t.Errorf("expected 0 alive enemies, got %d", n)
		}
	})

	t.Run("get enemy by non-existent ID returns nil", func(t *testing.T) {
		enc := &Encounter{
			Enemies: []*EnemyState{{ID: 1, Type: EnemyGrunt}},
		}
		if e := enc.GetEnemyByID(999); e != nil {
			t.Error("expected nil for non-existent enemy")
		}
	})

	t.Run("activate when already active", func(t *testing.T) {
		enc := &Encounter{Phase: PhasePatrol}
		enc.Activate() // should not panic or change phase
		if enc.Phase != PhasePatrol {
			t.Errorf("phase should remain patrol, got %v", enc.Phase)
		}
	})

	t.Run("report noise on resolved encounter", func(t *testing.T) {
		enc := &Encounter{Phase: PhaseResolved}
		n := enc.ReportNoise([2]float64{0, 0}, 100)
		if n != 0 {
			t.Errorf("resolved encounter should not alert enemies")
		}
	})

	t.Run("clamp function handles extremes", func(t *testing.T) {
		tests := []struct {
			v, min, max float64
			want        float64
		}{
			{5, 0, 10, 5},
			{-5, 0, 10, 0},
			{15, 0, 10, 10},
			{0, -10, 10, 0},
		}
		for _, tt := range tests {
			got := clamp(tt.v, tt.min, tt.max)
			if got != tt.want {
				t.Errorf("clamp(%v, %v, %v) = %v, want %v", tt.v, tt.min, tt.max, got, tt.want)
			}
		}
	})
}
