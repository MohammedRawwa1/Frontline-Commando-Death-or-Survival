// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — DEPLOYABLE EQUIPMENT SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Server-authoritative deployable equipment for PvE encounters:
//   - Sentry Turret: Auto-targets and fires at nearby enemies
//   - Ammo Box: Periodic ammo resupply for teammates in radius
//   - Portable Shield: Deployable cover that blocks enemy fire
//
// Each deployable has health, lifetime, and server-side behavior tick.
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"math"
	"math/rand/v2"
	"sync"
	"time"
)

// DeployableType defines the type of deployable equipment.
type DeployableType string

const (
	DeploySentry   DeployableType = "sentry_turret"
	DeployAmmoBox  DeployableType = "ammo_box"
	DeployShield   DeployableType = "portable_shield"
)

// DeployableConfig holds per-type stats for deployables.
type DeployableConfig struct {
	Type        DeployableType
	Name        string
	Health      int
	LifetimeSec int
	Radius      float64   // effect radius
	Damage      int       // sentry damage per shot
	FireRateMs  int       // sentry fire interval
	Accuracy    float64   // sentry accuracy
	MaxItems    int       // max deployables of this type per player
}

var DeployableConfigs = map[DeployableType]DeployableConfig{
	DeploySentry: {
		Type: DeploySentry, Name: "Sentry Turret",
		Health: 150, LifetimeSec: 60, Radius: 300,
		Damage: 15, FireRateMs: 800, Accuracy: 0.55,
		MaxItems: 2,
	},
	DeployAmmoBox: {
		Type: DeployAmmoBox, Name: "Ammo Box",
		Health: 50, LifetimeSec: 45, Radius: 200,
		Damage: 0, FireRateMs: 0, Accuracy: 0,
		MaxItems: 1,
	},
	DeployShield: {
		Type: DeployShield, Name: "Portable Shield",
		Health: 400, LifetimeSec: 90, Radius: 0,
		Damage: 0, FireRateMs: 0, Accuracy: 0,
		MaxItems: 2,
	},
}

// DeployableState tracks a single deployed equipment instance.
type DeployableState struct {
	ID          int64           `json:"id"`
	SessionID   int64           `json:"-"`       // which session this belongs to
	Type        DeployableType  `json:"type"`
	PlayerID    int64           `json:"player_id"`
	Team        int             `json:"team"`
	Position    [2]float64      `json:"position"`
	Health      int             `json:"health"`
	MaxHealth   int             `json:"max_health"`
	Alive       bool            `json:"alive"`
	SpawnTime   time.Time       `json:"-"`
	OwnerName   string          `json:"owner_name,omitempty"`
	LastFireTime time.Time      `json:"-"` // sentry last shot

	// Ammo box specific
	AmmoCharges   int `json:"ammo_charges,omitempty"`
	LastResupply  time.Time
}

// DeployableManager manages all active deployables across sessions.
type DeployableManager struct {
	mu          sync.RWMutex
	deployables map[int64]*DeployableState
	nextID      int64
	sm          *SessionManager
}

func NewDeployableManager(sm *SessionManager) *DeployableManager {
	return &DeployableManager{
		deployables: make(map[int64]*DeployableState),
		nextID:      1,
		sm:          sm,
	}
}

// Deploy creates a new deployable at the given position, bound to a specific session.
func (dm *DeployableManager) Deploy(playerID int64, sessionID int64, dType DeployableType, pos [2]float64, team int, ownerName string) (*DeployableState, error) {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	cfg, ok := DeployableConfigs[dType]
	if !ok {
		return nil, nil
	}

	// Count current deployables of this type for this player
	count := 0
	for _, d := range dm.deployables {
		if d.PlayerID == playerID && d.Type == dType && d.Alive {
			count++
		}
	}
	if count >= cfg.MaxItems {
		return nil, nil // Max reached
	}

	d := &DeployableState{
		ID:          dm.nextID,
		SessionID:   sessionID,
		Type:        dType,
		PlayerID:    playerID,
		Team:        team,
		Position:    pos,
		Health:      cfg.Health,
		MaxHealth:   cfg.Health,
		Alive:       true,
		SpawnTime:   time.Now(),
		OwnerName:   ownerName,
		LastFireTime: time.Now(),
		AmmoCharges: 5,
		LastResupply: time.Now(),
	}
	dm.nextID++
	dm.deployables[d.ID] = d

	return d, nil
}

// TickDeployables processes all active deployables for the given session.
// Called from the session tick loop. Only processes deployables belonging to this session.
func (dm *DeployableManager) TickDeployables(session *GameSession) {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	now := time.Now()
	expired := make([]int64, 0)

	for id, d := range dm.deployables {
		if !d.Alive || d.SessionID != session.ID {
			continue
		}

		// Check lifetime expiry
		cfg := DeployableConfigs[d.Type]
		if now.Sub(d.SpawnTime).Seconds() > float64(cfg.LifetimeSec) {
			d.Alive = false
			expired = append(expired, id)
			continue
		}

		// Per-type behavior
		switch d.Type {
		case DeploySentry:
			dm.tickSentry(d, session)
		case DeployAmmoBox:
			dm.tickAmmoBox(d, session)
		case DeployShield:
			// Shields are passive — just persist
		}
	}

	// Cleanup expired
	for _, id := range expired {
		delete(dm.deployables, id)
	}
}

func (dm *DeployableManager) tickSentry(d *DeployableState, session *GameSession) {
	cfg := DeployableConfigs[DeploySentry]

	// Fire rate cooldown
	if time.Since(d.LastFireTime).Milliseconds() < int64(cfg.FireRateMs) {
		return
	}

	// Find nearest alive enemy
	var nearestEnemy *SessionPlayer
	var nearestSqDist float64 = 999999

	for _, p := range session.Players {
		if !p.Alive || p.Team == d.Team {
			continue
		}
		dx := p.Position[0] - d.Position[0]
		dy := p.Position[1] - d.Position[1]
		sqDist := dx*dx + dy*dy
		if sqDist < cfg.Radius*cfg.Radius && sqDist < nearestSqDist {
			nearestSqDist = sqDist
			nearestEnemy = p
		}
	}

	if nearestEnemy == nil {
		return // No target in range
	}

	// Accuracy check
	if rand.Float64() > cfg.Accuracy {
		d.LastFireTime = time.Now()
		return // Missed
	}

	// Deal damage
	dmg := cfg.Damage + rand.IntN(5)
	nearestEnemy.Health -= dmg
	if nearestEnemy.Health <= 0 {
		nearestEnemy.Alive = false
		nearestEnemy.Health = 0
	}

	d.LastFireTime = time.Now()
}

func (dm *DeployableManager) tickAmmoBox(d *DeployableState, session *GameSession) {
	// Resupply teammates every 5 seconds if they are in range
	if time.Since(d.LastResupply).Seconds() < 5 {
		return
	}

	cfg := DeployableConfigs[DeployAmmoBox]

	for _, p := range session.Players {
		if !p.Alive || p.PlayerID >= 1000000 || p.Team != d.Team {
			continue
		}
		dx := p.Position[0] - d.Position[0]
		dy := p.Position[1] - d.Position[1]
		dist := math.Sqrt(dx*dx + dy*dy)

		if dist <= cfg.Radius && d.AmmoCharges > 0 {
			d.AmmoCharges--
			d.LastResupply = time.Now()
			// Resupply effect: award a small score bonus
			p.Score += 5
			break // One resupply per tick
		}
	}
}

// DamageDeployable deals damage to a deployable. Returns true if destroyed.
func (dm *DeployableManager) DamageDeployable(depID int64, damage int) bool {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	d, exists := dm.deployables[depID]
	if !exists || !d.Alive {
		return false
	}

	d.Health -= damage
	if d.Health <= 0 {
		d.Alive = false
		d.Health = 0
		return true
	}
	return false
}

// GetDeployableState returns a snapshot of all active deployables for a session.
type DeployableSummary struct {
	ID        int64           `json:"id"`
	Type      DeployableType  `json:"type"`
	Position  [2]float64      `json:"position"`
	Health    int             `json:"health"`
	MaxHealth int             `json:"max_health"`
	Alive     bool            `json:"alive"`
	Team      int             `json:"team"`
	OwnerName string          `json:"owner_name,omitempty"`
}

func (dm *DeployableManager) GetDeployableStates() []DeployableSummary {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	var summaries []DeployableSummary
	for _, d := range dm.deployables {
		if !d.Alive {
			continue
		}
		summaries = append(summaries, DeployableSummary{
			ID:        d.ID,
			Type:      d.Type,
			Position:  d.Position,
			Health:    d.Health,
			MaxHealth: d.MaxHealth,
			Alive:     d.Alive,
			Team:      d.Team,
			OwnerName: d.OwnerName,
		})
	}
	return summaries
}

// RemovePlayerDeployables removes all deployables for a player (on disconnect).
func (dm *DeployableManager) RemovePlayerDeployables(playerID int64) {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	for id, d := range dm.deployables {
		if d.PlayerID == playerID {
			d.Alive = false
			delete(dm.deployables, id)
		}
	}
}
