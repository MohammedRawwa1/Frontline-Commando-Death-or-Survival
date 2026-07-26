package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"

	"frontline/server/internal/game"
	"frontline/server/internal/story"
)

type storyChoiceReq struct {
	ChoiceID string `json:"choice_id"`
}

type storyRestartReq struct {
	Difficulty string `json:"difficulty"`
}

func (s *Server) handleStoryState(w http.ResponseWriter, r *http.Request, p *Player) {
	st, err := story.LoadOrStart(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}

	resp := storyView(st, p.Level)
	combatActive := false

	// If the current node has an encounter, ensure a session exists
	node := story.Nodes[st.NodeID]
	if node.EncounterPreset != "" && !st.Ended {
		session := s.sessionMgr.FindPlayerCampaignSession(p.ID)
		if session == nil {
			// Create a new campaign encounter session
			session = s.sessionMgr.CreateSession(game.SessionPVE, campaignMapID(st.NodeID), 4, 2)
			if joinErr := s.sessionMgr.JoinSession(session.ID, p.ID, p.Username); joinErr == nil {
				if startErr := s.sessionMgr.StartSession(session.ID); startErr == nil {
					enc, spawnErr := s.bm.SpawnEncounter(session, node.EncounterPreset)
					if spawnErr == nil {
						enc.PhaseDialogue = node.PhaseDialogue // store for real-time polling
						resp["encounter"] = map[string]any{
							"session_id":   session.ID,
							"encounter_id": enc.ID,
							"preset":       node.EncounterPreset,
							"phase_label":  enc.GetPhaseLabel(),
							"dialogue":     enc.GetPhaseDialogue(),
						}
						combatActive = true
					}
				}
			}
		} else {
			// Session already exists — return its state
			encResolved := session.EncountersResolved()
			encStates := session.GetEncounterStates()
			for _, enc := range encStates {
				resp["encounter"] = map[string]any{
					"session_id":   session.ID,
					"encounter_id": enc.ID,
					"preset":       node.EncounterPreset,
					"phase_label":  enc.PhaseLabel,
					"dialogue":     enc.PhaseDialogue,
				}
				break
			}
			combatActive = !encResolved
		}

		resp["combat_active"] = combatActive

		// Unlock choices if the encounter is resolved (or no encounters spawned)
		if !combatActive {
			if choicesRaw, ok := resp["choices"].([]map[string]any); ok {
				for i := range choicesRaw {
					choicesRaw[i]["locked"] = false
				}
			}
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleStoryChoice(w http.ResponseWriter, r *http.Request, p *Player) {
	var req storyChoiceReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.ChoiceID == "" || len(req.ChoiceID) > 64 {
		errorJSON(w, http.StatusUnprocessableEntity, "validation failed")
		return
	}

	// Check if current node has an active encounter that must be resolved first
	st, err := story.LoadOrStart(r.Context(), s.pool, p.ID)
	if err == nil {
		currentNode := story.Nodes[st.NodeID]
		if currentNode.EncounterPreset != "" && !st.Ended {
			campSession := s.sessionMgr.FindPlayerCampaignSession(p.ID)
			if campSession != nil && !s.sessionMgr.IsCampaignEncounterResolved(campSession.ID) {
				// Encounters still active — choices are locked
				errorJSON(w, http.StatusConflict, "combat encounter not resolved — eliminate all hostiles first")
				return
			}
		}
	}

	out, err := story.Advance(r.Context(), s.pool, p.ID, p.Level, req.ChoiceID)
	switch {
	case errors.Is(err, story.ErrEnded):
		errorJSON(w, http.StatusConflict, "campaign ended - restart to play again")
		return
	case errors.Is(err, story.ErrChoiceUnavailable):
		errorJSON(w, http.StatusUnprocessableEntity, "choice unavailable")
		return
	case err != nil:
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}

	newLevel, newXP := p.Level, p.XP
	if out.XPAwarded > 0 {
		newLevel, newXP = game.ApplyXP(p.Level, p.XP, out.XPAwarded)
		if err := s.awardXP(r, p.ID, newLevel, newXP, "mission_complete", out.XPAwarded); err != nil {
			errorJSON(w, http.StatusInternalServerError, "internal error")
			return
		}
	}

	// Build response
	resp := map[string]any{
		"events":     out.Events,
		"xp_awarded": out.XPAwarded,
		"timed_out":  out.TimedOut,
		"player":     map[string]any{"level": newLevel, "xp": newXP},
		"state":      storyView(out.State, newLevel),
	}

	// If the new node has a combat encounter, create or reuse a PvE session
	if out.EncounterPreset != "" {
		session := s.sessionMgr.FindPlayerCampaignSession(p.ID)
		if session == nil {
			session = s.sessionMgr.CreateSession(game.SessionPVE, campaignMapID(out.State.NodeID), 4, 2)
		}
		if s.sessionMgr.GetSession(session.ID) != nil {
			_ = s.sessionMgr.JoinSession(session.ID, p.ID, p.Username)
			if session.Status == game.SessionPending {
				_ = s.sessionMgr.StartSession(session.ID)
			}
			// Only spawn encounter if not already present
			if !session.HasEncounters() {
				enc, spawnErr := s.bm.SpawnEncounter(session, out.EncounterPreset)
				if spawnErr == nil {
					enc.PhaseDialogue = out.PhaseDialogue // store for real-time polling
					resp["encounter"] = map[string]any{
						"session_id":   session.ID,
						"encounter_id": enc.ID,
						"preset":       out.EncounterPreset,
						"phase_label":  enc.GetPhaseLabel(),
						"dialogue":     enc.GetPhaseDialogue(),
					}
					resp["combat_active"] = true
				}
			} else {
				// Return existing encounter state
				encStates := session.GetEncounterStates()
				for _, enc := range encStates {
				resp["encounter"] = map[string]any{
					"session_id":   session.ID,
					"encounter_id": enc.ID,
					"preset":       out.EncounterPreset,
					"phase_label":  enc.PhaseLabel,
					"dialogue":     enc.PhaseDialogue,
				}
				break
			}
			resp["combat_active"] = !session.EncountersResolved()
			}
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleStoryRestart(w http.ResponseWriter, r *http.Request, p *Player) {
	var req storyRestartReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	st, err := story.Restart(r.Context(), s.pool, p.ID, req.Difficulty)
	if errors.Is(err, story.ErrBadDifficulty) {
		errorJSON(w, http.StatusUnprocessableEntity, "invalid difficulty")
		return
	}
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, storyView(st, p.Level))
}

// awardXP persists a server-granted XP award atomically.
func (s *Server) awardXP(r *http.Request, playerID int64, newLevel, newXP int, eventType string, awarded int) error {
	tx, err := s.pool.Begin(r.Context())
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(r.Context()) }()
	if _, err := tx.Exec(r.Context(),
		`UPDATE players SET level = $1, xp = $2 WHERE id = $3`, newLevel, newXP, playerID); err != nil {
		return err
	}
	if _, err := tx.Exec(r.Context(),
		`INSERT INTO progression_events (player_id, event_type, xp_awarded) VALUES ($1, $2, $3)`,
		playerID, eventType, awarded); err != nil {
		return err
	}
	return tx.Commit(r.Context())
}

func storyView(st story.State, playerLevel int) map[string]any {
	node := story.Nodes[st.NodeID]

	collected := func(id string) bool {
		for _, got := range st.Intel {
			if got == id {
				return true
			}
		}
		return false
	}

	choices := make([]map[string]any, 0, len(node.Choices))
	encounterPresent := node.EncounterPreset != ""
	for _, c := range node.Choices {
		if c.IntelID != "" && collected(c.IntelID) {
			continue
		}
		locked := playerLevel < c.MinLevel || len(st.Alive) < c.RequiresAliveCount
		if node.MinLevelOverride > 0 && playerLevel < node.MinLevelOverride {
			locked = true
		}
		if encounterPresent {
			locked = true // choices unlock when encounter is resolved
		}
		choices = append(choices, map[string]any{
			"id":        c.ID,
			"label":     c.Label,
			"locked":    locked,
			"min_level": c.MinLevel,
		})
	}

	result := map[string]any{
		"act":         node.Act,
		"title":       node.Title,
		"briefing":    node.Briefing,
		"timed_ms":    story.ScaledTimerMS(node, st.Difficulty),
		"choices":     choices,
		"squad":       st.Alive,
		"reputation":  st.Reputation,
		"intel":       len(st.Intel),
		"intel_total": story.TotalIntel,
		"difficulty":  st.Difficulty,
		"ended":       st.Ended,
		"ending":      st.Ending,
		"required_weapon":   node.RequiredWeapon,
		"recommended_weapons": node.RecommendedWeapons,
	}
	if encounterPresent {
		result["encounter_preset"] = node.EncounterPreset
		result["combat_required"] = true
	}
	return result
}

// ─── Weapon Requirements & Node List Handlers ─────────────────────

type weaponReq struct {
	Required     string   `json:"required"`
	Recommended []string `json:"recommended"`
}

func (s *Server) handleStoryWeaponReqs(w http.ResponseWriter, r *http.Request, p *Player) {
	nodeID := r.URL.Query().Get("node_id")
	if nodeID == "" {
		errorJSON(w, http.StatusBadRequest, "node_id required")
		return
	}
	required, recommended := story.GetNodeWeaponRequirements(nodeID)
	writeJSON(w, http.StatusOK, weaponReq{
		Required:     required,
		Recommended: recommended,
	})
}

func (s *Server) handleStoryNodeList(w http.ResponseWriter, r *http.Request, p *Player) {
	type nodeSummary struct {
		ID               string   `json:"id"`
		Act              string   `json:"act"`
		Title            string   `json:"title"`
		HasEncounter     bool     `json:"has_encounter"`
		RequiredWeapon   string   `json:"required_weapon,omitempty"`
		RecommendedCount int      `json:"recommended_count,omitempty"`
	}
	var summaries []nodeSummary
	for _, node := range story.Nodes {
		if node.ID == "" {
			continue
		}
		summaries = append(summaries, nodeSummary{
			ID:               node.ID,
			Act:              node.Act,
			Title:            node.Title,
			HasEncounter:     node.EncounterPreset != "",
			RequiredWeapon:   node.RequiredWeapon,
			RecommendedCount: len(node.RecommendedWeapons),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"nodes": summaries})
}

// ─── Story Progress Handler ──────────────────────────────────────

func (s *Server) handleStoryProgress(w http.ResponseWriter, r *http.Request, p *Player) {
	type visitedSummary struct {
		NodeID     string `json:"node_id"`
		ChoiceID   string `json:"choice_id,omitempty"`
		TimedOut   bool   `json:"timed_out"`
		Count      int    `json:"count"`
	}

	rows, err := s.pool.Query(r.Context(),
		`SELECT node_id, choice_id, timed_out, COUNT(*) as count
		 FROM story_log WHERE player_id = $1
		 GROUP BY node_id, choice_id, timed_out
		 ORDER BY MAX(created_at) DESC`,
		p.ID,
	)
	if err != nil {
		// story_log table may not exist yet — return empty
		writeJSON(w, http.StatusOK, map[string]any{"visited": []visitedSummary{}, "total_nodes": len(story.Nodes)})
		return
	}
	defer rows.Close()

	var visited []visitedSummary
	for rows.Next() {
		var v visitedSummary
		if err := rows.Scan(&v.NodeID, &v.ChoiceID, &v.TimedOut, &v.Count); err != nil {
			continue
		}
		visited = append(visited, v)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"visited":     visited,
		"total_nodes": len(story.Nodes),
	})
}

// campaignMapID returns the session map ID for a given campaign node.
func campaignMapID(nodeID string) string {
	// Extract act prefix for map assignment
	if len(nodeID) < 2 {
		return "crossfire"
	}
	actPrefix := nodeID[:2]
	switch actPrefix {
	case "a1":
		return "crossfire"
	case "a2":
		return "dust"
	case "a3":
		return "dust"
	case "a4":
		return "crossfire"
	case "a5":
		return "dust"
	case "a6":
		return "crossfire"
	case "a7":
		return "frost"
	case "a8":
		return "crossfire"
	case "a9":
		return "dust"
	case "a10":
		return "dust"
	default:
		return "crossfire"
	}
}

