package httpserver

import (
	"encoding/json"
	"net/http"

	"frontline/server/internal/game"
)

// ─── Lobby HTTP Handlers ─────────────────────────────────────────────

// handleLobbyCreate creates a new multiplayer lobby.
// POST /lobby/create
// Body: { "max_players": 8, "team_count": 2 }
func (s *Server) handleLobbyCreate(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		MaxPlayers int `json:"max_players"`
		TeamCount  int `json:"team_count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.MaxPlayers < 2 {
		req.MaxPlayers = 8
	}
	if req.TeamCount < 1 {
		req.TeamCount = 2
	}
	if req.TeamCount > 4 {
		req.TeamCount = 4
	}

	// Check if player already has a lobby
	if existing := s.lobbyMgr.FindPlayerLobby(p.ID); existing != nil {
		errorJSON(w, http.StatusConflict, "already in a lobby")
		return
	}

	lobby := s.lobbyMgr.CreateLobby(p.ID, p.Username, req.MaxPlayers, req.TeamCount)
	writeJSON(w, http.StatusCreated, lobby.ToLobbyState())
}

// handleLobbyList returns all available public lobbies.
// GET /lobby/list
func (s *Server) handleLobbyList(w http.ResponseWriter, r *http.Request, p *Player) {
	lobbies := s.lobbyMgr.ListLobbies()
	writeJSON(w, http.StatusOK, map[string]any{"lobbies": lobbies})
}

// handleLobbyJoin joins an existing lobby by ID.
// POST /lobby/join
// Body: { "lobby_id": 1 }
func (s *Server) handleLobbyJoin(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		LobbyID int64 `json:"lobby_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := s.lobbyMgr.JoinLobby(req.LobbyID, p.ID, p.Username); err != nil {
		errorJSON(w, http.StatusConflict, err.Error())
		return
	}
	lobby := s.lobbyMgr.GetLobby(req.LobbyID)
	if lobby == nil {
		errorJSON(w, http.StatusNotFound, "lobby not found")
		return
	}
	writeJSON(w, http.StatusOK, lobby.ToLobbyState())
}

// handleLobbyLeave leaves the current lobby.
// POST /lobby/leave
func (s *Server) handleLobbyLeave(w http.ResponseWriter, r *http.Request, p *Player) {
	lobby := s.lobbyMgr.FindPlayerLobby(p.ID)
	if lobby == nil {
		errorJSON(w, http.StatusNotFound, "not in a lobby")
		return
	}
	s.lobbyMgr.LeaveLobby(lobby.ID, p.ID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "left"})
}

// handleLobbyReady toggles ready status.
// POST /lobby/ready
// Body: { "ready": true }
func (s *Server) handleLobbyReady(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		Ready bool `json:"ready"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}

	lobby := s.lobbyMgr.FindPlayerLobby(p.ID)
	if lobby == nil {
		errorJSON(w, http.StatusNotFound, "not in a lobby")
		return
	}

	if err := s.lobbyMgr.SetReady(lobby.ID, p.ID, req.Ready); err != nil {
		errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	// Broadcast lobby state to all players in the lobby via WebSocket
	lobbyState := lobby.ToLobbyState()
	if s.wsHub != nil {
		s.wsHub.BroadcastToLobby(lobby.ID, "lobby_update", lobbyState)
	}

	writeJSON(w, http.StatusOK, lobbyState)
}

// handleLobbySetTeam changes the player's team.
// POST /lobby/team
// Body: { "team": 0 }
func (s *Server) handleLobbySetTeam(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		Team int `json:"team"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}

	lobby := s.lobbyMgr.FindPlayerLobby(p.ID)
	if lobby == nil {
		errorJSON(w, http.StatusNotFound, "not in a lobby")
		return
	}

	if err := s.lobbyMgr.SetTeam(lobby.ID, p.ID, req.Team); err != nil {
		errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	lobbyState := lobby.ToLobbyState()
	if s.wsHub != nil {
		s.wsHub.BroadcastToLobby(lobby.ID, "lobby_update", lobbyState)
	}

	writeJSON(w, http.StatusOK, lobbyState)
}

// handleLobbyVoteMap casts a map vote.
// POST /lobby/vote
// Body: { "map_id": "crossfire" }
func (s *Server) handleLobbyVoteMap(w http.ResponseWriter, r *http.Request, p *Player) {
	var req struct {
		MapID string `json:"map_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}

	lobby := s.lobbyMgr.FindPlayerLobby(p.ID)
	if lobby == nil {
		errorJSON(w, http.StatusNotFound, "not in a lobby")
		return
	}

	if err := s.lobbyMgr.VoteMap(lobby.ID, p.ID, req.MapID); err != nil {
		errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	lobbyState := lobby.ToLobbyState()
	if s.wsHub != nil {
		s.wsHub.BroadcastToLobby(lobby.ID, "lobby_update", lobbyState)
	}

	writeJSON(w, http.StatusOK, lobbyState)
}

// handleLobbyStart launches the game from the lobby (host only).
// POST /lobby/start
func (s *Server) handleLobbyStart(w http.ResponseWriter, r *http.Request, p *Player) {
	lobby := s.lobbyMgr.FindPlayerLobby(p.ID)
	if lobby == nil {
		errorJSON(w, http.StatusNotFound, "not in a lobby")
		return
	}

	// Host check
	if lobby.HostID != p.ID {
		errorJSON(w, http.StatusForbidden, "only the host can start the game")
		return
	}

	// Check all players ready
	lobbyState := lobby.ToLobbyState()
	playersRaw, _ := lobbyState["players"].([]any)
	allReady := len(playersRaw) >= 2
	for _, plRaw := range playersRaw {
		pMap, ok := plRaw.(map[string]any)
		if !ok {
			allReady = false
			break
		}
		ready, _ := pMap["ready"].(bool)
		if !ready {
			allReady = false
			break
		}
	}
	if !allReady {
		errorJSON(w, http.StatusBadRequest, "not all players are ready")
		return
	}

	// Determine session type based on team setup
	sessionType := game.SessionPVP
	teamCount := lobby.TeamCount
	if teamCount <= 1 {
		sessionType = game.SessionPVE
		teamCount = 1
	}

	// Create game session from lobby
	session := s.sessionMgr.CreateSession(sessionType, lobby.MapID, lobby.MaxPlayers, teamCount)

	// Pre-populate session with lobby players and their team assignments
	// so the WebSocket join flow preserves the teams chosen in the lobby
	for _, lp := range lobby.Players {
		// Only add real players (not bots)
		if lp.PlayerID < 1000000 {
			_ = s.sessionMgr.JoinSession(session.ID, lp.PlayerID, lp.Username)
		}
	}

	// Now override team assignments from lobby on session players
	session.RLockPlayers(func(players map[int64]*game.SessionPlayer) {
		for _, lp := range lobby.Players {
			if sp, exists := players[lp.PlayerID]; exists {
				sp.Team = lp.Team
			}
		}
	})

	// Log lobby start
	s.log.Info("lobby starting game", "lobby_id", lobby.ID, "session_id", session.ID, "players", len(lobby.Players))

	// Since the session's WebSocket join flow handles actual player joining,
	// we set the lobby to launching state so the client knows
	lobbyState = lobby.ToLobbyState()
	lobbyState["session_id"] = session.ID
	lobbyState["status"] = "launching"

	// Broadcast session ID to all lobby members
	if s.wsHub != nil {
		s.wsHub.BroadcastToLobby(lobby.ID, "lobby_game_starting", map[string]any{
			"session_id": session.ID,
			"lobby_id":   lobby.ID,
			"map_id":     lobby.MapID,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"session_id": session.ID,
		"lobby_id":   lobby.ID,
		"map_id":     lobby.MapID,
	})
}

// handleLobbyState returns the current lobby state.
// GET /lobby/state
func (s *Server) handleLobbyState(w http.ResponseWriter, r *http.Request, p *Player) {
	lobby := s.lobbyMgr.FindPlayerLobby(p.ID)
	if lobby == nil {
		errorJSON(w, http.StatusNotFound, "not in a lobby")
		return
	}
	writeJSON(w, http.StatusOK, lobby.ToLobbyState())
}

