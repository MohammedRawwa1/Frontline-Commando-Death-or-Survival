// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — NUCLEAR WEAPONS SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Tactical nuclear killstreak with radiation zone mechanics, fallout
// persistence, and map-wiping devastation effects.
//
// Systems:
//   Tactical Nuke     — Map-wide killstreak (extends ks_nuke with fallout)
//   Radiation Zones   — Persistent AoE damage areas post-detonation
//   Fallout Timer     — Radiation decays over time (60s full → 0)
//   Hazmat Protection — Special armor that resists radiation damage
//
// Patterns: Call of Duty nuke + Warzone radiation circle
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"math"
	"math/rand/v2"
	"sync"
	"time"
)

// ─── Radiation Zone ───────────────────────────────────────────────────

// RadiationLevel defines the intensity of radiation in a zone.
type RadiationLevel int

const (
	RadLow    RadiationLevel = 1  // 5 DMG/s, outer edge
	RadMedium RadiationLevel = 2  // 15 DMG/s, mid zone
	RadHigh   RadiationLevel = 3  // 30 DMG/s, inner zone
	RadLethal RadiationLevel = 4  // 60 DMG/s, epicenter
)

// RadiationZone represents an active radiation area on the map.
type RadiationZone struct {
	ID          string          `json:"id"`
	Position    [2]float64      `json:"position"`
	Radius      float64         `json:"radius"`       // current radius (shrinks as it decays)
	MaxRadius   float64         `json:"max_radius"`
	Level       RadiationLevel  `json:"level"`
	CreatedAt   time.Time       `json:"created_at"`
	DurationSec int             `json:"duration_sec"` // total lifetime in seconds
	Team        int             `json:"team"`         // team that deployed it (-1 = environmental)
	Label       string          `json:"label,omitempty"`
	Expired     bool            `json:"expired"`
}

// ─── Fallout Decay ────────────────────────────────────────────────────

// RadiationManager manages all active radiation zones across sessions.
type RadiationManager struct {
	mu     sync.RWMutex
	zones  map[string]*RadiationZone
}

// NewRadiationManager creates a new radiation zone manager.
func NewRadiationManager() *RadiationManager {
	return &RadiationManager{
		zones: make(map[string]*RadiationZone),
	}
}

// DeployNuke creates a nuclear detonation with radiation zones.
// Returns the primary radiation zone at the epicenter.
func (rm *RadiationManager) DeployNuke(position [2]float64, team int) *RadiationZone {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	zoneID := "nuke_" + time.Now().Format("150405") + "_" + randString(4)

	// Primary zone — epicenter
	primary := &RadiationZone{
		ID:          zoneID + "_core",
		Position:    position,
		Radius:      50.0,
		MaxRadius:   50.0,
		Level:       RadLethal,
		CreatedAt:   time.Now(),
		DurationSec: 60,
		Team:        team,
		Label:       "NUKE EPICENTER",
	}
	rm.zones[primary.ID] = primary

	// Inner zone — high radiation
	inner := &RadiationZone{
		ID:          zoneID + "_inner",
		Position:    position,
		Radius:      150.0,
		MaxRadius:   150.0,
		Level:       RadHigh,
		CreatedAt:   time.Now(),
		DurationSec: 90,
		Team:        team,
		Label:       "NUKE INNER ZONE",
	}
	rm.zones[inner.ID] = inner

	// Mid zone — medium radiation
	mid := &RadiationZone{
		ID:          zoneID + "_mid",
		Position:    position,
		Radius:      300.0,
		MaxRadius:   300.0,
		Level:       RadMedium,
		CreatedAt:   time.Now(),
		DurationSec: 120,
		Team:        team,
		Label:       "NUKE MID ZONE",
	}
	rm.zones[mid.ID] = mid

	// Outer zone — low radiation
	outer := &RadiationZone{
		ID:          zoneID + "_outer",
		Position:    position,
		Radius:      500.0,
		MaxRadius:   500.0,
		Level:       RadLow,
		CreatedAt:   time.Now(),
		DurationSec: 150,
		Team:        team,
		Label:       "NUKE FALLOUT ZONE",
	}
	rm.zones[outer.ID] = outer

	return primary
}

// DeployTacticalNuke creates a smaller tactical nuke with shorter radiation.
// Used for the ks_nuke killstreak variant.
func (rm *RadiationManager) DeployTacticalNuke(position [2]float64, team int) *RadiationZone {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	zoneID := "tacnuke_" + time.Now().Format("150405")

	primary := &RadiationZone{
		ID:          zoneID + "_core",
		Position:    position,
		Radius:      30.0,
		MaxRadius:   30.0,
		Level:       RadLethal,
		CreatedAt:   time.Now(),
		DurationSec: 30,
		Team:        team,
		Label:       "TACTICAL NUKE",
	}
	rm.zones[primary.ID] = primary

	mid := &RadiationZone{
		ID:          zoneID + "_mid",
		Position:    position,
		Radius:      100.0,
		MaxRadius:   100.0,
		Level:       RadMedium,
		CreatedAt:   time.Now(),
		DurationSec: 45,
		Team:        team,
		Label:       "TACTICAL NUKE FALLOUT",
	}
	rm.zones[mid.ID] = mid

	return primary
}

// TickRadiationZones progresses all active radiation zones (decay + expiry).
// Should be called from the session tick loop (e.g., every 100ms).
// Returns damage events for players in radiation zones.
func (rm *RadiationManager) TickRadiationZones(elapsedMs int, players map[int64]*SessionPlayer) []RadiationDamageEvent {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	var events []RadiationDamageEvent
	now := time.Now()

	for id, zone := range rm.zones {
		if zone.Expired {
			continue
		}

		// Check if zone has expired
		ageSec := now.Sub(zone.CreatedAt).Seconds()
		if ageSec >= float64(zone.DurationSec) {
			zone.Expired = true
			continue
		}

		// Decay radiation level over time
		lifeRatio := ageSec / float64(zone.DurationSec)
		if lifeRatio > 0.5 {
			// After 50% of lifetime, radiation drops one level
			switch zone.Level {
			case RadLethal:
				zone.Level = RadHigh
			case RadHigh:
				zone.Level = RadMedium
			case RadMedium:
				zone.Level = RadLow
			case RadLow:
				// Low radiation persists until expiry
			}
		}

		// Shrink radius over time
		if lifeRatio > 0.3 {
			shrinkFactor := 1.0 - (lifeRatio-0.3)/0.7
			if shrinkFactor < 0.1 {
				shrinkFactor = 0.1
			}
			zone.Radius = zone.MaxRadius * shrinkFactor
		}

		// Check player positions for radiation damage
		for _, p := range players {
			if !p.Alive {
				continue
			}
			dx := p.Position[0] - zone.Position[0]
			dy := p.Position[1] - zone.Position[1]
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist <= zone.Radius {
				// Calculate radiation damage based on distance from center and level
				distanceRatio := 1.0 - (dist / zone.Radius)
				var baseDPS int
				switch zone.Level {
				case RadLethal:
					baseDPS = 60
				case RadHigh:
					baseDPS = 30
				case RadMedium:
					baseDPS = 15
				case RadLow:
					baseDPS = 5
				}

				damagePerTick := int(float64(baseDPS) * distanceRatio * 0.1) // 100ms tick = 1/10 of DPS
				if damagePerTick < 1 {
					damagePerTick = 1
				}

				p.Health -= damagePerTick
				p.Shield -= damagePerTick / 2

				if p.Health <= 0 {
					p.Alive = false
					p.Health = 0
				}

				events = append(events, RadiationDamageEvent{
					PlayerID:   p.PlayerID,
					ZoneID:     id,
					Damage:     damagePerTick,
					ZoneLabel:  zone.Label,
					RadLevel:   zone.Level,
					Fatal:      !p.Alive,
				})
			}
		}
	}

	return events
}

// GetActiveZones returns all non-expired radiation zones.
func (rm *RadiationManager) GetActiveZones() []RadiationZone {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	var zones []RadiationZone
	for _, z := range rm.zones {
		if !z.Expired {
			zones = append(zones, *z)
		}
	}
	return zones
}

// RemoveAllZones clears all radiation zones (e.g., on match end).
func (rm *RadiationManager) RemoveAllZones() {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	rm.zones = make(map[string]*RadiationZone)
}

// ─── Radiation Damage Event ──────────────────────────────────────────

// RadiationDamageEvent is broadcast to clients when a player takes radiation damage.
type RadiationDamageEvent struct {
	PlayerID  int64          `json:"player_id"`
	ZoneID    string         `json:"zone_id"`
	Damage    int            `json:"damage"`
	ZoneLabel string         `json:"zone_label"`
	RadLevel  RadiationLevel `json:"rad_level"`
	Fatal     bool           `json:"fatal"`
}

// ─── Nuclear Killstreak Effects ──────────────────────────────────────

// NukeEffectConfig defines the damage and radiation parameters for nuke variants.
type NukeEffectConfig struct {
	Name              string
	ScoreRequired     int
	DamageRadius      float64
	BaseDamage        int
	RadiationDuration int  // seconds
	ShakeScreen       bool // cinematic shake
	KillAllEnemies    bool // instant kill everything
}

// NukeVariants defines different nuclear killstreaks.
var NukeVariants = map[string]NukeEffectConfig{
	"ks_nuke_tactical": {
		Name:              "Tactical Nuke",
		ScoreRequired:     5000,
		DamageRadius:      200,
		BaseDamage:        150,
		RadiationDuration: 30,
		ShakeScreen:       true,
		KillAllEnemies:    true,
	},
	"ks_nuke_icbm": {
		Name:              "ICBM Strike",
		ScoreRequired:     8000,
		DamageRadius:      400,
		BaseDamage:        200,
		RadiationDuration: 60,
		ShakeScreen:       true,
		KillAllEnemies:    true,
	},
	"ks_nuke_neutron": {
		Name:              "Neutron Bomb",
		ScoreRequired:     12000,
		DamageRadius:      250,
		BaseDamage:        100,
		RadiationDuration: 10, // short radiation
		ShakeScreen:       true,
		KillAllEnemies:    true,
		// Neutron bomb kills organic targets but leaves infrastructure — less fallout
	},
	"ks_nuke_dirty": {
		Name:              "Dirty Bomb",
		ScoreRequired:     3000,
		DamageRadius:      100,
		BaseDamage:        60,
		RadiationDuration: 120, // long-lasting radiation
		ShakeScreen:       false,
		KillAllEnemies:    false,
		// Dirty bomb spreads radiation but doesn't instantly kill
	},
}

// ActivateNuclearKillstreak performs a nuclear killstreak with full radiation effects.
func (rm *RadiationManager) ActivateNuclearKillstreak(session *GameSession, playerID int64, variantID string, targetPos [2]float64) (*NukeEffectConfig, error) {
	variant, ok := NukeVariants[variantID]
	if !ok {
		// Fall back to default tactical nuke
		variant = NukeVariants["ks_nuke_tactical"]
	}

	// Phase 1: Instant kill all enemies if configured
	if variant.KillAllEnemies {
		session.mu.Lock()
		attacker := session.Players[playerID]
		for _, p := range session.Players {
			if p.Team != attacker.Team && p.Alive {
				p.Alive = false
				p.Health = 0
				attacker.Kills++
			}
		}
		session.mu.Unlock()
	}

	// Phase 2: Deploy radiation zones
	primary := rm.DeployTacticalNuke(targetPos, 0)

	// Override duration from variant
	primary.DurationSec = variant.RadiationDuration

	// Phase 3: End session if full nuke
	if variant.KillAllEnemies {
		session.mu.Lock()
		session.Status = SessionCompleted
		select {
		case <-session.done:
		default:
			close(session.done)
		}
		session.mu.Unlock()
	}

	return &variant, nil
}

// ─── Helper ──────────────────────────────────────────────────────────

func randString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.IntN(len(letters))]
	}
	return string(b)
}

// ─── Extended Nuke Killstreak Registration ───────────────────────────

// RegisterNuclearKillstreaks adds nuclear variants to the killstreak presets.
// Called at init() or server startup.
func RegisterNuclearKillstreaks() {
	for id, variant := range NukeVariants {
		// Only register if not already present
		if _, exists := KillstreakPresets[id]; !exists {
			var ksType KillstreakType
			switch {
			case variant.ScoreRequired >= 12000:
				ksType = KSSpecial
			case variant.ScoreRequired >= 5000:
				ksType = KSSpecial
			default:
				ksType = KSOffensive
			}

			KillstreakPresets[id] = KillstreakDef{
				ID:            id,
				Name:          variant.Name,
				Type:          ksType,
				ScoreRequired: variant.ScoreRequired,
				CooldownSec:   300,
				DurationSec:   variant.RadiationDuration,
				Description:   variant.Name + " — " + getVariantDescription(id),
				MinLevel:      30,
			}
		}
	}
}

func getVariantDescription(id string) string {
	switch id {
	case "ks_nuke_tactical":
		return "Deploy a tactical nuclear warhead. Instant kill + 30s radiation zone."
	case "ks_nuke_icbm":
		return "Intercontinental ballistic missile. Massive blast radius + 60s fallout."
	case "ks_nuke_neutron":
		return "Neutron bomb. Kills organic targets with minimal radiation persistence."
	case "ks_nuke_dirty":
		return "Radiological dirty bomb. Moderate damage with 120s persistent radiation zone."
	default:
		return "Nuclear strike."
	}
}
