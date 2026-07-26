package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"frontline/server/internal/game"
)

// ─── Request Types ──────────────────────────────────────────────────

type attachAttachmentReq struct {
	WeaponInventoryID int64  `json:"weapon_inventory_id"`
	AttachmentID      string `json:"attachment_id"`
}

type detachAttachmentReq struct {
	WeaponInventoryID int64  `json:"weapon_inventory_id"`
	Slot              string `json:"slot"`
}

// ═════════════════════════════════════════════════════════════════════
// GUNSMITH / ATTACHMENTS — List, attach, detach weapon modifications
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleAttachmentsList(w http.ResponseWriter, r *http.Request, p *Player) {
	allAttachments := game.GetAllAttachments()

	grouped := map[string][]game.AttachmentDef{
		"optic":       game.GetAttachmentsBySlot(game.AttachOptic),
		"barrel":      game.GetAttachmentsBySlot(game.AttachBarrel),
		"underbarrel": game.GetAttachmentsBySlot(game.AttachUnderbarrel),
		"magazine":    game.GetAttachmentsBySlot(game.AttachMagazine),
		"perk":        game.GetAttachmentsBySlot(game.AttachPerk),
		"ammunition":  game.GetAttachmentsBySlot(game.AttachAmmunition),
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"grouped": grouped,
		"all":     allAttachments,
	})
}

func (s *Server) handleAttachmentsForWeapon(w http.ResponseWriter, r *http.Request, p *Player) {
	weaponInvIDStr := r.URL.Query().Get("weapon_inventory_id")
	if weaponInvIDStr == "" {
		errorJSON(w, http.StatusUnprocessableEntity, "weapon_inventory_id query param required")
		return
	}
	weaponInvID, err := strconv.ParseInt(weaponInvIDStr, 10, 64)
	if err != nil {
		errorJSON(w, http.StatusUnprocessableEntity, "invalid weapon_inventory_id")
		return
	}

	attachments, err := game.GetWeaponAttachments(r.Context(), s.pool, p.ID, weaponInvID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}

	modifiedWeapon, stats, err := game.ComputeWeaponWithAttachments(r.Context(), s.pool, p.ID, weaponInvID)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"attachments": attachments,
			"stats":       nil,
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"attachments":      attachments,
		"modified_weapon":  modifiedWeapon,
		"attachment_stats": stats,
	})
}

func (s *Server) handleAttachAttachment(w http.ResponseWriter, r *http.Request, p *Player) {
	var req attachAttachmentReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.WeaponInventoryID <= 0 || req.AttachmentID == "" {
		errorJSON(w, http.StatusUnprocessableEntity, "weapon_inventory_id and attachment_id required")
		return
	}
	if len(req.AttachmentID) > 64 {
		errorJSON(w, http.StatusUnprocessableEntity, "invalid attachment_id")
		return
	}

	err := game.AttachAttachment(r.Context(), s.pool, p.ID, req.WeaponInventoryID, req.AttachmentID)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]string{"status": "attached"})
	case err == game.ErrSlotFull:
		errorJSON(w, http.StatusConflict, "slot already occupied — detach first")
	case err == game.ErrSlotNotCompatible:
		errorJSON(w, http.StatusUnprocessableEntity, "attachment not compatible with this weapon")
	case err == game.ErrWeaponNotOwned:
		errorJSON(w, http.StatusNotFound, "weapon not found")
	case err == game.ErrAttachmentNotOwned:
		errorJSON(w, http.StatusUnprocessableEntity, "you don't own this attachment")
	default:
		errorJSON(w, http.StatusUnprocessableEntity, err.Error())
	}
}

func (s *Server) handleDetachAttachment(w http.ResponseWriter, r *http.Request, p *Player) {
	var req detachAttachmentReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.WeaponInventoryID <= 0 || req.Slot == "" {
		errorJSON(w, http.StatusUnprocessableEntity, "weapon_inventory_id and slot required")
		return
	}
	validSlots := map[string]bool{"optic": true, "barrel": true, "underbarrel": true, "magazine": true, "perk": true, "ammunition": true}
	if !validSlots[req.Slot] {
		errorJSON(w, http.StatusUnprocessableEntity, "invalid slot (optic, barrel, underbarrel, magazine, perk, ammunition)")
		return
	}

	if err := game.DetachAttachment(r.Context(), s.pool, p.ID, req.WeaponInventoryID, req.Slot); err != nil {
		errorJSON(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "detached"})
}

// ─── Attachment Tuning ────────────────────────────────────────────────

type tuneAttachmentReq struct {
	WeaponInventoryID int64   `json:"weapon_inventory_id"`
	AttachmentID      string  `json:"attachment_id"`
	TuningAdjustment  float64 `json:"tuning_adjustment"` // -100 to +100 range
}

func (s *Server) handleAttachmentsTune(w http.ResponseWriter, r *http.Request, p *Player) {
	var req tuneAttachmentReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.WeaponInventoryID <= 0 || req.AttachmentID == "" {
		errorJSON(w, http.StatusUnprocessableEntity, "weapon_inventory_id and attachment_id required")
		return
	}
	if req.TuningAdjustment < -100 || req.TuningAdjustment > 100 {
		errorJSON(w, http.StatusUnprocessableEntity, "tuning_adjustment must be between -100 and +100")
		return
	}

	result, err := game.TuneAttachment(r.Context(), s.pool, p.ID, req.WeaponInventoryID, req.AttachmentID, req.TuningAdjustment)
	if err != nil {
		errorJSON(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "tuned",
		"result":  result,
	})
}
