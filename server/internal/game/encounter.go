package game

import (
	"math"
	"math/rand/v2"
	"sync"
	"time"
)

// ═════════════════════════════════════════════════════════════════════
// ENCOUNTER FINITE STATE MACHINE
// ═════════════════════════════════════════════════════════════════════
//
// Phase progression:
//   IDLE ──(enter zone)──→ PATROL ──(hear noise/sight)──→ SUSPICIOUS
//   SUSPICIOUS ──(confirm threat)──→ ALERT ──(alarm triggered)──→ COMBAT
//   COMBAT ──(all enemies dead/escaped)──→ RESOLVED
//
// Alarm: After ALERT phase, reinforcements spawn after a delay.
// Friendly fire: ProcessShoot already blocks same-team targeting.
// ═════════════════════════════════════════════════════════════════════

type EncounterPhase string

const (
	PhaseIdle        EncounterPhase = "idle"
	PhasePatrol      EncounterPhase = "patrol"       // Enemies patrolling, unaware
	PhaseSuspicious  EncounterPhase = "suspicious"    // Heard something, investigating
	PhaseAlert       EncounterPhase = "alert"         // Spotted player, calling reinforcements
	PhaseCombat      EncounterPhase = "combat"        // Full engagement
	PhaseResolved    EncounterPhase = "resolved"      // All enemies neutralized or escaped
)

// EnemyType defines the class of an enemy in an encounter.
type EnemyType string

const (
	EnemyGrunt      EnemyType = "grunt"
	EnemyHeavy      EnemyType = "heavy"
	EnemySniper     EnemyType = "sniper"
	EnemyCommander  EnemyType = "commander"
	EnemyEliteGuard EnemyType = "elite_guard" // elite unit, high stats
	EnemyBoss       EnemyType = "boss"        // boss enemy with phases
	EnemyTank       EnemyType = "tank"        // armoured vehicle
	EnemyHelicopter EnemyType = "helicopter"   // attack helicopter
)

// EnemyConfig holds per-type stats for encounter enemies.
type EnemyConfig struct {
	Type        EnemyType
	Name        string
	Health      int
	DamageMult  float64
	Accuracy    float64 // 0-1
	DetectionRange int  // how far they can detect the player
	HearingRange    int  // how far they can hear gunshots
	Speed       float64
	AlertOthers bool // when alerted, alerts nearby enemies too
}

var EnemyConfigs = map[EnemyType]EnemyConfig{
	EnemyGrunt: {
		Type: EnemyGrunt, Name: "Grunt", Health: 80, DamageMult: 0.8,
		Accuracy: 0.3, DetectionRange: 300, HearingRange: 400,
		Speed: 35, AlertOthers: false,
	},
	EnemyHeavy: {
		Type: EnemyHeavy, Name: "Heavy", Health: 200, DamageMult: 1.2,
		Accuracy: 0.35, DetectionRange: 250, HearingRange: 350,
		Speed: 20, AlertOthers: false,
	},
	EnemySniper: {
		Type: EnemySniper, Name: "Sniper", Health: 60, DamageMult: 1.5,
		Accuracy: 0.7, DetectionRange: 600, HearingRange: 500,
		Speed: 15, AlertOthers: false,
	},
	EnemyCommander: {
		Type: EnemyCommander, Name: "Commander", Health: 100, DamageMult: 1.0,
		Accuracy: 0.5, DetectionRange: 350, HearingRange: 500,
		Speed: 30, AlertOthers: true,
	},
	EnemyEliteGuard: {
		Type: EnemyEliteGuard, Name: "Elite Guard", Health: 350, DamageMult: 1.5,
		Accuracy: 0.55, DetectionRange: 400, HearingRange: 500,
		Speed: 30, AlertOthers: true,
	},
	EnemyBoss: {
		Type: EnemyBoss, Name: "BOSS", Health: 5000, DamageMult: 2.5,
		Accuracy: 0.85, DetectionRange: 500, HearingRange: 600,
		Speed: 20, AlertOthers: true,
	},
	EnemyTank: {
		Type: EnemyTank, Name: "Tank", Health: 2000, DamageMult: 3.0,
		Accuracy: 0.60, DetectionRange: 450, HearingRange: 600,
		Speed: 12, AlertOthers: true,
	},
	EnemyHelicopter: {
		Type: EnemyHelicopter, Name: "Helicopter", Health: 800, DamageMult: 2.0,
		Accuracy: 0.70, DetectionRange: 600, HearingRange: 800,
		Speed: 50, AlertOthers: true,
	},
}

// EnemyState tracks a single enemy in an encounter.
type EnemyState struct {
	ID          int64         `json:"id"`
	Type        EnemyType     `json:"type"`
	Name        string        `json:"name"`
	Health      int           `json:"health"`
	MaxHealth   int           `json:"max_health"`
	Position    [2]float64    `json:"position"`
	Phase       EncounterPhase `json:"phase"`       // individual awareness
	Alive       bool          `json:"alive"`
	Detected    bool          `json:"detected"`     // has detected the player
	LastKnownPos [2]float64   `json:"last_known_pos"`
	TargetID    int64         `json:"target_id"`    // who they're targeting
	PatrolCenter [2]float64   `json:"patrol_center"` // home position for patrol
	LastFireTime time.Time    `json:"-"`             // last time this enemy fired (for cooldown)
}

// EnemyAttackCooldown returns the fire rate interval (in ms) for an enemy type.
// This controls how often enemies can shoot at players.
func EnemyAttackCooldown(eType EnemyType) int {
	switch eType {
	case EnemyGrunt:
		return 1200  // slow, erratic fire
	case EnemyHeavy:
		return 1500  // heavy weapons fire slower
	case EnemySniper:
		return 2500  // careful aimed shots
	case EnemyCommander:
		return 1000  // skilled, dangerous
	case EnemyEliteGuard:
		return 900   // elite fire rate
	case EnemyBoss:
		return 700   // boss barrage
	case EnemyTank:
		return 2000  // main cannon reload
	case EnemyHelicopter:
		return 800   // rapid minigun fire
	default:
		return 1000
	}
}

// ReinforcementWave defines a group of enemies that spawn during alarm.
type ReinforcementWave struct {
	DelayMs    int         // ms after alarm before this wave arrives
	Enemies    []EnemyType // types of enemies in this wave
	SpawnPos   [2]float64
	Spawned    bool
}

// Encounter is the core FSM for a single combat encounter.
type Encounter struct {
	ID            int64            `json:"id"`
	SessionID     int64            `json:"session_id"`
	Phase         EncounterPhase   `json:"phase"`
	Enemies       []*EnemyState    `json:"enemies"`
	Difficulty    BotTier          `json:"difficulty"`
	AlarmRaised   bool             `json:"alarm_raised"`
	AlarmTime     time.Time        `json:"-"` // when alarm was raised
	Reinforcements []ReinforcementWave `json:"-"`
	PlayerTeam    int              `json:"-"` // which team are the players on
	mu            sync.Mutex       `json:"-"`
	PhaseDialogue map[string]string `json:"-"` // campaign phase dialogue for real-time HUD updates
}

// ─── Encounter Creation ──────────────────────────────────────────────

var nextEncounterID int64 = 1

// NewEncounter creates a fresh encounter with enemies in PhasePatrol.
// enemies is a list of (type, x, y) tuples defining the patrol layout.
func NewEncounter(sessionID int64, difficulty BotTier, playerTeam int, enemySlots []struct {
	Type EnemyType
	X, Y float64
}) *Encounter {
	e := &Encounter{
		ID:         nextEncounterID,
		SessionID:  sessionID,
		Phase:      PhaseIdle,
		Difficulty: difficulty,
		AlarmRaised: false,
		PlayerTeam: playerTeam,
	}
	nextEncounterID++

	conf := BotConfigs[difficulty]

	for i, slot := range enemySlots {
		cfg, ok := EnemyConfigs[slot.Type]
		if !ok {
			cfg = EnemyConfigs[EnemyGrunt]
		}

		adjustedHealth := int(float64(cfg.Health) * conf.HealthMult)
		enemy := &EnemyState{
			ID:           int64(i+1) + e.ID*1000,
			Type:         slot.Type,
			Name:         cfg.Name,
			Health:       adjustedHealth,
			MaxHealth:    adjustedHealth,
			Position:     [2]float64{slot.X, slot.Y},
			Phase:        PhasePatrol,
			Alive:        true,
			Detected:     false,
			PatrolCenter: [2]float64{slot.X, slot.Y},
		}
		e.Enemies = append(e.Enemies, enemy)
	}

	return e
}

// ─── Phase Transitions ─────────────────────────────────────────────

// Activate moves the encounter from Idle to Patrol (all enemies start patrolling).
func (e *Encounter) Activate() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.Phase == PhaseIdle {
		e.Phase = PhasePatrol
		for _, enemy := range e.Enemies {
			if enemy.Alive {
				enemy.Phase = PhasePatrol
			}
		}
	}
}

// ReportNoise notifies the encounter that a loud noise happened at a position.
// Returns the number of enemies that became suspicious.
func (e *Encounter) ReportNoise(pos [2]float64, noiseRadius int) int {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.Phase == PhaseResolved {
		return 0
	}

	alerted := 0
	for _, enemy := range e.Enemies {
		if !enemy.Alive {
			continue
		}
		dx := enemy.Position[0] - pos[0]
		dy := enemy.Position[1] - pos[1]
		dist := int(dx*dx + dy*dy)

		cfg, ok := EnemyConfigs[enemy.Type]
		if !ok {
			cfg = EnemyConfigs[EnemyGrunt]
		}
		hearRange := cfg.HearingRange
		if noiseRadius > 0 {
			hearRange = noiseRadius
		}

		if dist < hearRange*hearRange && enemy.Phase == PhasePatrol {
			enemy.Phase = PhaseSuspicious
			enemy.LastKnownPos = pos
			alerted++
		}
	}

	if alerted > 0 && e.Phase != PhaseSuspicious && e.Phase != PhaseAlert && e.Phase != PhaseCombat {
		e.Phase = PhaseSuspicious
	}

	return alerted
}

// ReportSighting notifies the encounter that a player was seen at a position.
// Can trigger Alarm phase if the seer is a Commander or if enough enemies have seen the player.
func (e *Encounter) ReportSighting(playerID int64, playerPos [2]float64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.Phase == PhaseResolved {
		return false
	}

	triggeredAlarm := false

	for _, enemy := range e.Enemies {
		if !enemy.Alive {
			continue
		}

		dx := enemy.Position[0] - playerPos[0]
		dy := enemy.Position[1] - playerPos[1]
		dist := dx*dx + dy*dy

		cfg, ok := EnemyConfigs[enemy.Type]
		if !ok {
			cfg = EnemyConfigs[EnemyGrunt]
		}
		detectionRangeSq := float64(cfg.DetectionRange * cfg.DetectionRange)
		if dist < detectionRangeSq {
			if !enemy.Detected {
				enemy.Detected = true
			}
			enemy.TargetID = playerID
			enemy.LastKnownPos = playerPos

			switch e.Phase {
			case PhasePatrol:
				enemy.Phase = PhaseSuspicious
				e.Phase = PhaseSuspicious
			case PhaseSuspicious:
				enemy.Phase = PhaseAlert
				e.Phase = PhaseAlert
				e.triggerAlarm()
				triggeredAlarm = true
			case PhaseAlert, PhaseCombat:
				enemy.Phase = PhaseCombat
				e.Phase = PhaseCombat
			}

			// Commanders alert nearby enemies instantly
			if cfg.AlertOthers {
				for _, other := range e.Enemies {
					if other != enemy && other.Alive && !other.Detected {
						odx := other.Position[0] - enemy.Position[0]
						ody := other.Position[1] - enemy.Position[1]
						odist := odx*odx + ody*ody
						if odist < float64(200*200) {
							other.Detected = true
							other.TargetID = playerID
							other.LastKnownPos = playerPos
							if other.Phase == PhasePatrol || other.Phase == PhaseSuspicious {
								other.Phase = PhaseAlert
							}
							if e.Phase != PhaseCombat {
								e.Phase = PhaseAlert
							}
						}
					}
				}
			}
		}
	}

	// If the encounter is in Alert and we haven't triggered alarm yet, do it now
	if e.Phase == PhaseAlert && !e.AlarmRaised {
		e.triggerAlarm()
		triggeredAlarm = true
	}

	return triggeredAlarm
}

// triggerAlarm raises the alarm and schedules reinforcement waves.
func (e *Encounter) triggerAlarm() {
	if e.AlarmRaised {
		return
	}
	e.AlarmRaised = true
	e.AlarmTime = time.Now()

	// Schedule reinforcement waves based on difficulty
	waveCount := 1 + int(e.Difficulty) // Recruit=1, Regular=2, Veteran=3, Elite=4
	for i := 0; i < waveCount; i++ {
		wave := ReinforcementWave{
			DelayMs: 3000 + i*5000, // first wave in 3s, then every 5s
			SpawnPos: e.randomSpawnPosition(),
			Spawned:  false,
		}

		// Higher difficulty = tougher reinforcements
		numEnemies := 2 + i + rand.IntN(2)
		for j := 0; j < numEnemies; j++ {
			roll := rand.Float64()
			switch {
			case roll < 0.5:
				wave.Enemies = append(wave.Enemies, EnemyGrunt)
			case roll < 0.75:
				wave.Enemies = append(wave.Enemies, EnemyHeavy)
			case roll < 0.9:
				wave.Enemies = append(wave.Enemies, EnemySniper)
			default:
				wave.Enemies = append(wave.Enemies, EnemyCommander)
			}
		}

		e.Reinforcements = append(e.Reinforcements, wave)
	}
}

// TickReinforcements checks if any reinforcement waves are ready to spawn.
// Returns newly spawned enemies.
func (e *Encounter) TickReinforcements() []*EnemyState {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.AlarmRaised || e.Phase == PhaseResolved {
		return nil
	}

	var spawned []*EnemyState
	now := time.Now()
	elapsed := now.Sub(e.AlarmTime)

	conf := BotConfigs[e.Difficulty]

	for i := range e.Reinforcements {
		w := &e.Reinforcements[i]
		if w.Spawned {
			continue
		}
		if elapsed.Milliseconds() >= int64(w.DelayMs) {
			w.Spawned = true
			for _, eType := range w.Enemies {
				cfg, ok := EnemyConfigs[eType]
				if !ok {
					cfg = EnemyConfigs[EnemyGrunt]
				}
				adjustedHealth := int(float64(cfg.Health) * conf.HealthMult)
				jitterX := rand.Float64()*100 - 50
				jitterY := rand.Float64()*100 - 50

				enemy := &EnemyState{
					ID:           int64(len(e.Enemies)+1) + e.ID*1000,
					Type:         eType,
					Name:         cfg.Name,
					Health:       adjustedHealth,
					MaxHealth:    adjustedHealth,
					Position:     [2]float64{w.SpawnPos[0] + jitterX, w.SpawnPos[1] + jitterY},
					Phase:        PhaseCombat,
					Alive:        true,
					Detected:     true, // reinforcements know where the fight is
				}
				e.Enemies = append(e.Enemies, enemy)
				spawned = append(spawned, enemy)
			}
		}
	}

	return spawned
}

// Advance transitions the encounter to its next logical phase.
func (e *Encounter) Advance(playerPositions map[int64][2]float64) EncounterPhase {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.Phase == PhaseResolved {
		return PhaseResolved
	}

	// Check if all enemies are dead
	allDead := true
	for _, enemy := range e.Enemies {
		if enemy.Alive {
			allDead = false
			break
		}
	}
	if allDead {
		e.Phase = PhaseResolved
		return PhaseResolved
	}

	// Check if enemies can detect nearby players (including already-detected ones for phase escalation)
	anyWithinRange := false
	for _, enemy := range e.Enemies {
		if !enemy.Alive {
			continue
		}
		// For undetected enemies, check if they see a player
		if !enemy.Detected {
			for _, pos := range playerPositions {
				dx := enemy.Position[0] - pos[0]
				dy := enemy.Position[1] - pos[1]
				dist := dx*dx + dy*dy

				cfg, ok := EnemyConfigs[enemy.Type]
				if !ok {
					cfg = EnemyConfigs[EnemyGrunt]
				}

				if dist < float64(cfg.DetectionRange*cfg.DetectionRange) {
					enemy.Detected = true
					anyWithinRange = true
					if e.Phase == PhasePatrol {
						e.Phase = PhaseSuspicious
						enemy.Phase = PhaseSuspicious
					}
					break
				}
			}
		} else {
			// Already detected — mark that we have at least one detected enemy in range
			anyWithinRange = true
		}
	}

	// Phase escalation for detected enemies: Suspicious → Alert (with alarm)
	if anyWithinRange && e.Phase == PhaseSuspicious {
		e.Phase = PhaseAlert
		for _, enemy := range e.Enemies {
			if enemy.Alive && enemy.Phase == PhaseSuspicious {
				enemy.Phase = PhaseAlert
			}
		}
		if !e.AlarmRaised {
			e.triggerAlarm()
		}
	}

	// If alarm was raised and enough time passed, escalate to full combat
	if e.AlarmRaised && e.Phase != PhaseCombat {
		if time.Since(e.AlarmTime).Milliseconds() > 2000 {
			e.Phase = PhaseCombat
			for _, enemy := range e.Enemies {
				if enemy.Alive && enemy.Phase != PhaseCombat {
					enemy.Phase = PhaseCombat
				}
			}
		}
	}

	return e.Phase
}

// ─── Damage Handling ────────────────────────────────────────────────

// ApplyDamage deals damage to an enemy. Returns true if the enemy died.
func (e *Encounter) ApplyDamage(enemyID int64, damage int, attackerID int64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	for _, enemy := range e.Enemies {
		if enemy.ID == enemyID && enemy.Alive {
			enemy.Health -= damage
			enemy.Detected = true
			enemy.TargetID = attackerID

			if e.Phase == PhasePatrol || e.Phase == PhaseSuspicious {
				e.Phase = PhaseAlert
				if !e.AlarmRaised {
					e.triggerAlarm()
				}
			}
			if e.Phase == PhaseAlert {
				e.Phase = PhaseCombat
			}
			enemy.Phase = PhaseCombat

			if enemy.Health <= 0 {
				enemy.Alive = false
				enemy.Health = 0
				return true // enemy died
			}
			return false
		}
	}
	return false
}

// ─── Enemy Movement AI ──────────────────────────────────────────────

// ─── Enemy Attack AI ──────────────────────────────────────────────

// TickEnemyAttacks checks all alive enemies in Alert/Combat phase and
// makes them shoot at the nearest player if within desiredRange.
// Returns a list of ShotTrails for client-side rendering.
// Called from the session tick loop (session.go).
func (e *Encounter) TickEnemyAttacks(playerPositions map[int64][2]float64, sessionPlayers map[int64]*SessionPlayer) []ShotTrail {
	if e.Phase != PhaseAlert && e.Phase != PhaseCombat {
		return nil
	}

	now := time.Now()
	var trails []ShotTrail

	for _, enemy := range e.Enemies {
		if !enemy.Alive || (enemy.Phase != PhaseAlert && enemy.Phase != PhaseCombat) {
			continue
		}

		// Check fire cooldown
		cooldownMs := EnemyAttackCooldown(enemy.Type)
		if now.Sub(enemy.LastFireTime).Milliseconds() < int64(cooldownMs) {
			continue
		}

		// Find nearest alive player (not on enemy team)
		var nearestPlayer *SessionPlayer
		var nearestSqDist float64 = 999999
		for _, sp := range sessionPlayers {
			if !sp.Alive || sp.Team == 1 {
				continue // skip dead players and other enemies (team 1 = enemy)
			}
			dx := sp.Position[0] - enemy.Position[0]
			dy := sp.Position[1] - enemy.Position[1]
			sqDist := dx*dx + dy*dy
			if sqDist < nearestSqDist {
				nearestSqDist = sqDist
				nearestPlayer = sp
			}
		}

		if nearestPlayer == nil {
			continue // no valid target
		}

		// Check if within desired range (with some tolerance)
		desiredRange := 150.0
		switch enemy.Type {
		case EnemySniper:
			desiredRange = 350.0
		case EnemyHeavy, EnemyEliteGuard:
			desiredRange = 100.0
		case EnemyHelicopter:
			desiredRange = 400.0
		case EnemyTank:
			desiredRange = 250.0
		case EnemyBoss:
			desiredRange = 180.0
		}

		// Compute actual distance (sqrt of squared distance) for range check and falloff
		sqDist := nearestSqDist
		actualDist := int(math.Sqrt(sqDist))
		if actualDist > int(desiredRange*1.5) {
			continue // too far to shoot (50% tolerance beyond desiredRange)
		}

		// Enemy hitscan: pick a weapon based on enemy type
		weaponID := enemyWeaponForType(enemy.Type)
		weaponDef, ok := WeaponPresets[weaponID]
		if !ok {
			weaponDef = WeaponPresets["ar_m4"]
		}

		// Use actual distance for damage falloff (clamped to at least 1)
		distance := actualDist
		if distance < 1 {
			distance = 1
		}

		// Accuracy check: enemies miss based on their accuracy stat
		cfg, ok := EnemyConfigs[enemy.Type]
		if !ok {
			cfg = EnemyConfigs[EnemyGrunt]
		}
		if rand.Float64() > cfg.Accuracy {
			// Miss — still record shot trail for visual feedback
			trails = append(trails, ShotTrail{
				OriginX: enemy.Position[0],
				OriginY: enemy.Position[1],
				TargetX: nearestPlayer.Position[0],
				TargetY: nearestPlayer.Position[1],
				WeaponID: weaponID,
				Hit:     false,
			})
			enemy.LastFireTime = now
			continue
		}

		// Apply difficulty multiplier from encounter's BotTier
		dmgMult := 1.0
		if diffCfg, ok := BotConfigs[e.Difficulty]; ok {
			dmgMult = diffCfg.DamageMult
		}

		// Hit! Calculate damage with base 0 defense (SessionPlayer has no armor stat)
		result := ResolveCombat(&weaponDef, 1, 0, distance)
		adjustedDmg := int(float64(result.DamageDealt) * dmgMult)

		// Apply damage to the player
		nearestPlayer.Health -= adjustedDmg

		// Record shot trail with hit
		trails = append(trails, ShotTrail{
			OriginX: enemy.Position[0],
			OriginY: enemy.Position[1],
			TargetX: nearestPlayer.Position[0],
			TargetY: nearestPlayer.Position[1],
			WeaponID: weaponID,
			Hit:     true,
		})

		// Check if player died
		if nearestPlayer.Health <= 0 {
			nearestPlayer.Alive = false
			nearestPlayer.Health = 0
		}

		enemy.LastFireTime = now
	}

	return trails
}

// enemyWeaponForType returns the appropriate weapon ID for an enemy type.
func enemyWeaponForType(eType EnemyType) string {
	switch eType {
	case EnemyGrunt:
		return "ar_m4"
	case EnemyHeavy:
		return "lmg_m249"
	case EnemySniper:
		return "sniper_l96"
	case EnemyCommander:
		return "ar_hk416"
	case EnemyEliteGuard:
		return "ar_beowulf"
	case EnemyBoss:
		return "lmg_m60"
	case EnemyTank:
		return "rpg_rpg7"
	case EnemyHelicopter:
		return "launcher_stinger"
	default:
		return "ar_m4"
	}
}

// TickEnemy moves an enemy based on its current phase, nearby players,
// and collision avoidance against other enemies. Returns the movement delta.
func (e *Encounter) TickEnemy(enemy *EnemyState, playerPositions map[int64][2]float64) [2]float64 {
	if !enemy.Alive {
		return [2]float64{0, 0}
	}

	cfg, ok := EnemyConfigs[enemy.Type]
	if !ok {
		cfg = EnemyConfigs[EnemyGrunt]
	}

	var moveX, moveY float64

	switch enemy.Phase {
	case PhasePatrol:
		// Wander around patrol center
		dx := enemy.PatrolCenter[0] - enemy.Position[0]
		dy := enemy.PatrolCenter[1] - enemy.Position[1]
		sqDist := dx*dx + dy*dy
		if sqDist > 10000 { // further than 100 units from center
			actualDist := math.Sqrt(sqDist)
			moveX = (dx / actualDist) * cfg.Speed * 0.5
			moveY = (dy / actualDist) * cfg.Speed * 0.5
		} else {
			// Random wander
			moveX = (rand.Float64() - 0.5) * cfg.Speed * 0.5
			moveY = (rand.Float64() - 0.5) * cfg.Speed * 0.5
		}

	case PhaseSuspicious:
		// Move toward last known position
		dx := enemy.LastKnownPos[0] - enemy.Position[0]
		dy := enemy.LastKnownPos[1] - enemy.Position[1]
		sqDist := dx*dx + dy*dy
		if sqDist > 2500 { // further than 50 units
			actualDist := math.Sqrt(sqDist)
			moveX = (dx / actualDist) * cfg.Speed * 1.2
			moveY = (dy / actualDist) * cfg.Speed * 1.2
		}

	case PhaseAlert, PhaseCombat:
		// Find nearest player and act
		var nearestPlayer [2]float64
		var nearestSqDist float64 = 999999
		for _, pos := range playerPositions {
			dx := pos[0] - enemy.Position[0]
			dy := pos[1] - enemy.Position[1]
			sqDist := dx*dx + dy*dy
			if sqDist < nearestSqDist {
				nearestSqDist = sqDist
				nearestPlayer = pos
			}
		}

		desiredRange := 150.0
		switch enemy.Type {
		case EnemySniper:
			desiredRange = 350.0
		case EnemyHeavy, EnemyEliteGuard:
			desiredRange = 100.0
		case EnemyHelicopter:
			desiredRange = 400.0
		case EnemyTank:
			desiredRange = 250.0
		case EnemyBoss:
			desiredRange = 180.0
		}

		if nearestSqDist < 999999 {
			dx := nearestPlayer[0] - enemy.Position[0]
			dy := nearestPlayer[1] - enemy.Position[1]
			actualDist := math.Sqrt(nearestSqDist)

			if actualDist < desiredRange && actualDist > 0 {
				// Too close, back up
				moveX = -(dx / actualDist) * cfg.Speed * 0.5
				moveY = -(dy / actualDist) * cfg.Speed * 0.5
			} else if actualDist > desiredRange*1.5 && actualDist > 0 {
				// Too far, advance
				moveX = (dx / actualDist) * cfg.Speed
				moveY = (dy / actualDist) * cfg.Speed
			}
			// In ideal range, hold position (strafe slightly)
			moveX += (rand.Float64() - 0.5) * 10
			moveY += (rand.Float64() - 0.5) * 10
		}
	}

	// ─── Preventive collision avoidance ─────────────────────────
	// Before applying movement, check if the new position would overlap
	// with another alive enemy. If so, nudge the movement vector away.
	// This prevents enemies from stacking on top of each other.
	newX := enemy.Position[0] + moveX
	newY := enemy.Position[1] + moveY
	myRadius := EnemyRadius(enemy.Type)

	for _, other := range e.Enemies {
		if other == enemy || !other.Alive {
			continue
		}
		otherRadius := EnemyRadius(other.Type)
		minDist := myRadius + otherRadius

		dx := other.Position[0] - newX
		dy := other.Position[1] - newY
		sqDist := dx*dx + dy*dy

		if sqDist < minDist*minDist {
			// Overlap detected — push this enemy away
			avoidStrength := (minDist - math.Sqrt(sqDist)) * 0.6
			if sqDist > 0 {
				invDist := 1.0 / math.Sqrt(sqDist)
				moveX -= dx * invDist * avoidStrength
				moveY -= dy * invDist * avoidStrength
			} else {
				// Same position — random nudge
				moveX += (rand.Float64() - 0.5) * minDist
				moveY += (rand.Float64() - 0.5) * minDist
			}
		}
	}

	// Clamp to map
	enemy.Position[0] = clamp(enemy.Position[0]+moveX, 0, 1000)
	enemy.Position[1] = clamp(enemy.Position[1]+moveY, 0, 1000)

	return [2]float64{moveX, moveY}
}

// ResolveEnemyCollisions checks all alive enemy pairs for overlap and
// pushes them apart. This is a safety net for any remaining overlap
// after the preventive avoidance in TickEnemy.
func (e *Encounter) ResolveEnemyCollisions() {
	alive := make([]*EnemyState, 0, len(e.Enemies))
	for _, en := range e.Enemies {
		if en.Alive {
			alive = append(alive, en)
		}
	}

	for i := 0; i < len(alive); i++ {
		for j := i + 1; j < len(alive); j++ {
			resolveCollision(alive[i], alive[j])
		}
	}
}

// ─── Collision Boundaries ───────────────────────────────────────────

// EnemyRadius returns the collision radius for an enemy type.
// Vehicles have larger radii to prevent overlapping.
func EnemyRadius(eType EnemyType) float64 {
	switch eType {
	case EnemyTank:
		return 40.0
	case EnemyHelicopter:
		return 50.0 // wide rotor span
	case EnemyBoss:
		return 30.0
	case EnemyHeavy, EnemyEliteGuard:
		return 20.0
	case EnemySniper:
		return 12.0
	case EnemyCommander:
		return 15.0
	default:
		return 10.0 // grunts
	}
}

// resolveCollision pushes two enemies apart if they overlap.
// Both positions are modified in-place (half the overlap each).
func resolveCollision(a, b *EnemyState) {
	radiusA := EnemyRadius(a.Type)
	radiusB := EnemyRadius(b.Type)
	minDist := radiusA + radiusB

	dx := b.Position[0] - a.Position[0]
	dy := b.Position[1] - a.Position[1]
	sqDist := dx*dx + dy*dy

	if sqDist >= minDist*minDist {
		return // not overlapping
	}

	// Same position: nudge apart randomly
	if sqDist == 0 {
		a.Position[0] -= minDist * 0.3
		a.Position[1] -= minDist * 0.3
		b.Position[0] += minDist * 0.3
		b.Position[1] += minDist * 0.3
		return
	}

	actualDist := math.Sqrt(sqDist)
	overlap := minDist - actualDist

	// Normalize direction
	nx := dx / actualDist
	ny := dy / actualDist

	// Push each enemy by half the overlap
	a.Position[0] -= nx * overlap * 0.5
	a.Position[1] -= ny * overlap * 0.5
	b.Position[0] += nx * overlap * 0.5
	b.Position[1] += ny * overlap * 0.5

	// Clamp to map bounds
	a.Position[0] = clamp(a.Position[0], 0, 1000)
	a.Position[1] = clamp(a.Position[1], 0, 1000)
	b.Position[0] = clamp(b.Position[0], 0, 1000)
	b.Position[1] = clamp(b.Position[1], 0, 1000)
}

// ─── Utility ────────────────────────────────────────────────────────

func (e *Encounter) randomSpawnPosition() [2]float64 {
	return [2]float64{
		800 + rand.Float64()*150, // spawn from right side
		100 + rand.Float64()*700,
	}
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// GetEnemyByID returns an enemy by its ID.
func (e *Encounter) GetEnemyByID(id int64) *EnemyState {
	for _, enemy := range e.Enemies {
		if enemy.ID == id {
			return enemy
		}
	}
	return nil
}

// AliveEnemyCount returns the number of alive enemies.
func (e *Encounter) AliveEnemyCount() int {
	count := 0
	for _, enemy := range e.Enemies {
		if enemy.Alive {
			count++
		}
	}
	return count
}

// ─── Encounter Config Presets ───────────────────────────────────────

// EncounterPreset defines a pre-designed encounter layout.
type EncounterPreset struct {
	Name        string
	Difficulty  BotTier
	EnemySlots  []struct{ Type EnemyType; X, Y float64 }
}

// EncounterPresets is a library of reusable encounter designs.
var EncounterPresets = map[string]EncounterPreset{
	"patrol_ambush": {
		Name: "Patrol Ambush", Difficulty: BotRecruit,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyGrunt, 300, 400},
			{EnemyGrunt, 320, 450},
			{EnemyGrunt, 280, 380},
		},
	},
	"heavily_guarded": {
		Name: "Heavily Guarded", Difficulty: BotRegular,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyGrunt, 400, 300},
			{EnemyGrunt, 420, 350},
			{EnemyHeavy, 380, 320},
			{EnemySniper, 500, 200},
		},
	},
	"commander_outpost": {
		Name: "Commander Outpost", Difficulty: BotVeteran,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyGrunt, 300, 500},
			{EnemyGrunt, 350, 520},
			{EnemyHeavy, 280, 480},
			{EnemySniper, 450, 350},
			{EnemyCommander, 320, 510},
		},
	},
	"elite_stronghold": {
		Name: "Elite Stronghold", Difficulty: BotElite,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyHeavy, 250, 400},
			{EnemyHeavy, 300, 450},
			{EnemySniper, 500, 250},
			{EnemySniper, 550, 300},
			{EnemyCommander, 350, 420},
			{EnemyCommander, 280, 380},
		},
	},

	// ── Vehicle / Boss Encounters ────────────────────────────────

	"tank_assault": {
		Name: "Tank Assault", Difficulty: BotVeteran,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyTank, 500, 500},     // M1A2 Abrams — center
			{EnemyGrunt, 450, 480},     // infantry escort left
			{EnemyGrunt, 550, 520},     // infantry escort right
			{EnemyHeavy, 480, 550},     // heavy support rear-left
			{EnemySniper, 600, 400},    // overwatch
		},
	},
	"chopper_assault": {
		Name: "Chopper Assault", Difficulty: BotVeteran,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyHelicopter, 500, 300}, // AH-64 Apache — airborne (altitude offset)
			{EnemyGrunt, 400, 450},      // ground support
			{EnemyGrunt, 600, 450},
			{EnemyCommander, 500, 550},  // commander directing air strikes
			{EnemySniper, 650, 350},     // anti-air screen
		},
	},
	"armored_convoy": {
		Name: "Armored Convoy", Difficulty: BotElite,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyTank, 400, 500},      // lead tank
			{EnemyTank, 600, 500},      // rear tank
			{EnemyEliteGuard, 500, 420}, // elite infantry between tanks
			{EnemyEliteGuard, 500, 580},
			{EnemySniper, 300, 400},    // far overwatch
			{EnemySniper, 700, 400},
			{EnemyHeavy, 450, 450},     // close support
			{EnemyHeavy, 550, 550},
		},
	},
	"nightmare_gauntlet": {
		Name: "Nightmare Gauntlet", Difficulty: BotElite,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyBoss, 500, 500},      // Colossus/Juggernaut — center
			{EnemyEliteGuard, 400, 400}, // bodyguards
			{EnemyEliteGuard, 600, 400},
			{EnemyEliteGuard, 400, 600},
			{EnemyEliteGuard, 600, 600},
			{EnemyHeavy, 350, 500},     // support
			{EnemyHeavy, 650, 500},
			{EnemySniper, 250, 300},    // elite overwatch
			{EnemySniper, 750, 300},
		},
	},
	"boss_arena": {
		Name: "Boss Arena — Elite Commander", Difficulty: BotElite,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyBoss, 500, 500},      // Colossus — center arena
			{EnemyEliteGuard, 350, 350}, // bodyguard NW
			{EnemyEliteGuard, 650, 350}, // bodyguard NE
			{EnemyEliteGuard, 350, 650}, // bodyguard SW
			{EnemyEliteGuard, 650, 650}, // bodyguard SE
			{EnemySniper, 250, 250},     // overwatch NW
			{EnemySniper, 750, 250},     // overwatch NE
		},
	},

	// ── Historical Encounter Presets ────────────────────────────

	"napoleonic_line": {
		Name: "Napoleonic Line Battle", Difficulty: BotRecruit,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyGrunt, 300, 350},
			{EnemyGrunt, 320, 380},
			{EnemyGrunt, 340, 410},
			{EnemyGrunt, 360, 440},
			{EnemyCommander, 400, 500},
		},
	},
	"napoleonic_cavalry": {
		Name: "Napoleonic Cavalry Charge", Difficulty: BotRegular,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyHeavy, 300, 300},
			{EnemyHeavy, 350, 350},
			{EnemyHeavy, 400, 400},
			{EnemyGrunt, 320, 380},
			{EnemyCommander, 450, 450},
		},
	},
	"civil_war_line": {
		Name: "Civil War Line Infantry", Difficulty: BotRecruit,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyGrunt, 400, 300},
			{EnemyGrunt, 420, 330},
			{EnemyGrunt, 440, 360},
			{EnemyGrunt, 460, 390},
			{EnemyCommander, 480, 420},
		},
	},
	"trench_assault": {
		Name: "WWI Trench Assault", Difficulty: BotRegular,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyGrunt, 200, 200},
			{EnemyGrunt, 250, 250},
			{EnemyHeavy, 300, 300},
			{EnemySniper, 150, 150},
			{EnemyGrunt, 350, 350},
			{EnemyGrunt, 400, 400},
			{EnemyCommander, 450, 450},
		},
	},
	"russian_winter": {
		Name: "Russian Winter Defense", Difficulty: BotVeteran,
		EnemySlots: []struct{ Type EnemyType; X, Y float64 }{
			{EnemyHeavy, 200, 300},
			{EnemyHeavy, 250, 350},
			{EnemySniper, 100, 100},
			{EnemySniper, 700, 100},
			{EnemyGrunt, 400, 400},
			{EnemyGrunt, 450, 450},
			{EnemyCommander, 500, 500},
			{EnemyEliteGuard, 300, 200},
		},
	},
}

// GetPhaseDialogue returns the narrative dialogue for the current encounter phase.
func (e *Encounter) GetPhaseDialogue() string {
	if e.PhaseDialogue == nil {
		return ""
	}
	var key string
	switch e.Phase {
	case PhasePatrol, PhaseSuspicious, PhaseIdle:
		key = "sighting"
	case PhaseAlert:
		key = "alarm"
	case PhaseCombat:
		key = "combat"
	case PhaseResolved:
		key = "resolved"
	default:
		return ""
	}
	if d, ok := e.PhaseDialogue[key]; ok {
		return d
	}
	return ""
}

// GetPhaseLabel returns a human-readable label for the current phase.
func (e *Encounter) GetPhaseLabel() string {
	switch e.Phase {
	case PhaseIdle:
		return "AREA CLEAR"
	case PhasePatrol:
		return "PATROLLING — Enemies unaware"
	case PhaseSuspicious:
		return "CONTACT — Enemies investigating"
	case PhaseAlert:
		return "⚠️ ALARM — Reinforcements incoming!"
	case PhaseCombat:
		return "🔴 COMBAT — Engaging hostiles"
	case PhaseResolved:
		return "✅ AREA SECURE"
	default:
		return "UNKNOWN"
	}
}
