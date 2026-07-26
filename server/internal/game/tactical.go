// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — MODERN WAR TACTICAL SYSTEMS
// ═════════════════════════════════════════════════════════════════════
// Tactical gas mechanics, explosive barrels, smoke/cover zones,
// and breaching charges for PvE encounters.
//
// Tactical Zone (Gas/Smoke):
//   - Deployed as area-denial tools
//   - Gas: deals DOT to enemies and players inside the zone
//   - Smoke: reduces enemy accuracy; players inside get damage reduction
//
// Explosive Barrel:
//   - Environment object placed in encounter maps
//   - When damaged (shot), explodes dealing AoE damage
//   - Can trigger chain reactions
//
// Breaching Charge:
//   - Player-deployable charge that blasts open doors/walls
//   - Creates new paths in encounters
//   - Stuns nearby enemies on detonation
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"math"
	"sync"
	"time"
)

// ─── Tactical Zone Types ──────────────────────────────────────────────

type TacticalZoneType string

const (
	TacticalGas   TacticalZoneType = "gas"
	TacticalSmoke TacticalZoneType = "smoke"
)

// TacticalZone defines an area-of-effect zone in the encounter space.
type TacticalZone struct {
	ID        int64            `json:"id"`
	Type      TacticalZoneType `json:"type"`
	Position  [2]float64       `json:"position"`
	Radius    float64          `json:"radius"`
	DurationMs int64            `json:"duration_ms"`
	SpawnTime time.Time        `json:"-"`

	// Gas damage per second
	DamagePerSec int `json:"damage_per_sec,omitempty"`

	// Smoke: accuracy penalty for enemies inside (0.0-1.0)
	AccuracyPenalty float64 `json:"accuracy_penalty,omitempty"`
	// Smoke: damage reduction for players inside (0.0-1.0)
	DamageReduction float64 `json:"damage_reduction,omitempty"`
}

// ─── Explosive Barrel ────────────────────────────────────────────────

// ExplosiveBarrel is a stationary environment object placed in encounter maps.
type ExplosiveBarrel struct {
	ID        int64       `json:"id"`
	Position  [2]float64  `json:"position"`
	Radius    float64     `json:"radius"`
	Health    int         `json:"health"`
	MaxHealth int         `json:"max_health"`
	Alive     bool        `json:"alive"`
	Damage    int         `json:"damage"`
	BlastRadius float64   `json:"blast_radius"`
	Exploded  bool        `json:"exploded"`
	ExplodeTime time.Time `json:"-"`

	// Chain reaction: if a barrel explodes within this range, trigger others
	ChainRadius float64 `json:"chain_radius"`
}

// ─── Breaching Charge ────────────────────────────────────────────────

// BreachingCharge is a player-deployable explosive that opens doors/walls.
type BreachingCharge struct {
	ID        int64       `json:"id"`
	PlayerID  int64       `json:"player_id"`
	Position  [2]float64  `json:"position"`
	Radius    float64     `json:"radius"`      // blast radius
	StunRadius float64    `json:"stun_radius"` // stun radius for enemies
	StunDurationMs int64  `json:"stun_duration_ms"`
	Breached  bool        `json:"breached"`
	DeployTime time.Time  `json:"-"`
	ArmTimeMs int64       `json:"arm_time_ms"` // time before charge is armed and can detonate
	DetonateTime time.Time `json:"-"`          // when detonation was triggered
}

// ─── Tactical Zone Manager ────────────────────────────────────────────

// TacticalManager manages all tactical elements in the session.
type TacticalManager struct {
	mu             sync.RWMutex
	zones          map[int64]*TacticalZone
	barrels        map[int64]*ExplosiveBarrel
	charges        map[int64]*BreachingCharge
	nextZoneID     int64
	nextBarrelID   int64
	nextChargeID   int64
}

func NewTacticalManager() *TacticalManager {
	return &TacticalManager{
		zones:    make(map[int64]*TacticalZone),
		barrels:  make(map[int64]*ExplosiveBarrel),
		charges:  make(map[int64]*BreachingCharge),
		nextZoneID:    1,
		nextBarrelID:  1,
		nextChargeID:  1,
	}
}

// ─── Zone Deployment ─────────────────────────────────────────────────

// DeployGas creates a gas zone at the given position.
func (tm *TacticalManager) DeployGas(pos [2]float64, radius float64, durationMs int64, dps int) *TacticalZone {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	zone := &TacticalZone{
		ID:          tm.nextZoneID,
		Type:        TacticalGas,
		Position:    pos,
		Radius:      radius,
		DurationMs:  durationMs,
		SpawnTime:   time.Now(),
		DamagePerSec: dps,
	}
	tm.nextZoneID++
	tm.zones[zone.ID] = zone
	return zone
}

// DeploySmoke creates a smoke zone at the given position.
func (tm *TacticalManager) DeploySmoke(pos [2]float64, radius float64, durationMs int64) *TacticalZone {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	zone := &TacticalZone{
		ID:              tm.nextZoneID,
		Type:            TacticalSmoke,
		Position:        pos,
		Radius:          radius,
		DurationMs:      durationMs,
		SpawnTime:       time.Now(),
		AccuracyPenalty: 0.6,  // enemies lose 60% accuracy in smoke
		DamageReduction: 0.4,  // players gain 40% damage reduction in smoke
	}
	tm.nextZoneID++
	tm.zones[zone.ID] = zone
	return zone
}

// ─── Explosive Barrel Creation ───────────────────────────────────────

// CreateBarrel creates an explosive barrel at the given position.
func (tm *TacticalManager) CreateBarrel(pos [2]float64) *ExplosiveBarrel {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	barrel := &ExplosiveBarrel{
		ID:          tm.nextBarrelID,
		Position:    pos,
		Radius:      15.0,
		Health:      20,
		MaxHealth:   20,
		Alive:       true,
		Damage:      150,
		BlastRadius: 120.0,
		ChainRadius: 180.0,
		Exploded:    false,
	}
	tm.nextBarrelID++
	tm.barrels[barrel.ID] = barrel
	return barrel
}

// ─── Breaching Charge ────────────────────────────────────────────────

// DeployBreachingCharge creates a breaching charge at the given position.
func (tm *TacticalManager) DeployBreachingCharge(playerID int64, pos [2]float64) *BreachingCharge {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	charge := &BreachingCharge{
		ID:             tm.nextChargeID,
		PlayerID:       playerID,
		Position:       pos,
		Radius:         80.0,
		StunRadius:     150.0,
		StunDurationMs: 3000,
		Breached:       false,
		DeployTime:     time.Now(),
		ArmTimeMs:      3000, // 3 seconds to arm
	}
	tm.nextChargeID++
	tm.charges[charge.ID] = charge
	return charge
}

// DetonateBreachingCharge detonates a breaching charge immediately.
func (tm *TacticalManager) DetonateBreachingCharge(chargeID int64) bool {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	charge, exists := tm.charges[chargeID]
	if !exists || charge.Breached {
		return false
	}

	charge.Breached = true
	charge.DetonateTime = time.Now()
	return true
}

// ─── Tick Processing ─────────────────────────────────────────────────

// TickZones processes all active zones for damage and effects.
// Called from the session tick loop. Returns gas damage applied to players.
func (tm *TacticalManager) TickZones(session *GameSession) map[int64]int {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	now := time.Now()
	expired := make([]int64, 0)
	gasDamage := make(map[int64]int) // playerID -> damage this tick

	for id, zone := range tm.zones {
		// Check expiry
		if now.Sub(zone.SpawnTime).Milliseconds() > zone.DurationMs {
			expired = append(expired, id)
			continue
		}

		switch zone.Type {
		case TacticalGas:
			// Apply gas DOT (damage per second / 10 ticks per second)
			dps := float64(zone.DamagePerSec) / 10.0
			for _, p := range session.Players {
				if !p.Alive {
					continue
				}
				dx := p.Position[0] - zone.Position[0]
				dy := p.Position[1] - zone.Position[1]
				dist := math.Sqrt(dx*dx + dy*dy)
				if dist <= zone.Radius {
					dmg := int(dps)
					if dmg < 1 {
						dmg = 1
					}
					p.Health -= dmg
					gasDamage[p.PlayerID] = gasDamage[p.PlayerID] + dmg
					if p.Health <= 0 {
						p.Alive = false
						p.Health = 0
					}
				}
			}

			// Gas also damages enemies in the zone
			if session.Encounters != nil {
				for _, enc := range session.Encounters {
					if enc.Phase == PhaseResolved {
						continue
					}
					for _, enemy := range enc.Enemies {
						if !enemy.Alive {
							continue
						}
						dx := enemy.Position[0] - zone.Position[0]
						dy := enemy.Position[1] - zone.Position[1]
						dist := math.Sqrt(dx*dx + dy*dy)
						if dist <= zone.Radius {
							dmg := int(dps)
							if dmg < 1 {
								dmg = 1
							}
							enemy.Health -= dmg
							if enemy.Health <= 0 {
								enemy.Alive = false
								enemy.Health = 0
							}
						}
					}
				}
			}

		case TacticalSmoke:
			// Smoke: apply accuracy penalty to enemies and damage reduction to players
			// Effects are applied in TickEnemyAttacks via combat modifiers
			// (handled by the encounter system pulling zone data)
		}
	}

	// Cleanup expired zones
	for _, id := range expired {
		delete(tm.zones, id)
	}

	return gasDamage
}

// TickExplosiveBarrels processes all explosive barrels for chain reactions.
// Returns damage events from explosions.
func (tm *TacticalManager) TickExplosiveBarrels(session *GameSession) []struct {
	Position [2]float64
	Radius   float64
	Damage   int
} {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	var explosions []struct {
		Position [2]float64
		Radius   float64
		Damage   int
	}

	// Check for newly exploded barrels
	for _, barrel := range tm.barrels {
		if !barrel.Alive && barrel.Exploded && !barrel.ExplodeTime.IsZero() {
			continue // already processed
		}

		if !barrel.Alive && !barrel.Exploded {
			// Explode!
			barrel.Exploded = true
			barrel.ExplodeTime = time.Now()

			explosions = append(explosions, struct {
				Position [2]float64
				Radius   float64
				Damage   int
			}{
				Position: barrel.Position,
				Radius:   barrel.BlastRadius,
				Damage:   barrel.Damage,
			})

			// Apply damage to players
			for _, p := range session.Players {
				if !p.Alive {
					continue
				}
				dx := p.Position[0] - barrel.Position[0]
				dy := p.Position[1] - barrel.Position[1]
				dist := math.Sqrt(dx*dx + dy*dy)
				if dist <= barrel.BlastRadius {
					falloff := 1.0 - (dist / barrel.BlastRadius * 0.5)
					if falloff < 0.3 {
						falloff = 0.3
					}
					dmg := int(float64(barrel.Damage) * falloff)
					p.Health -= dmg
					if p.Health <= 0 {
						p.Alive = false
						p.Health = 0
					}
				}
			}

			// Apply damage to enemies
			if session.Encounters != nil {
				for _, enc := range session.Encounters {
					if enc.Phase == PhaseResolved {
						continue
					}
					for _, enemy := range enc.Enemies {
						if !enemy.Alive {
							continue
						}
						dx := enemy.Position[0] - barrel.Position[0]
						dy := enemy.Position[1] - barrel.Position[1]
						dist := math.Sqrt(dx*dx + dy*dy)
						if dist <= barrel.BlastRadius {
							falloff := 1.0 - (dist / barrel.BlastRadius * 0.5)
							if falloff < 0.3 {
								falloff = 0.3
							}
							dmg := int(float64(barrel.Damage) * falloff)
							enemy.Health -= dmg
							if enemy.Health <= 0 {
								enemy.Alive = false
								enemy.Health = 0
							}
						}
					}
				}
			}

			// Chain reaction: trigger nearby alive barrels
			for _, other := range tm.barrels {
				if other == barrel || !other.Alive {
					continue
				}
				dx := other.Position[0] - barrel.Position[0]
				dy := other.Position[1] - barrel.Position[1]
				dist := math.Sqrt(dx*dx + dy*dy)
				if dist <= barrel.ChainRadius {
					other.Alive = false // trigger chain explosion
				}
			}
		}
	}

	return explosions
}

// TickBreachingCharges processes all breaching charges for detonation.
// Returns which charges are now breached.
func (tm *TacticalManager) TickBreachingCharges() []int64 {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	breached := make([]int64, 0)

	for id, charge := range tm.charges {
		if charge.Breached {
			continue // already detonated
		}
		// Check if armed and detonated
		if !charge.DetonateTime.IsZero() {
			charge.Breached = true
			breached = append(breached, id)
			delete(tm.charges, id)
		}
	}

	return breached
}

// ─── Barrel Damage ───────────────────────────────────────────────────

// DamageBarrel deals damage to an explosive barrel. Returns true if destroyed.
func (tm *TacticalManager) DamageBarrel(barrelID int64, damage int) bool {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	barrel, exists := tm.barrels[barrelID]
	if !exists || !barrel.Alive {
		return false
	}

	barrel.Health -= damage
	if barrel.Health <= 0 {
		barrel.Alive = false
		barrel.Health = 0
		return true // barrel destroyed (will explode on next tick)
	}
	return false
}

// ─── Zone Queries ────────────────────────────────────────────────────

// IsInSmoke checks if a position is inside any smoke zone.
// Used by the combat system to apply accuracy/reduction modifiers.
func (tm *TacticalManager) IsInSmoke(pos [2]float64) (bool, float64, float64) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	for _, zone := range tm.zones {
		if zone.Type != TacticalSmoke {
			continue
		}
		dx := pos[0] - zone.Position[0]
		dy := pos[1] - zone.Position[1]
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist <= zone.Radius {
			return true, zone.AccuracyPenalty, zone.DamageReduction
		}
	}
	return false, 0, 0
}

// ─── Zone/Breach/Barrel Summary ──────────────────────────────────────

// TacticalZoneSummary is the client-facing data for tactical zones.
type TacticalZoneSummary struct {
	ID        int64            `json:"id"`
	Type      TacticalZoneType `json:"type"`
	Position  [2]float64       `json:"position"`
	Radius    float64          `json:"radius"`
}

// ExplosiveBarrelSummary is the client-facing data for explosive barrels.
type ExplosiveBarrelSummary struct {
	ID        int64       `json:"id"`
	Position  [2]float64  `json:"position"`
	Alive     bool        `json:"alive"`
	Exploded  bool        `json:"exploded"`
}

// BreachingChargeSummary is the client-facing data for breaching charges.
type BreachingChargeSummary struct {
	ID       int64       `json:"id"`
	PlayerID int64       `json:"player_id"`
	Position [2]float64  `json:"position"`
	Breached bool        `json:"breached"`
}

// GetTacticalSummaries returns all active tactical data for client sync.
func (tm *TacticalManager) GetTacticalSummaries() (zones []TacticalZoneSummary, barrels []ExplosiveBarrelSummary, charges []BreachingChargeSummary) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	zones = make([]TacticalZoneSummary, 0, len(tm.zones))
	for _, z := range tm.zones {
		zones = append(zones, TacticalZoneSummary{
			ID:       z.ID,
			Type:     z.Type,
			Position: z.Position,
			Radius:   z.Radius,
		})
	}

	barrels = make([]ExplosiveBarrelSummary, 0, len(tm.barrels))
	for _, b := range tm.barrels {
		barrels = append(barrels, ExplosiveBarrelSummary{
			ID:       b.ID,
			Position: b.Position,
			Alive:    b.Alive,
			Exploded: b.Exploded,
		})
	}

	charges = make([]BreachingChargeSummary, 0, len(tm.charges))
	for _, c := range tm.charges {
		charges = append(charges, BreachingChargeSummary{
			ID:       c.ID,
			PlayerID: c.PlayerID,
			Position: c.Position,
			Breached: c.Breached,
		})
	}

	return
}

// ─── Encounter Barrel Placement ──────────────────────────────────────

// PlaceEncounterBarrels creates explosive barrels in an encounter's map area.
// Returns the number of barrels placed.
func (tm *TacticalManager) PlaceEncounterBarrels(positions [][2]float64) int {
	count := 0
	for _, pos := range positions {
		tm.CreateBarrel(pos)
		count++
	}
	return count
}

// ─── Zone Position Query for Smoke ───────────────────────────────────

// GetSmokeZones returns all active smoke zones.
func (tm *TacticalManager) GetSmokeZones() []*TacticalZone {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	var result []*TacticalZone
	for _, z := range tm.zones {
		if z.Type == TacticalSmoke {
			result = append(result, z)
		}
	}
	return result
}

// ─── Combat Modifiers for Smoke ──────────────────────────────────────

// GetCombatModifiers checks if attacker/defender is in smoke and returns modifiers.
func (tm *TacticalManager) GetCombatModifiers(attackerPos, defenderPos [2]float64) (attackerAccuracyPenalty float64, defenderDamageReduction float64) {
	// Check if attacker is in smoke
	inSmoke, accPenalty, _ := tm.IsInSmoke(attackerPos)
	if inSmoke {
		attackerAccuracyPenalty = accPenalty
	}

	// Check if defender is in smoke
	inSmoke2, _, dmgReduction := tm.IsInSmoke(defenderPos)
	if inSmoke2 {
		defenderDamageReduction = dmgReduction
	}

	return
}
