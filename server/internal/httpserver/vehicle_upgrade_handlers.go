package httpserver

import (
	"context"
	"encoding/json"
	"net/http"

	"frontline/server/internal/game"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Upgrade Types ──────────────────────────────────────────────────

// VehicleUpgradeDef represents one upgrade row from the defs table.
type VehicleUpgradeDef struct {
	ID              string  `json:"id"`
	VehicleID       string  `json:"vehicle_id"`
	UpgradeType     string  `json:"upgrade_type"`
	MaxLevel        int     `json:"max_level"`
	BaseCost        int     `json:"base_cost"`
	CostMult        float64 `json:"cost_mult"`
	SpeedPct        float64 `json:"speed_pct"`
	AccelPct        float64 `json:"accel_pct"`
	ArmorBonus      int     `json:"armor_bonus"`
	HPPct           float64 `json:"hp_pct"`
	HandlingBonus   int     `json:"handling_bonus"`
	BrakingBonus    int     `json:"braking_bonus"`
	FuelPct         float64 `json:"fuel_pct"`
	Description     string  `json:"description"`
}

// PlayerUpgradeState tracks the player's current upgrade level per vehicle.
type PlayerUpgradeState struct {
	PlayerID     int64  `json:"player_id"`
	VehicleID    string `json:"vehicle_id"`
	UpgradeType  string `json:"upgrade_type"`
	CurrentLevel int    `json:"current_level"`
}

// upgradeBuyReq is the payload for purchasing an upgrade.
type upgradeBuyReq struct {
	VehicleID   string `json:"vehicle_id"`
	UpgradeType string `json:"upgrade_type"`
}

// ═════════════════════════════════════════════════════════════════════
// HANDLERS
// ═════════════════════════════════════════════════════════════════════

// handleVehicleUpgradesList returns all available vehicle upgrade definitions
// and the player's current upgrade levels for their owned vehicles.
func (s *Server) handleVehicleUpgradesList(w http.ResponseWriter, r *http.Request, p *Player) {
	// Get all upgrade definitions
	defs, err := getAllUpgradeDefs(r.Context(), s.pool)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Get player's current upgrade levels
	playerUpgrades, err := getPlayerUpgrades(r.Context(), s.pool, p.ID)
	if err != nil {
		playerUpgrades = []PlayerUpgradeState{}
	}

	// Get owned vehicles from inventory
	ownedVehicles := getOwnedVehicleIDs(r.Context(), s.pool, p.ID)

	writeJSON(w, http.StatusOK, map[string]any{
		"defs":           defs,
		"player_upgrades": playerUpgrades,
		"owned_vehicles":  ownedVehicles,
	})
}

// handleVehicleUpgradeBuy processes an upgrade purchase with coin deduction.
func (s *Server) handleVehicleUpgradeBuy(w http.ResponseWriter, r *http.Request, p *Player) {
	var req upgradeBuyReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.VehicleID == "" || req.UpgradeType == "" {
		errorJSON(w, http.StatusUnprocessableEntity, "vehicle_id and upgrade_type required")
		return
	}
	if req.UpgradeType != "engine" && req.UpgradeType != "armor" && req.UpgradeType != "tires" {
		errorJSON(w, http.StatusUnprocessableEntity, "upgrade_type must be engine, armor, or tires")
		return
	}

	// Look up the upgrade def
	def, err := getUpgradeDef(r.Context(), s.pool, req.VehicleID, req.UpgradeType)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "upgrade definition not found for this vehicle")
		return
	}

	// Get current level
	currentLevel, err := getPlayerUpgradeLevel(r.Context(), s.pool, p.ID, req.VehicleID, req.UpgradeType)
	if err != nil {
		currentLevel = 0
	}

	// Check if already at max
	if currentLevel >= def.MaxLevel {
		errorJSON(w, http.StatusUnprocessableEntity, "upgrade already at max level")
		return
	}

	// Calculate cost: baseCost * (costMult ^ currentLevel)
	nextLevel := currentLevel + 1
	cost := calculateUpgradeCost(def.BaseCost, def.CostMult, nextLevel)

	// Check coin balance
	balance, err := game.GetCoinBalance(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	if balance < int64(cost) {
		errorJSON(w, http.StatusUnprocessableEntity, "insufficient coins")
		return
	}

	// Use a DB transaction for atomic coin deduction + upgrade save
	tx, err := s.pool.Begin(r.Context())
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer func() { _ = tx.Rollback(r.Context()) }()

	// Deduct coins within the transaction
	tag, err := tx.Exec(r.Context(), `
		UPDATE player_wallet SET
			war_cn = war_cn - $1,
			war_cn_total_spent = war_cn_total_spent + $1,
			updated_at = now()
		WHERE player_id = $2 AND war_cn >= $1`,
		int64(cost), p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	if tag.RowsAffected() == 0 {
		errorJSON(w, http.StatusUnprocessableEntity, "insufficient coins")
		return
	}

	// Save or update player upgrade level
	_, err = tx.Exec(r.Context(), `
		INSERT INTO player_vehicle_upgrades (player_id, vehicle_id, upgrade_type, current_level, updated_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (player_id, vehicle_id, upgrade_type) DO UPDATE SET
			current_level = $4, updated_at = now()`,
		p.ID, req.VehicleID, req.UpgradeType, nextLevel)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to save upgrade")
		return
	}

	// Commit the transaction
	if err := tx.Commit(r.Context()); err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Push wallet update
	s.pushWalletUpdate(r.Context(), p.ID, "vehicle_upgrade", int64(-cost), 0)

	writeJSON(w, http.StatusOK, map[string]any{
		"status":       "upgraded",
		"vehicle_id":   req.VehicleID,
		"upgrade_type": req.UpgradeType,
		"new_level":    nextLevel,
		"cost_paid":    cost,
	})
}

// ═════════════════════════════════════════════════════════════════════
// INTERNAL QUERIES
// ═════════════════════════════════════════════════════════════════════

func getAllUpgradeDefs(ctx context.Context, pool *pgxpool.Pool) ([]VehicleUpgradeDef, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, vehicle_id, upgrade_type, max_level, base_cost, cost_mult,
		       speed_pct, accel_pct, armor_bonus, hp_pct,
		       handling_bonus, braking_bonus, fuel_pct, description
		FROM vehicle_upgrade_defs
		ORDER BY vehicle_id, upgrade_type`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var defs []VehicleUpgradeDef
	for rows.Next() {
		var d VehicleUpgradeDef
		if err := rows.Scan(
			&d.ID, &d.VehicleID, &d.UpgradeType, &d.MaxLevel, &d.BaseCost, &d.CostMult,
			&d.SpeedPct, &d.AccelPct, &d.ArmorBonus, &d.HPPct,
			&d.HandlingBonus, &d.BrakingBonus, &d.FuelPct, &d.Description); err != nil {
			return nil, err
		}
		defs = append(defs, d)
	}
	if defs == nil {
		defs = []VehicleUpgradeDef{}
	}
	return defs, nil
}

func getUpgradeDef(ctx context.Context, pool *pgxpool.Pool, vehicleID, upgradeType string) (*VehicleUpgradeDef, error) {
	var d VehicleUpgradeDef
	err := pool.QueryRow(ctx, `
		SELECT id, vehicle_id, upgrade_type, max_level, base_cost, cost_mult,
		       speed_pct, accel_pct, armor_bonus, hp_pct,
		       handling_bonus, braking_bonus, fuel_pct, description
		FROM vehicle_upgrade_defs
		WHERE vehicle_id = $1 AND upgrade_type = $2`, vehicleID, upgradeType).Scan(
		&d.ID, &d.VehicleID, &d.UpgradeType, &d.MaxLevel, &d.BaseCost, &d.CostMult,
		&d.SpeedPct, &d.AccelPct, &d.ArmorBonus, &d.HPPct,
		&d.HandlingBonus, &d.BrakingBonus, &d.FuelPct, &d.Description)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func getPlayerUpgradeLevel(ctx context.Context, pool *pgxpool.Pool, playerID int64, vehicleID, upgradeType string) (int, error) {
	var level int
	err := pool.QueryRow(ctx, `
		SELECT current_level FROM player_vehicle_upgrades
		WHERE player_id = $1 AND vehicle_id = $2 AND upgrade_type = $3`,
		playerID, vehicleID, upgradeType).Scan(&level)
	return level, err
}

func getPlayerUpgrades(ctx context.Context, pool *pgxpool.Pool, playerID int64) ([]PlayerUpgradeState, error) {
	rows, err := pool.Query(ctx, `
		SELECT player_id, vehicle_id, upgrade_type, current_level
		FROM player_vehicle_upgrades
		WHERE player_id = $1`, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var states []PlayerUpgradeState
	for rows.Next() {
		var s PlayerUpgradeState
		if err := rows.Scan(&s.PlayerID, &s.VehicleID, &s.UpgradeType, &s.CurrentLevel); err != nil {
			return nil, err
		}
		states = append(states, s)
	}
	if states == nil {
		states = []PlayerUpgradeState{}
	}
	return states, nil
}

func getOwnedVehicleIDs(ctx context.Context, pool *pgxpool.Pool, playerID int64) []string {
	rows, err := pool.Query(ctx, `
		SELECT DISTINCT item_id FROM player_inventory
		WHERE player_id = $1 AND item_type = 'vehicle' AND quantity > 0`, playerID)
	if err != nil {
		return []string{}
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	if ids == nil {
		ids = []string{}
	}
	return ids
}

// calculateUpgradeCost computes the cost for a specific level.
// Formula: baseCost * (costMult ^ (level - 1))
func calculateUpgradeCost(baseCost int, costMult float64, level int) int {
	cost := float64(baseCost)
	for i := 1; i < level; i++ {
		cost *= costMult
	}
	if cost < float64(baseCost) {
		cost = float64(baseCost)
	}
	return int(cost)
}
