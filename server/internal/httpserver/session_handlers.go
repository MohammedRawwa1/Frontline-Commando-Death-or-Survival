package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"

	"frontline/server/internal/game"
)

// ─── Request Types ──────────────────────────────────────────────────

type createSessionReq struct {
	SessionType string `json:"session_type"`
	MapID       string `json:"map_id"`
}

type joinSessionReq struct {
	SessionID int64 `json:"session_id"`
}

// ═════════════════════════════════════════════════════════════════════
// GAME SESSIONS — Create and join PvP/PvE/Survival sessions
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleSessionCreate(w http.ResponseWriter, r *http.Request, p *Player) {
	var req createSessionReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.SessionType == "" {
		req.SessionType = "pvp"
	}
	if req.MapID == "" {
		req.MapID = "crossfire"
	}

	sType := game.SessionType(req.SessionType)
	if sType != game.SessionPVP && sType != game.SessionPVE && sType != game.SessionSurvival {
		errorJSON(w, http.StatusUnprocessableEntity, "invalid session type")
		return
	}

	session := s.sessionMgr.CreateSession(sType, req.MapID, 8, 2)
	if err := s.sessionMgr.JoinSession(session.ID, p.ID, p.Username); err != nil {
		errorJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"session_id": session.ID,
		"status":     session.Status,
		"type":       session.Type,
		"map_id":     session.MapID,
	})
}

func (s *Server) handleSessionJoin(w http.ResponseWriter, r *http.Request, p *Player) {
	var req joinSessionReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := s.sessionMgr.JoinSession(req.SessionID, p.ID, p.Username); err != nil {
		if errors.Is(err, game.ErrSessionFull) {
			errorJSON(w, http.StatusConflict, "session is full")
			return
		}
		errorJSON(w, http.StatusNotFound, "session not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"session_id": req.SessionID,
		"status":     "joined",
	})
}
