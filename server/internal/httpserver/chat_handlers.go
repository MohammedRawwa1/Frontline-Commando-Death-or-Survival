package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"frontline/server/internal/game"
)

// ─── Request Types ──────────────────────────────────────────────────

type sendChatReq struct {
	Channel     string `json:"channel"`
	Content     string `json:"content"`
	Team        int    `json:"team,omitempty"`
	ClanID      int64  `json:"clan_id,omitempty"`
	RecipientID int64  `json:"recipient_id,omitempty"`
}

// ═════════════════════════════════════════════════════════════════════
// CHAT — Send and retrieve messages
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleChatSend(w http.ResponseWriter, r *http.Request, p *Player) {
	var req sendChatReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	channel := game.ChatChannel(req.Channel)
	if channel == "" {
		channel = game.ChatGlobal
	}

	// Validate channel
	validChannels := map[string]bool{
		"global": true, "team": true, "clan": true, "whisper": true,
	}
	if !validChannels[string(channel)] {
		errorJSON(w, http.StatusUnprocessableEntity, "invalid channel: must be global, team, clan, or whisper")
		return
	}

	// Send message (ChatManager is stored on Server)
	if s.chatMgr == nil {
		errorJSON(w, http.StatusInternalServerError, "chat not available")
		return
	}

	msg, err := s.chatMgr.SendMessage(r.Context(), s.pool, channel, p.ID, p.Username, req.Content, req.Team, req.ClanID, req.RecipientID)
	if err != nil {
		switch err {
		case game.ErrRateLimited:
			errorJSON(w, http.StatusTooManyRequests, err.Error())
		case game.ErrMessageTooLong:
			errorJSON(w, http.StatusUnprocessableEntity, err.Error())
		case game.ErrEmptyMessage:
			errorJSON(w, http.StatusUnprocessableEntity, err.Error())
		default:
			errorJSON(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusCreated, msg)
}

func (s *Server) handleChatHistory(w http.ResponseWriter, r *http.Request, p *Player) {
	if s.chatMgr == nil {
		errorJSON(w, http.StatusInternalServerError, "chat not available")
		return
	}

	channel := r.URL.Query().Get("channel")
	if channel == "" {
		channel = "global"
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 50
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
		limit = l
	}

	beforeStr := r.URL.Query().Get("before")
	var before int64
	if b, err := strconv.ParseInt(beforeStr, 10, 64); err == nil {
		before = b
	}

	var messages []game.ChatMessage
	switch game.ChatChannel(channel) {
	case game.ChatClan:
		// Get player's clan
		clan, err := game.GetPlayerClan(r.Context(), s.pool, p.ID)
		if err != nil {
			errorJSON(w, http.StatusNotFound, "not in a clan")
			return
		}
		messages = s.chatMgr.GetClanChat(clan.ID, limit)
	case game.ChatGlobal:
		messages = s.chatMgr.GetGlobalChat(limit)
	default:
		messages = s.chatMgr.GetHistory(game.ChatChannel(channel), before, limit)
	}

	writeJSON(w, http.StatusOK, map[string]any{"messages": messages})
}

// ═════════════════════════════════════════════════════════════════════
// CLANS — Extended handlers (join requests, roles, search, leaderboard)
// ═════════════════════════════════════════════════════════════════════

func (s *Server) handleClanSearch(w http.ResponseWriter, r *http.Request, p *Player) {
	query := r.URL.Query().Get("q")
	pageStr := r.URL.Query().Get("page")
	page := 1
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	pageSizeStr := r.URL.Query().Get("page_size")
	pageSize := 20
	if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 50 {
		pageSize = ps
	}

	result, err := game.SearchClans(r.Context(), s.pool, query, page, pageSize)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "search failed")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type requestJoinReq struct {
	ClanID int64 `json:"clan_id"`
}

func (s *Server) handleClanRequestJoin(w http.ResponseWriter, r *http.Request, p *Player) {
	var req requestJoinReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := game.RequestJoinClan(r.Context(), s.pool, req.ClanID, p.ID); err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "request sent"})
}

func (s *Server) handleClanJoinRequests(w http.ResponseWriter, r *http.Request, p *Player) {
	clan, err := game.GetPlayerClan(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "not in a clan")
		return
	}
	requests, err := game.GetJoinRequests(r.Context(), s.pool, clan.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to get requests")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": requests})
}

type respondJoinReq struct {
	RequestID int64 `json:"request_id"`
	Approve   bool  `json:"approve"`
}

func (s *Server) handleClanRespondJoin(w http.ResponseWriter, r *http.Request, p *Player) {
	var req respondJoinReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := game.RespondJoinRequest(r.Context(), s.pool, p.ID, req.RequestID, req.Approve); err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "responded"})
}

type changeRoleReq struct {
	PlayerID int64  `json:"player_id"`
	NewRole  string `json:"new_role"`
}

func (s *Server) handleClanChangeRole(w http.ResponseWriter, r *http.Request, p *Player) {
	var req changeRoleReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := game.ChangeMemberRole(r.Context(), s.pool, p.ID, req.PlayerID, game.ClanRole(req.NewRole)); err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "role updated"})
}

type kickMemberReq struct {
	PlayerID int64 `json:"player_id"`
}

func (s *Server) handleClanKick(w http.ResponseWriter, r *http.Request, p *Player) {
	var req kickMemberReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := game.KickMember(r.Context(), s.pool, p.ID, req.PlayerID); err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "kicked"})
}

func (s *Server) handleClanPerks(w http.ResponseWriter, r *http.Request, p *Player) {
	clan, err := game.GetPlayerClan(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "not in a clan")
		return
	}
	perks := game.GetClanPerks(clan.Level)
	writeJSON(w, http.StatusOK, map[string]any{
		"clan_level": clan.Level,
		"perks":      perks,
	})
}

func (s *Server) handleClanLeaderboard(w http.ResponseWriter, r *http.Request, p *Player) {
	limit := 100
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 200 {
			limit = parsed
		}
	}
	entries, err := game.GetClanLeaderboard(r.Context(), s.pool, limit)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

func (s *Server) handleClanActiveMembers(w http.ResponseWriter, r *http.Request, p *Player) {
	clan, err := game.GetPlayerClan(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "not in a clan")
		return
	}
	days := 7
	if d := r.URL.Query().Get("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil && parsed > 0 && parsed <= 90 {
			days = parsed
		}
	}
	members, err := game.GetClanActiveMembers(r.Context(), s.pool, clan.ID, days)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to get active members")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"active_members": members})
}

// ═════════════════════════════════════════════════════════════════════
// VOICE CHAT — WebRTC signaling endpoints
// ═════════════════════════════════════════════════════════════════════

type voiceOfferReq struct {
	SessionID int64  `json:"session_id"`
	TargetID  int64  `json:"target_id"`
	SDP       string `json:"sdp"`
}

type voiceICECandidateReq struct {
	SessionID int64  `json:"session_id"`
	TargetID  int64  `json:"target_id"`
	Candidate string `json:"candidate"`
}

func (s *Server) handleVoiceOffer(w http.ResponseWriter, r *http.Request, p *Player) {
	if s.wsHub == nil {
		errorJSON(w, http.StatusInternalServerError, "voice not available")
		return
	}

	var req voiceOfferReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	// Forward the offer to the target player via WebSocket
	s.wsHub.sendToPlayer(req.SessionID, req.TargetID, "voice_offer", map[string]any{
		"sender_id": p.ID,
		"sender":    p.Username,
		"sdp":       req.SDP,
	})

	writeJSON(w, http.StatusOK, map[string]string{"status": "forwarded"})
}

func (s *Server) handleVoiceAnswer(w http.ResponseWriter, r *http.Request, p *Player) {
	if s.wsHub == nil {
		errorJSON(w, http.StatusInternalServerError, "voice not available")
		return
	}

	var req voiceOfferReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	s.wsHub.sendToPlayer(req.SessionID, req.TargetID, "voice_answer", map[string]any{
		"sender_id": p.ID,
		"sdp":       req.SDP,
	})

	writeJSON(w, http.StatusOK, map[string]string{"status": "forwarded"})
}

func (s *Server) handleVoiceICECandidate(w http.ResponseWriter, r *http.Request, p *Player) {
	if s.wsHub == nil {
		errorJSON(w, http.StatusInternalServerError, "voice not available")
		return
	}

	var req voiceICECandidateReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	s.wsHub.sendToPlayer(req.SessionID, req.TargetID, "voice_ice_candidate", map[string]any{
		"sender_id": p.ID,
		"candidate": req.Candidate,
	})

	writeJSON(w, http.StatusOK, map[string]string{"status": "forwarded"})
}
