package game

import (
	"context"
	"errors"
	"math/rand/v2"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInventoryFull    = errors.New("inventory is full")
	ErrItemNotFound     = errors.New("item not found in inventory")
	ErrNotEnoughCredits = errors.New("not enough credits")
	ErrCannotEquip      = errors.New("cannot equip item")
)

// ─── Loot Generation ───────────────────────────────────────────────────

type LootDrop struct {
	ItemType string `json:"item_type"`
	ItemID   string `json:"item_id"`
	Quantity int    `json:"quantity"`
	Rarity   Rarity `json:"rarity"`
}

// GenerateMissionLoot creates loot drops based on mission difficulty and player level.
func GenerateMissionLoot(playerLevel int, missionDifficulty string) []LootDrop {
	difficultyMult := 1.0
	switch missionDifficulty {
	case "hardened":
		difficultyMult = 1.5
	case "veteran":
		difficultyMult = 2.0
	}

	drops := []LootDrop{}

	// Credits always drop
	creditAmount := int((float64(50+playerLevel*10) + rand.Float64()*50) * difficultyMult)
	drops = append(drops, LootDrop{
		ItemType: "credits",
		ItemID:   "credits",
		Quantity: creditAmount,
		Rarity:   RarityCommon,
	})

	// Weapon drop chance
	if rand.Float64() < 0.3*difficultyMult {
		weapon := randomWeaponDrop(playerLevel)
		if weapon != nil {
			drops = append(drops, LootDrop{
				ItemType: "weapon",
				ItemID:   weapon.ID,
				Quantity: 1,
				Rarity:   weapon.Rarity,
			})
		}
	}

	// Armor drop chance
	if rand.Float64() < 0.2*difficultyMult {
		armor := randomArmorDrop(playerLevel)
		if armor != nil {
			drops = append(drops, LootDrop{
				ItemType: "armor",
				ItemID:   armor.ID,
				Quantity: 1,
				Rarity:   armor.Rarity,
			})
		}
	}

	// Material drops
	materialCount := int((1 + rand.Float64()*3) * difficultyMult)
	if materialCount > 0 {
		drops = append(drops, LootDrop{
			ItemType: "material",
			ItemID:   "scrap_metal",
			Quantity: materialCount,
			Rarity:   RarityCommon,
		})
	}

	return drops
}

func randomWeaponDrop(playerLevel int) *WeaponDef {
	var available []WeaponDef
	for _, w := range WeaponPresets {
		if w.MinLevel <= playerLevel {
			available = append(available, w)
		}
	}
	if len(available) == 0 {
		return nil
	}

	weights := make([]float64, len(available))
	totalWeight := 0.0
	for i, w := range available {
		weight := 100.0
		switch w.Rarity {
		case RarityCommon:
			weight = 100
		case RarityUncommon:
			weight = 50
		case RarityRare:
			weight = 20
		case RarityEpic:
			weight = 8
		case RarityLegendary:
			weight = 2
		}
		weights[i] = weight
		totalWeight += weight
	}

	roll := rand.Float64() * totalWeight
	cumulative := 0.0
	for i, w := range weights {
		cumulative += w
		if roll <= cumulative {
			return &available[i]
		}
	}
	return &available[0]
}

func randomArmorDrop(playerLevel int) *ArmorDef {
	var available []ArmorDef
	for _, a := range ArmorPresets {
		if a.MinLevel <= playerLevel {
			available = append(available, a)
		}
	}
	if len(available) == 0 {
		return nil
	}

	weights := make([]float64, len(available))
	totalWeight := 0.0
	for i, a := range available {
		weight := 100.0
		switch a.Rarity {
		case RarityCommon:
			weight = 100
		case RarityUncommon:
			weight = 50
		case RarityRare:
			weight = 20
		case RarityEpic:
			weight = 8
		case RarityLegendary:
			weight = 2
		}
		weights[i] = weight
		totalWeight += weight
	}

	roll := rand.Float64() * totalWeight
	cumulative := 0.0
	for i, w := range weights {
		cumulative += w
		if roll <= cumulative {
			return &available[i]
		}
	}
	return &available[0]
}

// ─── Inventory Operations ──────────────────────────────────────────────

func AddItemToInventory(ctx context.Context, pool *pgxpool.Pool, playerID int64, itemType, itemID string, quantity int) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO player_inventory (player_id, item_type, item_id, quantity)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (player_id, item_type, item_id)
		DO UPDATE SET quantity = player_inventory.quantity + EXCLUDED.quantity`,
		playerID, itemType, itemID, quantity)
	return err
}

func RemoveItemFromInventory(ctx context.Context, pool *pgxpool.Pool, playerID int64, itemType, itemID string, quantity int) error {
	result, err := pool.Exec(ctx, `
		UPDATE player_inventory
		SET quantity = quantity - $1
		WHERE player_id = $2 AND item_type = $3 AND item_id = $4 AND quantity >= $1`,
		quantity, playerID, itemType, itemID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrItemNotFound
	}
	_, _ = pool.Exec(ctx, `DELETE FROM player_inventory WHERE player_id = $1 AND quantity <= 0`, playerID)
	return nil
}

func EquipItem(ctx context.Context, pool *pgxpool.Pool, playerID int64, inventoryID int64) error {
	var itemType, itemID string
	err := pool.QueryRow(ctx,
		`SELECT item_type, item_id FROM player_inventory WHERE id = $1 AND player_id = $2 AND quantity > 0`,
		inventoryID, playerID).Scan(&itemType, &itemID)
	if err != nil {
		return ErrItemNotFound
	}

	switch itemType {
	case "weapon":
		_, err = pool.Exec(ctx, `
			INSERT INTO player_equipment (player_id, weapon_slot)
			VALUES ($1, $2)
			ON CONFLICT (player_id) DO UPDATE SET weapon_slot = EXCLUDED.weapon_slot, updated_at = now()`,
			playerID, itemID)
	case "armor":
		def, ok := ArmorPresets[itemID]
		if !ok {
			return ErrCannotEquip
		}
		var column string
		switch def.Slot {
		case ArmorHelmet:
			column = "helmet_slot"
		case ArmorVest:
			column = "vest_slot"
		case ArmorGloves:
			column = "gloves_slot"
		case ArmorBoots:
			column = "boots_slot"
		default:
			return ErrCannotEquip
		}
		_, err = pool.Exec(ctx, `
			INSERT INTO player_equipment (player_id, `+column+`)
			VALUES ($1, $2)
			ON CONFLICT (player_id) DO UPDATE SET `+column+` = EXCLUDED.`+column+`, updated_at = now()`,
			playerID, itemID)
	default:
		return ErrCannotEquip
	}
	return err
}

func UnequipItem(ctx context.Context, pool *pgxpool.Pool, playerID int64, slot string) error {
	// Build column name safely from validated slot value.
	validSlots := map[string]bool{"weapon": true, "helmet": true, "vest": true, "gloves": true, "boots": true}
	if !validSlots[slot] {
		return errors.New("invalid slot: " + slot)
	}
	column := slot + "_slot"
	sql := `UPDATE player_equipment SET ` + column + ` = NULL, updated_at = now() WHERE player_id = $1`
	_, err := pool.Exec(ctx, sql, playerID)
	return err
}

// ─── Crafting ──────────────────────────────────────────────────────────

type CraftingRecipe struct {
	ID              string `json:"id"`
	OutputItemType  string `json:"output_item_type"`
	OutputItemID    string `json:"output_item_id"`
	OutputQuantity  int    `json:"output_quantity"`
	RequiredLevel   int    `json:"required_level"`
	CraftTimeMS     int    `json:"craft_time_ms"`
	CreditsCost     int    `json:"credits_cost"`
}

type RecipeMaterial struct {
	MaterialType string `json:"material_type"`
	MaterialID   string `json:"material_id"`
	Quantity     int    `json:"quantity"`
}

func CraftItem(ctx context.Context, pool *pgxpool.Pool, playerID int64, recipeID string) error {
	var recipe CraftingRecipe
	err := pool.QueryRow(ctx,
		`SELECT id, output_item_type, output_item_id, output_quantity, required_level, craft_time_ms, credits_cost
		 FROM crafting_recipes WHERE id = $1`, recipeID).
		Scan(&recipe.ID, &recipe.OutputItemType, &recipe.OutputItemID,
			&recipe.OutputQuantity, &recipe.RequiredLevel, &recipe.CraftTimeMS, &recipe.CreditsCost)
	if err != nil {
		return errors.New("recipe not found")
	}

	var playerLevel int
	err = pool.QueryRow(ctx, `SELECT level FROM players WHERE id = $1`, playerID).Scan(&playerLevel)
	if err != nil || playerLevel < recipe.RequiredLevel {
		return errors.New("level requirement not met")
	}

	rows, err := pool.Query(ctx,
		`SELECT material_type, material_id, quantity FROM crafting_recipe_materials WHERE recipe_id = $1`, recipeID)
	if err != nil {
		return err
	}
	defer rows.Close()

	var materials []RecipeMaterial
	for rows.Next() {
		var m RecipeMaterial
		if err := rows.Scan(&m.MaterialType, &m.MaterialID, &m.Quantity); err != nil {
			return err
		}
		materials = append(materials, m)
	}

	if recipe.CreditsCost > 0 {
		var credits int
		err = pool.QueryRow(ctx, `SELECT credits FROM economy WHERE player_id = $1`, playerID).Scan(&credits)
		if err != nil || credits < recipe.CreditsCost {
			return ErrNotEnoughCredits
		}
	}

	for _, m := range materials {
		err = RemoveItemFromInventory(ctx, pool, playerID, m.MaterialType, m.MaterialID, m.Quantity)
		if err != nil {
			return errors.New("missing materials: " + m.MaterialID)
		}
	}

	if recipe.CreditsCost > 0 {
		_, err = pool.Exec(ctx,
			`UPDATE economy SET credits = credits - $1, total_credits_spent = total_credits_spent + $1, updated_at = now()
			 WHERE player_id = $2`,
			recipe.CreditsCost, playerID)
		if err != nil {
			return err
		}
	}

	err = AddItemToInventory(ctx, pool, playerID, recipe.OutputItemType, recipe.OutputItemID, recipe.OutputQuantity)
	if err != nil {
		return err
	}

	return nil
}
