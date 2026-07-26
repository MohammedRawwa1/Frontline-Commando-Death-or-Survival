package game

import (
	"errors"
	"log/slog"
	"sync"
	"time"
)

// ─── Lobby Types ─────────────────────────────────────────────────────────

type LobbyStatus string

const (
	LobbyWaiting   LobbyStatus = "waiting"
	LobbyReady     LobbyStatus = "ready"
	LobbyLaunching LobbyStatus = "launching"
	LobbyInGame    LobbyStatus = "in_game"
)

type LobbyPlayer struct {
	PlayerID int64  `json:"player_id"`
	Username string `json:"username"`
	Team     int    `json:"team"`      // 0 or 1
	Ready    bool   `json:"ready"`
	IsHost   bool   `json:"is_host"`
}

type Lobby struct {
	ID          int64                 `json:"id"`
	HostID      int64                 `json:"host_id"`
	Status      LobbyStatus           `json:"status"`
	MapID       string                `json:"map_id"`
	MaxPlayers  int                   `json:"max_players"`
	Players     map[int64]*LobbyPlayer `json:"players"`
	TeamCount   int                   `json:"team_count"`
	Maps        []string              `json:"maps,omitempty"`
	Votes       map[string]int        `json:"votes,omitempty"` // mapID -> vote count
	CreatedAt   time.Time             `json:"created_at"`
	mu          sync.RWMutex
}

// ─── Lobby Manager ───────────────────────────────────────────────────────

type LobbyManager struct {
	lobbies map[int64]*Lobby
	mu      sync.RWMutex
	nextID  int64
	log     *slog.Logger
}

var (
	ErrLobbyFull      = errors.New("lobby is full")
	ErrLobbyNotJoinable = errors.New("lobby is not joinable")
	ErrPlayerInLobby  = errors.New("player already in a lobby")
	ErrNotHost        = errors.New("only the host can perform this action")
	ErrTeamsLocked    = errors.New("teams locked when ready")
)

func NewLobbyManager(log *slog.Logger) *LobbyManager {
	return &LobbyManager{
		lobbies: make(map[int64]*Lobby),
		nextID:  1,
		log:     log,
	}
}

func (lm *LobbyManager) CreateLobby(hostID int64, hostName string, maxPlayers, teamCount int) *Lobby {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	lobby := &Lobby{
		ID:         lm.nextID,
		HostID:     hostID,
		Status:     LobbyWaiting,
		MapID:      "crossfire",
		MaxPlayers: maxPlayers,
		Players: map[int64]*LobbyPlayer{
			hostID: {
				PlayerID: hostID,
				Username: hostName,
				Team:     0,
				Ready:    false,
				IsHost:   true,
			},
		},
		TeamCount:  teamCount,
		Maps:      []string{"bootleg", "dome", "outpost", "underground", "village", "seatown", "hardhat", "fallen"},
		Votes:     make(map[string]int),
		CreatedAt: time.Now(),
	}
	lm.nextID++
	lm.lobbies[lobby.ID] = lobby
	lm.log.Info("lobby created", "id", lobby.ID, "host", hostName)
	return lobby
}

func (lm *LobbyManager) GetLobby(id int64) *Lobby {
	lm.mu.RLock()
	defer lm.mu.RUnlock()
	return lm.lobbies[id]
}

// ListLobbies returns a list of all public lobbies that are still waiting for players.
func (lm *LobbyManager) ListLobbies() []map[string]any {
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	var result []map[string]any
	for _, lobby := range lm.lobbies {
		lobby.mu.RLock()
		if lobby.Status == LobbyWaiting || lobby.Status == LobbyReady {
			result = append(result, lobby.ToLobbyState())
		}
		lobby.mu.RUnlock()
	}
	return result
}

func (lm *LobbyManager) FindPlayerLobby(playerID int64) *Lobby {
	lm.mu.RLock()
	defer lm.mu.RUnlock()
	for _, lobby := range lm.lobbies {
		lobby.mu.RLock()
		_, exists := lobby.Players[playerID]
		lobby.mu.RUnlock()
		if exists {
			return lobby
		}
	}
	return nil
}

func (lm *LobbyManager) JoinLobby(lobbyID, playerID int64, username string) error {
	lm.mu.RLock()
	lobby, ok := lm.lobbies[lobbyID]
	lm.mu.RUnlock()
	if !ok {
		return ErrLobbyNotJoinable
	}

	// Check if player is already in any lobby
	if existing := lm.FindPlayerLobby(playerID); existing != nil {
		return ErrPlayerInLobby
	}

	lobby.mu.Lock()
	defer lobby.mu.Unlock()

	if lobby.Status != LobbyWaiting {
		return ErrLobbyNotJoinable
	}
	if len(lobby.Players) >= lobby.MaxPlayers {
		return ErrLobbyFull
	}

	// Assign to smallest team
	teamCounts := make([]int, lobby.TeamCount)
	for _, p := range lobby.Players {
		if p.Team < lobby.TeamCount {
			teamCounts[p.Team]++
		}
	}
	minTeam := 0
	minCount := teamCounts[0]
	for i, c := range teamCounts {
		if c < minCount {
			minCount = c
			minTeam = i
		}
	}

	lobby.Players[playerID] = &LobbyPlayer{
		PlayerID: playerID,
		Username: username,
		Team:     minTeam,
		Ready:    false,
		IsHost:   false,
	}
	lm.log.Info("player joined lobby", "lobby_id", lobbyID, "player_id", playerID)
	return nil
}

func (lm *LobbyManager) LeaveLobby(lobbyID, playerID int64) {
	lm.mu.RLock()
	lobby, ok := lm.lobbies[lobbyID]
	lm.mu.RUnlock()
	if !ok {
		return
	}

	lobby.mu.Lock()
	defer lobby.mu.Unlock()

	delete(lobby.Players, playerID)

	// If no players left, delete lobby
	if len(lobby.Players) == 0 {
		lm.mu.Lock()
		delete(lm.lobbies, lobbyID)
		lm.mu.Unlock()
		return
	}

	// If host left, assign new host
	if playerID == lobby.HostID {
		for id := range lobby.Players {
			lobby.HostID = id
			lobby.Players[id].IsHost = true
			break
		}
	}
}

func (lm *LobbyManager) SetReady(lobbyID, playerID int64, ready bool) error {
	lm.mu.RLock()
	lobby, ok := lm.lobbies[lobbyID]
	lm.mu.RUnlock()
	if !ok {
		return ErrLobbyNotJoinable
	}

	lobby.mu.Lock()
	defer lobby.mu.Unlock()

	p, exists := lobby.Players[playerID]
	if !exists {
		return errors.New("not in lobby")
	}
	p.Ready = ready

	// Check if all players ready
	allReady := len(lobby.Players) >= 2
	for _, lp := range lobby.Players {
		if !lp.Ready {
			allReady = false
			break
		}
	}
	if allReady {
		lobby.Status = LobbyReady
	} else {
		lobby.Status = LobbyWaiting
	}
	return nil
}

func (lm *LobbyManager) SetTeam(lobbyID, playerID int64, team int) error {
	lm.mu.RLock()
	lobby, ok := lm.lobbies[lobbyID]
	lm.mu.RUnlock()
	if !ok {
		return ErrLobbyNotJoinable
	}

	lobby.mu.Lock()
	defer lobby.mu.Unlock()

	p, exists := lobby.Players[playerID]
	if !exists {
		return errors.New("not in lobby")
	}
	if p.Ready {
		return ErrTeamsLocked
	}
	if team < 0 || team >= lobby.TeamCount {
		return errors.New("invalid team")
	}

	// Count current team sizes
	teamSizes := make(map[int]int)
	for _, lp := range lobby.Players {
		teamSizes[lp.Team]++
	}
	// Allow switching if team has room
	if teamSizes[team] >= (lobby.MaxPlayers/lobby.TeamCount)+1 {
		return errors.New("team is full")
	}

	p.Team = team
	return nil
}

func (lm *LobbyManager) VoteMap(lobbyID, playerID int64, mapID string) error {
	lm.mu.RLock()
	lobby, ok := lm.lobbies[lobbyID]
	lm.mu.RUnlock()
	if !ok {
		return ErrLobbyNotJoinable
	}

	lobby.mu.Lock()
	defer lobby.mu.Unlock()

	if _, exists := lobby.Players[playerID]; !exists {
		return errors.New("not in lobby")
	}

	// Check if map is valid
	validMap := false
	for _, m := range lobby.Maps {
		if m == mapID {
			validMap = true
			break
		}
	}
	if !validMap {
		return errors.New("invalid map")
	}

	lobby.Votes[mapID]++
	lobby.MapID = mapID
	return nil
}

// ToLobbyState returns a snapshot for client broadcasting (thread-safe).
func (l *Lobby) ToLobbyState() map[string]any {
	l.mu.RLock()
	defer l.mu.RUnlock()

	players := make([]map[string]any, 0, len(l.Players))
	for _, p := range l.Players {
		players = append(players, map[string]any{
			"player_id": p.PlayerID,
			"username":  p.Username,
			"team":      p.Team,
			"ready":     p.Ready,
			"is_host":   p.IsHost,
		})
	}

	return map[string]any{
		"id":          l.ID,
		"host_id":     l.HostID,
		"status":      l.Status,
		"map_id":      l.MapID,
		"max_players": l.MaxPlayers,
		"team_count":  l.TeamCount,
		"players":     players,
		"maps":        l.Maps,
		"votes":       l.Votes,
	}
}
