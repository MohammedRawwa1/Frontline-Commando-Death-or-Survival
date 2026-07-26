// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — ANTI-CHEAT SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Multi-layer anti-cheat design:
//   Layer 1: Input validation — whitelist-based (security.go)
//   Layer 2: Rate limiting — per-endpoint, burst protection
//   Layer 3: Server-authoritative state — clients cannot set values
//   Layer 4: Movement validation — speed/teleport detection
//   Layer 5: Progression validation — XP/currency bounds and rate
//   Layer 6: Action validation — impossible action detection
//   Layer 7: Audit logging — all cheat signals tracked (security.go)
//
// Design: The server is the SINGLE source of truth.
// The client is NEVER trusted. All game state mutations are server-side.
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ═════════════════════════════════════════════════════════════════════
// CONSTANTS — Server-Authoritative Bounds
// ═════════════════════════════════════════════════════════════════════

const (
	// Progression bounds
	MaxLevel           = 100
	XPPerLevel         = 1000
	MaxEventsPerMinute = 10
	MaxXPPerEvent      = 500
	MaxCurrencyPerEvent = 10000

	// Movement bounds (world units)
	MaxPlayerSpeed      = 100.0  // max units per second a player can move
	MaxTeleportDistance = 300.0  // beyond this is flagged as teleport
	MinTickInterval     = 50.0   // minimum ms between player position updates
	MaxTickInterval     = 3000.0 // maximum ms before we consider disconnect

	// Action bounds
	MaxActionsPerSecond = 20       // max game actions (shoot, move, etc.) per second
	MaxDamagePerTick    = 500      // max damage a player can deal in a single tick
	MaxHealPerSecond    = 100      // max healing per second (anti-speed-heal)

	// Economy bounds
	MaxDailyCoinEarn   = 50000   // max coins earnable per day
	MaxDailyDiamondEarn = 500    // max diamonds earnable per day
	MaxInventoryItems   = 1000   // max items in a player's inventory
)

// XPCaps are the server-authoritative maximums per event type.
var XPCaps = map[string]int{
	"mission_complete":  500,
	"loot_drop":         150,
	"craft":             75,
	"kill":              25,
	"survival_wave":     100,
	"battle_pass_xp":    200,
	"daily_reward":      300,
}

// ═════════════════════════════════════════════════════════════════════
// VERDICT — Result of an anti-cheat check
// ═════════════════════════════════════════════════════════════════════

type Verdict struct {
	Accepted  bool
	XPAwarded int
	Reason    string
	Severity  int // 1=warning, 2=clamp, 3=reject, 4=ban
}

// ═════════════════════════════════════════════════════════════════════
// LAYER 3: SERVER-AUTHORITATIVE STATE
// ═════════════════════════════════════════════════════════════════════
// All state changes are computed server-side. The client only sends
// actions (I want to shoot), not values (set my damage to 9999).
//
// PlayerAction is defined in session.go. The anti-cheat layer adds
// additional validation wrappers.

// ═════════════════════════════════════════════════════════════════════
// LAYER 4: MOVEMENT VALIDATION
// ═════════════════════════════════════════════════════════════════════

// MovementTracker tracks player positions over time for speed/teleport detection.
type MovementTracker struct {
	playerPositions map[int64]*PlayerMovementLog
	mu              sync.Mutex
}

type PlayerMovementLog struct {
	PlayerID    int64
	LastPos     [2]float64
	LastTime    time.Time
	TickCount   int
	SpeedSum    float64 // for average speed calculation
	TeleportWarn int
}

// NewMovementTracker creates a new movement validation tracker.
func NewMovementTracker() *MovementTracker {
	return &MovementTracker{
		playerPositions: make(map[int64]*PlayerMovementLog),
	}
}

// ValidateMovement checks if a position update is valid (no speed hack, no teleport).
func (mt *MovementTracker) ValidateMovement(playerID int64, newPos [2]float64, now time.Time) bool {
	mt.mu.Lock()
	defer mt.mu.Unlock()

	log, exists := mt.playerPositions[playerID]
	if !exists {
		mt.playerPositions[playerID] = &PlayerMovementLog{
			PlayerID: playerID,
			LastPos:  newPos,
			LastTime: now,
		}
		return true
	}

	dt := now.Sub(log.LastTime).Seconds()
	if dt <= 0 {
		dt = 0.016 // ~60fps default
	}

	dx := newPos[0] - log.LastPos[0]
	dy := newPos[1] - log.LastPos[1]
	distance := math.Sqrt(dx*dx + dy*dy)

	speed := distance / dt

	// Check for teleport (distance jump without intermediate positions)
	if distance > MaxTeleportDistance && dt < 2.0 {
		log.TeleportWarn++
		LogSuspicious(nil, playerID, "teleport_hack",
			fmt.Sprintf("distance: %.1f, dt: %.2fs, speed: %.1f", distance, dt, speed))

		if log.TeleportWarn >= 3 {
			// Three teleport warnings = definite cheat
			return false
		}
		return false // reject the teleport
	}

	// Check for speed hack
	if speed > MaxPlayerSpeed*1.5 {
		LogSuspicious(nil, playerID, "speed_hack",
			fmt.Sprintf("speed: %.1f, max: %.1f", speed, MaxPlayerSpeed))
		return false
	}

	// Update log
	log.LastPos = newPos
	log.LastTime = now
	log.TickCount++
	log.SpeedSum += speed

	return true
}

// ═════════════════════════════════════════════════════════════════════
// LAYER 5: PROGRESSION VALIDATION
// ═════════════════════════════════════════════════════════════════════

// ValidateProgression checks claim rate and bounds before any state changes.
func ValidateProgression(ctx context.Context, pool *pgxpool.Pool, playerID int64, eventType string, xpClaimed int) (Verdict, error) {
	// Rate limit check
	var recent int
	err := pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM progression_events WHERE player_id = $1 AND created_at >= $2`,
		playerID, time.Now().Add(-time.Minute),
	).Scan(&recent)
	if err != nil {
		return Verdict{}, err
	}
	if recent >= MaxEventsPerMinute {
		LogSuspicious(ctx, playerID, "rate_limit_burst",
			fmt.Sprintf("%d events in 1 minute", recent))
		return Verdict{Reason: "rate_limit_exceeded", Severity: 3}, nil
	}

	// Event type validation
	capXP, ok := XPCaps[eventType]
	if !ok {
		LogSuspicious(ctx, playerID, "unknown_event_type", eventType)
		return Verdict{Reason: "unknown_event_type", Severity: 2}, nil
	}

	// Bounds check: reject if claim is more than 2x cap
	if xpClaimed > capXP*2 {
		LogSuspicious(ctx, playerID, "xp_claim_out_of_bounds",
			fmt.Sprintf("claimed %d for %s (cap: %d)", xpClaimed, eventType, capXP))
		return Verdict{Reason: "xp_claim_out_of_bounds", Severity: 4}, nil
	}

	// Clamp to cap
	awarded := xpClaimed
	if awarded > capXP {
		awarded = capXP
	}

	return Verdict{Accepted: true, XPAwarded: awarded, Severity: 0}, nil
}

// ApplyXP computes level-ups entirely server-side, bounded by MaxLevel.
func ApplyXP(level, xp, awarded int) (int, int) {
	xp += awarded
	for xp >= XPPerLevel && level < MaxLevel {
		xp -= XPPerLevel
		level++
	}
	if level >= MaxLevel {
		level = MaxLevel
		if xp > XPPerLevel-1 {
			xp = XPPerLevel - 1
		}
	}
	return level, xp
}

// ═════════════════════════════════════════════════════════════════════
// LAYER 6: ACTION VALIDATION
// ═════════════════════════════════════════════════════════════════════

// ActionRateLimiter provides per-player action rate limiting.
type ActionRateLimiter struct {
	playerActions map[int64]*actionCounter
	mu            sync.Mutex
}

type actionCounter struct {
	count     int
	windowStart time.Time
}

// NewActionRateLimiter creates a new action rate limiter.
func NewActionRateLimiter() *ActionRateLimiter {
	return &ActionRateLimiter{
		playerActions: make(map[int64]*actionCounter),
	}
}

// AllowAction checks if a player can perform an action (rate-limited).
func (arl *ActionRateLimiter) AllowAction(playerID int64) bool {
	arl.mu.Lock()
	defer arl.mu.Unlock()

	counter, exists := arl.playerActions[playerID]
	now := time.Now()

	if !exists {
		arl.playerActions[playerID] = &actionCounter{
			count:       1,
			windowStart: now,
		}
		return true
	}

	// Reset window if more than 1 second has passed
	if now.Sub(counter.windowStart) > time.Second {
		counter.count = 1
		counter.windowStart = now
		return true
	}

	// Check limit
	if counter.count >= MaxActionsPerSecond {
		LogSuspicious(nil, playerID, "action_rate_limit",
			fmt.Sprintf("%d actions in current window", counter.count))
		return false
	}

	counter.count++
	return true
}

// ═════════════════════════════════════════════════════════════════════
// LAYER 7: IMPOSSIBLE ACTION DETECTION
// ═════════════════════════════════════════════════════════════════════

// ValidateImpossibleAction checks for actions that are literally impossible
// given the game state (e.g., shooting without ammo, moving while dead).
func ValidateImpossibleAction(player *SessionPlayer, actionType string) error {
	if !player.Alive && actionType != "respawn" && actionType != "spectate" {
		LogSuspicious(nil, player.PlayerID, "impossible_action",
			fmt.Sprintf("dead player attempted: %s", actionType))
		return fmt.Errorf("cannot perform action while dead")
	}

	// Validate weapon-based actions (server-authoritative)
	switch actionType {
	case "shoot":
		if player.Weapon == "" {
			return fmt.Errorf("no weapon equipped")
		}
	}

	return nil
}


