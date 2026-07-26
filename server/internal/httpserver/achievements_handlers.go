// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — ACHIEVEMENTS + DAILY LOGIN + CLAN WARS HANDLERS
// ═════════════════════════════════════════════════════════════════════

package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"frontline/server/internal/game"
)

// decodeBody is a helper to decode JSON request bodies with size limits.
func decodeBody(w http.ResponseWriter, r *http.Request, v any) error {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(v)
}

// ═════════════════════════════════════════════════════════════════════
// ACHIEVEMENTS
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleAchievementsList(w http.ResponseWriter, r *http.Request, _ *Player) {
	catStr := r.URL.Query().Get("category")
	if catStr != "" {
		cat := game.AchievementCategory(catStr)
		achievements := game.GetAchievementsByCategory(cat)
		writeJSON(w, http.StatusOK, map[string]any{
			"achievements": achievements,
			"category":     catStr,
			"count":        len(achievements),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"achievements": game.AllAchievements,
		"total":        len(game.AllAchievements),
		"summary":      game.GetAchievementSummary(),
	})
}

func (s *Server) handleAchievementsMyProgress(w http.ResponseWriter, r *http.Request, p *Player) {
	achievements, err := game.GetPlayerAchievements(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load achievements")
		return
	}
	stats, err := game.GetAchievementStats(r.Context(), s.pool, p.ID)
	if err != nil {
		stats = map[string]any{}
	}
	titles, _ := game.GetPlayerTitles(r.Context(), s.pool, p.ID)
	if titles == nil {
		titles = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"achievements": achievements,
		"stats":        stats,
		"titles":       titles,
	})
}

func (s *Server) handleAchievementsSummary(w http.ResponseWriter, _ *http.Request, _ *Player) {
	writeJSON(w, http.StatusOK, map[string]any{
		"summary": game.GetAchievementSummary(),
		"count":   len(game.AllAchievements),
	})
}

// ═════════════════════════════════════════════════════════════════════
// DAILY LOGIN CALENDAR
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleDailyLoginStatus(w http.ResponseWriter, r *http.Request, p *Player) {
	status, err := game.GetCalendarStatus(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load calendar status")
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (s *Server) handleDailyLoginClaim(w http.ResponseWriter, r *http.Request, p *Player) {
	canClaim, err := game.CanClaimDailyReward(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to check claim status")
		return
	}
	if !canClaim {
		errorJSON(w, http.StatusConflict, "daily reward already claimed today")
		return
	}

	baseReward, premiumReward, err := game.ClaimDailyLoginReward(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Push wallet update
	if baseReward != nil {
		s.pushWalletUpdate(r.Context(), p.ID, "daily_login",
			baseReward.Coins+(premiumReward.Coins),
			baseReward.Diamonds+(premiumReward.Diamonds))
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"claimed":        true,
		"base_reward":    baseReward,
		"premium_reward": premiumReward,
		"message":        "Daily reward claimed! Come back tomorrow for more.",
	})
}

func (s *Server) handleDailyLoginStreak(w http.ResponseWriter, r *http.Request, p *Player) {
	state, err := game.GetPlayerLoginState(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load streak data")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"current_streak":     state.CurrentStreak,
		"best_streak":        state.BestStreak,
		"total_logins":       state.TotalLogins,
		"calendar_day":       state.CalendarDay,
		"streak_multiplier":  game.GetStreakMultiplier(state.CurrentStreak),
	})
}

// ═════════════════════════════════════════════════════════════════════
// CLAN WARS V2
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleClanWarFindOpponent(w http.ResponseWriter, r *http.Request, p *Player) {
	clan, err := game.GetPlayerClan(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "you are not in a clan")
		return
	}
	if clan.Level < game.MinClanLevelForWar {
		errorJSON(w, http.StatusBadRequest, "clan must be at least level 2 to participate in wars")
		return
	}

	opponent, err := game.FindWarOpponent(r.Context(), s.pool, clan.ID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"opponent":   opponent,
		"your_clan":  clan,
	})
}

func (s *Server) handleClanWarDeclare(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		OpponentClanID int64 `json:"opponent_clan_id"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request")
		return
	}

	clan, err := game.GetPlayerClan(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "you are not in a clan")
		return
	}
	if clan.LeaderID != p.ID {
		errorJSON(w, http.StatusForbidden, "only the clan leader can declare war")
		return
	}

	war, err := game.DeclareWarV2(r.Context(), s.pool, clan.ID, req.OpponentClanID)
	if err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"war":     war,
		"message": "War declared! The opposing clan has 30 minutes to accept.",
	})
}

func (s *Server) handleClanWarAccept(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		WarID int64 `json:"war_id"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request")
		return
	}

	clan, err := game.GetPlayerClan(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "you are not in a clan")
		return
	}
	if clan.LeaderID != p.ID {
		errorJSON(w, http.StatusForbidden, "only the clan leader can accept war")
		return
	}

	war, err := game.AcceptWar(r.Context(), s.pool, req.WarID)
	if err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"war":     war,
		"message": "War accepted! Fight for your clan's glory!",
	})
}

func (s *Server) handleClanWarStatus(w http.ResponseWriter, r *http.Request, p *Player) {
	clan, err := game.GetPlayerClan(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "you are not in a clan")
		return
	}

	war, err := game.GetActiveWarForClan(r.Context(), s.pool, clan.ID)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"active_war": nil,
			"message":    "No active war. Declare war on another clan!",
		})
		return
	}

	participants, _ := game.GetWarParticipants(r.Context(), s.pool, war.ID)
	if participants == nil {
		participants = []game.ClanWarParticipant{}
	}

	tierA, tierAName := game.GetWarTier(war.WarRatingA)
	tierB, tierBName := game.GetWarTier(war.WarRatingB)
	_ = tierA
	_ = tierB
	writeJSON(w, http.StatusOK, map[string]any{
		"active_war":   war,
		"participants": participants,
		"tier_a":       tierAName,
		"tier_b":       tierBName,
	})
}

func (s *Server) handleClanWarComplete(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		WarID int64 `json:"war_id"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request")
		return
	}

	clan, err := game.GetPlayerClan(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "you are not in a clan")
		return
	}
	if clan.LeaderID != p.ID {
		errorJSON(w, http.StatusForbidden, "only the clan leader can complete a war")
		return
	}

	war, err := game.CompleteWar(r.Context(), s.pool, req.WarID)
	if err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}

	// Calculate rewards for participants
	participants, _ := game.GetWarParticipants(r.Context(), s.pool, war.ID)
	rewards := make([]map[string]any, 0)
	for _, part := range participants {
		rwd := game.CalculateWarRewards(war, part.Kills)
		rewards = append(rewards, map[string]any{
			"player_id": part.PlayerID,
			"username":  part.Username,
			"kills":     part.Kills,
			"reward":    rwd,
		})
	}

	winnerID := int64(0)
	if war.ScoreA > war.ScoreB {
		winnerID = war.ClanAID
	} else if war.ScoreB > war.ScoreA {
		winnerID = war.ClanBID
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"war":         war,
		"winner_id":   winnerID,
		"rewards":     rewards,
		"message":     "War completed! Rewards distributed to participants.",
	})
}

func (s *Server) handleClanWarHistory(w http.ResponseWriter, r *http.Request, p *Player) {
	clan, err := game.GetPlayerClan(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "you are not in a clan")
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 20
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 50 {
		limit = l
	}

	wars, err := game.GetWarHistory(r.Context(), s.pool, clan.ID, limit)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load war history")
		return
	}
	if wars == nil {
		wars = []game.ClanWarV2{}
	}

	rating, _ := game.GetOrCreateClanWarRating(r.Context(), s.pool, clan.ID)
	_, tierName := game.GetWarTier(rating.Rating)

	writeJSON(w, http.StatusOK, map[string]any{
		"wars":     wars,
		"count":    len(wars),
		"rating":   rating,
		"tier":     tierName,
	})
}

func (s *Server) handleClanWarLeaderboard(w http.ResponseWriter, r *http.Request, _ *Player) {
	limitStr := r.URL.Query().Get("limit")
	limit := 100
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 200 {
		limit = l
	}

	entries, err := game.GetWarLeaderboard(r.Context(), s.pool, limit)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load war leaderboard")
		return
	}
	if entries == nil {
		entries = []struct {
			ClanID        int64  `json:"clan_id"`
			ClanName      string `json:"clan_name"`
			ClanTag       string `json:"clan_tag"`
			Rating        int    `json:"rating"`
			Wins          int    `json:"wins"`
			Losses        int    `json:"losses"`
			CurrentStreak int    `json:"current_streak"`
			Tier          string `json:"tier"`
			Rank          int    `json:"rank"`
		}{}
	}

	season, _ := game.GetOrCreateActiveWarSeason(r.Context(), s.pool)

	writeJSON(w, http.StatusOK, map[string]any{
		"leaderboard": entries,
		"season":      season,
		"total":       len(entries),
	})
}


