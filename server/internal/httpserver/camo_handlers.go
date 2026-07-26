// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — Weapon Camos HTTP Handlers
// ═════════════════════════════════════════════════════════════════════

package httpserver

import (
	"encoding/json"
	"net/http"

	"frontline/server/internal/game"
)

// ─── GET /camos — List all camo definitions ───────────────────────

func (s *Server) handleCamoList(w http.ResponseWriter, r *http.Request, p *Player) {
	defs, err := game.LoadAllCamoDefs(r.Context(), s.pool)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to load camo definitions"})
		return
	}

	// Optional weapon_id filter
	weaponID := r.URL.Query().Get("weapon_id")
	if weaponID != "" {
		filtered := make([]game.CamoDef, 0, len(defs))
		for _, d := range defs {
			if d.WeaponID == "*" || d.WeaponID == weaponID {
				filtered = append(filtered, d)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"camos": filtered})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"camos": defs})
}

// ─── GET /camos/progress — Get player's camo progress ────────────

func (s *Server) handleCamoProgress(w http.ResponseWriter, r *http.Request, p *Player) {
	progress, err := game.GetPlayerCamoProgress(r.Context(), s.pool, p.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to load camo progress"})
		return
	}

	equipped, err := game.GetPlayerEquippedCamos(r.Context(), s.pool, p.ID)
	if err != nil {
		equipped = []game.PlayerEquippedCamo{}
	}

	recentUnlocks, err := game.GetRecentCamoUnlocks(r.Context(), s.pool, p.ID, 10)
	if err != nil {
		recentUnlocks = []game.PlayerCamoProgress{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"progress":       progress,
		"equipped":       equipped,
		"recent_unlocks": recentUnlocks,
	})
}

// ─── POST /camos/equip — Equip a camo on a weapon ────────────────

func (s *Server) handleCamoEquip(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		WeaponID string `json:"weapon_id"`
		CamoID   string `json:"camo_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if req.WeaponID == "" || req.CamoID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "weapon_id and camo_id are required"})
		return
	}

	if err := game.EquipCamo(r.Context(), s.pool, p.ID, req.WeaponID, req.CamoID); err != nil {
		errStr := err.Error()
		status := http.StatusBadRequest
		if len(errStr) >= 14 && errStr[:14] == "camo not found" {
			status = http.StatusNotFound
		} else if len(errStr) >= 17 && errStr[:17] == "camo not unlocked" {
			status = http.StatusForbidden
		}
		writeJSON(w, status, map[string]string{"error": errStr})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "equipped", "weapon_id": req.WeaponID, "camo_id": req.CamoID})
}

// ─── GET /camos/weapon?weapon_id=X — Camos available for a specific weapon ──

func (s *Server) handleCamoWeapon(w http.ResponseWriter, r *http.Request, p *Player) {
	weaponID := r.URL.Query().Get("weapon_id")
	if weaponID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "weapon_id query param required"})
		return
	}

	defs, err := game.LoadAllCamoDefs(r.Context(), s.pool)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to load camo definitions"})
		return
	}

	progress, err := game.GetPlayerCamoProgress(r.Context(), s.pool, p.ID)
	if err != nil {
		progress = make(map[string]*game.PlayerCamoProgress)
	}

	equipped, err := game.GetEquippedCamoForWeapon(r.Context(), s.pool, p.ID, weaponID)
	if err != nil {
		equipped = nil
	}

	// Filter camos available for this weapon
	type CamoWithProgress struct {
		game.CamoDef
		Progress *game.PlayerCamoProgress `json:"progress,omitempty"`
		Equipped bool                     `json:"equipped"`
	}

	result := make([]CamoWithProgress, 0, len(defs))
	for _, d := range defs {
		if d.WeaponID == "*" || d.WeaponID == weaponID {
			cp := CamoWithProgress{CamoDef: d}
			if p, ok := progress[d.ID]; ok {
				cp.Progress = p
			}
			if equipped != nil && equipped.CamoID == d.ID {
				cp.Equipped = true
			}
			result = append(result, cp)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"weapon_id": weaponID,
		"camos":     result,
	})
}

// ─── POST /camos/progress/increment — Process a camo event from combat ──

func (s *Server) handleCamoProgressIncrement(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		WeaponID string `json:"weapon_id"`
		Type     string `json:"type"`
		Count    int    `json:"count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if req.Type == "" || req.Count <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "type and positive count required"})
		return
	}

	unlocks, err := game.ProcessCamoEvent(r.Context(), s.pool, game.CamoEvent{
		PlayerID: p.ID,
		WeaponID: req.WeaponID,
		Type:     req.Type,
		Count:    req.Count,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to process camo event"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":      "processed",
		"new_unlocks": unlocks,
	})
}
