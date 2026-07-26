// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — Weapon Camos / Skins System
// ═════════════════════════════════════════════════════════════════════
// COD-style weapon camo grinding with challenge progression.
// Each weapon earns camos through headshots, kills, longshots, etc.
// Gold → Diamond → Damascus → Dark Matter mastery ladder.
// Server-authoritative progress (client cannot spoof unlocks).
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Types ─────────────────────────────────────────────────────────

// CamoDef represents a weapon skin/camo definition.
type CamoDef struct {
	ID              string `json:"id"`
	WeaponID        string `json:"weapon_id"`        // "*" = universal
	Category        string `json:"category"`         // challenge | purchase | mastery | prestige
	Name            string `json:"name"`
	Description     string `json:"description"`
	Rarity          string `json:"rarity"`
	IconEmoji       string `json:"icon_emoji"`
	SortOrder       int    `json:"sort_order"`

	ChallengeType   string `json:"challenge_type,omitempty"`
	ChallengeCount  int    `json:"challenge_count,omitempty"`

	RequiresCamo    string `json:"requires_camo,omitempty"`

	PriceDiamonds   int    `json:"price_$$,omitempty"`
	PriceCoins      int    `json:"price_cn,omitempty"`

	PatternType     string `json:"pattern_type,omitempty"`
	PrimaryColor    string `json:"primary_color,omitempty"`
	SecondaryColor  string `json:"secondary_color,omitempty"`
	Animated        bool   `json:"animated,omitempty"`
	ParticleEffect  string `json:"particle_effect,omitempty"`
}

// PlayerCamoProgress tracks a player's progress toward unlocking a camo.
type PlayerCamoProgress struct {
	CamoID     string `json:"camo_id"`
	Current    int    `json:"current"`
	Target     int    `json:"target"`
	Unlocked   bool   `json:"unlocked"`
	UnlockedAt string `json:"unlocked_at,omitempty"`
}

// PlayerEquippedCamo records which camo is on which weapon.
type PlayerEquippedCamo struct {
	WeaponID  string `json:"weapon_id"`
	CamoID    string `json:"camo_id"`
}

// ─── Camo Challenge Event ─────────────────────────────────────────

// CamoEvent describes a combat action that may progress camo challenges.
// Sent from combat resolution or match end.
type CamoEvent struct {
	PlayerID int64
	WeaponID string  // weapon def ID (e.g., "ar_m4")
	Type     string  // event type matching camo challenge_type
	Count    int     // how many (default 1)
}

// ─── Load All Camo Defs ───────────────────────────────────────────

// LoadAllCamoDefs returns every camo definition from the database.
func LoadAllCamoDefs(ctx context.Context, pool *pgxpool.Pool) ([]CamoDef, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, weapon_id, category, name, description, rarity, icon_emoji, sort_order,
		       COALESCE(challenge_type,''), COALESCE(challenge_count,0),
		       COALESCE(requires_camo,''), COALESCE(price_$$,0), COALESCE(price_cn,0),
		       COALESCE(pattern_type,''), COALESCE(primary_color,''), COALESCE(secondary_color,''),
		       COALESCE(animated,FALSE), COALESCE(particle_effect,'')
		FROM camo_defs
		ORDER BY sort_order, id
	`)
	if err != nil {
		return nil, fmt.Errorf("load camo defs: %w", err)
	}
	defer rows.Close()

	var defs []CamoDef
	for rows.Next() {
		var d CamoDef
		if err := rows.Scan(
			&d.ID, &d.WeaponID, &d.Category, &d.Name, &d.Description,
			&d.Rarity, &d.IconEmoji, &d.SortOrder,
			&d.ChallengeType, &d.ChallengeCount,
			&d.RequiresCamo, &d.PriceDiamonds, &d.PriceCoins,
			&d.PatternType, &d.PrimaryColor, &d.SecondaryColor,
			&d.Animated, &d.ParticleEffect,
		); err != nil {
			return nil, fmt.Errorf("scan camo def: %w", err)
		}
		defs = append(defs, d)
	}
	if defs == nil {
		defs = []CamoDef{}
	}
	return defs, nil
}

// ─── Get Player Camo Progress ─────────────────────────────────────

// GetPlayerCamoProgress returns all camo progress for a player.
// Auto-inserts missing progress rows for challenge camos.
func GetPlayerCamoProgress(ctx context.Context, pool *pgxpool.Pool, playerID int64) (map[string]*PlayerCamoProgress, error) {
	rows, err := pool.Query(ctx, `
		SELECT cp.camo_id, cp.current, cp.target, cp.unlocked,
		       COALESCE(to_char(cp.unlocked_at, 'YYYY-MM-DD\"T\"HH24:MI:SS\"Z\"'), '')
		FROM player_camo_progress cp
		WHERE cp.player_id = $1
	`, playerID)
	if err != nil {
		return nil, fmt.Errorf("load camo progress: %w", err)
	}
	defer rows.Close()

	progress := make(map[string]*PlayerCamoProgress)
	for rows.Next() {
		var p PlayerCamoProgress
		if err := rows.Scan(&p.CamoID, &p.Current, &p.Target, &p.Unlocked, &p.UnlockedAt); err != nil {
			return nil, fmt.Errorf("scan camo progress: %w", err)
		}
		progress[p.CamoID] = &p
	}

	// Auto-insert missing challenge camos for this player
	defs, err := LoadAllCamoDefs(ctx, pool)
	if err != nil {
		return nil, err
	}

	for _, d := range defs {
		if d.ChallengeType == "" {
			continue // purchase/prestige camos don't need progress rows
		}
		if _, exists := progress[d.ID]; !exists {
			// Only insert universal camos or weapon-specific ones
			if d.WeaponID == "*" {
				// Insert universal camo progress
				_, _ = pool.Exec(ctx, `
					INSERT INTO player_camo_progress (player_id, camo_id, current, target, unlocked)
					VALUES ($1, $2, 0, $3, FALSE)
					ON CONFLICT (player_id, camo_id) DO NOTHING
				`, playerID, d.ID, d.ChallengeCount)

				progress[d.ID] = &PlayerCamoProgress{
					CamoID:   d.ID,
					Current:  0,
					Target:   d.ChallengeCount,
					Unlocked: false,
				}
			}
		}
	}

	return progress, nil
}

// ─── Get Player Equipped Camos ────────────────────────────────────

// GetPlayerEquippedCamos returns which camos are equipped on which weapons.
func GetPlayerEquippedCamos(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]PlayerEquippedCamo, error) {
	rows, err := pool.Query(ctx, `
		SELECT weapon_id, camo_id
		FROM player_equipped_camos
		WHERE player_id = $1
	`, playerID)
	if err != nil {
		return nil, fmt.Errorf("load equipped camos: %w", err)
	}
	defer rows.Close()

	var camos []PlayerEquippedCamo
	for rows.Next() {
		var e PlayerEquippedCamo
		if err := rows.Scan(&e.WeaponID, &e.CamoID); err != nil {
			return nil, fmt.Errorf("scan equipped camo: %w", err)
		}
		camos = append(camos, e)
	}
	if camos == nil {
		camos = []PlayerEquippedCamo{}
	}
	return camos, nil
}

// ─── Equip Camo on Weapon ─────────────────────────────────────────

// EquipCamo sets a player's camo on a specific weapon.
// Validates that the camo exists and is unlocked by the player.
func EquipCamo(ctx context.Context, pool *pgxpool.Pool, playerID int64, weaponID, camoID string) error {
	// Verify camo exists
	var exists bool
	err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM camo_defs WHERE id = $1)`, camoID).Scan(&exists)
	if err != nil || !exists {
		return fmt.Errorf("camo not found: %s", camoID)
	}

	// Check if camo is challenge-based — verify it's unlocked
	var isChallenge bool
	var challengeCount int
	err = pool.QueryRow(ctx, `SELECT challenge_type IS NOT NULL AND challenge_type != '', COALESCE(challenge_count,0) FROM camo_defs WHERE id = $1`, camoID).Scan(&isChallenge, &challengeCount)
	if err != nil {
		return fmt.Errorf("verify camo: %w", err)
	}

	if isChallenge {
		var unlocked bool
		err = pool.QueryRow(ctx, `SELECT unlocked FROM player_camo_progress WHERE player_id = $1 AND camo_id = $2`, playerID, camoID).Scan(&unlocked)
		if err == pgx.ErrNoRows {
			return fmt.Errorf("camo %s not unlocked — no progress found", camoID)
		}
		if err != nil {
			return fmt.Errorf("check camo unlock: %w", err)
		}
		if !unlocked {
			return fmt.Errorf("camo %s not yet unlocked", camoID)
		}
	}

	// Purchase camos: check if owned (bought from shop)
	// For now, all non-challenge camos are equipable

	// Equip — upsert replaces any previous equipped camo on this weapon
	_, err = pool.Exec(ctx, `
		INSERT INTO player_equipped_camos (player_id, weapon_id, camo_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (player_id, weapon_id)
		DO UPDATE SET camo_id = $3, equipped_at = NOW()
	`, playerID, weaponID, camoID)

	if err != nil {
		return fmt.Errorf("equip camo: %w", err)
	}
	return nil
}

// ─── Process Camo Event ──────────────────────────────────────────

// ProcessCamoEvent increments challenge progress for matching camos.
// Called from combat resolution — server-authoritative.
// Returns the number of camos that were newly unlocked.
func ProcessCamoEvent(ctx context.Context, pool *pgxpool.Pool, event CamoEvent) (newUnlocks int, err error) {
	// Load all universal camo defs that match this event type
	defs, err := LoadAllCamoDefs(ctx, pool)
	if err != nil {
		return 0, err
	}

	unlocked := 0

	for _, d := range defs {
		// Only process challenge camos
		if d.ChallengeType == "" {
			continue
		}
		// Match event type to challenge type
		if d.ChallengeType != event.Type {
			continue
		}
		// Match weapon (universal "*" or specific weapon ID)
		if d.WeaponID != "*" && d.WeaponID != event.WeaponID {
			continue
		}

		// Increment progress
		var newCurrent int
		var wasUnlocked bool
		err := pool.QueryRow(ctx, `
			INSERT INTO player_camo_progress (player_id, camo_id, current, target, unlocked)
			VALUES ($1, $2, $3, $4, FALSE)
			ON CONFLICT (player_id, camo_id)
			DO UPDATE SET current = player_camo_progress.current + EXCLUDED.current,
			              updated_at = NOW()
			RETURNING current, unlocked
		`, event.PlayerID, d.ID, event.Count, d.ChallengeCount).Scan(&newCurrent, &wasUnlocked)

		if err != nil {
			continue // skip problematic rows
		}

		// Check if just unlocked
		if !wasUnlocked && newCurrent >= d.ChallengeCount {
			_, _ = pool.Exec(ctx, `
				UPDATE player_camo_progress
				SET unlocked = TRUE, unlocked_at = NOW()
				WHERE player_id = $1 AND camo_id = $2
			`, event.PlayerID, d.ID)
			unlocked++
		}
	}

	return unlocked, nil
}

// ─── Batch Process Camo Events (from session end) ────────────────

// ProcessMatchCamoEvents processes all camo events from a completed match.
// Aggregates kills, headshots, and other stats into camo progress.
func ProcessMatchCamoEvents(ctx context.Context, pool *pgxpool.Pool, playerID int64, weaponID string, kills, headshots, longshots, bloodthirsties int) (int, error) {
	totalUnlocks := 0

	// Process basic kills
	if kills > 0 {
		n, err := ProcessCamoEvent(ctx, pool, CamoEvent{
			PlayerID: playerID, WeaponID: weaponID, Type: "kills", Count: kills,
		})
		if err == nil {
			totalUnlocks += n
		}
	}

	// Process headshots
	if headshots > 0 {
		n, err := ProcessCamoEvent(ctx, pool, CamoEvent{
			PlayerID: playerID, WeaponID: weaponID, Type: "headshots", Count: headshots,
		})
		if err == nil {
			totalUnlocks += n
		}
	}

	// Process longshots
	if longshots > 0 {
		n, err := ProcessCamoEvent(ctx, pool, CamoEvent{
			PlayerID: playerID, WeaponID: weaponID, Type: "longshot_kills", Count: longshots,
		})
		if err == nil {
			totalUnlocks += n
		}
	}

	// Process bloodthirsty (5 kills without dying) increments
	if bloodthirsties > 0 {
		n, err := ProcessCamoEvent(ctx, pool, CamoEvent{
			PlayerID: playerID, WeaponID: weaponID, Type: "bloodthirsty", Count: bloodthirsties,
		})
		if err == nil {
			totalUnlocks += n
		}
	}

	return totalUnlocks, nil
}

// ─── Check Recent Unlocks ─────────────────────────────────────────

// GetRecentCamoUnlocks returns recently unlocked camos for a player.
func GetRecentCamoUnlocks(ctx context.Context, pool *pgxpool.Pool, playerID int64, limit int) ([]PlayerCamoProgress, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := pool.Query(ctx, `
		SELECT cp.camo_id, cp.current, cp.target, cp.unlocked,
		       COALESCE(to_char(cp.unlocked_at, 'YYYY-MM-DD\"T\"HH24:MI:SS\"Z\"'), '')
		FROM player_camo_progress cp
		WHERE cp.player_id = $1 AND cp.unlocked = TRUE
		ORDER BY cp.unlocked_at DESC
		LIMIT $2
	`, playerID, limit)
	if err != nil {
		return nil, fmt.Errorf("load recent unlocks: %w", err)
	}
	defer rows.Close()

	var unlocks []PlayerCamoProgress
	for rows.Next() {
		var p PlayerCamoProgress
		if err := rows.Scan(&p.CamoID, &p.Current, &p.Target, &p.Unlocked, &p.UnlockedAt); err != nil {
			return nil, fmt.Errorf("scan recent unlock: %w", err)
		}
		unlocks = append(unlocks, p)
	}
	if unlocks == nil {
		unlocks = []PlayerCamoProgress{}
	}
	return unlocks, nil
}

// ─── Acquire Camo from Crate ───────────────────────────────────────
// AcquireCamoFromCrate unlocks a camo for a player (from crate open).
// If the camo is already unlocked, returns a duplicate flag.
// Purchase/prestige camos are always auto-unlocked on crate pull.
func AcquireCamoFromCrate(ctx context.Context, pool *pgxpool.Pool, playerID int64, camoID string) (alreadyUnlocked bool, err error) {
	// Verify camo def exists
	var challengeType string
	var challengeCount int
	err = pool.QueryRow(ctx, `
		SELECT COALESCE(challenge_type,''), COALESCE(challenge_count,0)
		FROM camo_defs WHERE id = $1
	`, camoID).Scan(&challengeType, &challengeCount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, fmt.Errorf("camo %s not found", camoID)
		}
		return false, err
	}

	// Check if already owned
	var unlocked bool
	err = pool.QueryRow(ctx, `
		SELECT unlocked FROM player_camo_progress WHERE player_id = $1 AND camo_id = $2
	`, playerID, camoID).Scan(&unlocked)
	if err == nil && unlocked {
		return true, nil // duplicate — give credit compensation instead
	}

	// Insert or update as unlocked
	_, err = pool.Exec(ctx, `
		INSERT INTO player_camo_progress (player_id, camo_id, current, target, unlocked, unlocked_at)
		VALUES ($1, $2, $3, $3, TRUE, NOW())
		ON CONFLICT (player_id, camo_id)
		DO UPDATE SET unlocked = TRUE, unlocked_at = NOW(),
		              current = GREATEST(player_camo_progress.current, $3)
	`, playerID, camoID, challengeCount)
	if err != nil {
		return false, fmt.Errorf("acquire camo: %w", err)
	}

	return false, nil
}


// ─── Get Camos Equipped in Loadout ────────────────────────────────

// GetEquippedCamoForWeapon returns the camo equipped on a specific weapon.
func GetEquippedCamoForWeapon(ctx context.Context, pool *pgxpool.Pool, playerID int64, weaponID string) (*PlayerEquippedCamo, error) {
	var e PlayerEquippedCamo
	err := pool.QueryRow(ctx, `
		SELECT weapon_id, camo_id
		FROM player_equipped_camos
		WHERE player_id = $1 AND weapon_id = $2
	`, playerID, weaponID).Scan(&e.WeaponID, &e.CamoID)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load equipped camo: %w", err)
	}
	return &e, nil
}


