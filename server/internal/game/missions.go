package game

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ═════════════════════════════════════════════════════════════════════
// MISSION DEFINITIONS
// ═════════════════════════════════════════════════════════════════════

type MissionDef struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	Type             string `json:"type"` // daily, weekly, seasonal, event
	RequirementType  string `json:"requirement_type"`
	RequirementCount int    `json:"requirement_count"`
	MinLevel         int    `json:"min_level"`
	RewardType       string `json:"reward_type"`
	RewardID         string `json:"reward_id"`
	RewardQuantity   int    `json:"reward_quantity"`
	BattlePassXP     int    `json:"battle_pass_xp"`
	ExpiresInHours   int    `json:"expires_in_hours"`
	Faction          string `json:"faction"`
}

// Daily missions — easy, short, designed for daily login engagement
var dailyMissions = []MissionDef{
	// ── Combat ──────────────────────────────────────────────
	{ID: "daily_kills_10", Name: "Target Practice", Description: "Get 10 kills in any mode", Type: "daily", RequirementType: "kills", RequirementCount: 10, RewardType: "xp", RewardQuantity: 500, BattlePassXP: 1000},
	{ID: "daily_kills_25", Name: "Heavy Hitter", Description: "Get 25 kills", Type: "daily", RequirementType: "kills", RequirementCount: 25, RewardType: "credits", RewardQuantity: 200, BattlePassXP: 1500, MinLevel: 5},
	{ID: "daily_headshots_5", Name: "Between the Eyes", Description: "Get 5 headshots", Type: "daily", RequirementType: "headshots", RequirementCount: 5, RewardType: "xp", RewardQuantity: 750, BattlePassXP: 1200},
	{ID: "daily_headshots_10", Name: "Deadshot", Description: "Get 10 headshots", Type: "daily", RequirementType: "headshots", RequirementCount: 10, RewardType: "credits", RewardQuantity: 300, BattlePassXP: 1800, MinLevel: 10},

	// ── Match-based ─────────────────────────────────────────
	{ID: "daily_matches_1", Name: "Boots on the Ground", Description: "Complete 1 match", Type: "daily", RequirementType: "matches", RequirementCount: 1, RewardType: "xp", RewardQuantity: 200, BattlePassXP: 500},
	{ID: "daily_matches_3", Name: "Tour of Duty", Description: "Complete 3 matches", Type: "daily", RequirementType: "matches", RequirementCount: 3, RewardType: "credits", RewardQuantity: 150, BattlePassXP: 1000},
	{ID: "daily_wins_1", Name: "First Victory", Description: "Win 1 match", Type: "daily", RequirementType: "wins", RequirementCount: 1, RewardType: "credits", RewardQuantity: 500, BattlePassXP: 2000},

	// ── Damage-based ────────────────────────────────────────
	{ID: "daily_damage_1000", Name: "Suppressing Fire", Description: "Deal 1,000 damage", Type: "daily", RequirementType: "damage", RequirementCount: 1000, RewardType: "xp", RewardQuantity: 600, BattlePassXP: 1000},
	{ID: "daily_damage_5000", Name: "Heavy Ordnance", Description: "Deal 5,000 damage", Type: "daily", RequirementType: "damage", RequirementCount: 5000, RewardType: "material", RewardID: "scrap_metal", RewardQuantity: 5, BattlePassXP: 2000, MinLevel: 15},

	// ── Weapon-specific ─────────────────────────────────────
	{ID: "daily_ar_kills", Name: "Rifleman", Description: "Get 15 kills with assault rifles", Type: "daily", RequirementType: "kills", RequirementCount: 15, RewardType: "xp", RewardQuantity: 500, BattlePassXP: 1200, MinLevel: 3},
	{ID: "daily_smg_kills", Name: "Room Sweeper", Description: "Get 15 kills with SMGs", Type: "daily", RequirementType: "kills", RequirementCount: 15, RewardType: "xp", RewardQuantity: 500, BattlePassXP: 1200, MinLevel: 3},
	{ID: "daily_shotgun_kills", Name: "Close Quarters", Description: "Get 10 kills with shotguns", Type: "daily", RequirementType: "kills", RequirementCount: 10, RewardType: "credits", RewardQuantity: 250, BattlePassXP: 1500, MinLevel: 5},
	{ID: "daily_sniper_kills", Name: "One Shot, One Kill", Description: "Get 5 kills with sniper rifles", Type: "daily", RequirementType: "kills", RequirementCount: 5, RewardType: "credits", RewardQuantity: 350, BattlePassXP: 1500, MinLevel: 10},

	// ── Mode-specific ───────────────────────────────────────
	{ID: "daily_survival_wave", Name: "Survival Instinct", Description: "Survive 3 waves in Spec Ops", Type: "daily", RequirementType: "matches", RequirementCount: 3, RewardType: "xp", RewardQuantity: 400, BattlePassXP: 1000},
	{ID: "daily_killstreak_3", Name: "On Fire", Description: "Get a 3 kill streak", Type: "daily", RequirementType: "killstreak", RequirementCount: 3, RewardType: "xp", RewardQuantity: 1000, BattlePassXP: 2000, MinLevel: 5},

	// ── Progression ─────────────────────────────────────────
	{ID: "daily_xp_2000", Name: "Training Regimen", Description: "Earn 2,000 XP", Type: "daily", RequirementType: "xp_earned", RequirementCount: 2000, RewardType: "credits", RewardQuantity: 200, BattlePassXP: 1000},
	{ID: "daily_credits_500", Name: "Paid in Full", Description: "Earn 500 credits", Type: "daily", RequirementType: "credits_earned", RequirementCount: 500, RewardType: "credits", RewardQuantity: 100, BattlePassXP: 800},

	// ── Faction-themed ──────────────────────────────────────
	{ID: "daily_wolves", Name: "Wolf Pack", Description: "Get 20 kills as Iron Wolves", Type: "daily", RequirementType: "kills", RequirementCount: 20, RewardType: "xp", RewardQuantity: 800, BattlePassXP: 1500, Faction: "iron_wolves", MinLevel: 5},
	{ID: "daily_syndicate", Name: "Shadow Work", Description: "Get 15 headshots as Shadow Syndicate", Type: "daily", RequirementType: "headshots", RequirementCount: 15, RewardType: "credits", RewardQuantity: 350, BattlePassXP: 2000, Faction: "shadow_syndicate", MinLevel: 8},
	{ID: "daily_dawn", Name: "Crimson Tide", Description: "Deal 3,000 damage as Crimson Dawn", Type: "daily", RequirementType: "damage", RequirementCount: 3000, RewardType: "material", RewardID: "scrap_metal", RewardQuantity: 3, BattlePassXP: 1500, Faction: "crimson_dawn", MinLevel: 5},
}

// Weekly missions — harder, longer-term, higher rewards
var weeklyMissions = []MissionDef{
	{ID: "weekly_kills_100", Name: "Century", Description: "Get 100 kills", Type: "weekly", RequirementType: "kills", RequirementCount: 100, RewardType: "credits", RewardQuantity: 1500, BattlePassXP: 5000},
	{ID: "weekly_kills_250", Name: "War Machine", Description: "Get 250 kills", Type: "weekly", RequirementType: "kills", RequirementCount: 250, RewardType: "crate", RewardID: "crate_standard", RewardQuantity: 3, BattlePassXP: 10000, MinLevel: 15},
	{ID: "weekly_headshots_30", Name: "Bullseye", Description: "Get 30 headshots", Type: "weekly", RequirementType: "headshots", RequirementCount: 30, RewardType: "credits", RewardQuantity: 2000, BattlePassXP: 6000},
	{ID: "weekly_headshots_50", Name: "Precision", Description: "Get 50 headshots", Type: "weekly", RequirementType: "headshots", RequirementCount: 50, RewardType: "crate", RewardID: "crate_premium", RewardQuantity: 1, BattlePassXP: 12000, MinLevel: 20},
	{ID: "weekly_wins_5", Name: "Dominance", Description: "Win 5 matches", Type: "weekly", RequirementType: "wins", RequirementCount: 5, RewardType: "credits", RewardQuantity: 3000, BattlePassXP: 8000},
	{ID: "weekly_wins_10", Name: "Unstoppable", Description: "Win 10 matches", Type: "weekly", RequirementType: "wins", RequirementCount: 10, RewardType: "crate", RewardID: "crate_premium", RewardQuantity: 2, BattlePassXP: 15000, MinLevel: 25},
	{ID: "weekly_damage_25000", Name: "Artillery", Description: "Deal 25,000 damage", Type: "weekly", RequirementType: "damage", RequirementCount: 25000, RewardType: "credits", RewardQuantity: 4000, BattlePassXP: 10000},
	{ID: "weekly_damage_100000", Name: "Carpet Bombing", Description: "Deal 100,000 damage", Type: "weekly", RequirementType: "damage", RequirementCount: 100000, RewardType: "crate", RewardID: "crate_premium", RewardQuantity: 3, BattlePassXP: 20000, MinLevel: 30},
	{ID: "weekly_matches_15", Name: "Dedicated", Description: "Complete 15 matches", Type: "weekly", RequirementType: "matches", RequirementCount: 15, RewardType: "credits", RewardQuantity: 2000, BattlePassXP: 5000},
	{ID: "weekly_matches_30", Name: "Iron Will", Description: "Complete 30 matches", Type: "weekly", RequirementType: "matches", RequirementCount: 30, RewardType: "crate", RewardID: "crate_standard", RewardQuantity: 5, BattlePassXP: 12000, MinLevel: 10},
	{ID: "weekly_killstreak_5", Name: "Bloodthirsty", Description: "Get a 5 kill streak", Type: "weekly", RequirementType: "killstreak", RequirementCount: 5, RewardType: "credits", RewardQuantity: 5000, BattlePassXP: 15000, MinLevel: 10},
	{ID: "weekly_xp_30000", Name: "Grind", Description: "Earn 30,000 XP", Type: "weekly", RequirementType: "xp_earned", RequirementCount: 30000, RewardType: "crate", RewardID: "crate_standard", RewardQuantity: 2, BattlePassXP: 8000},
	{ID: "weekly_credits_5000", Name: "War Bonds", Description: "Earn 5,000 credits", Type: "weekly", RequirementType: "credits_earned", RequirementCount: 5000, RewardType: "credits", RewardQuantity: 1000, BattlePassXP: 5000},
	{ID: "weekly_mastery_10", Name: "Weapons Expert", Description: "Level up any weapon to level 10", Type: "weekly", RequirementType: "xp_earned", RequirementCount: 5000, RewardType: "xp", RewardQuantity: 5000, BattlePassXP: 10000},
}

// AllMissions is the complete list for lookup
var AllMissions = func() map[string]MissionDef {
	m := make(map[string]MissionDef)
	for _, md := range dailyMissions {
		m[md.ID] = md
	}
	for _, mw := range weeklyMissions {
		m[mw.ID] = mw
	}
	return m
}()

// ═════════════════════════════════════════════════════════════════════
// MISSION TRACKING
// ═════════════════════════════════════════════════════════════════════

type PlayerMission struct {
	ID          int64     `json:"id"`
	PlayerID    int64     `json:"player_id"`
	MissionID   string    `json:"mission_id"`
	Progress    int       `json:"progress"`
	Completed   bool      `json:"completed"`
	Claimed     bool      `json:"claimed"`
	ExpiresAt   time.Time `json:"expires_at"`
	AssignedAt  time.Time `json:"assigned_at"`
	Definition  *MissionDef `json:"definition,omitempty"`
}

// AssignDailyMissions assigns 3 random daily missions to a player.
func AssignDailyMissions(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]PlayerMission, error) {
	// Clear old expired missions first
	_, _ = pool.Exec(ctx, `DELETE FROM player_missions WHERE player_id = $1 AND expires_at < now()`, playerID)

	// Count existing active missions
	var activeCount int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM player_missions WHERE player_id = $1 AND claimed = FALSE`, playerID).Scan(&activeCount)
	if activeCount >= 3 {
		return GetPlayerMissions(ctx, pool, playerID)
	}

	// Pick random missions not currently assigned
	assigned, _ := getAssignedMissionIDs(ctx, pool, playerID)

	var available []MissionDef
	for _, m := range dailyMissions {
		if !contains(assigned, m.ID) {
			available = append(available, m)
		}
	}

	needed := 3 - activeCount
	if needed > len(available) {
		needed = len(available)
	}

	// Shuffle and pick
	rand.Shuffle(len(available), func(i, j int) { available[i], available[j] = available[j], available[i] })
	picked := available[:needed]

	now := time.Now()
	for _, m := range picked {
		expires := now.Add(time.Duration(m.ExpiresInHours) * time.Hour)
		_, err := pool.Exec(ctx, `
			INSERT INTO player_missions (player_id, mission_id, expires_at)
			VALUES ($1, $2, $3) ON CONFLICT (player_id, mission_id) DO NOTHING`,
			playerID, m.ID, expires)
		if err != nil {
			return nil, err
		}
	}

	return GetPlayerMissions(ctx, pool, playerID)
}

// AssignWeeklyMissions assigns 5 random weekly missions to a player.
func AssignWeeklyMissions(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]PlayerMission, error) {
	_, _ = pool.Exec(ctx, `DELETE FROM player_missions WHERE player_id = $1 AND expires_at < now()`, playerID)

	var activeCount int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM player_missions WHERE player_id = $1 AND claimed = FALSE`, playerID).Scan(&activeCount)

	assigned, _ := getAssignedMissionIDs(ctx, pool, playerID)
	var available []MissionDef
	for _, m := range weeklyMissions {
		if !contains(assigned, m.ID) {
			available = append(available, m)
		}
	}

	needed := 5 - activeCount
	if needed > len(available) {
		needed = len(available)
	}

	rand.Shuffle(len(available), func(i, j int) { available[i], available[j] = available[j], available[i] })
	picked := available[:needed]

	now := time.Now()
	for _, m := range picked {
		expires := now.Add(time.Duration(m.ExpiresInHours) * time.Hour)
		_, err := pool.Exec(ctx, `
			INSERT INTO player_missions (player_id, mission_id, expires_at)
			VALUES ($1, $2, $3) ON CONFLICT (player_id, mission_id) DO NOTHING`,
			playerID, m.ID, expires)
		if err != nil {
			return nil, err
		}
	}

	return GetPlayerMissions(ctx, pool, playerID)
}

// GetPlayerMissions returns all active missions for a player.
func GetPlayerMissions(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]PlayerMission, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, player_id, mission_id, progress, completed, claimed, expires_at, assigned_at
		FROM player_missions WHERE player_id = $1 AND expires_at > now()
		ORDER BY assigned_at DESC`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var missions []PlayerMission
	for rows.Next() {
		var pm PlayerMission
		if err := rows.Scan(&pm.ID, &pm.PlayerID, &pm.MissionID, &pm.Progress, &pm.Completed, &pm.Claimed, &pm.ExpiresAt, &pm.AssignedAt); err != nil {
			return nil, err
		}
		if def, ok := AllMissions[pm.MissionID]; ok {
			pm.Definition = &def
		}
		missions = append(missions, pm)
	}
	return missions, nil
}

// ═════════════════════════════════════════════════════════════════════
// PROGRESS TRACKING
// ═════════════════════════════════════════════════════════════════════

// UpdateMissionProgress increments progress for missions matching a requirement type.
// Returns the updated missions that changed.
func UpdateMissionProgress(ctx context.Context, pool *pgxpool.Pool, playerID int64, reqType string, amount int) ([]PlayerMission, error) {
	missions, err := GetPlayerMissions(ctx, pool, playerID)
	if err != nil {
		return nil, err
	}

	var updated []PlayerMission
	for _, pm := range missions {
		if pm.Claimed || pm.Completed {
			continue
		}
		def, ok := AllMissions[pm.MissionID]
		if !ok || def.RequirementType != reqType {
			continue
		}

		newProgress := pm.Progress + amount
		if newProgress > def.RequirementCount {
			newProgress = def.RequirementCount
		}
		completed := newProgress >= def.RequirementCount

		_, err := pool.Exec(ctx, `
			UPDATE player_missions SET progress = $3, completed = $4
			WHERE id = $1 AND player_id = $2`,
			pm.ID, playerID, newProgress, completed)
		if err != nil {
			return nil, err
		}

		pm.Progress = newProgress
		pm.Completed = completed
		pm.Definition = &def
		updated = append(updated, pm)
	}

	return updated, nil
}

// ═════════════════════════════════════════════════════════════════════
// REWARD CLAIMING
// ═════════════════════════════════════════════════════════════════════

var ErrMissionNotCompleted = errors.New("mission not completed")
var ErrMissionAlreadyClaimed = errors.New("mission already claimed")

type MissionReward struct {
	MissionID   string `json:"mission_id"`
	XP          int    `json:"xp"`
	Credits     int    `json:"credits"`
	BattlePassXP int   `json:"battle_pass_xp"`
	ItemType    string `json:"item_type,omitempty"`
	ItemID      string `json:"item_id,omitempty"`
	ItemQty     int    `json:"item_qty,omitempty"`
}

// ClaimMissionReward claims a completed mission's reward.
func ClaimMissionReward(ctx context.Context, pool *pgxpool.Pool, playerID int64, missionID string) (*MissionReward, error) {
	// Verify the mission exists
	def, ok := AllMissions[missionID]
	if !ok {
		return nil, errors.New("mission not found")
	}

	// Get the player's mission record
	var pm PlayerMission
	err := pool.QueryRow(ctx, `
		SELECT id, player_id, mission_id, progress, completed, claimed
		FROM player_missions WHERE player_id = $1 AND mission_id = $2 AND expires_at > now()`,
		playerID, missionID).Scan(&pm.ID, &pm.PlayerID, &pm.MissionID, &pm.Progress, &pm.Completed, &pm.Claimed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("mission not found or expired")
	}
	if err != nil {
		return nil, err
	}
	if pm.Claimed {
		return nil, ErrMissionAlreadyClaimed
	}
	if !pm.Completed {
		return nil, ErrMissionNotCompleted
	}

	// Mark as claimed
	_, err = pool.Exec(ctx, `UPDATE player_missions SET claimed = TRUE WHERE id = $1 AND player_id = $2`, pm.ID, playerID)
	if err != nil {
		return nil, err
	}

	reward := &MissionReward{
		MissionID:    missionID,
		BattlePassXP: def.BattlePassXP,
	}

	// Award the reward
	switch def.RewardType {
	case "xp":
		reward.XP = def.RewardQuantity
		// XP is tracked in the reward for level-up processing by the caller
	case "credits":
		reward.Credits = def.RewardQuantity
		if err := AddCredits(ctx, pool, playerID, def.RewardQuantity); err != nil {
			return nil, err
		}
	case "material":
		reward.ItemType = "material"
		reward.ItemID = def.RewardID
		reward.ItemQty = def.RewardQuantity
		if err := AddItemToInventory(ctx, pool, playerID, "material", def.RewardID, def.RewardQuantity); err != nil {
			return nil, err
		}
	case "crate":
		reward.ItemType = "crate"
		reward.ItemID = def.RewardID
		reward.ItemQty = def.RewardQuantity
	// Future: crate assignment logic
	}

	// Award battle pass XP
	if def.BattlePassXP > 0 {
		_, _ = AddBattlePassXP(ctx, pool, playerID, def.BattlePassXP)
	}

	return reward, nil
}

// ═════════════════════════════════════════════════════════════════════
// HELPERS
// ═════════════════════════════════════════════════════════════════════

func getAssignedMissionIDs(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]string, error) {
	rows, err := pool.Query(ctx, `SELECT mission_id FROM player_missions WHERE player_id = $1 AND claimed = FALSE`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}


