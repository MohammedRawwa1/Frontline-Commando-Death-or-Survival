package httpserver

import (
	"encoding/json"
	"net/http"

	"frontline/server/internal/game"
)

// ─── Request Types ──────────────────────────────────────────────────

type buyCrateReq struct {
	CrateID string `json:"crate_id"`
}

type openCrateReq struct {
	CrateID string `json:"crate_id"`
}

// ═════════════════════════════════════════════════════════════════════
// CRATES / LOOTBOXES — List, purchase, open, and history with pity
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleCratesList(w http.ResponseWriter, r *http.Request, p *Player) {
	crates, err := game.LoadAllCrateDefs(r.Context(), s.pool)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"crates": crates})
}

func (s *Server) handleCrateBuy(w http.ResponseWriter, r *http.Request, p *Player) {
	var req buyCrateReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.CrateID == "" || len(req.CrateID) > 64 {
		errorJSON(w, http.StatusUnprocessableEntity, "crate_id required")
		return
	}

	result, err := game.PurchaseAndOpenCrate(r.Context(), s.pool, p.ID, req.CrateID)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]any{"result": result})
	case err == game.ErrCrateInactive:
		errorJSON(w, http.StatusNotFound, "crate not available")
	case err == game.ErrCrateNotAffordable:
		errorJSON(w, http.StatusUnprocessableEntity, "insufficient credits")
	case err == game.ErrItemNotFound:
		errorJSON(w, http.StatusNotFound, "crate not found")
	default:
		errorJSON(w, http.StatusUnprocessableEntity, err.Error())
	}
}

func (s *Server) handleCrateOpen(w http.ResponseWriter, r *http.Request, p *Player) {
	var req openCrateReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.CrateID == "" || len(req.CrateID) > 64 {
		errorJSON(w, http.StatusUnprocessableEntity, "crate_id required")
		return
	}

	result, err := game.OpenCrate(r.Context(), s.pool, p.ID, req.CrateID)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]any{"result": result})
	case err == game.ErrCrateInactive:
		errorJSON(w, http.StatusNotFound, "crate not available")
	case err == game.ErrItemNotFound:
		errorJSON(w, http.StatusNotFound, "crate not found")
	case err == game.ErrCrateItemPoolEmpty:
		errorJSON(w, http.StatusInternalServerError, "crate has no items")
	default:
		errorJSON(w, http.StatusUnprocessableEntity, err.Error())
	}
}

func (s *Server) handleCrateHistory(w http.ResponseWriter, r *http.Request, p *Player) {
	history, err := game.GetCrateOpenHistory(r.Context(), s.pool, p.ID, 50)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}

	pityMap := make(map[string]*game.PlayerPity)
	pityRows, err := s.pool.Query(r.Context(), `
		SELECT crate_id, opens_since_rare, opens_since_epic, opens_since_legendary
		FROM player_crate_pity WHERE player_id = $1`, p.ID)
	if err == nil {
		defer pityRows.Close()
		for pityRows.Next() {
			var ps game.PlayerPity
			if err := pityRows.Scan(&ps.CrateID, &ps.OpensSinceRare, &ps.OpensSinceEpic, &ps.OpensSinceLegendary); err == nil {
				ps.PlayerID = p.ID
				pityMap[ps.CrateID] = &ps
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"history": history,
		"pity":    pityMap,
	})
}
