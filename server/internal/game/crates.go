package game

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ═════════════════════════════════════════════════════════════════════
// CRATE DEFINITIONS
// ═════════════════════════════════════════════════════════════════════

var (
	ErrCrateInactive       = errors.New("crate is not active")
	ErrCrateNotAffordable  = errors.New("cannot afford crate")
	ErrCrateItemPoolEmpty  = errors.New("crate has no items")
)

type CrateDef struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	Type            string        `json:"type"` // standard, premium, seasonal, event
	PriceCredits    int           `json:"price_credits"`
	PricePremium    int           `json:"price_premium"`
	ContainsJSON    string        `json:"-"`        // raw JSON from DB
	Contains        []CrateRarity `json:"contains"` // parsed
	PityRare        int           `json:"pity_rare"`
	PityEpic        int           `json:"pity_epic"`
	PityLegendary   int           `json:"pity_legendary"`
	IsActive        bool          `json:"is_active"`
}

type CrateRarity struct {
	Rarity string       `json:"rarity"`
	Weight int          `json:"weight"`
	Items  []CrateItem `json:"items"`
}

type CrateItem struct {
	Type     string `json:"type"`
	ID       string `json:"id"`
	QtyRange []int  `json:"qty,omitempty"` // [min, max] for variable quantities
}

// CrateOpenResult is what the player gets from opening a crate.
type CrateOpenResult struct {
	CrateID   string `json:"crate_id"`
	ItemType  string `json:"item_type"`
	ItemID    string `json:"item_id"`
	Rarity    string `json:"rarity"`
	Quantity  int    `json:"quantity"`
	PityPull  bool   `json:"pity_pull"` // true if guaranteed by pity
	PricePaid int    `json:"price_paid,omitempty"`
}

// CrateOpenHistory records a crate opening.
type CrateOpenHistory struct {
	ID        int64  `json:"id"`
	CrateID   string `json:"crate_id"`
	ItemType  string `json:"item_type"`
	ItemID    string `json:"item_id"`
	Rarity    string `json:"rarity"`
	OpenedAt  string `json:"opened_at"`
}

// PlayerPity tracks pity counters per player per crate.
type PlayerPity struct {
	PlayerID          int64 `json:"player_id"`
	CrateID           string `json:"crate_id"`
	OpensSinceRare    int   `json:"opens_since_rare"`
	OpensSinceEpic    int   `json:"opens_since_epic"`
	OpensSinceLegendary int `json:"opens_since_legendary"`
}

// ═════════════════════════════════════════════════════════════════════
// CRATE LOOKUP & LOADING
// ═════════════════════════════════════════════════════════════════════

// LoadCrateDef loads a single crate definition from the DB (with parsed JSON).
func LoadCrateDef(ctx context.Context, pool *pgxpool.Pool, crateID string) (*CrateDef, error) {
	var c CrateDef
	err := pool.QueryRow(ctx, `
		SELECT id, name, type, price_credits, price_premium, contains::text,
			pity_rare, pity_epic, pity_legendary, is_active
		FROM crate_defs WHERE id = $1`, crateID).Scan(
		&c.ID, &c.Name, &c.Type, &c.PriceCredits, &c.PricePremium,
		&c.ContainsJSON, &c.PityRare, &c.PityEpic, &c.PityLegendary, &c.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrItemNotFound
	}
	if err != nil {
		return nil, err
	}

	if c.ContainsJSON != "" {
		if err := json.Unmarshal([]byte(c.ContainsJSON), &c.Contains); err != nil {
			return nil, fmt.Errorf("parse crate contains: %w", err)
		}
	}
	return &c, nil
}

// LoadAllCrateDefs loads all active crate definitions.
func LoadAllCrateDefs(ctx context.Context, pool *pgxpool.Pool) ([]*CrateDef, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, name, type, price_credits, price_premium, contains::text,
			pity_rare, pity_epic, pity_legendary, is_active
		FROM crate_defs ORDER BY price_credits ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var crates []*CrateDef
	for rows.Next() {
		var c CrateDef
		if err := rows.Scan(&c.ID, &c.Name, &c.Type, &c.PriceCredits, &c.PricePremium,
			&c.ContainsJSON, &c.PityRare, &c.PityEpic, &c.PityLegendary, &c.IsActive); err != nil {
			return nil, fmt.Errorf("scan crate: %w", err)
		}
		if c.ContainsJSON != "" {
			if err := json.Unmarshal([]byte(c.ContainsJSON), &c.Contains); err != nil {
				return nil, fmt.Errorf("parse crate contains: %w", err)
			}
		}
		crates = append(crates, &c)
	}
	return crates, nil
}

// ═════════════════════════════════════════════════════════════════════
// PITY MANAGEMENT
// ═════════════════════════════════════════════════════════════════════

// GetOrCreatePity loads a player's pity counters for a crate, creating if absent.
func GetOrCreatePity(ctx context.Context, pool *pgxpool.Pool, playerID int64, crateID string) (*PlayerPity, error) {
	var p PlayerPity
	err := pool.QueryRow(ctx, `
		SELECT player_id, crate_id, opens_since_rare, opens_since_epic, opens_since_legendary
		FROM player_crate_pity WHERE player_id = $1 AND crate_id = $2`,
		playerID, crateID).Scan(&p.PlayerID, &p.CrateID, &p.OpensSinceRare, &p.OpensSinceEpic, &p.OpensSinceLegendary)
	if errors.Is(err, pgx.ErrNoRows) {
		_, err = pool.Exec(ctx, `
			INSERT INTO player_crate_pity (player_id, crate_id)
			VALUES ($1, $2) ON CONFLICT DO NOTHING`, playerID, crateID)
		if err != nil {
			return nil, err
		}
		return &PlayerPity{PlayerID: playerID, CrateID: crateID}, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// incrementPity increments all pity counters for a player on a crate.
func incrementPity(ctx context.Context, pool *pgxpool.Pool, playerID int64, crateID string) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO player_crate_pity (player_id, crate_id, opens_since_rare, opens_since_epic, opens_since_legendary)
		VALUES ($1, $2, 1, 1, 1)
		ON CONFLICT (player_id, crate_id) DO UPDATE SET
			opens_since_rare = player_crate_pity.opens_since_rare + 1,
			opens_since_epic = player_crate_pity.opens_since_epic + 1,
			opens_since_legendary = player_crate_pity.opens_since_legendary + 1`,
		playerID, crateID)
	return err
}

// resetPity resets a specific pity counter to 0 after a guaranteed pull.
func resetPity(ctx context.Context, pool *pgxpool.Pool, playerID int64, crateID string, tier string) error {
	var column string
	switch tier {
	case "rare":
		column = "opens_since_rare"
	case "epic":
		column = "opens_since_epic"
	case "legendary":
		column = "opens_since_legendary"
	default:
		return nil
	}
	_, err := pool.Exec(ctx,
		`UPDATE player_crate_pity SET `+column+` = 0 WHERE player_id = $1 AND crate_id = $2`,
		playerID, crateID)
	return err
}

// ═════════════════════════════════════════════════════════════════════
// WEIGHTED RARITY ROLL
// ═════════════════════════════════════════════════════════════════════

// rarityRank maps rarity string to a numeric rank for comparison.
var rarityRank = map[string]int{
	"common":    0,
	"uncommon":  1,
	"rare":      2,
	"epic":      3,
	"legendary": 4,
	"exotic":    5,
	"mythic":    6,
	"heirloom":  7,
}

// rollRarity selects a rarity from the crate's item pool using weighted random selection.
// If pity thresholds are met, the minimum guaranteed tier is forced.
func rollRarity(crate *CrateDef, pity *PlayerPity) (CrateRarity, bool, string) {
	// Determine minimum guaranteed tier from pity
	guarantee := ""
	if crate.PityLegendary > 0 && pity.OpensSinceLegendary >= crate.PityLegendary {
		guarantee = "legendary"
	} else if crate.PityEpic > 0 && pity.OpensSinceEpic >= crate.PityEpic {
		guarantee = "epic"
	} else if crate.PityRare > 0 && pity.OpensSinceRare >= crate.PityRare {
		guarantee = "rare"
	}

	if guarantee != "" {
		// Filter to rarities at or above guarantee tier
		var eligible []CrateRarity
		for _, r := range crate.Contains {
			if rarityRank[r.Rarity] >= rarityRank[guarantee] {
				eligible = append(eligible, r)
			}
		}
		if len(eligible) > 0 {
			// Weighted roll among eligible tiers
			totalWeight := 0
			for _, r := range eligible {
				totalWeight += r.Weight
			}
			if totalWeight > 0 {
				roll := rand.IntN(totalWeight)
				cumulative := 0
				for _, r := range eligible {
					cumulative += r.Weight
					if roll < cumulative {
						return r, true, guarantee
					}
				}
			}
			// Fallback to first eligible
			return eligible[0], true, guarantee
		}
	}

	// Normal weighted roll across all rarities
	totalWeight := 0
	for _, r := range crate.Contains {
		totalWeight += r.Weight
	}
	if totalWeight == 0 {
		return CrateRarity{}, false, ""
	}

	roll := rand.IntN(totalWeight)
	cumulative := 0
	for _, r := range crate.Contains {
		cumulative += r.Weight
		if roll < cumulative {
			return r, false, ""
		}
	}

	// Fallback to last rarity tier
	return crate.Contains[len(crate.Contains)-1], false, ""
}

// pickItem randomly selects one item from a rarity tier's item list.
func pickItem(rarity CrateRarity) (CrateItem, int) {
	if len(rarity.Items) == 0 {
		return CrateItem{}, 0
	}
	item := rarity.Items[rand.IntN(len(rarity.Items))]

	// Determine quantity
	qty := 1
	if len(item.QtyRange) == 2 {
		min, max := item.QtyRange[0], item.QtyRange[1]
		if max > min {
			qty = min + rand.IntN(max-min+1)
		} else {
			qty = min
		}
	}
	return item, qty
}

// ═════════════════════════════════════════════════════════════════════
// OPEN CRATE
// ═════════════════════════════════════════════════════════════════════

// OpenCrate performs the full crate opening flow:
//  1. Validates crate is active
//  2. Loads/creates pity counters
//  3. Rolls rarity (with pity forcing)
//  4. Picks a random item from the rolled tier
//  5. Awards item to player inventory
//  6. Logs the open in crate_opens
//  7. Updates pity counters (increments all, resets the hit tier)
func OpenCrate(ctx context.Context, pool *pgxpool.Pool, playerID int64, crateID string) (*CrateOpenResult, error) {
	// Load crate definition
	crate, err := LoadCrateDef(ctx, pool, crateID)
	if err != nil {
		return nil, err
	}
	if !crate.IsActive {
		return nil, ErrCrateInactive
	}
	if len(crate.Contains) == 0 {
		return nil, ErrCrateItemPoolEmpty
	}

	// Load/create pity counters
	pity, err := GetOrCreatePity(ctx, pool, playerID, crateID)
	if err != nil {
		return nil, err
	}

	// Roll rarity (pity may force minimum tier)
	rolledRarity, pityPull, guarantee := rollRarity(crate, pity)

	// Pick a random item from the rolled tier
	item, qty := pickItem(rolledRarity)

	result := &CrateOpenResult{
		CrateID:  crateID,
		ItemType: item.Type,
		ItemID:   item.ID,
		Rarity:   rolledRarity.Rarity,
		Quantity: qty,
		PityPull: pityPull,
	}

	// Award item based on type — special handling per type
	switch item.Type {
	case "credits":
		// Credits go to economy balance (not inventory)
		if err := AddCredits(ctx, pool, playerID, qty); err != nil {
			return nil, err
		}

	case "exotic":
		// Acquire exotic weapon (idempotent)
		_, err := pool.Exec(ctx, `
			INSERT INTO player_exotics (player_id, exotic_id)
			VALUES ($1, $2) ON CONFLICT (player_id, exotic_id) DO NOTHING`,
			playerID, item.ID)
		if err != nil {
			return nil, err
		}

	case "camo":
		// Acquire weapon camo via crate drop
		alreadyOwned, err := AcquireCamoFromCrate(ctx, pool, playerID, item.ID)
		if err != nil {
			return nil, err
		}
		if alreadyOwned {
			// Duplicate protection — give credits instead
			dupComp := qty
			if dupComp <= 0 {
				dupComp = 200
			}
			if err := AddCredits(ctx, pool, playerID, dupComp); err != nil {
				return nil, err
			}
			result.ItemType = "credits"
			result.ItemID = "credits"
			result.Quantity = dupComp
			result.Rarity = "common"
		} else {
			result.ItemType = "camo"
			result.ItemID = item.ID
			result.Quantity = 1
		}

	case "crate":
		// Award another crate (nested drop — adds to inventory)
		if err := AddItemToInventory(ctx, pool, playerID, item.Type, item.ID, qty); err != nil {
			return nil, err
		}

	default:
		// Add to regular inventory (weapons, attachments, armor, materials, etc.)
		if err := AddItemToInventory(ctx, pool, playerID, item.Type, item.ID, qty); err != nil {
			return nil, err
		}
	}

	// Log the crate opening
	_, err = pool.Exec(ctx, `
		INSERT INTO crate_opens (player_id, crate_id, item_type, item_id, rarity)
		VALUES ($1, $2, $3, $4, $5)`,
		playerID, crateID, item.Type, item.ID, rolledRarity.Rarity)
	if err != nil {
		return nil, err
	}

	// Update pity counters
	if err := incrementPity(ctx, pool, playerID, crateID); err != nil {
		return nil, err
	}
	if pityPull && guarantee != "" {
		if err := resetPity(ctx, pool, playerID, crateID, guarantee); err != nil {
			return nil, err
		}
	}

	return result, nil
}

// ═════════════════════════════════════════════════════════════════════
// PURCHASE & OPEN
// ═════════════════════════════════════════════════════════════════════

// PurchaseAndOpenCrate buys a crate with credits and immediately opens it.
func PurchaseAndOpenCrate(ctx context.Context, pool *pgxpool.Pool, playerID int64, crateID string) (*CrateOpenResult, error) {
	crate, err := LoadCrateDef(ctx, pool, crateID)
	if err != nil {
		return nil, err
	}
	if !crate.IsActive {
		return nil, ErrCrateInactive
	}

	// Deduct credits
	if crate.PriceCredits > 0 {
		if err := SpendCredits(ctx, pool, playerID, crate.PriceCredits); err != nil {
			return nil, ErrCrateNotAffordable
		}
	}

	// Open the crate
	result, err := OpenCrate(ctx, pool, playerID, crateID)
	if err != nil {
		return nil, err
	}
	result.PricePaid = crate.PriceCredits
	return result, nil
}



// ═════════════════════════════════════════════════════════════════════
// HISTORY
// ═════════════════════════════════════════════════════════════════════

// GetCrateOpenHistory returns the last N crate openings for a player.
func GetCrateOpenHistory(ctx context.Context, pool *pgxpool.Pool, playerID int64, limit int) ([]CrateOpenHistory, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := pool.Query(ctx, `
		SELECT id, crate_id, item_type, item_id, rarity, opened_at
		FROM crate_opens WHERE player_id = $1
		ORDER BY opened_at DESC LIMIT $2`, playerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []CrateOpenHistory
	for rows.Next() {
		var h CrateOpenHistory
		var openedAt interface{}
		if err := rows.Scan(&h.ID, &h.CrateID, &h.ItemType, &h.ItemID, &h.Rarity, &openedAt); err != nil {
			return nil, err
		}
		h.OpenedAt = fmt.Sprintf("%v", openedAt)
		history = append(history, h)
	}
	return history, nil
}

// GetPlayerPityForCrate returns the pity counters for a specific crate.
func GetPlayerPityForCrate(ctx context.Context, pool *pgxpool.Pool, playerID int64, crateID string) (*PlayerPity, error) {
	return GetOrCreatePity(ctx, pool, playerID, crateID)
}

// GetCrateStats returns aggregate statistics for a crate's openings.
type CrateStats struct {
	CrateID      string `json:"crate_id"`
	TotalOpens   int    `json:"total_opens"`
	CommonPct    float64 `json:"common_pct"`
	UncommonPct  float64 `json:"uncommon_pct"`
	RarePct      float64 `json:"rare_pct"`
	EpicPct      float64 `json:"epic_pct"`
	LegendaryPct float64 `json:"legendary_pct"`
	ExoticPct    float64 `json:"exotic_pct"`
}

func GetCrateStats(ctx context.Context, pool *pgxpool.Pool, crateID string) (*CrateStats, error) {
	var stats CrateStats
	stats.CrateID = crateID

	err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM crate_opens WHERE crate_id = $1`, crateID).Scan(&stats.TotalOpens)
	if err != nil || stats.TotalOpens == 0 {
		return &stats, nil
	}

	rarityCounts := make(map[string]int)
	rows, err := pool.Query(ctx, `
		SELECT rarity, COUNT(*) FROM crate_opens WHERE crate_id = $1 GROUP BY rarity`, crateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var rarity string
		var count int
		if err := rows.Scan(&rarity, &count); err != nil {
			return nil, err
		}
		rarityCounts[rarity] = count
	}

	total := float64(stats.TotalOpens)
	stats.CommonPct = float64(rarityCounts["common"]) / total * 100
	stats.UncommonPct = float64(rarityCounts["uncommon"]) / total * 100
	stats.RarePct = float64(rarityCounts["rare"]) / total * 100
	stats.EpicPct = float64(rarityCounts["epic"]) / total * 100
	stats.LegendaryPct = float64(rarityCounts["legendary"]) / total * 100
	stats.ExoticPct = float64(rarityCounts["exotic"]+rarityCounts["mythic"]) / total * 100

	return &stats, nil
}
