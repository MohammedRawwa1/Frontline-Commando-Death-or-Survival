package httpserver

import (
	"net/http"

	"frontline/server/internal/game"
)

// ═════════════════════════════════════════════════════════════════════
// PRESTIGE — Prestige levels, rewards, and activation
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handlePrestigeGet(w http.ResponseWriter, r *http.Request, p *Player) {
	prestige, err := game.GetPlayerPrestige(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	rewards := game.PrestigeRewards
	writeJSON(w, http.StatusOK, map[string]any{
		"prestige": prestige,
		"rewards":  rewards,
	})
}

func (s *Server) handlePrestigeRewards(w http.ResponseWriter, r *http.Request, p *Player) {
	writeJSON(w, http.StatusOK, map[string]any{"rewards": game.PrestigeRewards})
}

func (s *Server) handlePrestigeActivate(w http.ResponseWriter, r *http.Request, p *Player) {
	result, err := game.PrestigePlayer(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"prestige": result,
		"message":  "Prestige activated! Level reset to 1 with permanent bonuses.",
	})
}

// ═════════════════════════════════════════════════════════════════════
// WEAPON MASTERY — Track and view weapon proficiency
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleMasteryWeapon(w http.ResponseWriter, r *http.Request, p *Player) {
	weaponID := r.URL.Query().Get("weapon_id")
	if weaponID == "" {
		errorJSON(w, http.StatusUnprocessableEntity, "weapon_id query param required")
		return
	}
	mastery, err := game.GetWeaponMastery(r.Context(), s.pool, p.ID, weaponID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, mastery)
}

func (s *Server) handleMasteryProgress(w http.ResponseWriter, r *http.Request, p *Player) {
	progress, err := game.GetMasteryProgress(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, progress)
}
