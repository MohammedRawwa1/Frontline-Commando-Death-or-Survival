package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"frontline/server/internal/game"
)

// ─── Request Types ──────────────────────────────────────────────────

type recordRankedMatchReq struct {
	Result     string `json:"result"` // win, loss, draw
	Kills      int    `json:"kills"`
	Deaths     int    `json:"deaths"`
	Assists    int    `json:"assists"`
	OpponentSR int    `json:"opponent_sr"`
}

// ═════════════════════════════════════════════════════════════════════
// RANKED STATUS — Current SR, tier, placement progress, win/loss record
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleRankedStatus(w http.ResponseWriter, r *http.Request, p *Player) {
	pr, err := game.GetPlayerRanked(r.Context(), s.pool, p.ID)
	if err != nil {
		// No active season or not enrolled
		tier, div := game.GetSRTier(1000)
		writeJSON(w, http.StatusOK, map[string]any{
			"enrolled": false,
			"sr":       1000,
			"tier":     string(tier),
			"division": div,
			"message":  "No active ranked season or player not enrolled",
		})
		return
	}

	placement := game.GetPlacementStatus(pr)
	winChange, lossChange := game.GetEstimatedSRChange(pr.SR, 1500, placement["complete"].(bool) == false, pr.WinStreak)

	writeJSON(w, http.StatusOK, map[string]any{
		"enrolled":               true,
		"sr":                     pr.SR,
		"peak_sr":                pr.PeakSR,
		"tier":                   string(pr.Tier),
		"division":               pr.Division,
		"matches_played":         pr.MatchesPlayed,
		"wins":                   pr.Wins,
		"losses":                 pr.Losses,
		"win_streak":             pr.WinStreak,
		"placement":              placement,
		"estimated_sr_gain":      winChange,
		"estimated_sr_loss":      lossChange,
		"tier_label":             game.GetTierLabel(pr.Tier, pr.Division),
		"peak_tier_label":        game.GetTierLabel(pr.Tier, pr.Division),
		"next_tier_sr":           getNextTierSR(pr.SR),
		"sr_to_next_tier":        getSRToNextTier(pr.SR),
	})
}

// ═════════════════════════════════════════════════════════════════════
// RANKED LEADERBOARD — Top players by SR
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleRankedLeaderboard(w http.ResponseWriter, r *http.Request, p *Player) {
	limitStr := r.URL.Query().Get("limit")
	limit := 100
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 500 {
		limit = l
	}

	aroundMe := r.URL.Query().Get("around_me") == "true"

	var entries []game.RankedLeaderboardEntry
	var err error

	if aroundMe {
		entries, err = game.GetRankedLeaderboardAroundPlayer(r.Context(), s.pool, p.ID, 5)
		if errors.Is(err, game.ErrNotEnrolled) {
			// Player not enrolled — fall back to global leaderboard
			entries, err = game.GetRankedLeaderboard(r.Context(), s.pool, limit)
		}
	} else {
		entries, err = game.GetRankedLeaderboard(r.Context(), s.pool, limit)
	}

	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load leaderboard")
		return
	}

	if entries == nil {
		entries = []game.RankedLeaderboardEntry{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"entries": entries,
		"count":   len(entries),
	})
}

// ═════════════════════════════════════════════════════════════════════
// RANKED MATCH HISTORY — Last N matches with SR changes
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleRankedHistory(w http.ResponseWriter, r *http.Request, p *Player) {
	limitStr := r.URL.Query().Get("limit")
	limit := 20
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
		limit = l
	}

	history, err := game.GetRankedMatchHistory(r.Context(), s.pool, p.ID, limit)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load match history")
		return
	}

	if history == nil {
		history = []game.RankedMatchHistoryEntry{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"history": history,
		"count":   len(history),
	})
}

// ═════════════════════════════════════════════════════════════════════
// RANKED REWARDS — Seasonal reward track for current season
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleRankedRewards(w http.ResponseWriter, r *http.Request, p *Player) {
	rewards, err := game.GetSeasonalRewards(r.Context(), s.pool)
	if err != nil {
		// Return default rewards if no active season
		rewards = game.GetDefaultRewards()
	}

	pr, _ := game.GetPlayerRanked(r.Context(), s.pool, p.ID)

	type RewardWithStatus struct {
		*game.SeasonalReward
		Achieved bool `json:"achieved"`
		Current  bool `json:"current"`
	}

	var result []RewardWithStatus
	bestTierIdx := 0
	if pr != nil {
		bestTierIdx = game.TierIndex(pr.Tier)
	}

	for _, rw := range rewards {
		tierIdx := game.TierIndex(rw.Tier)
		result = append(result, RewardWithStatus{
			SeasonalReward: rw,
			Achieved:       tierIdx <= bestTierIdx,
			Current:        tierIdx == bestTierIdx,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"rewards": result,
		"count":   len(result),
	})
}

// ═════════════════════════════════════════════════════════════════════
// RANKED SEASONS — Season history for the player
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleRankedSeasonHistory(w http.ResponseWriter, r *http.Request, p *Player) {
	history, err := game.GetPlayerSeasonHistory(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load season history")
		return
	}

	if history == nil {
		history = []game.PlayerSeasonSummary{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"seasons": history,
		"count":   len(history),
	})
}

// ═════════════════════════════════════════════════════════════════════
// RANKED TIER BREAKDOWN — Top players by tier
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleRankedTierBreakdown(w http.ResponseWriter, r *http.Request, p *Player) {
	breakdown, err := game.GetTopPlayersByTier(r.Context(), s.pool)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load tier breakdown")
		return
	}

	if breakdown == nil {
		breakdown = make(map[string][]game.RankedLeaderboardEntry)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"breakdown": breakdown,
	})
}

// ═════════════════════════════════════════════════════════════════════
// RECORD RANKED MATCH — Submit a ranked match result
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleRankedMatch(w http.ResponseWriter, r *http.Request, p *Player) {
	var req recordRankedMatchReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	if req.Result != "win" && req.Result != "loss" && req.Result != "draw" {
		errorJSON(w, http.StatusUnprocessableEntity, "result must be win, loss, or draw")
		return
	}

	if req.Kills < 0 || req.Deaths < 0 || req.Assists < 0 {
		errorJSON(w, http.StatusUnprocessableEntity, "stats cannot be negative")
		return
	}

	if req.OpponentSR <= 0 {
		req.OpponentSR = 1500
	}

	result, err := game.RecordRankedMatch(r.Context(), s.pool, p.ID, req.Result, req.Kills, req.Deaths, req.Assists, req.OpponentSR)
	if err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"result": result,
	})
}

// ═════════════════════════════════════════════════════════════════════
// HELPERS
// ═════════════════════════════════════════════════════════════════════

// getNextTierSR returns the SR threshold for the next tier/division.
func getNextTierSR(sr int) int {
	thresholds := []int{1000, 1500, 2000, 2500, 3000, 3500, 4000, 4500, 5000}
	for _, t := range thresholds {
		if sr < t {
			return t
		}
	}
	return 5500
}

// getSRToNextTier returns the SR needed to reach the next tier.
func getSRToNextTier(sr int) int {
	next := getNextTierSR(sr)
	if next <= sr {
		return 0
	}
	return next - sr
}
