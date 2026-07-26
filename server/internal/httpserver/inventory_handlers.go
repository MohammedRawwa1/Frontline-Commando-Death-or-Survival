package httpserver

import (
	"encoding/json"
	"net/http"

	"frontline/server/internal/game"
)

// ─── Request Types ──────────────────────────────────────────────────

type equipReq struct {
	InventoryID int64  `json:"inventory_id"`
	Slot        string `json:"slot"`
}

// ═════════════════════════════════════════════════════════════════════
// INVENTORY — List, equip, and unequip items
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleInventory(w http.ResponseWriter, r *http.Request, p *Player) {
	rows, err := s.pool.Query(r.Context(), `
		SELECT id, item_type, item_id, quantity, durability
		FROM player_inventory WHERE player_id = $1 AND quantity > 0
		ORDER BY item_type, item_id`, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer rows.Close()

	type invItem struct {
		ID         int64  `json:"id"`
		ItemType   string `json:"item_type"`
		ItemID     string `json:"item_id"`
		Quantity   int    `json:"quantity"`
		Durability int    `json:"durability"`
	}

	var items []invItem
	for rows.Next() {
		var it invItem
		if err := rows.Scan(&it.ID, &it.ItemType, &it.ItemID, &it.Quantity, &it.Durability); err != nil {
			errorJSON(w, http.StatusInternalServerError, "internal error")
			return
		}
		items = append(items, it)
	}

	var weapon, helmet, vest, gloves, boots *string
	err = s.pool.QueryRow(r.Context(), `
		SELECT weapon_slot, helmet_slot, vest_slot, gloves_slot, boots_slot
		FROM player_equipment WHERE player_id = $1`, p.ID).
		Scan(&weapon, &helmet, &vest, &gloves, &boots)
	if err != nil {
		// No equipment row yet — that's fine
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"equipment": map[string]any{
			"weapon": weapon, "helmet": helmet,
			"vest": vest, "gloves": gloves, "boots": boots,
		},
	})
}

func (s *Server) handleInventoryEquip(w http.ResponseWriter, r *http.Request, p *Player) {
	var req equipReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.InventoryID <= 0 {
		errorJSON(w, http.StatusUnprocessableEntity, "inventory_id required")
		return
	}
	if err := game.EquipItem(r.Context(), s.pool, p.ID, req.InventoryID); err != nil {
		errorJSON(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "equipped"})
}

func (s *Server) handleInventoryUnequip(w http.ResponseWriter, r *http.Request, p *Player) {
	var req equipReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Slot == "" {
		errorJSON(w, http.StatusUnprocessableEntity, "slot required (weapon, helmet, vest, gloves, boots)")
		return
	}
	if err := game.UnequipItem(r.Context(), s.pool, p.ID, req.Slot); err != nil {
		errorJSON(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "unequipped"})
}
