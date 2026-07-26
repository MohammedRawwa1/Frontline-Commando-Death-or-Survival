// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — DUAL-CURRENCY ECONOMY ENGINE
// ═════════════════════════════════════════════════════════════════════
// Two-currency system:
//   war-cn (🪙 Coins)    — Soft currency, earned through gameplay
//   war-$$ (💎 Diamonds) — Hard/premium currency, purchased or rare
//
// Patterns from: Call of Duty CP, Genshin Primogems, PUBG UC,
// Warframe Platinum, Free Fire Diamonds
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrNegativeAmount    = errors.New("amount must be positive")
)

// ─── Wallet Types ─────────────────────────────────────────────────────

// CurrencyType identifies which currency is being used.
type CurrencyType string

const (
	CurrencyCoins    CurrencyType = "war-cn"   // 🪙
	CurrencyDiamonds CurrencyType = "war-$$"   // 💎
)

// Wallet represents a player's complete wallet state.
type Wallet struct {
	PlayerID int64 `json:"player_id"`

	// war-cn 🪙
	Coins         int64 `json:"war_cn"`
	CoinsEarned   int64 `json:"war_cn_total_earned"`
	CoinsSpent    int64 `json:"war_cn_total_spent"`

	// war-$$ 💎
	Diamonds         int64 `json:"war_$$"`
	DiamondsEarned   int64 `json:"war_$$_total_earned"`
	DiamondsSpent    int64 `json:"war_$$_total_spent"`
}

// ─── Initialization ───────────────────────────────────────────────────

// InitWallet creates a new wallet for a player with starting coins.
func InitWallet(ctx context.Context, pool *pgxpool.Pool, playerID int64) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO player_wallet (player_id, war_cn, war_$$)
		VALUES ($1, 1000, 0)
		ON CONFLICT (player_id) DO NOTHING`,
		playerID)
	return err
}

// ─── Wallet Queries ───────────────────────────────────────────────────

// ─── Wallet Update Payload ────────────────────────────────────────────

// WalletUpdatePayload is pushed via WebSocket when a player's wallet changes.
type WalletUpdatePayload struct {
	PlayerID      int64  `json:"player_id"`
	Coins         int64  `json:"war_cn"`
	Diamonds      int64  `json:"war_$$"`
	CoinsDelta    int64  `json:"coins_delta,omitempty"`
	DiamondsDelta int64  `json:"diamonds_delta,omitempty"`
	Reason        string `json:"reason,omitempty"`
}

// BuildWalletUpdate constructs a wallet update payload from a full Wallet and a reason.
func BuildWalletUpdate(w *Wallet, reason string) *WalletUpdatePayload {
	return &WalletUpdatePayload{
		PlayerID: w.PlayerID,
		Coins:    w.Coins,
		Diamonds: w.Diamonds,
		Reason:   reason,
	}
}

// GetWallet returns the full wallet state for a player.
func GetWallet(ctx context.Context, pool *pgxpool.Pool, playerID int64) (*Wallet, error) {
	var w Wallet
	err := pool.QueryRow(ctx, `
		SELECT player_id, war_cn, war_cn_total_earned, war_cn_total_spent,
		       war_$$, war_$$_total_earned, war_$$_total_spent
		FROM player_wallet WHERE player_id = $1`, playerID).Scan(
		&w.PlayerID, &w.Coins, &w.CoinsEarned, &w.CoinsSpent,
		&w.Diamonds, &w.DiamondsEarned, &w.DiamondsSpent)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := InitWallet(ctx, pool, playerID); err != nil {
			return nil, err
		}
		return &Wallet{PlayerID: playerID, Coins: 1000}, nil
	}
	return &w, err
}

// GetCoinBalance returns just the war-cn 🪙 balance.
func GetCoinBalance(ctx context.Context, pool *pgxpool.Pool, playerID int64) (int64, error) {
	var balance int64
	err := pool.QueryRow(ctx, `SELECT war_cn FROM player_wallet WHERE player_id = $1`, playerID).Scan(&balance)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := InitWallet(ctx, pool, playerID); err != nil {
			return 0, err
		}
		return 1000, nil
	}
	return balance, err
}

// GetDiamondBalance returns just the war-$$ 💎 balance.
func GetDiamondBalance(ctx context.Context, pool *pgxpool.Pool, playerID int64) (int64, error) {
	var balance int64
	err := pool.QueryRow(ctx, `SELECT war_$$ FROM player_wallet WHERE player_id = $1`, playerID).Scan(&balance)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := InitWallet(ctx, pool, playerID); err != nil {
			return 0, err
		}
		return 0, nil
	}
	return balance, err
}

// ─── Coin Operations (war-cn 🪙) ─────────────────────────────────────

// AddCoins adds war-cn to the player's wallet.
func AddCoins(ctx context.Context, pool *pgxpool.Pool, playerID int64, amount int64) error {
	if amount <= 0 {
		return ErrNegativeAmount
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO player_wallet (player_id, war_cn, war_cn_total_earned)
		VALUES ($1, $2, $2)
		ON CONFLICT (player_id) DO UPDATE SET
			war_cn = player_wallet.war_cn + $2,
			war_cn_total_earned = player_wallet.war_cn_total_earned + $2,
			updated_at = now()`,
		playerID, amount)
	return err
}

// SpendCoins deducts war-cn from the player's wallet.
func SpendCoins(ctx context.Context, pool *pgxpool.Pool, playerID int64, amount int64) error {
	if amount <= 0 {
		return ErrNegativeAmount
	}
	result, err := pool.Exec(ctx, `
		UPDATE player_wallet SET
			war_cn = war_cn - $1,
			war_cn_total_spent = war_cn_total_spent + $1,
			updated_at = now()
		WHERE player_id = $2 AND war_cn >= $1`,
		amount, playerID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrInsufficientFunds
	}
	return nil
}

// ─── Diamond Operations (war-$$ 💎) ──────────────────────────────────

// AddDiamonds adds war-$$ to the player's wallet.
func AddDiamonds(ctx context.Context, pool *pgxpool.Pool, playerID int64, amount int64) error {
	if amount <= 0 {
		return ErrNegativeAmount
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO player_wallet (player_id, war_$$, war_$$_total_earned)
		VALUES ($1, $2, $2)
		ON CONFLICT (player_id) DO UPDATE SET
			war_$$ = player_wallet.war_$$ + $2,
			war_$$_total_earned = player_wallet.war_$$_total_earned + $2,
			updated_at = now()`,
		playerID, amount)
	return err
}

// SpendDiamonds deducts war-$$ from the player's wallet.
func SpendDiamonds(ctx context.Context, pool *pgxpool.Pool, playerID int64, amount int64) error {
	if amount <= 0 {
		return ErrNegativeAmount
	}
	result, err := pool.Exec(ctx, `
		UPDATE player_wallet SET
			war_$$ = war_$$ - $1,
			war_$$_total_spent = war_$$_total_spent + $1,
			updated_at = now()
		WHERE player_id = $2 AND war_$$ >= $1`,
		amount, playerID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrInsufficientFunds
	}
	return nil
}

// ─── Cross-Currency Operations ───────────────────────────────────────

// ExchangeCoinsToDiamonds converts war-cn to war-$$ at a given rate.
// Rate is defined as coins_needed per 1 diamond (e.g., 200 = 200 coins for 1 diamond).
func ExchangeCoinsToDiamonds(ctx context.Context, pool *pgxpool.Pool, playerID int64, diamondsWanted int64, rate int64) error {
	if diamondsWanted <= 0 || rate <= 0 {
		return errors.New("invalid exchange parameters")
	}
	coinsNeeded := diamondsWanted * rate

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // no-op if committed

	// Atomically deduct coins with FOR UPDATE to prevent race conditions
	result, err := tx.Exec(ctx, `
		UPDATE player_wallet SET
			war_cn = war_cn - $1,
			war_cn_total_spent = war_cn_total_spent + $1,
			updated_at = now()
		WHERE player_id = $2 AND war_cn >= $1`,
		coinsNeeded, playerID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrInsufficientFunds
	}

	// Add diamonds within same transaction
	_, err = tx.Exec(ctx, `
		UPDATE player_wallet SET
			war_$$ = war_$$ + $1,
			war_$$_total_earned = war_$$_total_earned + $1,
			updated_at = now()
		WHERE player_id = $2`,
		diamondsWanted, playerID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// ─── Reward Calculation ──────────────────────────────────────────────

// Reward represents a currency reward that can be awarded for gameplay.
type Reward struct {
	Coins    int64 `json:"coins"`
	Diamonds int64 `json:"diamonds"`
	XP       int   `json:"xp"`
}

// CalculatePVPReward computes post-match coin rewards for PvP.
func CalculatePVPReward(won bool, kills, deaths, playerLevel int) Reward {
	baseXP := 100
	baseCoins := int64(200)

	kdRatio := 1.0
	if deaths > 0 {
		kdRatio = float64(kills) / float64(deaths)
	}
	perfMult := kdRatio * 0.5
	if perfMult < 0.5 {
		perfMult = 0.5
	}
	if perfMult > 3.0 {
		perfMult = 3.0
	}

	winMult := 1.0
	if won {
		winMult = 1.5
	}

	levelMult := 1.0 + float64(playerLevel)*0.02
	if levelMult > 2.0 {
		levelMult = 2.0
	}

	xp := int(float64(baseXP) * winMult * perfMult * levelMult)
	coins := int64(float64(baseCoins) * winMult * perfMult * levelMult)

	// Diamond bonus for exceptional performance
	var diamonds int64
	if kills >= 10 {
		diamonds = 5
	} else if kills >= 5 && won {
		diamonds = 2
	}

	return Reward{XP: xp, Coins: coins, Diamonds: diamonds}
}

// CalculateSurvivalReward computes rewards for survival wave completion.
func CalculateSurvivalReward(wave int) Reward {
	baseCoins := int64(50 + wave*15)
	baseXP := 25 + wave*10
	if baseXP > 150 {
		baseXP = 150
	}
	if baseCoins > 500 {
		baseCoins = 500
	}
	var diamonds int64
	if wave%10 == 0 { // Every 10 waves: diamond bonus
		diamonds = int64(wave / 2)
	}
	return Reward{XP: baseXP, Coins: baseCoins, Diamonds: diamonds}
}

// CalculateMissionReward computes rewards for mission completion.
func CalculateMissionReward(missionType string, difficulty int) Reward {
	switch missionType {
	case "daily":
		return Reward{
			Coins: int64(100 + difficulty*50),
			Diamonds: int64(rand.IntN(difficulty + 1)),
			XP:    200 + difficulty*100,
		}
	case "weekly":
		return Reward{
			Coins: int64(500 + difficulty*250),
			Diamonds: int64(5 + rand.IntN(difficulty*2+1)),
			XP:    1000 + difficulty*500,
		}
	default:
		return Reward{Coins: 50, XP: 100}
	}
}

// ─── Purchase Processing ─────────────────────────────────────────────

// PurchaseRecord represents a completed purchase transaction.
type PurchaseRecord struct {
	ID           int64        `json:"id"`
	PlayerID     int64        `json:"player_id"`
	ShopItemID   string       `json:"shop_item_id"`
	ItemType     string       `json:"item_type"`
	ItemID       string       `json:"item_id"`
	Quantity     int          `json:"quantity"`
	CurrencyType CurrencyType `json:"currency_type"`
	PricePaid    int64        `json:"price_paid"`
	CreatedAt    time.Time    `json:"created_at"`
}

// RecordPurchase logs a completed purchase in the history.
func RecordPurchase(ctx context.Context, pool *pgxpool.Pool, playerID int64, shopItemID string,
	itemType, itemID string, quantity int, currencyType CurrencyType, pricePaid int64, playerLevel int) error {

	_, err := pool.Exec(ctx, `
		INSERT INTO purchase_history
			(player_id, shop_item_id, item_type, item_id, item_quantity,
			 currency_type, price_paid, player_level)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		playerID, shopItemID, itemType, itemID, quantity,
		string(currencyType), pricePaid, playerLevel)
	return err
}

// GetPurchaseHistory returns the player's recent purchase history.
func GetPurchaseHistory(ctx context.Context, pool *pgxpool.Pool, playerID int64, limit int) ([]PurchaseRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := pool.Query(ctx, `
		SELECT id, player_id, shop_item_id, item_type, item_id, item_quantity,
		       currency_type, price_paid, created_at
		FROM purchase_history
		WHERE player_id = $1
		ORDER BY created_at DESC
		LIMIT $2`, playerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []PurchaseRecord
	for rows.Next() {
		var r PurchaseRecord
		var ct string
		if err := rows.Scan(&r.ID, &r.PlayerID, &r.ShopItemID, &r.ItemType, &r.ItemID,
			&r.Quantity, &ct, &r.PricePaid, &r.CreatedAt); err != nil {
			return nil, err
		}
		r.CurrencyType = CurrencyType(ct)
		records = append(records, r)
	}
	if records == nil {
		records = []PurchaseRecord{}
	}
	return records, nil
}

// ─── Daily Deal State ─────────────────────────────────────────────────

// CanRefreshDailyDeals checks if the player can refresh daily deals (once per day).
func CanRefreshDailyDeals(ctx context.Context, pool *pgxpool.Pool, playerID int64) (bool, error) {
	var lastRefresh time.Time
	err := pool.QueryRow(ctx, `SELECT last_refresh_at FROM daily_deal_state WHERE player_id = $1`, playerID).Scan(&lastRefresh)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil // never refreshed
	}
	return time.Since(lastRefresh) > 24*time.Hour, nil
}

// MarkDailyRefresh records a daily deal refresh.
func MarkDailyRefresh(ctx context.Context, pool *pgxpool.Pool, playerID int64) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO daily_deal_state (player_id, last_refresh_at, refresh_count)
		VALUES ($1, now(), 1)
		ON CONFLICT (player_id) DO UPDATE SET
			last_refresh_at = now(),
			refresh_count = daily_deal_state.refresh_count + 1`,
		playerID)
	return err
}

// Legacy compatibility shims — delegate to new wallet system.
// GetCredits and AddCredits/SpendCredits are kept for backward compatibility.

func GetCredits(ctx context.Context, pool *pgxpool.Pool, playerID int64) (int, error) {
	bal, err := GetCoinBalance(ctx, pool, playerID)
	return int(bal), err
}

func AddCredits(ctx context.Context, pool *pgxpool.Pool, playerID int64, amount int) error {
	return AddCoins(ctx, pool, playerID, int64(amount))
}

func SpendCredits(ctx context.Context, pool *pgxpool.Pool, playerID int64, amount int) error {
	return SpendCoins(ctx, pool, playerID, int64(amount))
}
