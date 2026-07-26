// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — SHOP SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Complete item shop with dual-currency (war-cn 🪙 / war-$$ 💎),
// daily deals, featured items, bundles, and purchase validation.
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"context"
	"errors"
	"time"

	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrShopItemNotFound  = errors.New("shop item not found")
	ErrLevelTooLow       = errors.New("level too low for this item")
	ErrPurchaseLimit     = errors.New("purchase limit reached")
	ErrDailyNotAvailable = errors.New("daily deal not currently available")
	ErrInactiveItem      = errors.New("item is not currently for sale")
)

// ─── Shop Types ──────────────────────────────────────────────────────

// ShopItem represents an item listed in the shop.
type ShopItem struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	Category       string    `json:"category"`
	ItemType       string    `json:"item_type"`
	ItemID         string    `json:"item_id"`
	ItemQuantity   int       `json:"item_quantity"`
	PriceCN        int64     `json:"price_cn"`
	PriceDiamonds        int64     `json:"price_$$"`
	MinLevel       int       `json:"min_level"`
	IsDaily        bool      `json:"is_daily"`
	DailyEndAt     *time.Time `json:"daily_end_at,omitempty"`
	IsFeatured     bool      `json:"is_featured"`
	IsBundle       bool      `json:"is_bundle"`
	DiscountPct    int       `json:"discount_pct"`
	PurchaseLimit  int       `json:"purchase_limit"`
	LimitPerPlayer int       `json:"limit_per_player"`
	ImageURL       string    `json:"image_url"`
	Rarity         string    `json:"rarity"`
	SortOrder      int       `json:"sort_order"`
	Active         bool      `json:"active"`
}

// ShopPurchaseRequest is the payload for a buy request.
type ShopPurchaseRequest struct {
	ShopItemID   string       `json:"shop_item_id"`
	CurrencyType CurrencyType `json:"currency_type"` // "war-cn" or "war-$$"
}

// ShopPurchaseResult is the response after a successful purchase.
type ShopPurchaseResult struct {
	Success      bool         `json:"success"`
	ShopItemID   string       `json:"shop_item_id"`
	ItemType     string       `json:"item_type"`
	ItemID       string       `json:"item_id"`
	Quantity     int          `json:"quantity"`
	CurrencyType CurrencyType `json:"currency_type"`
	PricePaid    int64        `json:"price_paid"`
	NewBalance   int64        `json:"new_balance"`
}

// ─── Shop Queries ────────────────────────────────────────────────────

// GetShopItems returns all active shop items, optionally filtered by category.
func GetShopItems(ctx context.Context, pool *pgxpool.Pool, category string, playerLevel int) ([]ShopItem, error) {
	query := `SELECT id, name, description, category, item_type, item_id, item_quantity,
		price_cn, price_$$, min_level,
		is_daily, daily_end_at, is_featured, is_bundle,
		discount_pct, purchase_limit, limit_per_player,
		image_url, rarity, sort_order, active
		FROM shop_defs WHERE active = TRUE AND min_level <= $1`
	args := []any{playerLevel}
	argIdx := 2

	if category != "" {
		query += ` AND category = $` + fmt.Sprintf("%d", argIdx)
		args = append(args, category)
		argIdx++
	}

	query += ` ORDER BY sort_order ASC`

	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []ShopItem
	for rows.Next() {
		var item ShopItem
		if err := rows.Scan(
			&item.ID, &item.Name, &item.Description, &item.Category,
			&item.ItemType, &item.ItemID, &item.ItemQuantity,
			&item.PriceCN, &item.PriceDiamonds, &item.MinLevel,
			&item.IsDaily, &item.DailyEndAt, &item.IsFeatured, &item.IsBundle,
			&item.DiscountPct, &item.PurchaseLimit, &item.LimitPerPlayer,
			&item.ImageURL, &item.Rarity, &item.SortOrder, &item.Active,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if items == nil {
		items = []ShopItem{}
	}
	return items, nil
}

// GetShopItemByID returns a single shop item by its ID.
func GetShopItemByID(ctx context.Context, pool *pgxpool.Pool, itemID string) (*ShopItem, error) {
	var item ShopItem
	err := pool.QueryRow(ctx, `
		SELECT id, name, description, category, item_type, item_id, item_quantity,
			price_cn, price_$$, min_level,
			is_daily, daily_end_at, is_featured, is_bundle,
			discount_pct, purchase_limit, limit_per_player,
			image_url, rarity, sort_order, active
		FROM shop_defs WHERE id = $1`, itemID).Scan(
		&item.ID, &item.Name, &item.Description, &item.Category,
		&item.ItemType, &item.ItemID, &item.ItemQuantity,
		&item.PriceCN, &item.PriceDiamonds, &item.MinLevel,
		&item.IsDaily, &item.DailyEndAt, &item.IsFeatured, &item.IsBundle,
		&item.DiscountPct, &item.PurchaseLimit, &item.LimitPerPlayer,
		&item.ImageURL, &item.Rarity, &item.SortOrder, &item.Active)
	if err != nil {
		return nil, ErrShopItemNotFound
	}
	return &item, nil
}

// GetFeaturedItems returns all currently featured shop items.
func GetFeaturedItems(ctx context.Context, pool *pgxpool.Pool) ([]ShopItem, error) {
	return GetShopItems(ctx, pool, "featured", 1)
}

// GetDailyDeals returns daily deal items that are currently active.
func GetDailyDeals(ctx context.Context, pool *pgxpool.Pool) ([]ShopItem, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, name, description, category, item_type, item_id, item_quantity,
			price_cn, price_$$, min_level,
			is_daily, daily_end_at, is_featured, is_bundle,
			discount_pct, purchase_limit, limit_per_player,
			image_url, rarity, sort_order, active
		FROM shop_defs
		WHERE active = TRUE AND is_daily = TRUE
		  AND (daily_end_at IS NULL OR daily_end_at > now())
		ORDER BY sort_order ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []ShopItem
	for rows.Next() {
		var item ShopItem
		if err := rows.Scan(
			&item.ID, &item.Name, &item.Description, &item.Category,
			&item.ItemType, &item.ItemID, &item.ItemQuantity,
			&item.PriceCN, &item.PriceDiamonds, &item.MinLevel,
			&item.IsDaily, &item.DailyEndAt, &item.IsFeatured, &item.IsBundle,
			&item.DiscountPct, &item.PurchaseLimit, &item.LimitPerPlayer,
			&item.ImageURL, &item.Rarity, &item.SortOrder, &item.Active,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if items == nil {
		items = []ShopItem{}
	}
	return items, nil
}

// ─── Purchase Validation ─────────────────────────────────────────────

// ValidateShopPurchase checks all pre-conditions for a purchase.
func ValidateShopPurchase(ctx context.Context, pool *pgxpool.Pool, playerID int64, item *ShopItem, currency CurrencyType, playerLevel int) error {
	// Check item is active
	if !item.Active {
		return ErrInactiveItem
	}

	// Check level requirement
	if playerLevel < item.MinLevel {
		return ErrLevelTooLow
	}

	// Check daily deal availability
	if item.IsDaily && item.DailyEndAt != nil && time.Now().After(*item.DailyEndAt) {
		return ErrDailyNotAvailable
	}

	// Check purchase limit per player
	if item.LimitPerPlayer > 0 {
		var count int
		err := pool.QueryRow(ctx, `
			SELECT COUNT(*) FROM purchase_history
			WHERE player_id = $1 AND shop_item_id = $2`, playerID, item.ID).Scan(&count)
		if err == nil && count >= item.LimitPerPlayer {
			return ErrPurchaseLimit
		}
	}

	// Check global purchase limit
	if item.PurchaseLimit > 0 {
		var totalSold int
		err := pool.QueryRow(ctx, `
			SELECT COUNT(*) FROM purchase_history WHERE shop_item_id = $1`, item.ID).Scan(&totalSold)
		if err == nil && totalSold >= item.PurchaseLimit {
			return ErrPurchaseLimit
		}
	}

	// Check sufficient balance
	var balance int64
	switch currency {
	case CurrencyCoins:
		balance, _ = GetCoinBalance(ctx, pool, playerID)
		if balance < item.PriceCN {
			return ErrInsufficientFunds
		}
	case CurrencyDiamonds:
		balance, _ = GetDiamondBalance(ctx, pool, playerID)
		if balance < item.PriceDiamonds {
			return ErrInsufficientFunds
		}
	default:
		return errors.New("invalid currency type")
	}

	return nil
}

// ─── Shop Bundle Processing ──────────────────────────────────────────

// BundleContents defines what a bundle contains.
type BundleContents struct {
	Items []BundleItem `json:"items"`
}

// BundleItem is a single item within a bundle.
type BundleItem struct {
	ItemType string `json:"item_type"`
	ItemID   string `json:"item_id"`
	Quantity int    `json:"quantity"`
}

// GetBundleContents returns the predefined contents of a known bundle ID.
func GetBundleContents(bundleID string) *BundleContents {
	bundles := map[string]*BundleContents{
		"bundle_starter": {
			Items: []BundleItem{
				{ItemType: "weapon", ItemID: "ar_m4", Quantity: 1},
				{ItemType: "attachment", ItemID: "optic_red_dot", Quantity: 1},
				{ItemType: "currency", ItemID: "war-cn", Quantity: 500},
			},
		},
		"bundle_operator": {
			Items: []BundleItem{
				{ItemType: "weapon", ItemID: "ar_hk416", Quantity: 1},
				{ItemType: "attachment", ItemID: "underbarrel_foregrip", Quantity: 1},
				{ItemType: "attachment", ItemID: "barrel_compensator", Quantity: 1},
				{ItemType: "currency", ItemID: "war-cn", Quantity: 1200},
				{ItemType: "boost", ItemID: "xp_boost", Quantity: 1},
			},
		},
		"bundle_elite": {
			Items: []BundleItem{
				{ItemType: "weapon", ItemID: "ar_beowulf", Quantity: 1},
				{ItemType: "weapon", ItemID: "smg_vector", Quantity: 1},
				{ItemType: "attachment", ItemID: "optic_thermal", Quantity: 1},
				{ItemType: "attachment", ItemID: "mag_extended_fast", Quantity: 1},
				{ItemType: "currency", ItemID: "war-cn", Quantity: 5000},
			},
		},
	}
	return bundles[bundleID]
}
