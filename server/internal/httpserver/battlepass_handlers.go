package httpserver

import (
	"encoding/json"
	"net/http"

	"frontline/server/internal/game"
)

// ─── Request Types ──────────────────────────────────────────────────

type claimBPTierReq struct {
	Tier int `json:"tier"`
}

// ═════════════════════════════════════════════════════════════════════
// BATTLE PASS — Status and tier reward claiming
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleBattlePassStatus(w http.ResponseWriter, r *http.Request, p *Player) {
	bp, err := game.GetBattlePass(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, bp)
}

func (s *Server) handleBattlePassClaim(w http.ResponseWriter, r *http.Request, p *Player) {
	var req claimBPTierReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Tier < 1 || req.Tier > 100 {
		errorJSON(w, http.StatusUnprocessableEntity, "tier must be between 1 and 100")
		return
	}
	if err := game.ClaimBattlePassTier(r.Context(), s.pool, p.ID, req.Tier); err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "claimed"})
}

// ═════════════════════════════════════════════════════════════════════
// SERVICE RECORD & WAR CHRONICLE — Player stats and history
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleServiceRecord(w http.ResponseWriter, r *http.Request, p *Player) {
	record, err := game.GetServiceRecord(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, record)
}

func (s *Server) handleWarChronicle(w http.ResponseWriter, r *http.Request, p *Player) {
	entries, err := game.GetWarChronicle(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"chronicle": entries})
}

func (s *Server) handleMemorial(w http.ResponseWriter, r *http.Request, p *Player) {
	memorial := game.GetMemorial()
	writeJSON(w, http.StatusOK, map[string]any{"fallen": memorial})
}

func (s *Server) handleCommendations(w http.ResponseWriter, r *http.Request, p *Player) {
	allCommendations := game.Commendations

	earned, err := game.GetPlayerCommendations(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}

	type CommendationWithStatus struct {
		game.Commendation
		Earned bool `json:"earned"`
	}

	var result []CommendationWithStatus
	earnedMap := make(map[string]bool)
	for _, e := range earned {
		earnedMap[e.ID] = true
	}
	for _, c := range allCommendations {
		result = append(result, CommendationWithStatus{
			Commendation: c,
			Earned:       earnedMap[c.ID],
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"commendations": result,
		"earned_count":  len(earned),
		"total_count":   len(allCommendations),
	})
}
