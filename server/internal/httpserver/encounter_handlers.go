package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"frontline/server/internal/game"
)

// ─── Request Types ──────────────────────────────────────────────────

type spawnEncounterReq struct {
	SessionID       int64  `json:"session_id"`
	EncounterPreset string `json:"encounter_preset"`
}

// ═════════════════════════════════════════════════════════════════════
// POST /encounters/spawn — Trigger a PvE encounter from a preset
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleEncounterSpawn(w http.ResponseWriter, r *http.Request, p *Player) {
	var req spawnEncounterReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	session := s.sessionMgr.GetSession(req.SessionID)
	if session == nil {
		errorJSON(w, http.StatusNotFound, "session not found")
		return
	}

	enc, err := s.bm.SpawnEncounter(session, req.EncounterPreset)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to spawn encounter: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"encounter": enc,
		"message":   "Encounter spawned successfully",
	})
}

// ═════════════════════════════════════════════════════════════════════
// GET /encounters/state — Get current encounter phase and enemy states
// Uses session.GetEncounterStates() which safely acquires the read lock.
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleEncounterState(w http.ResponseWriter, r *http.Request, p *Player) {
	sessionIDStr := r.URL.Query().Get("session_id")
	if sessionIDStr == "" {
		errorJSON(w, http.StatusBadRequest, "session_id query parameter required")
		return
	}

	sessionID, err := strconv.ParseInt(sessionIDStr, 10, 64)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid session_id")
		return
	}

	session := s.sessionMgr.GetSession(sessionID)
	if session == nil {
		errorJSON(w, http.StatusNotFound, "session not found")
		return
	}

	// GetEncounterStates() acquires the read lock internally and returns
	// a safe snapshot with Phase, PhaseLabel, PhaseDialogue, and Enemies.
	rawStates := session.GetEncounterStates()

	type EncounterView struct {		ID          int64               `json:"id"`
		Phase       string              `json:"phase"`
		PhaseLabel  string              `json:"phase_label,omitempty"`
		Dialogue    string              `json:"dialogue,omitempty"`
		AlarmRaised bool                `json:"alarm_raised"`
		Enemies     []game.EnemySummary `json:"enemies"`
	}

	var views []EncounterView
	for _, es := range rawStates {
		v := EncounterView{
			ID:          es.ID,
			Phase:       string(es.Phase),
			PhaseLabel:  es.PhaseLabel,
			Dialogue:    es.PhaseDialogue,
			AlarmRaised: es.AlarmRaised,
		}
		// Build enemy summaries
		for _, e := range es.Enemies {
			v.Enemies = append(v.Enemies, game.EnemySummary{
				ID:        e.ID,
				Type:      e.Type,
				Name:      e.Name,
				Health:    e.Health,
				MaxHealth: e.MaxHealth,
				Alive:     e.Alive,
				Phase:     e.Phase,
			})
		}
		views = append(views, v)
	}

	if views == nil {
		views = []EncounterView{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"encounters": views,
		"count":      len(views),
		"session_id": sessionID,
		"status":     session.Status,
	})
}
