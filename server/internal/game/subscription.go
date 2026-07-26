// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — SUBSCRIPTION SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Premium subscription service with daily rewards, exclusive crates,
// subscriber-only battle pass track, and loyalty bonuses.
//
// Tiers:
//   Free       — Basic daily rewards, standard battle pass
//   Bronze     — $2.99/mo: Bonus daily coins, 1 premium crate/month
//   Silver     — $4.99/mo: Extra diamonds, 3 premium crates, XP boost
//   Gold       - $9.99/mo: All previous + exclusive weapon skins + battle pass skip
//   Platinum   - $19.99/mo: All previous + subscriber-only shop + priority support
//
// Patterns: PUBG Prime, COD Battle Pass, Genshin Welkin Moon, Free Fish
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Subscription Tiers ──────────────────────────────────────────────

type SubscriptionTier string

const (
	SubFree    SubscriptionTier = "free"
	SubBronze  SubscriptionTier = "bronze"
	SubSilver  SubscriptionTier = "silver"
	SubGold    SubscriptionTier = "gold"
	SubPlatinum SubscriptionTier = "platinum"
)

// SubscriptionTierConfig defines the benefits for each tier.
type SubscriptionTierConfig struct {
	Tier              SubscriptionTier `json:"tier"`
	Name              string           `json:"name"`
	PriceUSD          float64          `json:"price_usd"`
	DailyCoins        int64            `json:"daily_coins"`
	DailyDiamonds     int64            `json:"daily_diamonds"`
	PremiumCratesPerMonth int          `json:"premium_crates_per_month"`
	XPMultiplier      float64          `json:"xp_multiplier"`
	CoinMultiplier    float64          `json:"coin_multiplier"`
	ExclusiveShop     bool             `json:"exclusive_shop"`
	BattlePassSkip    int              `json:"battle_pass_skip_tiers"` // free tiers per season
	PrioritySupport   bool             `json:"priority_support"`
	SpecialTitle      string           `json:"special_title"`
	Color             string           `json:"color"`
}

// SubscriptionTiers defines all available subscription tier benefits.
var SubscriptionTiers = map[SubscriptionTier]SubscriptionTierConfig{
	SubFree: {
		Tier: SubFree, Name: "Free", PriceUSD: 0,
		DailyCoins: 50, DailyDiamonds: 0,
		PremiumCratesPerMonth: 0, XPMultiplier: 1.0, CoinMultiplier: 1.0,
		ExclusiveShop: false, BattlePassSkip: 0, PrioritySupport: false,
		SpecialTitle: "Recruit", Color: "#5a6a7c",
	},
	SubBronze: {
		Tier: SubBronze, Name: "Bronze", PriceUSD: 2.99,
		DailyCoins: 200, DailyDiamonds: 5,
		PremiumCratesPerMonth: 1, XPMultiplier: 1.15, CoinMultiplier: 1.1,
		ExclusiveShop: false, BattlePassSkip: 5, PrioritySupport: false,
		SpecialTitle: "Bronze Operative", Color: "#d4a844",
	},
	SubSilver: {
		Tier: SubSilver, Name: "Silver", PriceUSD: 4.99,
		DailyCoins: 500, DailyDiamonds: 15,
		PremiumCratesPerMonth: 3, XPMultiplier: 1.25, CoinMultiplier: 1.2,
		ExclusiveShop: false, BattlePassSkip: 10, PrioritySupport: false,
		SpecialTitle: "Silver Agent", Color: "#a0b4c8",
	},
	SubGold: {
		Tier: SubGold, Name: "Gold", PriceUSD: 9.99,
		DailyCoins: 1000, DailyDiamonds: 30,
		PremiumCratesPerMonth: 5, XPMultiplier: 1.5, CoinMultiplier: 1.35,
		ExclusiveShop: true, BattlePassSkip: 20, PrioritySupport: false,
		SpecialTitle: "Gold Commander", Color: "#ffd700",
	},
	SubPlatinum: {
		Tier: SubPlatinum, Name: "Platinum", PriceUSD: 19.99,
		DailyCoins: 2500, DailyDiamonds: 75,
		PremiumCratesPerMonth: 10, XPMultiplier: 2.0, CoinMultiplier: 1.5,
		ExclusiveShop: true, BattlePassSkip: 35, PrioritySupport: true,
		SpecialTitle: "Platinum Legend", Color: "#e5e4e2",
	},
}

// ─── Player Subscription State ───────────────────────────────────────

// PlayerSubscription represents a player's current subscription state.
type PlayerSubscription struct {
	PlayerID            int64            `json:"player_id"`
	Tier                SubscriptionTier `json:"tier"`
	StartedAt           time.Time        `json:"started_at"`
	ExpiresAt           time.Time        `json:"expires_at"`
	AutoRenew           bool             `json:"auto_renew"`
	LastDailyClaim      time.Time        `json:"last_daily_claim"`
	LifetimeDays        int              `json:"lifetime_days"`     // total days subscribed
	ConsecutiveMonths   int              `json:"consecutive_months"` // streak for loyalty bonus
	PremiumCratesClaimed int             `json:"premium_crates_claimed"`
	TotalSpentUSD       float64          `json:"total_spent_usd"`
	Active              bool             `json:"active"`
}

// ─── Daily Rewards ───────────────────────────────────────────────────

// DailyRewardResult is the result of claiming a daily reward.
type DailyRewardResult struct {
	Claimed          bool   `json:"claimed"`
	CoinsAwarded     int64  `json:"coins_awarded"`
	DiamondsAwarded  int64  `json:"diamonds_awarded"`
	Tier             string `json:"tier"`
	StreakDays       int    `json:"streak_days"`
	Message          string `json:"message"`
}

// ClaimDailyReward claims the daily subscription reward for a player.
// Can be called once per day per player. Rewards scale with tier.
func ClaimDailyReward(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*DailyRewardResult, error) {
	sub, err := GetPlayerSubscription(ctx, pool, playerID)
	if err != nil {
		return nil, err
	}

	// Check if already claimed today
	now := time.Now().Truncate(24 * time.Hour)
	lastClaim := sub.LastDailyClaim.Truncate(24 * time.Hour)
	if !lastClaim.IsZero() && !now.After(lastClaim) {
		return &DailyRewardResult{
			Claimed: false,
			Message: "Daily reward already claimed today. Come back tomorrow!",
		}, nil
	}

	config := SubscriptionTiers[sub.Tier]

	// Calculate streak
	streakDays := sub.ConsecutiveMonths * 30
	if streakDays < 1 {
		streakDays = 1
	}

	// Streak bonus: +1% per day of streak up to 50%
	streakBonus := 1.0 + float64(streakDays)*0.01
	if streakBonus > 1.5 {
		streakBonus = 1.5
	}

	coinsAwarded := int64(float64(config.DailyCoins) * streakBonus)
	diamondsAwarded := int64(float64(config.DailyDiamonds) * streakBonus)

	// Award currency
	if coinsAwarded > 0 {
		if err := AddCoins(ctx, pool, playerID, coinsAwarded); err != nil {
			return nil, err
		}
	}
	if diamondsAwarded > 0 {
		if err := AddDiamonds(ctx, pool, playerID, diamondsAwarded); err != nil {
			return nil, err
		}
	}

	// Update last claim time
	_, err = pool.Exec(ctx, `
		UPDATE player_subscriptions SET
			last_daily_claim = now(),
			lifetime_days = lifetime_days + 1,
			updated_at = now()
		WHERE player_id = $1`, playerID)
	if err != nil {
		return nil, err
	}

	return &DailyRewardResult{
		Claimed:         true,
		CoinsAwarded:    coinsAwarded,
		DiamondsAwarded: diamondsAwarded,
		Tier:            string(sub.Tier),
		StreakDays:      streakDays,
		Message:         "Daily reward claimed! Come back tomorrow for more.",
	}, nil
}

// ─── Subscription Management ─────────────────────────────────────────

// SubscribePlayer activates a subscription for a player.
// tier: the subscription tier
// durationDays: 30 for monthly, 365 for yearly
// autoRenew: whether to auto-renew at expiry
func SubscribePlayer(ctx context.Context, pool *pgxpool.Pool, playerID int64, tier SubscriptionTier, durationDays int, autoRenew bool, priceUSD float64) (*PlayerSubscription, error) {
	if _, ok := SubscriptionTiers[tier]; !ok {
		return nil, errors.New("invalid subscription tier")
	}
	if tier == SubFree {
		return nil, errors.New("cannot subscribe to free tier")
	}
	if durationDays <= 0 {
		durationDays = 30
	}

	now := time.Now()
	expiresAt := now.AddDate(0, 0, durationDays)

	_, err := pool.Exec(ctx, `
		INSERT INTO player_subscriptions
			(player_id, tier, started_at, expires_at, auto_renew,
			 lifetime_days, consecutive_months, total_spent_usd, active)
		VALUES ($1, $2, $3, $4, $5, $6, 1, $7, TRUE)
		ON CONFLICT (player_id) DO UPDATE SET
			tier = EXCLUDED.tier,
			started_at = CASE WHEN player_subscriptions.active THEN player_subscriptions.started_at ELSE EXCLUDED.started_at END,
			expires_at = EXCLUDED.expires_at,
			auto_renew = EXCLUDED.auto_renew,
			lifetime_days = player_subscriptions.lifetime_days + $6,
			consecutive_months = player_subscriptions.consecutive_months + 1,
			total_spent_usd = player_subscriptions.total_spent_usd + $7,
			active = TRUE,
			updated_at = now()`,
		playerID, string(tier), now, expiresAt, autoRenew,
		durationDays, priceUSD)
	if err != nil {
		return nil, err
	}

	return GetPlayerSubscription(ctx, pool, playerID)
}

// CancelSubscription cancels auto-renew for a player's subscription.
// The subscription remains active until the current expiry date.
func CancelSubscription(ctx context.Context, pool *pgxpool.Pool, playerID int64) error {
	_, err := pool.Exec(ctx, `
		UPDATE player_subscriptions SET
			auto_renew = FALSE,
			updated_at = now()
		WHERE player_id = $1 AND active = TRUE`, playerID)
	return err
}

// GetPlayerSubscription returns the player's current subscription state.
func GetPlayerSubscription(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*PlayerSubscription, error) {
	var sub PlayerSubscription
	var tierStr string
	err := pool.QueryRow(ctx, `
		SELECT player_id, tier, started_at, expires_at, auto_renew,
		       last_daily_claim, lifetime_days, consecutive_months,
		       premium_crates_claimed, total_spent_usd, active
		FROM player_subscriptions WHERE player_id = $1`, playerID,
	).Scan(&sub.PlayerID, &tierStr, &sub.StartedAt, &sub.ExpiresAt,
		&sub.AutoRenew, &sub.LastDailyClaim, &sub.LifetimeDays,
		&sub.ConsecutiveMonths, &sub.PremiumCratesClaimed,
		&sub.TotalSpentUSD, &sub.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return &PlayerSubscription{
			PlayerID: playerID,
			Tier:     SubFree,
			Active:   true, // free tier is always active
		}, nil
	}
	if err != nil {
		return nil, err
	}
	sub.Tier = SubscriptionTier(tierStr)

	// Check if subscription has expired
	if sub.Active && sub.Tier != SubFree && time.Now().After(sub.ExpiresAt) {
		if sub.AutoRenew {
			// Auto-renew: extend by 30 days
			sub.ExpiresAt = time.Now().AddDate(0, 0, 30)
			sub.LifetimeDays += 30
			_, _ = pool.Exec(ctx, `
				UPDATE player_subscriptions SET
					expires_at = $2, lifetime_days = lifetime_days + 30,
					consecutive_months = consecutive_months + 1,
					updated_at = now()
				WHERE player_id = $1`, playerID, sub.ExpiresAt)
		} else {
			// Expired: revert to free
			sub.Tier = SubFree
			sub.Active = true
			_, _ = pool.Exec(ctx, `
				UPDATE player_subscriptions SET
					tier = 'free', active = TRUE, updated_at = now()
				WHERE player_id = $1`, playerID)
		}
	}

	return &sub, nil
}

// ─── Subscription Bonuses ────────────────────────────────────────────

// GetSubscriptionMultiplier returns the XP and coin multipliers for a player's tier.
func GetSubscriptionMultiplier(ctx context.Context, pool *pgxpool.Pool, playerID int64) (xpMult, coinMult float64, err error) {
	sub, err := GetPlayerSubscription(ctx, pool, playerID)
	if err != nil {
		return 1.0, 1.0, err
	}
	config := SubscriptionTiers[sub.Tier]
	return config.XPMultiplier, config.CoinMultiplier, nil
}

// GetSubscriptionTitle returns the special title for a player's subscription tier.
func GetSubscriptionTitle(ctx context.Context, pool *pgxpool.Pool, playerID int64) (string, string, error) {
	sub, err := GetPlayerSubscription(ctx, pool, playerID)
	if err != nil {
		return "", "", err
	}
	config := SubscriptionTiers[sub.Tier]
	return config.SpecialTitle, config.Color, nil
}

// ─── Premium Crate Claiming ──────────────────────────────────────────

// ClaimPremiumCrate claims one of the player's monthly premium crates.
// Returns the crate ID to open.
func ClaimPremiumCrate(ctx context.Context, pool *pgxpool.Pool, playerID int64) (string, error) {
	sub, err := GetPlayerSubscription(ctx, pool, playerID)
	if err != nil {
		return "", err
	}

	config := SubscriptionTiers[sub.Tier]
	if sub.PremiumCratesClaimed >= config.PremiumCratesPerMonth {
		return "", errors.New("no premium crates remaining this month")
	}

	// Determine crate type based on tier
	var crateID string
	switch sub.Tier {
	case SubBronze:
		crateID = "crate_rare"
	case SubSilver:
		crateID = "crate_epic"
	case SubGold:
		crateID = "crate_legendary"
	case SubPlatinum:
		crateID = "crate_mythic"
	default:
		return "", errors.New("no premium crate for free tier")
	}

	_, err = pool.Exec(ctx, `
		UPDATE player_subscriptions SET
			premium_crates_claimed = premium_crates_claimed + 1,
			updated_at = now()
		WHERE player_id = $1`, playerID)
	if err != nil {
		return "", err
	}

	// Grant the crate to the player's inventory
	_, err = pool.Exec(ctx, `
		INSERT INTO player_inventory (player_id, item_type, item_id, quantity)
		VALUES ($1, 'crate', $2, 1)
		ON CONFLICT (player_id, item_type, item_id) DO UPDATE SET
			quantity = player_inventory.quantity + 1`,
		playerID, crateID)
	if err != nil {
		return "", err
	}

	return crateID, nil
}

// ─── Subscription Status ────────────────────────────────────────────

// SubscriptionStatus is the full subscription overview returned to the client.
type SubscriptionStatus struct {
	Tier                SubscriptionTier     `json:"tier"`
	TierConfig          SubscriptionTierConfig `json:"tier_config"`
	Active              bool                 `json:"active"`
	ExpiresAt           string               `json:"expires_at,omitempty"`
	AutoRenew           bool                 `json:"auto_renew"`
	LastDailyClaim      string               `json:"last_daily_claim,omitempty"`
	CanClaimDaily       bool                 `json:"can_claim_daily"`
	PremiumCratesRemaining int               `json:"premium_crates_remaining"`
	LifetimeDays        int                  `json:"lifetime_days"`
	ConsecutiveMonths   int                  `json:"consecutive_months"`
	AvailableTiers      []SubscriptionTierConfig `json:"available_tiers"`
}

// GetSubscriptionStatus returns the full subscription overview.
func GetSubscriptionStatus(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*SubscriptionStatus, error) {
	sub, err := GetPlayerSubscription(ctx, pool, playerID)
	if err != nil {
		return nil, err
	}

	config := SubscriptionTiers[sub.Tier]

	// Check if daily can be claimed
	now := time.Now().Truncate(24 * time.Hour)
	lastClaim := sub.LastDailyClaim.Truncate(24 * time.Hour)
	canClaimDaily := lastClaim.IsZero() || now.After(lastClaim)

	// Build available tiers list (all paid tiers)
	var availableTiers []SubscriptionTierConfig
	for _, tc := range SubscriptionTiers {
		if tc.Tier != SubFree {
			availableTiers = append(availableTiers, tc)
		}
	}

	remaining := config.PremiumCratesPerMonth - sub.PremiumCratesClaimed
	if remaining < 0 {
		remaining = 0
	}

	status := &SubscriptionStatus{
		Tier:                   sub.Tier,
		TierConfig:             config,
		Active:                 sub.Active || sub.Tier != SubFree,
		AutoRenew:              sub.AutoRenew,
		CanClaimDaily:          canClaimDaily,
		PremiumCratesRemaining: remaining,
		LifetimeDays:           sub.LifetimeDays,
		ConsecutiveMonths:      sub.ConsecutiveMonths,
		AvailableTiers:         availableTiers,
	}

	if sub.Tier != SubFree {
		status.ExpiresAt = sub.ExpiresAt.Format(time.RFC3339)
	}
	if !sub.LastDailyClaim.IsZero() {
		status.LastDailyClaim = sub.LastDailyClaim.Format(time.RFC3339)
	}

	return status, nil
}
