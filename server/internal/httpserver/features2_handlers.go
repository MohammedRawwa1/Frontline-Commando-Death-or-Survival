// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — FEATURES GROUP 2 HANDLERS
// Multiplayer Maps + Custom Game Modes + Casino/Gambling
// ═════════════════════════════════════════════════════════════════════

package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"frontline/server/internal/game"
)

// ═════════════════════════════════════════════════════════════════════
// MAP HANDLERS
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleMapsList(w http.ResponseWriter, _ *http.Request, _ *Player) {
	presets := game.GetMapPresets()
	maps := make([]map[string]any, 0)
	for id, m := range presets {
		maps = append(maps, map[string]any{
			"id":          id,
			"name":        m.Name,
			"description": m.Description,
			"width":       m.Width,
			"height":      m.Height,
			"max_players": m.MaxPlayers,
			"team_count":  m.TeamCount,
			"theme":       m.Theme,
			"ambience":    m.Ambience,
			"obstacles":   m.Obstacles,
			"pickup_spots": m.Pickups,
			"zones":       m.Zones,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"maps": maps})
}

// ═════════════════════════════════════════════════════════════════════
// GAME MODE HANDLERS
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleGameModesList(w http.ResponseWriter, _ *http.Request, _ *Player) {
	modes := game.ListGameModes()
	writeJSON(w, http.StatusOK, map[string]any{"game_modes": modes})
}

func (s *Server) handleGameModeConfig(w http.ResponseWriter, r *http.Request, _ *Player) {
	modeStr := r.URL.Query().Get("mode")
	if modeStr == "" {
		errorJSON(w, http.StatusBadRequest, "mode query parameter required")
		return
	}
	mode, ok := game.GetGameMode(game.GameModeType(modeStr))
	if !ok {
		errorJSON(w, http.StatusNotFound, "unknown game mode")
		return
	}
	writeJSON(w, http.StatusOK, mode)
}

// ═════════════════════════════════════════════════════════════════════
// CASINO / GAMBLING HANDLERS
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleCasinoStatus(w http.ResponseWriter, _ *http.Request, _ *Player) {
	if s.casinoMgr == nil {
		errorJSON(w, http.StatusServiceUnavailable, "casino not available")
		return
	}
	status := s.casinoMgr.GetCasinoStatus()
	writeJSON(w, http.StatusOK, status)
}

func (s *Server) handleCasinoCoinFlip(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		Choice      string `json:"choice"`       // heads or tails
		Bet         int64  `json:"bet"`
		UseDiamonds bool   `json:"use_diamonds"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if s.casinoMgr == nil {
		errorJSON(w, http.StatusServiceUnavailable, "casino not available")
		return
	}
	result, err := s.casinoMgr.CoinFlip(r.Context(), s.pool, p.ID, req.Choice, req.Bet, req.UseDiamonds)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	// Push wallet update if won
	if result.Won && result.Payout > 0 {
		s.pushWalletUpdate(r.Context(), p.ID, "casino_win", result.Payout, 0)
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleCasinoDiceRoll(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		Prediction  int  `json:"prediction"`   // 1-6
		Bet         int64 `json:"bet"`
		UseDiamonds bool `json:"use_diamonds"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if s.casinoMgr == nil {
		errorJSON(w, http.StatusServiceUnavailable, "casino not available")
		return
	}
	result, err := s.casinoMgr.DiceRoll(r.Context(), s.pool, p.ID, req.Prediction, req.Bet, req.UseDiamonds)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleCasinoSlots(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		Bet         int64 `json:"bet"`
		UseDiamonds bool  `json:"use_diamonds"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if s.casinoMgr == nil {
		errorJSON(w, http.StatusServiceUnavailable, "casino not available")
		return
	}
	result, err := s.casinoMgr.SpinSlots(r.Context(), s.pool, p.ID, req.Bet, req.UseDiamonds)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleCasinoJackpot(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		Bet int64 `json:"bet"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if s.casinoMgr == nil {
		errorJSON(w, http.StatusServiceUnavailable, "casino not available")
		return
	}
	// Get username for the jackpot win record
	user := p.Username
	result, err := s.casinoMgr.PlayJackpot(r.Context(), s.pool, p.ID, req.Bet, user)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	if result.JackpotWin {
		_ = game.RecordJackpotWin(r.Context(), s.pool, p.ID, result.JackpotPrize)
		s.pushWalletUpdate(r.Context(), p.ID, "jackpot_win", 0, result.JackpotPrize)
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleCasinoJackpotHistory(w http.ResponseWriter, r *http.Request, _ *Player) {
	limitStr := r.URL.Query().Get("limit")
	limit := 20
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
		limit = l
	}
	wins, err := game.GetRecentJackpotWins(r.Context(), s.pool, limit)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to load jackpot history")
		return
	}
	pool := int64(0)
	if s.casinoMgr != nil {
		pool, _ = s.casinoMgr.GetJackpotStatus()
	}
	writeJSON(w, http.StatusOK, map[string]any{"jackpot_pool": pool, "recent_winners": wins})
}

// ─── Lobby: Update maps list ────────────────────────────────────────

func (s *Server) handleLobbyUpdateMaps(w http.ResponseWriter, _ *http.Request, _ *Player) {
	writeJSON(w, http.StatusOK, map[string]any{"maps": game.GetMapNames()})
}
