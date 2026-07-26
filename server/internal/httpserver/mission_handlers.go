package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"

	"frontline/server/internal/game"
)

// ─── Request Types ──────────────────────────────────────────────────

type claimMissionReq struct {
	MissionID string `json:"mission_id"`
}

type activateKSReq struct {
	SessionID int64   `json:"session_id"`
	StreakID  string  `json:"streak_id"`
	TargetX   float64 `json:"target_x"`
	TargetY   float64 `json:"target_y"`
}

// ═════════════════════════════════════════════════════════════════════
// MISSIONS — List, claim, and refresh daily/weekly challenges
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleMissionsList(w http.ResponseWriter, r *http.Request, p *Player) {
	missions, err := game.GetPlayerMissions(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}

	if len(missions) == 0 {
		daily, err := game.AssignDailyMissions(r.Context(), s.pool, p.ID)
		if err != nil {
			errorJSON(w, http.StatusInternalServerError, "internal error")
			return
		}
		weekly, err := game.AssignWeeklyMissions(r.Context(), s.pool, p.ID)
		if err != nil {
			errorJSON(w, http.StatusInternalServerError, "internal error")
			return
		}
		missions = append(daily, weekly...)
	}

	var dailyM, weeklyM []game.PlayerMission
	for _, m := range missions {
		if m.Definition != nil && m.Definition.Type == "weekly" {
			weeklyM = append(weeklyM, m)
		} else {
			dailyM = append(dailyM, m)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"daily":  dailyM,
		"weekly": weeklyM,
	})
}

func (s *Server) handleMissionsClaim(w http.ResponseWriter, r *http.Request, p *Player) {
	var req claimMissionReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.MissionID == "" || len(req.MissionID) > 64 {
		errorJSON(w, http.StatusUnprocessableEntity, "mission_id required")
		return
	}

	reward, err := game.ClaimMissionReward(r.Context(), s.pool, p.ID, req.MissionID)
	switch {
	case errors.Is(err, game.ErrMissionNotCompleted):
		errorJSON(w, http.StatusConflict, "mission not completed")
		return
	case errors.Is(err, game.ErrMissionAlreadyClaimed):
		errorJSON(w, http.StatusConflict, "mission already claimed")
		return
	case err != nil:
		errorJSON(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	newLevel, newXP := p.Level, p.XP
	if reward.XP > 0 {
		newLevel, newXP = game.ApplyXP(p.Level, p.XP, reward.XP)
		if err := s.awardXP(r, p.ID, newLevel, newXP, "mission_complete", reward.XP); err != nil {
			errorJSON(w, http.StatusInternalServerError, "internal error")
			return
		}
	}

	// Push wallet update for coin rewards
	coinsDelta := int64(reward.Credits)
	if reward.Credits > 0 {
		wallet, err := game.GetWallet(r.Context(), s.pool, p.ID)
		if err == nil {
			reward.Credits = int(wallet.Coins) // still overwrites for the client response
		}
	}

	// Push wallet update via WebSocket if coins were awarded
	if coinsDelta > 0 {
		s.pushWalletUpdate(r.Context(), p.ID, "mission_complete", coinsDelta, 0)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"reward": reward,
		"player": map[string]any{"level": newLevel, "xp": newXP},
	})
}

func (s *Server) handleMissionsRefresh(w http.ResponseWriter, r *http.Request, p *Player) {
	_, _ = s.pool.Exec(r.Context(),
		`DELETE FROM player_missions WHERE player_id = $1 AND claimed = FALSE`, p.ID)

	daily, err := game.AssignDailyMissions(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	weekly, err := game.AssignWeeklyMissions(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"daily":   daily,
		"weekly":  weekly,
		"message": "Missions refreshed!",
	})
}

// ═════════════════════════════════════════════════════════════════════
// KILLSTREAKS — List and activate scorestreak rewards
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleKillstreaksList(w http.ResponseWriter, r *http.Request, p *Player) {
	var available []game.KillstreakDef
	for _, k := range game.KillstreakPresets {
		if k.MinLevel <= p.Level {
			available = append(available, k)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"killstreaks": available})
}

func (s *Server) handleKillstreakActivate(w http.ResponseWriter, r *http.Request, p *Player) {
	var req activateKSReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.SessionID <= 0 || req.StreakID == "" || len(req.StreakID) > 64 {
		errorJSON(w, http.StatusUnprocessableEntity, "session_id and streak_id required")
		return
	}

	session := s.sessionMgr.GetSession(req.SessionID)
	if session == nil {
		errorJSON(w, http.StatusNotFound, "session not found")
		return
	}

	effect, err := game.ActivateKillstreak(session, p.ID, req.StreakID, [2]float64{req.TargetX, req.TargetY})
	if err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"effect":    effect,
		"streak_id": req.StreakID,
		"activated": true,
	})
}
