// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — DAILY LOGIN CALENDAR SYSTEM
// ═════════════════════════════════════════════════════════════════════
// 30-day rolling calendar with escalating daily rewards, streak bonuses,
// and premium track for subscribers.
//
// Patterns from: Genshin Impact Daily Login, COD Mobile Daily Rewards,
// PUBG Mobile RP Daily Missions, Free Fire Diamond Royale
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Constants ──────────────────────────────────────────────────────────

const (
	DefaultLoginDayReset = 2 // UTC hour at which the day resets (02:00 UTC)
	MaxLoginStreak       = 365
	MinLoginStreak       = 1
	CalendarDays         = 30 // rolling calendar size
)

// ─── Types ──────────────────────────────────────────────────────────────

type PlayerLoginState struct {
	PlayerID       int64      `json:"player_id"`
	LastLoginDate  string     `json:"last_login_date"` // YYYY-MM-DD
	CurrentStreak  int        `json:"current_streak"`
	BestStreak     int        `json:"best_streak"`
	TotalLogins    int        `json:"total_logins"`
	CalendarDay    int        `json:"calendar_day"` // 1-30, current position in calendar
	LastClaimedDay int        `json:"last_claimed_day"` // last claimed calendar day
	LastClaimedAt  *time.Time `json:"last_claimed_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type DailyReward struct {
	Day             int   `json:"day"`
	Coins           int64 `json:"coins,omitempty"`
	Diamonds        int64 `json:"diamonds,omitempty"`
	XP              int   `json:"xp,omitempty"`
	SpecialReward   string `json:"special_reward,omitempty"` // "crate", "camo", "title"
	SpecialItemID   string `json:"special_item_id,omitempty"`
	PremiumOnly     bool   `json:"premium_only,omitempty"` // only for subscribers
}

// ─── Daily Reward Table ────────────────────────────────────────────────
// 30-day calendar with escalating rewards. Days 7, 15, 22, 30 have
// premium bonuses. Day 30 is the grand prize.

var DailyRewardTable = [CalendarDays]DailyReward{
	// Week 1 — Foundation
	{Day: 1, Coins: 100, XP: 50},
	{Day: 2, Coins: 150, XP: 75},
	{Day: 3, Coins: 200, Diamonds: 2, XP: 100},
	{Day: 4, Coins: 250, XP: 125},
	{Day: 5, Coins: 300, XP: 150},
	{Day: 6, Coins: 400, Diamonds: 3, XP: 200},
	{Day: 7, Coins: 500, Diamonds: 10, XP: 300, SpecialReward: "bronze_crate", PremiumOnly: false},
	// Week 2 — Growth
	{Day: 8, Coins: 350, XP: 175},
	{Day: 9, Coins: 400, XP: 200},
	{Day: 10, Coins: 500, Diamonds: 5, XP: 250},
	{Day: 11, Coins: 550, XP: 275},
	{Day: 12, Coins: 600, XP: 300},
	{Day: 13, Coins: 700, Diamonds: 5, XP: 350},
	{Day: 14, Coins: 800, Diamonds: 15, XP: 400, SpecialReward: "silver_crate", PremiumOnly: false},
	// Week 3 — Strength
	{Day: 15, Coins: 600, XP: 300},
	{Day: 16, Coins: 650, XP: 325},
	{Day: 17, Coins: 750, Diamonds: 8, XP: 375},
	{Day: 18, Coins: 800, XP: 400},
	{Day: 19, Coins: 900, XP: 450},
	{Day: 20, Coins: 1000, Diamonds: 10, XP: 500},
	{Day: 21, Coins: 1200, Diamonds: 20, XP: 600, SpecialReward: "gold_crate", PremiumOnly: false},
	// Week 4 — Power
	{Day: 22, Coins: 800, XP: 400},
	{Day: 23, Coins: 900, XP: 450},
	{Day: 24, Coins: 1000, Diamonds: 10, XP: 500},
	{Day: 25, Coins: 1100, XP: 550},
	{Day: 26, Coins: 1200, XP: 600},
	{Day: 27, Coins: 1500, Diamonds: 15, XP: 750},
	{Day: 28, Coins: 2000, Diamonds: 25, XP: 1000, SpecialReward: "platinum_crate", PremiumOnly: false},
	// Day 29-30 — Grand Finale
	{Day: 29, Coins: 2500, Diamonds: 30, XP: 1250},
	{Day: 30, Coins: 5000, Diamonds: 100, XP: 2500, SpecialReward: "legendary_crate", SpecialItemID: "lootbox_legendary", PremiumOnly: false},
}

// ─── Premium Track ────────────────────────────────────────────────────
// Extra rewards for subscribers (added on top of base rewards).
// Premium track is unlocked by having an active subscription.

var PremiumTrackTable = [CalendarDays]DailyReward{
	{Day: 1, Coins: 200, XP: 50, Diamonds: 2},
	{Day: 3, Diamonds: 5},
	{Day: 5, Coins: 300, XP: 100},
	{Day: 7, Diamonds: 15, SpecialReward: "premium_crate"},
	{Day: 10, Diamonds: 10, Coins: 500},
	{Day: 14, Diamonds: 20, SpecialReward: "premium_crate"},
	{Day: 17, Diamonds: 15, Coins: 750},
	{Day: 21, Diamonds: 30, SpecialReward: "exclusive_camo_01"},
	{Day: 24, Diamonds: 20, Coins: 1000},
	{Day: 28, Diamonds: 40, SpecialReward: "premium_crate"},
	{Day: 30, Diamonds: 150, Coins: 5000, SpecialReward: "exclusive_title:loyal_soldier"},
}

// ─── Streak Multipliers ───────────────────────────────────────────────

func GetStreakMultiplier(streak int) float64 {
	switch {
	case streak >= 30:
		return 2.0
	case streak >= 14:
		return 1.75
	case streak >= 7:
		return 1.5
	case streak >= 3:
		return 1.25
	default:
		return 1.0
	}
}

// ─── Date Helpers ──────────────────────────────────────────────────────

func getLoginDateString() string {
	now := time.Now().UTC()
	// Adjust for day reset (02:00 UTC)
	if now.Hour() < DefaultLoginDayReset {
		now = now.AddDate(0, 0, -1)
	}
	return now.Format("2006-01-02")
}

func getYesterdayDateString() string {
	now := time.Now().UTC()
	if now.Hour() < DefaultLoginDayReset {
		now = now.AddDate(0, 0, -2)
	} else {
		now = now.AddDate(0, 0, -1)
	}
	return now.Format("2006-01-02")
}

// ─── Login State Management ───────────────────────────────────────────

func GetPlayerLoginState(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*PlayerLoginState, error) {
	state := &PlayerLoginState{}
	err := pool.QueryRow(ctx, `
		SELECT player_id, last_login_date, current_streak, best_streak, total_logins,
		       calendar_day, last_claimed_day, last_claimed_at, created_at, updated_at
		FROM player_login_calendar WHERE player_id = $1`, playerID).Scan(
		&state.PlayerID, &state.LastLoginDate, &state.CurrentStreak, &state.BestStreak,
		&state.TotalLogins, &state.CalendarDay, &state.LastClaimedDay,
		&state.LastClaimedAt, &state.CreatedAt, &state.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return createLoginState(ctx, pool, playerID)
		}
		return nil, err
	}
	return state, nil
}

func createLoginState(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*PlayerLoginState, error) {
	now := time.Now().UTC()
	today := getLoginDateString()
	state := &PlayerLoginState{
		PlayerID:       playerID,
		LastLoginDate:  today,
		CurrentStreak:  1,
		BestStreak:     1,
		TotalLogins:    1,
		CalendarDay:    1,
		LastClaimedDay: 0,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO player_login_calendar
			(player_id, last_login_date, current_streak, best_streak, total_logins,
			 calendar_day, last_claimed_day, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		playerID, today, 1, 1, 1, 1, 0, now, now)
	if err != nil {
		return nil, err
	}
	return state, nil
}

// ─── Daily Claim Logic ─────────────────────────────────────────────────

// ClaimDailyReward attempts to claim the daily login reward for the player.
// Returns the claimed reward details and whether the streak was maintained.
//
// Flow:
// 1. Get player's login state
// 2. Check if already claimed today
// 3. Check streak (consecutive days or broken?)
// 4. Calculate rewards (base + streak multiplier)
// 5. Award rewards
// 6. Update state
func ClaimDailyLoginReward(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*DailyReward, *DailyReward, error) {
	state, err := GetPlayerLoginState(ctx, pool, playerID)
	if err != nil {
		return nil, nil, err
	}

	today := getLoginDateString()
	yesterday := getYesterdayDateString()

	// Check if already claimed today
	if state.LastClaimedAt != nil {
		lastClaimedDate := state.LastClaimedAt.Format("2006-01-02")
		if lastClaimedDate == today {
			return nil, nil, errors.New("daily reward already claimed today")
		}
		// If last claimed was yesterday, streak continues
		if lastClaimedDate == yesterday {
			state.CurrentStreak++
		} else {
			// Streak broken — reset to 1 (current login counts)
			state.CurrentStreak = 1
		}
	} else {
		// First-ever claim — streak starts at 1
		state.CurrentStreak = 1
	}

	// Update total logins
	state.TotalLogins++
	if state.CurrentStreak > state.BestStreak {
		state.BestStreak = state.CurrentStreak
	}

	// Calculate calendar day (rolls over at 30)
	state.CalendarDay = (state.LastClaimedDay % CalendarDays) + 1
	state.LastClaimedDay = state.CalendarDay
	now := time.Now().UTC()
	state.LastClaimedAt = &now
	state.LastLoginDate = today
	state.UpdatedAt = now

	// Get base reward for the calendar day
	rewardIndex := state.CalendarDay - 1
	baseReward := DailyRewardTable[rewardIndex]

	// Apply streak multiplier
	mult := GetStreakMultiplier(state.CurrentStreak)
	coinsReward := int64(float64(baseReward.Coins) * mult)
	diamondsReward := int64(float64(baseReward.Diamonds) * mult)
	xpReward := int(float64(baseReward.XP) * mult)

	// Award base rewards
	if coinsReward > 0 {
		_ = AddCoins(ctx, pool, playerID, coinsReward)
	}
	if diamondsReward > 0 {
		_ = AddDiamonds(ctx, pool, playerID, diamondsReward)
	}

	// Create the claimed reward object
	claimedReward := &DailyReward{
		Day:           state.CalendarDay,
		Coins:         coinsReward,
		Diamonds:      diamondsReward,
		XP:            xpReward,
		SpecialReward: baseReward.SpecialReward,
		SpecialItemID: baseReward.SpecialItemID,
	}

	// Check premium track (if player has active subscription)
	premiumReward := (*DailyReward)(nil)
	if hasActiveSubscription(ctx, pool, playerID) {
		// Find premium reward for this day
		for _, pr := range PremiumTrackTable {
			if pr.Day == state.CalendarDay {
				premCoins := int64(float64(pr.Coins) * mult)
				premDiamonds := int64(float64(pr.Diamonds) * mult)
				premXP := int(float64(pr.XP) * mult)

				if premCoins > 0 {
					_ = AddCoins(ctx, pool, playerID, premCoins)
				}
				if premDiamonds > 0 {
					_ = AddDiamonds(ctx, pool, playerID, premDiamonds)
				}

				premiumReward = &DailyReward{
					Day:           pr.Day,
					Coins:         premCoins,
					Diamonds:      premDiamonds,
					XP:            premXP,
					SpecialReward: pr.SpecialReward,
					SpecialItemID: pr.SpecialItemID,
				}

				// Award special items from premium track
				if pr.SpecialReward != "" {
					if pr.SpecialReward == "premium_crate" {
						awardCrateToPlayer(ctx, pool, playerID, "lootbox_premium")
					} else if pr.SpecialReward == "exclusive_camo_01" {
						awardCamoToPlayer(ctx, pool, playerID, "camo_premium_daily")
					}
				}
				break
			}
		}
	}

	// Award special items from base track
	if baseReward.SpecialReward != "" {
		crateName := baseReward.SpecialReward
		if baseReward.SpecialItemID != "" {
			awardCrateToPlayer(ctx, pool, playerID, baseReward.SpecialItemID)
		} else {
			awardCrateToPlayer(ctx, pool, playerID, "lootbox_"+crateName)
		}
	}

	// Award XP
	if xpReward > 0 {
		_ = AwardLoginXP(ctx, pool, playerID, xpReward)
	}

	// Update state in DB
	_, err = pool.Exec(ctx, `
		UPDATE player_login_calendar SET
			last_login_date = $1,
			current_streak = $2,
			best_streak = $3,
			total_logins = $4,
			calendar_day = $5,
			last_claimed_day = $6,
			last_claimed_at = $7,
			updated_at = $8
		WHERE player_id = $9`,
		today, state.CurrentStreak, state.BestStreak, state.TotalLogins,
		state.CalendarDay, state.LastClaimedDay, now, now, playerID)
	if err != nil {
		return nil, nil, err
	}

	return claimedReward, premiumReward, nil
}

// ─── Check Login Status ───────────────────────────────────────────────

// CanClaimDailyReward checks if the player can claim their daily reward.
func CanClaimDailyReward(ctx context.Context, pool *pgxpool.Pool, playerID int64) (bool, error) {
	state, err := GetPlayerLoginState(ctx, pool, playerID)
	if err != nil {
		return false, err
	}
	if state.LastClaimedAt == nil {
		return true, nil
	}
	today := getLoginDateString()
	lastClaimedDate := state.LastClaimedAt.Format("2006-01-02")
	return lastClaimedDate != today, nil
}

// GetCalendarStatus returns the full calendar state for the player.
func GetCalendarStatus(ctx context.Context, pool *pgxpool.Pool, playerID int64) (map[string]any, error) {
	state, err := GetPlayerLoginState(ctx, pool, playerID)
	if err != nil {
		return nil, err
	}

	canClaim, err := CanClaimDailyReward(ctx, pool, playerID)
	if err != nil {
		canClaim = true
	}

	hasPremium := hasActiveSubscription(ctx, pool, playerID)

	// Build calendar entry list
	type CalendarEntry struct {
		Day        int    `json:"day"`
		Coins      int64  `json:"coins"`
		Diamonds   int64  `json:"diamonds"`
		XP         int    `json:"xp"`
		Special    string `json:"special,omitempty"`
		Claimed    bool   `json:"claimed"`
		Premium    bool   `json:"premium"`
	}

	var calendar []CalendarEntry
	for i := 0; i < CalendarDays; i++ {
		r := DailyRewardTable[i]
		entry := CalendarEntry{
			Day:      r.Day,
			Coins:    r.Coins,
			Diamonds: r.Diamonds,
			XP:       r.XP,
			Special:  r.SpecialReward,
			Claimed:  r.Day <= state.LastClaimedDay,
			Premium:  r.Day == state.CalendarDay && hasPremium,
		}
		calendar = append(calendar, entry)
	}

	return map[string]any{
		"player_id":        state.PlayerID,
		"current_streak":   state.CurrentStreak,
		"best_streak":      state.BestStreak,
		"total_logins":     state.TotalLogins,
		"calendar_day":     state.CalendarDay,
		"can_claim":        canClaim,
		"has_premium":      hasPremium,
		"streak_multiplier": GetStreakMultiplier(state.CurrentStreak),
		"calendar":         calendar,
	}, nil
}

// ─── Streak History ───────────────────────────────────────────────────

func GetStreakHistory(ctx context.Context, pool *pgxpool.Pool, playerID int64, limit int) ([]PlayerLoginState, error) {
	if limit < 1 || limit > 30 {
		limit = 7
	}
	rows, err := pool.Query(ctx, `
		SELECT player_id, last_login_date, current_streak, best_streak, total_logins,
		       calendar_day, last_claimed_day, last_claimed_at, created_at, updated_at
		FROM player_login_calendar WHERE player_id = $1
		ORDER BY updated_at DESC LIMIT $2`, playerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var states []PlayerLoginState
	for rows.Next() {
		var s PlayerLoginState
		if err := rows.Scan(&s.PlayerID, &s.LastLoginDate, &s.CurrentStreak, &s.BestStreak,
			&s.TotalLogins, &s.CalendarDay, &s.LastClaimedDay,
			&s.LastClaimedAt, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		states = append(states, s)
	}
	return states, nil
}

// ─── Helper: Subscription Check ───────────────────────────────────────

func hasActiveSubscription(ctx context.Context, pool *pgxpool.Pool, playerID int64) bool {
	sub, err := GetPlayerSubscription(ctx, pool, playerID)
	if err != nil || sub == nil {
		return false
	}
	return time.Now().Before(sub.ExpiresAt)
}

// ─── Helper: Award Crate ──────────────────────────────────────────────

func awardCrateToPlayer(ctx context.Context, pool *pgxpool.Pool, playerID int64, crateItemID string) {
	_, _ = pool.Exec(ctx, `
		INSERT INTO inventory (player_id, item_type, item_id, quantity)
		VALUES ($1, 'crate', $2, 1)
		ON CONFLICT (player_id, item_type, item_id) DO UPDATE SET
			quantity = inventory.quantity + 1`,
		playerID, crateItemID)
}

// ─── Helper: Award Camo ──────────────────────────────────────────────

func awardCamoToPlayer(ctx context.Context, pool *pgxpool.Pool, playerID int64, camoID string) {
	_, _ = pool.Exec(ctx, `
		INSERT INTO player_camo_progress (player_id, camo_id, current, target, unlocked)
		VALUES ($1, $2, 1, 1, TRUE)
		ON CONFLICT (player_id, camo_id) DO NOTHING`,
		playerID, camoID)
}

// ─── Helper: Award XP ────────────────────────────────────────────────

func AwardLoginXP(ctx context.Context, pool *pgxpool.Pool, playerID int64, xp int) error {
	_, err := pool.Exec(ctx, `
		UPDATE players SET
			xp = xp + $1,
			level = GREATEST(1, floor((xp + $1) / 1000.0) + 1)
		WHERE id = $2`, xp, playerID)
	return err
}

// ─── Global Login Stats ──────────────────────────────────────────────

func GetGlobalLoginStats(ctx context.Context, pool *pgxpool.Pool) (map[string]any, error) {
	var dailyActiveUsers int
	var averageStreak float64
	var totalLoginDays int

	err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM player_login_calendar
		WHERE last_login_date = $1`, getLoginDateString()).Scan(&dailyActiveUsers)
	if err != nil {
		dailyActiveUsers = 0
	}

	err = pool.QueryRow(ctx, `
		SELECT COALESCE(AVG(current_streak), 0) FROM player_login_calendar`).Scan(&averageStreak)
	if err != nil {
		averageStreak = 0
	}

	err = pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(total_logins), 0) FROM player_login_calendar`).Scan(&totalLoginDays)
	if err != nil {
		totalLoginDays = 0
	}

	return map[string]any{
		"daily_active_users": dailyActiveUsers,
		"average_streak":     averageStreak,
		"total_login_days":   totalLoginDays,
	}, nil
}
