package game

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ═════════════════════════════════════════════════════════════════════
// KILLSTREAK DEFINITIONS
// ═════════════════════════════════════════════════════════════════════

type KillstreakType string

const (
	KSIntel     KillstreakType = "intel"
	KSOffensive KillstreakType = "offensive"
	KSDefensive KillstreakType = "defensive"
	KSSpecial   KillstreakType = "special"
)

type KillstreakDef struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Type          KillstreakType `json:"type"`
	ScoreRequired int            `json:"score_required"`
	CooldownSec   int            `json:"cooldown_sec"`
	DurationSec   int            `json:"duration_sec"`
	Description   string         `json:"description"`
	MinLevel      int            `json:"min_level"`
}

// KillstreakPresets is the in-memory cache of all killstreak definitions.
var KillstreakPresets = map[string]KillstreakDef{
	"ks_uav": {
		ID: "ks_uav", Name: "UAV Recon", Type: KSIntel,
		ScoreRequired: 500, CooldownSec: 30, DurationSec: 15,
		Description: "Deploy an aerial drone. Reveals all enemy positions on the minimap for 15 seconds.",
		MinLevel:    1,
	},
	"ks_airstrike": {
		ID: "ks_airstrike", Name: "Precision Airstrike", Type: KSOffensive,
		ScoreRequired: 1000, CooldownSec: 60, DurationSec: 10,
		Description: "Call in a precision bombing run. Deals heavy damage to a targeted area.",
		MinLevel:    10,
	},
	"ks_chopper": {
		ID: "ks_chopper", Name: "Chopper Support", Type: KSOffensive,
		ScoreRequired: 2000, CooldownSec: 90, DurationSec: 30,
		Description: "Deploy an attack helicopter that automatically engages enemies for 30 seconds.",
		MinLevel:    20,
	},
	"ks_nuke": {
		ID: "ks_nuke", Name: "Tactical Nuke", Type: KSSpecial,
		ScoreRequired: 5000, CooldownSec: 300, DurationSec: 0,
		Description: "Devastating tactical strike. Instantly eliminates all enemies and ends the match.",
		MinLevel:    40,
	},
}

// ═════════════════════════════════════════════════════════════════════
// PLAYER KILLSTREAK STATE (in-session)
// ═════════════════════════════════════════════════════════════════════

// PlayerKillstreakState tracks killstreak readiness for a player in a session.
type PlayerKillstreakState struct {
	CurrentScore   int                `json:"current_score"`
	Available      []KillstreakDef    `json:"available"`       // unlocked and ready to deploy
	Deployed       map[string]int64   `json:"-"`               // killstreak ID → last used unix timestamp
	mu             sync.Mutex         `json:"-"`
}

// NewPlayerKillstreakState creates a fresh killstreak tracker for a player.
func NewPlayerKillstreakState() *PlayerKillstreakState {
	return &PlayerKillstreakState{
		Deployed: make(map[string]int64),
	}
}

// AddScore adds score and checks for newly unlocked killstreaks.
// Returns the list of newly unlocked killstreak definitions.
func (ks *PlayerKillstreakState) AddScore(amount int) []KillstreakDef {
	ks.mu.Lock()
	defer ks.mu.Unlock()

	ks.CurrentScore += amount

	var newlyUnlocked []KillstreakDef
	already := make(map[string]bool, len(ks.Available))
	for _, a := range ks.Available {
		already[a.ID] = true
	}

	for _, k := range KillstreakPresets {
		if !already[k.ID] && ks.CurrentScore >= k.ScoreRequired {
			newlyUnlocked = append(newlyUnlocked, k)
			ks.Available = append(ks.Available, k)
		}
	}

	return newlyUnlocked
}

// CanActivate checks if a killstreak can be activated (available + off cooldown).
func (ks *PlayerKillstreakState) CanActivate(killstreakID string) (KillstreakDef, bool) {
	ks.mu.Lock()
	defer ks.mu.Unlock()

	def, ok := KillstreakPresets[killstreakID]
	if !ok {
		return KillstreakDef{}, false
	}

	// Check if available
	found := false
	for _, a := range ks.Available {
		if a.ID == killstreakID {
			found = true
			break
		}
	}
	if !found {
		return KillstreakDef{}, false
	}

	// Check cooldown
	if lastUsed, exists := ks.Deployed[killstreakID]; exists {
		elapsed := time.Now().Unix() - lastUsed
		if elapsed < int64(def.CooldownSec) {
			return KillstreakDef{}, false // on cooldown
		}
	}

	return def, true
}

// MarkActivated records that a killstreak was deployed (for cooldown).
func (ks *PlayerKillstreakState) MarkActivated(killstreakID string) {
	ks.mu.Lock()
	defer ks.mu.Unlock()
	ks.Deployed[killstreakID] = time.Now().Unix()
}

// ═════════════════════════════════════════════════════════════════════
// KILLSTREAK EFFECTS
// ═════════════════════════════════════════════════════════════════════

// KillstreakEffect describes what happens when a killstreak is activated.
type KillstreakEffect struct {
	Type        string   `json:"type"`        // "reveal", "airstrike", "chopper", "nuke"
	DurationSec int      `json:"duration_sec"` // how long the effect lasts (0 = instant)
	TargetTeam  int      `json:"-"`           // which team deployed it
	TargetPos   [2]float64 `json:"-"`         // where it was deployed (for airstrike)
}

// ActivateKillstreak performs the killstreak action on a session.
func ActivateKillstreak(session *GameSession, playerID int64, killstreakID string, targetPos [2]float64) (*KillstreakEffect, error) {
	session.mu.Lock()
	defer session.mu.Unlock()

	player, exists := session.Players[playerID]
	if !exists {
		return nil, ErrPlayerNotInGame
	}

	// Initialize killstreak state if needed
	if player.KSState == nil {
		player.KSState = NewPlayerKillstreakState()
	}

	def, ok := player.KSState.CanActivate(killstreakID)
	if !ok {
		return nil, errors.New("killstreak not available or on cooldown")
	}

	player.KSState.MarkActivated(killstreakID)

	effect := &KillstreakEffect{
		Type:        string(def.Type),
		DurationSec: def.DurationSec,
		TargetTeam:  player.Team,
		TargetPos:   targetPos,
	}

	switch killstreakID {
	case "ks_uav":
		return activateUAV(session, player, effect)
	case "ks_airstrike":
		return activateAirstrike(session, player, effect)
	case "ks_chopper":
		return activateChopper(session, player, effect)
	case "ks_nuke":
		return activateNuke(session, player, effect)
	default:
		return nil, errors.New("unknown killstreak")
	}
}

func activateUAV(session *GameSession, player *SessionPlayer, effect *KillstreakEffect) (*KillstreakEffect, error) {
	// UAV reveals all enemy positions on the minimap.
	// This is handled client-side via WebSocket broadcast.
	// The session tracks that UAV is active for the duration.
	session.ActiveEffects["uav"] = &ActiveEffect{
		Type:       "reveal",
		Team:       player.Team,
		StartTick:  session.TickCount,
		DurationMs: effect.DurationSec * 1000,
	}
	effect.Type = "reveal"
	return effect, nil
}

func activateAirstrike(session *GameSession, player *SessionPlayer, effect *KillstreakEffect) (*KillstreakEffect, error) {
	// Airstrike deals heavy damage to all enemies in a radius around the target position
	damageRadius := 150.0
	baseDamage := 85

	for _, p := range session.Players {
		if p.Team == player.Team || !p.Alive {
			continue
		}
		dx := p.Position[0] - effect.TargetPos[0]
		dy := p.Position[1] - effect.TargetPos[1]
		dist := dx*dx + dy*dy

		if dist < damageRadius*damageRadius {
			// Damage falloff: full at center, 50% at edge
			falloff := 1.0 - (dist/(damageRadius*damageRadius))*0.5
			damage := int(float64(baseDamage) * falloff)
			if damage < 10 {
				damage = 10
			}

			p.Health -= damage
			if p.Health <= 0 {
				p.Alive = false
				p.Health = 0
				player.Kills++
			}
		}
	}

	effect.Type = "airstrike"
	return effect, nil
}

func activateChopper(session *GameSession, player *SessionPlayer, effect *KillstreakEffect) (*KillstreakEffect, error) {
	// Chopper is a persistent effect that auto-targets enemies over duration.
	session.ActiveEffects["chopper"] = &ActiveEffect{
		Type:       "chopper",
		Team:       player.Team,
		StartTick:  session.TickCount,
		DurationMs: effect.DurationSec * 1000,
		DamagePerTick: 15,
		OwnerID:    player.PlayerID,
	}

	// Initial burst — deal immediate damage to one random enemy
	var aliveEnemies []*SessionPlayer
	for _, p := range session.Players {
		if p.Team != player.Team && p.Alive {
			aliveEnemies = append(aliveEnemies, p)
		}
	}
	if len(aliveEnemies) > 0 {
		target := aliveEnemies[rand.IntN(len(aliveEnemies))]
		target.Health -= 25
		if target.Health <= 0 {
			target.Alive = false
			target.Health = 0
			player.Kills++
		}
	}

	effect.Type = "chopper"
	return effect, nil
}

func activateNuke(session *GameSession, player *SessionPlayer, effect *KillstreakEffect) (*KillstreakEffect, error) {
	// Nuke kills all enemies instantly and ends the match.
	for _, p := range session.Players {
		if p.Team != player.Team && p.Alive {
			p.Alive = false
			p.Health = 0
			player.Kills++
		}
	}

	// End the session — set completed, close done chan
	session.Status = SessionCompleted
	select {
	case <-session.done:
		// already closed
	default:
		close(session.done)
	}

	effect.Type = "nuke"
	return effect, nil
}

// ActiveEffect tracks a persistent killstreak effect in a session.
type ActiveEffect struct {
	Type          string `json:"type"`
	Team          int    `json:"team"`
	StartTick     int    `json:"start_tick"`
	DurationMs    int    `json:"duration_ms"`
	DamagePerTick int    `json:"damage_per_tick,omitempty"`
	OwnerID       int64  `json:"owner_id,omitempty"`
}

// ═════════════════════════════════════════════════════════════════════
// CHECK KILLSTREAKS ON KILL (called from session.go processShoot)
// ═════════════════════════════════════════════════════════════════════

// CheckKillstreakUnlocks checks if a player's score has unlocked new killstreaks.
// Returns newly unlocked killstreaks. Called from session.go after adding score.
func CheckKillstreakUnlocks(player *SessionPlayer, scoreGained int) []KillstreakDef {
	if player.KSState == nil {
		player.KSState = NewPlayerKillstreakState()
	}
	return player.KSState.AddScore(scoreGained)
}

// ═════════════════════════════════════════════════════════════════════
// DATABASE LOOKUP
// ═════════════════════════════════════════════════════════════════════

// LoadKillstreakDefFromDB loads a killstreak definition from the database.
func LoadKillstreakDefFromDB(ctx context.Context, pool *pgxpool.Pool, id string) (*KillstreakDef, error) {
	var k KillstreakDef
	err := pool.QueryRow(ctx, `
		SELECT id, name, type, score_required, cooldown_sec, duration_sec, description, min_level
		FROM killstreak_defs WHERE id = $1`, id).Scan(
		&k.ID, &k.Name, &k.Type, &k.ScoreRequired, &k.CooldownSec, &k.DurationSec, &k.Description, &k.MinLevel)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrItemNotFound
	}
	return &k, err
}

// LoadAllKillstreakDefs loads all killstreak definitions from the database.
func LoadAllKillstreakDefs(ctx context.Context, pool *pgxpool.Pool) ([]KillstreakDef, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, name, type, score_required, cooldown_sec, duration_sec, description, min_level
		FROM killstreak_defs ORDER BY score_required ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var killstreaks []KillstreakDef
	for rows.Next() {
		var k KillstreakDef
		if err := rows.Scan(&k.ID, &k.Name, &k.Type, &k.ScoreRequired, &k.CooldownSec, &k.DurationSec, &k.Description, &k.MinLevel); err != nil {
			return nil, fmt.Errorf("scan killstreak: %w", err)
		}
		killstreaks = append(killstreaks, k)
	}
	return killstreaks, nil
}
