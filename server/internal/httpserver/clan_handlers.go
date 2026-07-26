package httpserver

import (
	"encoding/json"
	"net/http"

	"frontline/server/internal/game"
)

// ─── Request Types ──────────────────────────────────────────────────

type createClanReq struct {
	Name        string `json:"name"`
	Tag         string `json:"tag"`
	Description string `json:"description"`
	BannerColor string `json:"banner_color"`
}

type clanJoinReq struct {
	ClanID int64 `json:"clan_id"`
}

// ═════════════════════════════════════════════════════════════════════
// CLANS — Create, join, leave, members
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleClanCreate(w http.ResponseWriter, r *http.Request, p *Player) {
	var req createClanReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if len(req.Name) < 3 || len(req.Name) > 24 {
		errorJSON(w, http.StatusUnprocessableEntity, "name must be 3-24 characters")
		return
	}
	if len(req.Tag) < 2 || len(req.Tag) > 6 {
		errorJSON(w, http.StatusUnprocessableEntity, "tag must be 2-6 characters")
		return
	}
	clan, err := game.CreateClan(r.Context(), s.pool, req.Name, req.Tag, req.Description, p.ID, req.BannerColor)
	if err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, clan)
}

func (s *Server) handleClanMine(w http.ResponseWriter, r *http.Request, p *Player) {
	clan, err := game.GetPlayerClan(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "not in a clan")
		return
	}
	writeJSON(w, http.StatusOK, clan)
}

func (s *Server) handleClanJoin(w http.ResponseWriter, r *http.Request, p *Player) {
	var req clanJoinReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := game.JoinClan(r.Context(), s.pool, req.ClanID, p.ID); err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "joined"})
}

func (s *Server) handleClanLeave(w http.ResponseWriter, r *http.Request, p *Player) {
	if err := game.LeaveClan(r.Context(), s.pool, p.ID); err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "left"})
}

func (s *Server) handleClanMembers(w http.ResponseWriter, r *http.Request, p *Player) {
	clan, err := game.GetPlayerClan(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "not in a clan")
		return
	}
	members, err := game.GetClanMembers(r.Context(), s.pool, clan.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"clan":    clan,
		"members": members,
	})
}

// ═════════════════════════════════════════════════════════════════════
// LEADERBOARD
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleLeaderboard(w http.ResponseWriter, r *http.Request, p *Player) {
	limit := 50
	entries, err := game.GetLeaderboard(r.Context(), s.pool, limit)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}
