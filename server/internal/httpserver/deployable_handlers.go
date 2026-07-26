package httpserver

import (
	"net/http"
)

// ═════════════════════════════════════════════════════════════════════
// DEPLOYABLE EQUIPMENT — List active deployables in session
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleDeployablesList(w http.ResponseWriter, r *http.Request, p *Player) {
	if s.sessionMgr == nil || s.dm == nil {
		errorJSON(w, http.StatusServiceUnavailable, "deployable system not available")
		return
	}

	// Find the player's active session
	session := s.sessionMgr.FindPlayerCampaignSession(p.ID)
	if session == nil {
		// No active session — return empty
		writeJSON(w, http.StatusOK, map[string]any{
			"deployables": []any{},
		})
		return
	}

	// Get all active deployables
	deployables := s.dm.GetDeployableStates()

	writeJSON(w, http.StatusOK, map[string]any{
		"deployables": deployables,
	})
}

// ═════════════════════════════════════════════════════════════════════
// TACTICAL STATE — Active zones, barrels, breaching charges
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleTacticalState(w http.ResponseWriter, r *http.Request, p *Player) {
	if s.tm == nil {
		errorJSON(w, http.StatusServiceUnavailable, "tactical system not available")
		return
	}

	zones, barrels, charges := s.tm.GetTacticalSummaries()

	// Only include deployables owned by this player's session
	session := s.sessionMgr.FindPlayerCampaignSession(p.ID)
	if session == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"zones":   zones,
			"barrels": barrels,
			"charges": charges,
		})
		return
	}

	_ = session // session reference for future filtering

	writeJSON(w, http.StatusOK, map[string]any{
		"zones":   zones,
		"barrels": barrels,
		"charges": charges,
	})
}
