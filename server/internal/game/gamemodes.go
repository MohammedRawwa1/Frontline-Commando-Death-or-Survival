// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — CUSTOM GAME MODES
// ═════════════════════════════════════════════════════════════════════
// Full ruleset implementations for:
//   CTF (Capture The Flag)    — Capture enemy flag, return to base
//   FFA (Free For All)        — Every player for themselves
//   DOM (Domination)          — Hold capture points for score
//   KC (Kill Confirmed)       — Collect dog tags from kills
//   SND (Search & Destroy)    — Plant/defuse bomb at target sites
//
// Patterns: Call of Duty MW3 .dsr config files
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"math"
	"sync"
	"time"
)

// ─── Game Mode Types ──────────────────────────────────────────────────

type GameModeType string

const (
	ModeFFA GameModeType = "ffa"   // Free For All
	ModeCTF GameModeType = "ctf"   // Capture The Flag
	ModeDOM GameModeType = "dom"   // Domination
	ModeKC  GameModeType = "kc"    // Kill Confirmed
	ModeSND GameModeType = "snd"   // Search & Destroy
)

// GameModeConfig defines the ruleset for a custom game mode.
type GameModeConfig struct {
	Type             GameModeType `json:"type"`
	Name             string       `json:"name"`
	Description      string       `json:"description"`
	MinPlayers       int          `json:"min_players"`
	MaxPlayers       int          `json:"max_players"`
	TeamCount        int          `json:"team_count"`
	ScoreLimit       int          `json:"score_limit"`
	TimeLimitMin     int          `json:"time_limit_min"`
	RespawnDelayMs   int          `json:"respawn_delay_ms"`
	HasFlags         bool         `json:"has_flags"`
	HasCapturePoints bool         `json:"has_capture_points"`
	HasDogTags       bool         `json:"has_dog_tags"`
	HasBombSites     bool         `json:"has_bomb_sites"`
	AllowKillstreaks bool         `json:"allow_killstreaks"`
	AllowPerks       bool         `json:"allow_perks"`
	FriendlyFire     bool         `json:"friendly_fire"`
	OvertimeEnabled  bool         `json:"overtime_enabled"`
	OvertimeDuration int          `json:"overtime_duration_sec"`
}

// GameModeRegistry defines all available game modes.
var GameModeRegistry = map[GameModeType]GameModeConfig{
	ModeFFA: {
		Type: ModeFFA, Name: "Free For All", Description: "Every player for themselves. First to the score limit wins.",
		MinPlayers: 2, MaxPlayers: 8, TeamCount: 0, ScoreLimit: 30, TimeLimitMin: 10,
		RespawnDelayMs: 3000, AllowKillstreaks: true, AllowPerks: true, OvertimeEnabled: true, OvertimeDuration: 120,
	},
	ModeCTF: {
		Type: ModeCTF, Name: "Capture The Flag", Description: "Capture the enemy flag and return it to your base. First to 3 captures wins.",
		MinPlayers: 4, MaxPlayers: 8, TeamCount: 2, ScoreLimit: 3, TimeLimitMin: 15,
		RespawnDelayMs: 5000, HasFlags: true, AllowKillstreaks: true, AllowPerks: true,
		FriendlyFire: false, OvertimeEnabled: true, OvertimeDuration: 180,
	},
	ModeDOM: {
		Type: ModeDOM, Name: "Domination", Description: "Hold capture points to earn score for your team. First to 200 points wins.",
		MinPlayers: 4, MaxPlayers: 8, TeamCount: 2, ScoreLimit: 200, TimeLimitMin: 15,
		RespawnDelayMs: 5000, HasCapturePoints: true, AllowKillstreaks: true, AllowPerks: true,
		FriendlyFire: false, OvertimeEnabled: false,
	},
	ModeKC: {
		Type: ModeKC, Name: "Kill Confirmed", Description: "Collect dog tags from kills. Confirm your kills, deny the enemy theirs.",
		MinPlayers: 2, MaxPlayers: 8, TeamCount: 2, ScoreLimit: 65, TimeLimitMin: 10,
		RespawnDelayMs: 3000, HasDogTags: true, AllowKillstreaks: true, AllowPerks: true,
		FriendlyFire: false, OvertimeEnabled: true, OvertimeDuration: 120,
	},
	ModeSND: {
		Type: ModeSND, Name: "Search & Destroy", Description: "Attackers plant a bomb at a target site. Defenders stop them. No respawns.",
		MinPlayers: 2, MaxPlayers: 8, TeamCount: 2, ScoreLimit: 6, TimeLimitMin: 4,
		RespawnDelayMs: 0, HasBombSites: true, AllowKillstreaks: false, AllowPerks: true,
		FriendlyFire: true, OvertimeEnabled: false, // rounds, not timed
	},
}

// ─── Capture The Flag State ──────────────────────────────────────────

// CTFState tracks flag positions and carrier status.
type CTFState struct {
	mu            sync.RWMutex
	Team0Flag     [2]float64   // flag at team 0 base
	Team1Flag     [2]float64   // flag at team 1 base
	Team0Home     [2]float64   // team 0 base location
	Team1Home     [2]float64   // team 1 base location
	Team0Carrier  int64        // player ID carrying team 0's flag
	Team1Carrier  int64        // player ID carrying team 1's flag
	Team0AtHome   bool         // flag is at home base
	Team1AtHome   bool         // flag is at home base
	Captures      [2]int       // captures per team
	FlagReturnSec int          // seconds for flag to auto-return
}

// NewCTFState creates CTF state with default flag positions.
func NewCTFState() *CTFState {
	return &CTFState{
		Team0Home: [2]float64{50, 50},
		Team1Home: [2]float64{950, 950},
		Team0Flag: [2]float64{50, 50},
		Team1Flag: [2]float64{950, 950},
		Team0AtHome: true,
		Team1AtHome: true,
		FlagReturnSec: 30,
	}
}

// CheckFlagPickup checks if a player can pick up a flag.
func (c *CTFState) CheckFlagPickup(playerID int64, team int, pos [2]float64) string {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Check enemy flag (team 1 for team 0 players, team 0 for team 1 players)
	if team == 0 {
		// Can pick up team 1's flag if it's not at home and not already carried
		if !c.Team1AtHome && c.Team1Carrier == 0 {
			dist := math.Sqrt(math.Pow(pos[0]-c.Team1Flag[0], 2) + math.Pow(pos[1]-c.Team1Flag[1], 2))
			if dist < 30 {
				c.Team1Carrier = playerID
				return "flag_pickup"
			}
		}
		// Can return team 0's flag if it's not at home
		if !c.Team0AtHome && c.Team0Carrier == 0 {
			dist := math.Sqrt(math.Pow(pos[0]-c.Team0Flag[0], 2) + math.Pow(pos[1]-c.Team0Flag[1], 2))
			if dist < 30 {
				c.returnFlag(0)
				return "flag_return"
			}
		}
	} else {
		if !c.Team0AtHome && c.Team0Carrier == 0 {
			dist := math.Sqrt(math.Pow(pos[0]-c.Team0Flag[0], 2) + math.Pow(pos[1]-c.Team0Flag[1], 2))
			if dist < 30 {
				c.Team0Carrier = playerID
				return "flag_pickup"
			}
		}
		if !c.Team1AtHome && c.Team1Carrier == 0 {
			dist := math.Sqrt(math.Pow(pos[0]-c.Team1Flag[0], 2) + math.Pow(pos[1]-c.Team1Flag[1], 2))
			if dist < 30 {
				c.returnFlag(1)
				return "flag_return"
			}
		}
	}
	return ""
}

// CheckFlagCapture checks if a carrier has reached the enemy base.
func (c *CTFState) CheckFlagCapture(team int, pos [2]float64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if team == 0 && c.Team1Carrier != 0 {
		homeDist := math.Sqrt(math.Pow(pos[0]-c.Team0Home[0], 2) + math.Pow(pos[1]-c.Team0Home[1], 2))
		if homeDist < 40 {
			c.Captures[0]++
			c.Team1Carrier = 0
			c.resetFlag(1)
			return true
		}
	}
	if team == 1 && c.Team0Carrier != 0 {
		homeDist := math.Sqrt(math.Pow(pos[0]-c.Team1Home[0], 2) + math.Pow(pos[1]-c.Team1Home[1], 2))
		if homeDist < 40 {
			c.Captures[1]++
			c.Team0Carrier = 0
			c.resetFlag(0)
			return true
		}
	}
	return false
}

func (c *CTFState) returnFlag(team int) {
	if team == 0 {
		c.Team0Flag = c.Team0Home
		c.Team0AtHome = true
		c.Team0Carrier = 0
	} else {
		c.Team1Flag = c.Team1Home
		c.Team1AtHome = true
		c.Team1Carrier = 0
	}
}

func (c *CTFState) resetFlag(team int) {
	if team == 0 {
		c.Team0Flag = c.Team0Home
		c.Team0AtHome = true
	} else {
		c.Team1Flag = c.Team1Home
		c.Team1AtHome = true
	}
}

// ─── Domination State ────────────────────────────────────────────────

// DominationState tracks capture point ownership and progress.
type DominationState struct {
	mu          sync.RWMutex
	Points      []DominationPoint
	TeamScore   [2]int
	TickRateSec int // score tick interval
}

// DominationPoint represents a single capture point.
type DominationPoint struct {
	Label     string     `json:"label"`     // "A", "B", "C"
	Position  [2]float64 `json:"position"`
	Radius    float64    `json:"radius"`
	Owner     int        `json:"owner"`      // -1 = neutral, 0 = team 0, 1 = team 1
	Progress  float64    `json:"progress"`   // 0-1 capture progress
	Capturing int        `json:"capturing"`  // which team is capturing (-1 = none)
}

// NewDominationState creates domination state with 3 capture points.
func NewDominationState() *DominationState {
	return &DominationState{
		Points: []DominationPoint{
			{Label: "A", Position: [2]float64{500, 200}, Radius: 50, Owner: -1},
			{Label: "B", Position: [2]float64{250, 600}, Radius: 50, Owner: -1},
			{Label: "C", Position: [2]float64{750, 600}, Radius: 50, Owner: -1},
		},
		TickRateSec: 5,
	}
}

// TickCapturePoints ticks the domination capture mechanics.
func (d *DominationState) TickCapturePoints(players map[int64]*SessionPlayer) {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Count players near each point per team
	for i := range d.Points {
		pt := &d.Points[i]
		team0near := 0
		team1near := 0

		for _, p := range players {
			if !p.Alive {
				continue
			}
			dx := p.Position[0] - pt.Position[0]
			dy := p.Position[1] - pt.Position[1]
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist < pt.Radius {
				if p.Team == 0 {
					team0near++
				} else {
					team1near++
				}
			}
		}

		// Determine capture direction
		if team0near > 0 && team1near == 0 {
			pt.Progress += 0.02 * float64(team0near)
			pt.Capturing = 0
		} else if team1near > 0 && team0near == 0 {
			pt.Progress += 0.02 * float64(team1near)
			pt.Capturing = 1
		} else if team0near == 0 && team1near == 0 {
			// Decay progress if no one is near
			if pt.Owner == -1 && pt.Progress > 0 {
				pt.Progress -= 0.01
			}
			pt.Capturing = -1
		}

		// Clamp progress
		if pt.Progress > 1.0 {
			pt.Progress = 1.0
		}
		if pt.Progress < 0 {
			pt.Progress = 0
		}

		// Check if captured
		if pt.Progress >= 1.0 && pt.Capturing >= 0 && pt.Owner != pt.Capturing {
			pt.Owner = pt.Capturing
			pt.Progress = 0
		}
	}

	// Award score per tick based on owned points
	for _, pt := range d.Points {
		if pt.Owner == 0 {
			d.TeamScore[0]++
		} else if pt.Owner == 1 {
			d.TeamScore[1]++
		}
	}
}

// ─── Kill Confirmed / Dog Tag State ──────────────────────────────────

// DogTag represents a collectible tag from a killed player.
type DogTag struct {
	ID       int64       `json:"id"`
	Position [2]float64  `json:"position"`
	OwnerID  int64       `json:"owner_id"`  // player who killed
	Team     int         `json:"team"`      // team of the killed player
	Collected bool       `json:"collected"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt time.Time  `json:"expires_at"`
}

// KCState tracks dog tags on the map.
type KCState struct {
	mu       sync.RWMutex
	Tags     []DogTag
	TeamScore [2]int
	TagLifetimeSec int
	nextID   int64
}

// NewKCState creates KC state.
func NewKCState() *KCState {
	return &KCState{
		TagLifetimeSec: 15,
		nextID: 1,
	}
}

// SpawnTag creates a dog tag at a position.
func (k *KCState) SpawnTag(pos [2]float64, ownerID int64, team int) {
	k.mu.Lock()
	defer k.mu.Unlock()
	now := time.Now()
	k.Tags = append(k.Tags, DogTag{
		ID: k.nextID, Position: pos, OwnerID: ownerID,
		Team: team, CreatedAt: now, ExpiresAt: now.Add(time.Duration(k.TagLifetimeSec) * time.Second),
	})
	k.nextID++
}

// CollectTag checks if a player can collect a tag at their position.
func (k *KCState) CollectTag(playerPos [2]float64, playerTeam int) *DogTag {
	k.mu.Lock()
	defer k.mu.Unlock()

	for i, tag := range k.Tags {
		if tag.Collected || time.Now().After(tag.ExpiresAt) {
			continue
		}
		dx := playerPos[0] - tag.Position[0]
		dy := playerPos[1] - tag.Position[1]
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist < 25 {
			// Confirm: pickup enemy tag. Deny: pickup teammate tag.
			if playerTeam != tag.Team {
				k.TeamScore[playerTeam]++
			}
			k.Tags[i].Collected = true
			return &k.Tags[i]
		}
	}
	return nil
}

// CleanupExpiredTags removes expired tags.
func (k *KCState) CleanupExpiredTags() {
	k.mu.Lock()
	defer k.mu.Unlock()
	now := time.Now()
	var active []DogTag
	for _, tag := range k.Tags {
		if !tag.Collected && now.Before(tag.ExpiresAt) {
			active = append(active, tag)
		}
	}
	k.Tags = active
}

// ─── Bomb / Search & Destroy State ──────────────────────────────────

// BombState tracks the bomb carrier and bomb sites.
type BombState struct {
	mu            sync.RWMutex
	BombCarrier   int64       // player ID carrying the bomb
	BombPlanted   bool
	BombSite      string      // "A" or "B"
	BombPosition  [2]float64  // where the bomb was planted
	PlantProgress  float64    // 0-1 plant progress
	DefuseProgress float64    // 0-1 defuse progress
	PlantTime     time.Time
	DefuseTime    time.Time
	FuseTimeSec   int         // seconds until bomb detonates
	PlantRange    float64     // 30 units
	Sites         []BombSite
	Rounds        [2]int      // scores per team
	CurrentRound  int
	SwitchSidesAt int         // switch after this many rounds
}

// BombSite defines a bomb plant location.
type BombSite struct {
	Label    string     `json:"label"`    // "A" or "B"
	Position [2]float64 `json:"position"`
	Radius   float64    `json:"radius"`
}

// NewBombState creates bomb state for S&D mode.
func NewBombState() *BombState {
	return &BombState{
		FuseTimeSec: 45,
		PlantRange:  30,
		Sites: []BombSite{
			{Label: "A", Position: [2]float64{300, 300}, Radius: 40},
			{Label: "B", Position: [2]float64{700, 700}, Radius: 40},
		},
		SwitchSidesAt: 3,
	}
}

// ─── Game Mode Registry ─────────────────────────────────────────────

// GetGameMode returns a game mode config by type.
func GetGameMode(mode GameModeType) (GameModeConfig, bool) {
	m, ok := GameModeRegistry[mode]
	return m, ok
}

// ListGameModes returns all available game modes.
func ListGameModes() []GameModeConfig {
	modes := make([]GameModeConfig, 0, len(GameModeRegistry))
	for _, m := range GameModeRegistry {
		modes = append(modes, m)
	}
	return modes
}

// ─── Game Mode Session Integration ──────────────────────────────────

// GameModeSession extends a GameSession with mode-specific state.
type GameModeSession struct {
	Session      *GameSession
	Mode         GameModeType
	Config       GameModeConfig
	CTF          *CTFState          `json:"ctf,omitempty"`
	Domination   *DominationState   `json:"domination,omitempty"`
	KC           *KCState           `json:"kc,omitempty"`
	Bomb         *BombState         `json:"bomb,omitempty"`
	StartedAt    time.Time
	Scores       []int              // per-team or per-player scores
}

// GameModeManager manages custom game mode sessions.
type GameModeManager struct {
	mu       sync.RWMutex
	sessions map[int64]*GameModeSession
}

// NewGameModeManager creates a new game mode manager.
func NewGameModeManager() *GameModeManager {
	return &GameModeManager{
		sessions: make(map[int64]*GameModeSession),
	}
}

// CreateGameModeSession creates a new game mode session.
func (gmm *GameModeManager) CreateGameModeSession(session *GameSession, mode GameModeType) *GameModeSession {
	gmm.mu.Lock()
	defer gmm.mu.Unlock()

	config, ok := GameModeRegistry[mode]
	if !ok {
		config = GameModeRegistry[ModeFFA]
	}

	gms := &GameModeSession{
		Session:   session,
		Mode:      mode,
		Config:    config,
		StartedAt: time.Now(),
		Scores:    make([]int, config.TeamCount+1), // +1 for FFA
	}

	// Initialize mode-specific state
	switch mode {
	case ModeCTF:
		gms.CTF = NewCTFState()
	case ModeDOM:
		gms.Domination = NewDominationState()
	case ModeKC:
		gms.KC = NewKCState()
	case ModeSND:
		gms.Bomb = NewBombState()
	}

	gmm.sessions[session.ID] = gms
	return gms
}

// GetGameModeSession returns the game mode state for a session.
func (gmm *GameModeManager) GetGameModeSession(sessionID int64) *GameModeSession {
	gmm.mu.RLock()
	defer gmm.mu.RUnlock()
	return gmm.sessions[sessionID]
}

// RemoveGameModeSession removes a game mode session.
func (gmm *GameModeManager) RemoveGameModeSession(sessionID int64) {
	gmm.mu.Lock()
	defer gmm.mu.Unlock()
	delete(gmm.sessions, sessionID)
}
