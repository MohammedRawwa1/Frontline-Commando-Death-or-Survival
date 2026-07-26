package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"frontline/server/internal/game"
)

// ═════════════════════════════════════════════════════════════════════
// FRIENDS — Friend requests, management, search, lobby invites
// ═════════════════════════════════════════════════════════════════════

// ─── Send Friend Request ──────────────────────────────────────────

type friendReq struct {
	TargetID int64 `json:"target_id"`
}

func (s *Server) handleFriendSendRequest(w http.ResponseWriter, r *http.Request, p *Player) {
	var req friendReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.TargetID <= 0 {
		errorJSON(w, http.StatusUnprocessableEntity, "invalid target player")
		return
	}

	result, err := game.SendFriendRequest(r.Context(), s.pool, p.ID, req.TargetID)
	if err != nil {
		switch err {
		case game.ErrFriendSelf:
			errorJSON(w, http.StatusUnprocessableEntity, err.Error())
		case game.ErrFriendExists:
			errorJSON(w, http.StatusConflict, err.Error())
		case game.ErrPlayerNotFound:
			errorJSON(w, http.StatusNotFound, err.Error())
		default:
			errorJSON(w, http.StatusInternalServerError, "failed to send request")
		}
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

// ─── Accept Friend Request ────────────────────────────────────────

type friendRespondReq struct {
	SenderID int64 `json:"sender_id"`
}

func (s *Server) handleFriendAccept(w http.ResponseWriter, r *http.Request, p *Player) {
	var req friendRespondReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	if err := game.AcceptFriendRequest(r.Context(), s.pool, p.ID, req.SenderID); err != nil {
		errorJSON(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "accepted"})
}

// ─── Decline Friend Request ───────────────────────────────────────

func (s *Server) handleFriendDecline(w http.ResponseWriter, r *http.Request, p *Player) {
	var req friendRespondReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	if err := game.DeclineFriendRequest(r.Context(), s.pool, p.ID, req.SenderID); err != nil {
		errorJSON(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "declined"})
}

// ─── Remove Friend ────────────────────────────────────────────────

type friendRemoveReq struct {
	FriendID int64 `json:"friend_id"`
}

func (s *Server) handleFriendRemove(w http.ResponseWriter, r *http.Request, p *Player) {
	var req friendRemoveReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	if err := game.RemoveFriend(r.Context(), s.pool, p.ID, req.FriendID); err != nil {
		errorJSON(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "removed"})
}

// ─── Block Player ─────────────────────────────────────────────────

type friendBlockReq struct {
	TargetID int64 `json:"target_id"`
}

func (s *Server) handleFriendBlock(w http.ResponseWriter, r *http.Request, p *Player) {
	var req friendBlockReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	if err := game.BlockPlayer(r.Context(), s.pool, p.ID, req.TargetID); err != nil {
		errorJSON(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "blocked"})
}

// ─── List Friends ─────────────────────────────────────────────────

func (s *Server) handleFriendList(w http.ResponseWriter, r *http.Request, p *Player) {
	friends, err := game.ListFriends(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to list friends")
		return
	}
	if friends == nil {
		friends = []game.Friendship{}
	}

	writeJSON(w, http.StatusOK, map[string]any{"friends": friends})
}

// ─── List Incoming Requests ───────────────────────────────────────

func (s *Server) handleFriendRequestsList(w http.ResponseWriter, r *http.Request, p *Player) {
	requests, err := game.ListIncomingRequests(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to list requests")
		return
	}
	if requests == nil {
		requests = []game.Friendship{}
	}

	writeJSON(w, http.StatusOK, map[string]any{"requests": requests})
}

// ─── Search Players ───────────────────────────────────────────────

func (s *Server) handleFriendSearch(w http.ResponseWriter, r *http.Request, p *Player) {
	query := r.URL.Query().Get("q")
	if query == "" {
		errorJSON(w, http.StatusBadRequest, "search query required")
		return
	}
	if len(query) < 2 {
		errorJSON(w, http.StatusUnprocessableEntity, "query must be at least 2 characters")
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 20
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 50 {
		limit = l
	}

	results, err := game.SearchPlayers(r.Context(), s.pool, query, p.ID, limit)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "search failed")
		return
	}
	if results == nil {
		results = []game.PlayerSearchResult{}
	}

	writeJSON(w, http.StatusOK, map[string]any{"players": results})
}

// ═════════════════════════════════════════════════════════════════════
// LOBBY INVITES
// ═════════════════════════════════════════════════════════════════════

// ─── Send Lobby Invite ────────────────────────────────────────────

type lobbyInviteReq struct {
	LobbyID   int64 `json:"lobby_id"`
	InviteeID int64 `json:"invitee_id"`
}

func (s *Server) handleFriendLobbyInvite(w http.ResponseWriter, r *http.Request, p *Player) {
	var req lobbyInviteReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	inv, err := game.SendLobbyInvite(r.Context(), s.pool, req.LobbyID, p.ID, req.InviteeID)
	if err != nil {
		switch err {
		case game.ErrAlreadyInvited:
			errorJSON(w, http.StatusConflict, err.Error())
		default:
			errorJSON(w, http.StatusInternalServerError, "failed to send invite")
		}
		return
	}

	writeJSON(w, http.StatusCreated, inv)
}

// ─── Respond to Lobby Invite ──────────────────────────────────────

type lobbyInviteRespondReq struct {
	InviteID int64 `json:"invite_id"`
	Accept   bool  `json:"accept"`
}

func (s *Server) handleFriendLobbyInviteRespond(w http.ResponseWriter, r *http.Request, p *Player) {
	var req lobbyInviteRespondReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid json")
		return
	}

	if err := game.RespondLobbyInvite(r.Context(), s.pool, req.InviteID, p.ID, req.Accept); err != nil {
		errorJSON(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":  map[bool]string{true: "accepted", false: "declined"}[req.Accept],
		"lobby_id": nil, // Client should fetch the lobby state after accept
	})
}

// ─── List Lobby Invites ───────────────────────────────────────────

func (s *Server) handleFriendLobbyInvitesList(w http.ResponseWriter, r *http.Request, p *Player) {
	invites, err := game.ListLobbyInvites(r.Context(), s.pool, p.ID)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "failed to list invites")
		return
	}
	if invites == nil {
		invites = []game.LobbyInvite{}
	}

	writeJSON(w, http.StatusOK, map[string]any{"invites": invites})
}
