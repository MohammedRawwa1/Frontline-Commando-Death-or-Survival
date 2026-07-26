package game

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Shot Trail Data ──────────────────────────────────────────────────

// ShotTrail tracks a single shot for client-side bullet trail rendering.
type ShotTrail struct {
	OriginX  float64 `json:"ox"`
	OriginY  float64 `json:"oy"`
	TargetX  float64 `json:"tx"`
	TargetY  float64 `json:"ty"`
	WeaponID string  `json:"weapon"`
	Hit      bool    `json:"hit"`
}

// ─── Session Types ─────────────────────────────────────────────────────

var (
	ErrSessionFull      = errors.New("session is full")
	ErrSessionNotActive = errors.New("session is not active")
	ErrPlayerNotInGame  = errors.New("player not in this game session")
	ErrNotYourTurn      = errors.New("not your turn in the action queue")
)

type SessionStatus string

const (
	SessionPending   SessionStatus = "pending"
	SessionActive    SessionStatus = "active"
	SessionCompleted SessionStatus = "completed"
	SessionAbandoned SessionStatus = "abandoned"
)

type SessionType string

const (
	SessionPVP  SessionType = "pvp"
	SessionPVE  SessionType = "pve"
	SessionSurvival SessionType = "survival"
)

// ─── Player in Session ─────────────────────────────────────────────────

type SessionPlayer struct {
	PlayerID int64            `json:"player_id"`
	Username string           `json:"username"`
	Team     int              `json:"team"`
	Health   int              `json:"health"`
	MaxHealth int             `json:"max_health"`
	Shield   int              `json:"shield"`
	MaxShield int             `json:"max_shield"`
	Position [2]float64       `json:"position"`    // x, y
	Alive    bool             `json:"alive"`
	Score    int              `json:"score"`
	Kills    int              `json:"kills"`
	Deaths   int              `json:"deaths"`
	Assists  int              `json:"assists"`
	Weapon   string           `json:"weapon"`      // weapon_id
	Level    int              `json:"-"`            // cached player level for reward calculations
	KSState  *PlayerKillstreakState `json:"-"`     // killstreak tracking (not serialized to clients)
	WeaponInvID int64               `json:"-"`     // cached inventory ID for attachment lookups (not serialized)
	HasSuppressor bool               `json:"-"`     // cached suppressor check (not serialized)
	CamoKillStreak int               `json:"-"`     // consecutive kills without death (for bloodthirsty camos)

	// Exposed killstreak data for client-side HUD (populated from KSState in toState)
	KillstreakScore     int              `json:"ks_score,omitempty"`
	AvailableKillstreaks []KillstreakDef  `json:"ks_available,omitempty"`
}

// ─── Session ───────────────────────────────────────────────────────────

type GameSession struct {
	ID        int64
	Type      SessionType
	Status    SessionStatus
	MapID     string
	MaxPlayers int
	Players   map[int64]*SessionPlayer
	TeamCount int
	TickCount int
	StartTime time.Time
	mu        sync.RWMutex
	done      chan struct{}

	// Callback to send state to connected clients
	BroadcastFunc func(sessionID int64, state *SessionState) error

	// Active killstreak effects
	ActiveEffects map[string]*ActiveEffect `json:"-"`

	// Active PvE encounters (FSM-based)
	Encounters map[int64]*Encounter `json:"-"`

	// Recent shot trails (accumulated between broadcasts)
	RecentShots []ShotTrail
}

type SessionState struct {
	SessionID int64                    `json:"session_id"`
	Status    SessionStatus            `json:"status"`
	Tick      int                      `json:"tick"`
	Players   map[int64]*SessionPlayer `json:"players"`
	Duration  int64                    `json:"duration_ms"`
	Winner    int                      `json:"winner_team"` // -1 = none yet
	Shots     []ShotTrail              `json:"shots,omitempty"` // bullet trails for this tick

	// Encounter state for real-time boss health bars and phase tracking
	Encounters []EncounterStateSummary `json:"encounters,omitempty"`

	// Active killstreak effects for client-side HUD indicators
	ActiveEffects []ActiveEffectSummary `json:"active_effects,omitempty"`
}

// ActiveEffectSummary is a minimal view of active effects for client-side display.
type ActiveEffectSummary struct {
	Type       string `json:"type"`
	Team       int    `json:"team"`
	RemainingMs int   `json:"remaining_ms"`
}

// EncounterStateSummary is a minimal view of an encounter for client-side HUD rendering.
type EncounterStateSummary struct {
	ID        int64           `json:"id"`
	Phase     EncounterPhase  `json:"phase"`
	Preset    string          `json:"preset,omitempty"` // encounter preset name (tank_assault, etc.)
	AlarmOn   bool            `json:"alarm_raised"`
	Enemies   []EnemySummary  `json:"enemies"`
}

// EnemySummary is a lightweight enemy view for broadcasting to clients.
type EnemySummary struct {
	ID        int64       `json:"id"`
	Type      EnemyType   `json:"type"`
	Name      string      `json:"name"`
	Health    int         `json:"health"`
	MaxHealth int         `json:"max_health"`
	Alive     bool        `json:"alive"`
	Phase     EncounterPhase `json:"phase"`
}

// ─── Wallet Push Callback ─────────────────────────────────────────────

// WalletUpdateFn is a callback that pushes wallet state to a specific player.
// Set by WSHub after SessionManager is created to avoid circular dependencies.
type WalletUpdateFn func(playerID int64, payload *WalletUpdatePayload)

// ─── Session Manager ───────────────────────────────────────────────────

type SessionManager struct {
	sessions       map[int64]*GameSession
	mu             sync.RWMutex
	nextID         int64
	log            *slog.Logger
	pool           *pgxpool.Pool // for mission progress tracking & rewards
	walletCallback WalletUpdateFn // set by WSHub for real-time wallet push
	dm             *DeployableManager // deployable equipment manager
	tm             *TacticalManager   // tactical zone/barrel/breach manager
}

func NewSessionManager(log *slog.Logger, pool *pgxpool.Pool) *SessionManager {
	return &SessionManager{
		sessions: make(map[int64]*GameSession),
		nextID:   1,
		log:      log,
		pool:     pool,
	}
}

func (sm *SessionManager) SetDeployableManager(dm *DeployableManager) {
	sm.dm = dm
}

func (sm *SessionManager) SetTacticalManager(tm *TacticalManager) {
	sm.tm = tm
}

// SetWalletCallback registers the wallet push function (called from WSHub after creation).
func (sm *SessionManager) SetWalletCallback(fn WalletUpdateFn) {
	sm.walletCallback = fn
}

func (sm *SessionManager) CreateSession(sType SessionType, mapID string, maxPlayers, teamCount int) *GameSession {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	session := &GameSession{
		ID:            sm.nextID,
		Type:          sType,
		Status:        SessionPending,
		MapID:         mapID,
		MaxPlayers:    maxPlayers,
		Players:       make(map[int64]*SessionPlayer),
		TeamCount:     teamCount,
		TickCount:     0,
		StartTime:     time.Now(),
		done:          make(chan struct{}),
		ActiveEffects: make(map[string]*ActiveEffect),
		Encounters:    make(map[int64]*Encounter),
	}
	sm.nextID++

	sm.sessions[session.ID] = session
	sm.log.Info("session created", "id", session.ID, "type", sType, "map", mapID)
	return session
}

func (sm *SessionManager) GetSession(id int64) *GameSession {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.sessions[id]
}

func (sm *SessionManager) JoinSession(sessionID, playerID int64, username string) error {
	sm.mu.RLock()
	session, ok := sm.sessions[sessionID]
	sm.mu.RUnlock()
	if !ok {
		return ErrSessionNotActive
	}

	session.mu.Lock()
	defer session.mu.Unlock()

	if len(session.Players) >= session.MaxPlayers {
		return ErrSessionFull
	}
	if _, exists := session.Players[playerID]; exists {
		return nil // already in
	}

	// Assign to smallest team
	teamCounts := make([]int, session.TeamCount)
	for _, p := range session.Players {
		if p.Team < session.TeamCount {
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

	session.Players[playerID] = &SessionPlayer{
		PlayerID:  playerID,
		Username:  username,
		Team:      minTeam,
		Health:    100,
		MaxHealth: 100,
		Shield:    0,
		MaxShield: 0,
		Position:  spawnPosition(session.MapID, minTeam),
		Alive:     true,
		Weapon:    "pist_glock",
		Level:     1, // default; will be updated on session start
	}

	sm.log.Info("player joined session", "session_id", sessionID, "player_id", playerID)
	return nil
}

func (sm *SessionManager) LeaveSession(sessionID, playerID int64) error {
	sm.mu.RLock()
	session, ok := sm.sessions[sessionID]
	sm.mu.RUnlock()
	if !ok {
		return ErrSessionNotActive
	}

	session.mu.Lock()
	defer session.mu.Unlock()

	if _, exists := session.Players[playerID]; !exists {
		return ErrPlayerNotInGame
	}
	delete(session.Players, playerID)

	// If no players left, abandon the session
	if len(session.Players) == 0 {
		session.Status = SessionAbandoned
		close(session.done)
	}

	sm.log.Info("player left session", "session_id", sessionID, "player_id", playerID)
	return nil
}

func (sm *SessionManager) StartSession(sessionID int64) error {
	sm.mu.RLock()
	session, ok := sm.sessions[sessionID]
	sm.mu.RUnlock()
	if !ok {
		return ErrSessionNotActive
	}

	session.mu.Lock()
	if session.Status != SessionPending {
		session.mu.Unlock()
		return errors.New("session already started or completed")
	}
	session.Status = SessionActive
	session.StartTime = time.Now()

	// Fetch actual player levels from DB for reward calculations
	if sm.pool != nil {
		ctx := context.Background()
		for _, p := range session.Players {
			if p.PlayerID < 1000000 { // real players only
				var level int
				err := sm.pool.QueryRow(ctx, `SELECT level FROM players WHERE id = $1`, p.PlayerID).Scan(&level)
				if err == nil && level > 0 {
					p.Level = level
				}
			}
		}
	}

	session.mu.Unlock()

	// Start game tick loop
	go sm.tickLoop(session)
	return nil
}

func (sm *SessionManager) tickLoop(session *GameSession) {
	ticker := time.NewTicker(100 * time.Millisecond) // 10 ticks/sec
	defer ticker.Stop()

	for {
		select {
		case <-session.done:
			return
		case <-ticker.C:
			sm.tick(session)
		}
	}
}

func (sm *SessionManager) tick(session *GameSession) {
	session.mu.Lock()
	defer session.mu.Unlock()

	if session.Status != SessionActive {
		return
	}

	session.TickCount++

	// ── Process Active Killstreak Effects (Chopper tick damage, expiry cleanup) ──
	tickMs := 100 // each tick is 100ms
	for effectKey, effect := range session.ActiveEffects {
		elapsedMs := (session.TickCount - effect.StartTick) * tickMs
		if elapsedMs >= effect.DurationMs {
			delete(session.ActiveEffects, effectKey) // expired — cleanup
			continue
		}
		// Chopper: deal damage per tick to random alive enemy on the opposing team
		if effect.Type == "chopper" && effect.DamagePerTick > 0 {
			var aliveEnemies []*SessionPlayer
			for _, p := range session.Players {
				if p.Team != effect.Team && p.Alive {
					aliveEnemies = append(aliveEnemies, p)
				}
			}
			if len(aliveEnemies) > 0 {
				target := aliveEnemies[rand.IntN(len(aliveEnemies))]
				target.Health -= effect.DamagePerTick
				if target.Health <= 0 {
					target.Alive = false
					target.Health = 0
					// Credit the kill to the chopper owner
					if owner, exists := session.Players[effect.OwnerID]; exists && owner.Alive {
						owner.Kills++
					}
				}
			}
		}
	}

	// ── Tick Deployable Equipment (Sentry turrets, ammo boxes, shields) ──
	if sm.dm != nil {
		sm.dm.TickDeployables(session)
	}

	// ── Tick Tactical Zones (gas DOT, smoke effects) ──
	if sm.tm != nil {
		sm.tm.TickZones(session)
		sm.tm.TickExplosiveBarrels(session)
		sm.tm.TickBreachingCharges()
	}

	// Tick PvE encounters (reinforcement spawning, phase transitions, enemy attacks)
	if len(session.Encounters) > 0 {
		playerPositions := make(map[int64][2]float64)
		for _, p := range session.Players {
			if p.PlayerID < 1000000 && p.Alive {
				playerPositions[p.PlayerID] = p.Position
			}
		}
		for _, enc := range session.Encounters {
			if enc.Phase == PhaseResolved {
				continue
			}
			// Advance the encounter FSM
			enc.Advance(playerPositions)
			// Tick reinforcement waves
			spawned := enc.TickReinforcements()
			for _, es := range spawned {
				// Register spawned reinforcements as bots in the session
				botID := nextBotID
				nextBotID++
				es.ID = botID
				session.Players[botID] = &SessionPlayer{
					PlayerID:  botID,
					Username:  es.Name + "_R",
					Team:      1, // enemies always team 1
					Health:    es.Health,
					MaxHealth: es.MaxHealth,
					Position:  es.Position,
					Alive:     true,
					Weapon:    "ar_m4",
				}
			}
			// Enemy attacks: enemies shoot at nearby players within desiredRange
			trails := enc.TickEnemyAttacks(playerPositions, session.Players)
			for _, t := range trails {
				session.RecentShots = append(session.RecentShots, t)
			}
			// Resolve collisions: push overlapping enemies apart (vehicles need larger spacing)
			enc.ResolveEnemyCollisions()
		}
	}

	// Check win condition: one team eliminated
	aliveByTeam := make(map[int]int)
	for _, p := range session.Players {
		if p.Alive {
			aliveByTeam[p.Team]++
		}
	}

	if len(aliveByTeam) <= 1 && len(session.Players) > 0 {
		winner := -1
		for team := range aliveByTeam {
			winner = team
		}
		session.Status = SessionCompleted
		close(session.done)

		sm.log.Info("session completed", "id", session.ID, "winner_team", winner, "ticks", session.TickCount)

		// Award rewards, track missions, and push wallet updates (non-blocking background context)
		if sm.pool != nil {
			ctx := context.Background()
			for _, p := range session.Players {
				_, _ = UpdateMissionProgress(ctx, sm.pool, p.PlayerID, "matches", 1)
				won := p.Team == winner
				if won {
					_, _ = UpdateMissionProgress(ctx, sm.pool, p.PlayerID, "wins", 1)
				}
				// Track killstreak milestone missions
				if p.Kills >= 3 {
					_, _ = UpdateMissionProgress(ctx, sm.pool, p.PlayerID, "killstreak", 1)
				}

				// Calculate and award match rewards (coins + diamonds)
				// Use the cached player level (fetched from DB in StartSession)
				if p.PlayerID < 1000000 { // only real players, not bots
					playerLevel := p.Level
					if playerLevel < 1 {
						playerLevel = 1
					}
					reward := CalculatePVPReward(won, p.Kills, p.Deaths, playerLevel)
					var reason string
					if won {
						reason = "match_win"
					} else {
						reason = "match_complete"
					}

					if reward.Coins > 0 {
						_ = AddCoins(ctx, sm.pool, p.PlayerID, reward.Coins)
					}
					if reward.Diamonds > 0 {
						_ = AddDiamonds(ctx, sm.pool, p.PlayerID, reward.Diamonds)
					}

					// Push wallet update via WebSocket if callback is set
					if sm.walletCallback != nil && (reward.Coins > 0 || reward.Diamonds > 0) {
						w, err := GetWallet(ctx, sm.pool, p.PlayerID)
						if err == nil {
							payload := BuildWalletUpdate(w, reason)
							payload.CoinsDelta = reward.Coins
							payload.DiamondsDelta = reward.Diamonds
							sm.walletCallback(p.PlayerID, payload)
						}
					}
				}
			}
		}

		// Broadcast final state
		if session.BroadcastFunc != nil {
			state := session.toState(winner)
			_ = session.BroadcastFunc(session.ID, state)
		}
		return
	}

	// Broadcast state every tick
	if session.BroadcastFunc != nil {
		state := session.toState(-1)
		_ = session.BroadcastFunc(session.ID, state)
	}
}

// ─── Player Actions ────────────────────────────────────────────────────

type PlayerAction struct {
	SessionID int64   `json:"session_id"`
	PlayerID  int64   `json:"player_id"`
	Type      string  `json:"type"` // "move", "shoot", "reload", "use_item"
	Data      any     `json:"data"`
}

type MoveAction struct {
	TargetX float64 `json:"target_x"`
	TargetY float64 `json:"target_y"`
}

type ShootAction struct {
	TargetPlayerID int64   `json:"target_player_id"`
	WeaponID       string  `json:"weapon_id"`
	Distance       int     `json:"distance"`
}

func (sm *SessionManager) ProcessAction(ctx context.Context, action PlayerAction) error {
	sm.mu.RLock()
	session, ok := sm.sessions[action.SessionID]
	sm.mu.RUnlock()
	if !ok {
		return ErrSessionNotActive
	}

	session.mu.Lock()
	defer session.mu.Unlock()

	player, exists := session.Players[action.PlayerID]
	if !exists {
		return ErrPlayerNotInGame
	}
	if !player.Alive {
		return errors.New("player is dead")
	}

	switch action.Type {
	case "move":
		return sm.processMove(player, action.Data)
	case "shoot":
		return sm.processShoot(session, player, action.Data)
	case "switch_weapon":
		// Client-side loadout switching — update weapon ID on the session player
		data, ok := action.Data.(map[string]any)
		if !ok {
			return errors.New("invalid switch_weapon data")
		}
		if wp, exists := data["weapon_id"]; exists {
			if wpStr, ok2 := wp.(string); ok2 {
				player.Weapon = wpStr
			}
		}
		return nil
	case "deploy":
		// Deploy equipment — handled by WSHub directly with access to DeployableManager
		return errors.New("deploy handled via WebSocket hub directly")
	case "use_grenade":
		// Tactical grenade — handled by WSHub directly with access to TacticalManager
		return errors.New("grenade handled via WebSocket hub directly")
	case "throw_tactical":
		// Client-side tactical throw — currently handled client-side for visuals
		// Future: server-authoritative throw with area-of-effect damage
		return nil
	case "activate_killstreak":
		data, ok := action.Data.(map[string]any)
		if !ok {
			return errors.New("invalid activate_killstreak data")
		}
		ksID, _ := data["killstreak_id"].(string)
		targetX, _ := data["target_x"].(float64)
		targetY, _ := data["target_y"].(float64)
		targetPos := [2]float64{targetX, targetY}
		_, err := ActivateKillstreak(session, action.PlayerID, ksID, targetPos)
		return err
	default:
		return fmt.Errorf("unknown action type: %s", action.Type)
	}
}

func (sm *SessionManager) processMove(player *SessionPlayer, data any) error {
	move, ok := data.(MoveAction)
	if !ok {
		// Try map decode
		m, ok2 := data.(map[string]any)
		if !ok2 {
			return errors.New("invalid move data")
		}
		move.TargetX, _ = m["target_x"].(float64)
		move.TargetY, _ = m["target_y"].(float64)
	}

	// Clamp to map bounds (1000x1000)
	if move.TargetX < 0 {
		move.TargetX = 0
	}
	if move.TargetX > 1000 {
		move.TargetX = 1000
	}
	if move.TargetY < 0 {
		move.TargetY = 0
	}
	if move.TargetY > 1000 {
		move.TargetY = 1000
	}

	player.Position = [2]float64{move.TargetX, move.TargetY}
	return nil
}

func (sm *SessionManager) processShoot(session *GameSession, attacker *SessionPlayer, data any) error {
	shoot, ok := data.(ShootAction)
	if !ok {
		m, ok2 := data.(map[string]any)
		if !ok2 {
			return errors.New("invalid shoot data")
		}
		shoot.TargetPlayerID = int64(m["target_player_id"].(float64))
		shoot.WeaponID, _ = m["weapon_id"].(string)
		shoot.Distance = int(m["distance"].(float64))
	}

	target, exists := session.Players[shoot.TargetPlayerID]
	if !exists || !target.Alive || target.Team == attacker.Team {
		return errors.New("invalid target")
	}

	// Record shot trail (before damage so we capture original positions)
	session.RecentShots = append(session.RecentShots, ShotTrail{
		OriginX:  attacker.Position[0],
		OriginY:  attacker.Position[1],
		TargetX:  target.Position[0],
		TargetY:  target.Position[1],
		WeaponID: shoot.WeaponID,
		Hit:      true,
	})

	weaponDef, ok := WeaponPresets[shoot.WeaponID]
	if !ok {
		return fmt.Errorf("unknown weapon: %s", shoot.WeaponID)
	}

	// Load attachments and compute modified weapon stats — query DB only once per session
	if sm.pool != nil {
		ctx := context.Background()
		weaponInvID := attacker.WeaponInvID
		if weaponInvID == 0 {
			_ = sm.pool.QueryRow(ctx,
				`SELECT id FROM player_inventory
				 WHERE player_id = $1 AND item_type = 'weapon' AND item_id = $2 AND quantity > 0
				 ORDER BY id DESC LIMIT 1`,
				attacker.PlayerID, shoot.WeaponID).Scan(&weaponInvID)
			if weaponInvID > 0 {
				attacker.WeaponInvID = weaponInvID // cache for subsequent shots
			}
		}
		if weaponInvID > 0 {
			if modified, _, err := ComputeWeaponWithAttachments(ctx, sm.pool, attacker.PlayerID, weaponInvID); err == nil {
				weaponDef = *modified
			}
			// Check for suppressor only once per session and cache it
			if !attacker.HasSuppressor {
				attachRows, aErr := sm.pool.Query(ctx,
					`SELECT attachment_id FROM weapon_attachments
					 WHERE player_id = $1 AND weapon_inventory_id = $2`,
					attacker.PlayerID, weaponInvID)
				if aErr == nil {
					for attachRows.Next() {
						var aid string
						if attachRows.Scan(&aid) == nil && aid == "barrel_suppressor" {
							attacker.HasSuppressor = true
						}
					}
					attachRows.Close()
				}
			}
		}
	}

	result := ResolveCombat(&weaponDef, 1, 0, shoot.Distance)

	target.Health -= result.DamageDealt
	attacker.Score += result.DamageDealt

	// Track damage dealt for missions (non-blocking)
	if sm.pool != nil {
		ctx := context.Background()
		_, _ = UpdateMissionProgress(ctx, sm.pool, attacker.PlayerID, "damage", result.DamageDealt)
		if result.Headshot {
			_, _ = UpdateMissionProgress(ctx, sm.pool, attacker.PlayerID, "headshots", 1)
		}
	}

	// Check for killstreak unlocks
	_ = CheckKillstreakUnlocks(attacker, result.DamageDealt)

	if result.Headshot {
		attacker.Score += 10 // bonus for headshot
		_ = CheckKillstreakUnlocks(attacker, 10)
	}

	// Noise propagation: report gunfire to PvE encounters
	if len(session.Encounters) > 0 {
		noiseRadius := getWeaponNoiseRadius(weaponDef.Type)
		if attacker.HasSuppressor {
			noiseRadius /= 2
		}
		if noiseRadius > 0 {
			for _, enc := range session.Encounters {
				_ = enc.ReportNoise(attacker.Position, noiseRadius)
			}
		}
	}

	if target.Health <= 0 {
		target.Alive = false
		target.Health = 0
		attacker.Kills++
		target.Deaths++

		// Track kill for missions (non-blocking)
		if sm.pool != nil {
			ctx := context.Background()
			_, _ = UpdateMissionProgress(ctx, sm.pool, attacker.PlayerID, "kills", 1)

			// ── Weapon Camo Progress Tracking ──
			// Track kills, headshots, and longshots per weapon for camo challenges.
			// Runs non-blocking to avoid slowing the tick loop.
			camoWeapon := shoot.WeaponID
			if camoWeapon == "" {
				camoWeapon = attacker.Weapon
			}

			// Every kill counts toward "kills" camos
			_, _ = ProcessCamoEvent(ctx, sm.pool, CamoEvent{
				PlayerID: attacker.PlayerID,
				WeaponID: camoWeapon,
				Type:     "kills",
				Count:    1,
			})

			// Headshot bonus for "headshots" camos
			if result.Headshot {
				_, _ = ProcessCamoEvent(ctx, sm.pool, CamoEvent{
					PlayerID: attacker.PlayerID,
					WeaponID: camoWeapon,
					Type:     "headshots",
					Count:    1,
				})
			}

			// Longshot for distance > 80 units
			if shoot.Distance > 80 {
				_, _ = ProcessCamoEvent(ctx, sm.pool, CamoEvent{
					PlayerID: attacker.PlayerID,
					WeaponID: camoWeapon,
					Type:     "longshot_kills",
					Count:    1,
				})
			}

			// Bloodthirsty: every 5 consecutive kills without dying
			attacker.CamoKillStreak++
			if attacker.CamoKillStreak%5 == 0 {
				_, _ = ProcessCamoEvent(ctx, sm.pool, CamoEvent{
					PlayerID: attacker.PlayerID,
					WeaponID: camoWeapon,
					Type:     "bloodthirsty",
					Count:    1,
				})
			}
		}

		// Assist nearby teammates
		for _, p := range session.Players {
			if p.Team == attacker.Team && p.PlayerID != attacker.PlayerID {
				dx := p.Position[0] - target.Position[0]
				dy := p.Position[1] - target.Position[1]
				dist := dx*dx + dy*dy
				if dist < 10000 { // within 100 units
					p.Assists++
				}
			}
		}

		// Reset the victim's kill streak (they died)
		target.CamoKillStreak = 0
	}

	sm.log.Debug("combat resolved",
		"attacker", attacker.PlayerID, "target", target.PlayerID,
		"damage", result.DamageDealt, "headshot", result.Headshot,
		"target_alive", target.Alive)

	return nil
}

// ─── Noise Propagation ────────────────────────────────────────────────

// getWeaponNoiseRadius returns the noise distance for a weapon type.
// Higher-caliber weapons are louder and alert enemies from further away.
func getWeaponNoiseRadius(wType WeaponType) int {
	switch wType {
	case WeaponPistol:
		return 150
	case WeaponSMG:
		return 250
	case WeaponAssaultRifle:
		return 350
	case WeaponShotgun:
		return 300
	case WeaponSniper:
		return 500
	case WeaponRPG:
		return 600
	case WeaponMelee:
		return 0 // silent
	default:
		return 250
	}
}

// ─── Helper Functions ──────────────────────────────────────────────────

func spawnPosition(mapID string, team int) [2]float64 {
	// Use new map system with proper spawn points
	x, y := GetSpawnPosition(mapID, team)
	return [2]float64{x, y}
}

func (s *GameSession) toState(winner int) *SessionState {
	players := make(map[int64]*SessionPlayer, len(s.Players))
	for id, p := range s.Players {
		cp := *p
		// Expose killstreak data to clients from the KSState struct
		if cp.KSState != nil {
			cp.KillstreakScore = cp.KSState.CurrentScore
			// Filter out streaks that are on cooldown so the client doesn't show
			// them as available (prevents flicker from optimistic removal)
			nowUnix := time.Now().Unix()
			for _, ks := range cp.KSState.Available {
				if lastUsed, exists := cp.KSState.Deployed[ks.ID]; exists {
					if nowUnix-lastUsed < int64(ks.CooldownSec) {
						continue // still on cooldown
					}
				}
				cp.AvailableKillstreaks = append(cp.AvailableKillstreaks, ks)
			}
		}
		players[id] = &cp
	}

	// Capture and clear recent shots
	shots := make([]ShotTrail, len(s.RecentShots))
	copy(shots, s.RecentShots)
	s.RecentShots = s.RecentShots[:0]

	// Build encounter summary for client-side boss health bars
	var encSummaries []EncounterStateSummary
	for _, enc := range s.Encounters {
		if enc.Phase == PhaseResolved {
			continue // skip resolved encounters
		}
		summary := EncounterStateSummary{
			ID:      enc.ID,
			Phase:   enc.Phase,
			AlarmOn: enc.AlarmRaised,
		}
		for _, enemy := range enc.Enemies {
			summary.Enemies = append(summary.Enemies, EnemySummary{
				ID:        enemy.ID,
				Type:      enemy.Type,
				Name:      enemy.Name,
				Health:    enemy.Health,
				MaxHealth: enemy.MaxHealth,
				Alive:     enemy.Alive,
				Phase:     enemy.Phase,
			})
		}
		encSummaries = append(encSummaries, summary)
	}

	// Build active effects summary for client-side HUD
	var activeEffects []ActiveEffectSummary
	for _, effect := range s.ActiveEffects {
		elapsedMs := int64(s.TickCount-effect.StartTick) * 100 // each tick is 100ms
		remainingMs := effect.DurationMs - int(elapsedMs)
		if remainingMs <= 0 {
			continue // expired
		}
		activeEffects = append(activeEffects, ActiveEffectSummary{
			Type:        effect.Type,
			Team:        effect.Team,
			RemainingMs: remainingMs,
		})
	}

	return &SessionState{
		SessionID:    s.ID,
		Status:       s.Status,
		Tick:         s.TickCount,
		Players:      players,
		Duration:     time.Since(s.StartTime).Milliseconds(),
		Winner:       winner,
		Shots:        shots,
		Encounters:   encSummaries,
		ActiveEffects: activeEffects,
	}

	// Note: Deployable and tactical summaries are not included in SessionState
	// to avoid overloading the broadcast. They are fetched via dedicated HTTP endpoints
	// (GET /deployables, GET /tactical) when the client is in an active session.
}

// ToState is the exported variant used by the WebSocket hub.
func (s *GameSession) ToState(winner int) *SessionState {
	state := s.toState(winner)
	// toState already handled shots, but ToState is also called directly
	// from the WebSocket hub; ensure no stale shots remain
	return state
}

// EncountersResolved returns true if all encounters in this session are resolved.
// Thread-safe: acquires read lock internally.
func (s *GameSession) EncountersResolved() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, enc := range s.Encounters {
		if enc.Phase != PhaseResolved {
			return false
		}
	}
	return true
}

// GetEncounterStates returns a snapshot of encounter state under read lock.
// This is the exported safe version for http handlers outside the game package.
func (s *GameSession) GetEncounterStates() []struct {
	ID          int64
	Phase       EncounterPhase
	PhaseLabel  string
	PhaseDialogue string
	Difficulty  BotTier
	AlarmRaised bool
	Enemies     []*EnemyState
	AliveCount  int
} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]struct {
		ID          int64
		Phase       EncounterPhase
		PhaseLabel  string
		PhaseDialogue string
		Difficulty  BotTier
		AlarmRaised bool
		Enemies     []*EnemyState
		AliveCount  int
	}, 0, len(s.Encounters))

	for _, enc := range s.Encounters {
		enemies := make([]*EnemyState, len(enc.Enemies))
		for i, e := range enc.Enemies {
			enemies[i] = e
		}
		result = append(result, struct {
			ID          int64
			Phase       EncounterPhase
			PhaseLabel  string
			PhaseDialogue string
			Difficulty  BotTier
			AlarmRaised bool
			Enemies     []*EnemyState
			AliveCount  int
		}{
			ID:            enc.ID,
			Phase:         enc.Phase,
			PhaseLabel:    enc.GetPhaseLabel(),
			PhaseDialogue: enc.GetPhaseDialogue(),
			Difficulty:    enc.Difficulty,
			AlarmRaised:   enc.AlarmRaised,
			Enemies:       enemies,
			AliveCount:    enc.AliveEnemyCount(),
		})
	}
	return result
}

// HasEncounters checks if the session has any encounters (thread-safe).
func (s *GameSession) HasEncounters() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.Encounters) > 0
}

// RLockPlayers acquires a read lock and invokes the callback with the players map.
// This allows external packages to safely read player data without accessing
// the unexported mu field directly.
func (s *GameSession) RLockPlayers(fn func(map[int64]*SessionPlayer)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fn(s.Players)
}

// ─── Campaign Encounter Session Lookup ───────────────────────────────

// FindPlayerCampaignSession finds an active PvE session for the given player.
// This is used to deduplicate session creation for campaign encounters.
func (sm *SessionManager) FindPlayerCampaignSession(playerID int64) *GameSession {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	for _, session := range sm.sessions {
		if session.Status != SessionActive || session.Type != SessionPVE {
			continue
		}
		session.mu.RLock()
		_, exists := session.Players[playerID]
		session.mu.RUnlock()
		if exists {
			return session
		}
	}
	return nil
}

// IsCampaignEncounterResolved checks if all encounters in a session are resolved.
func (sm *SessionManager) IsCampaignEncounterResolved(sessionID int64) bool {
	session := sm.GetSession(sessionID)
	if session == nil {
		return true // session gone, treat as resolved
	}
	session.mu.RLock()
	defer session.mu.RUnlock()
	for _, enc := range session.Encounters {
		if enc.Phase != PhaseResolved {
			return false
		}
	}
	return true
}

// ─── Cleanup ───────────────────────────────────────────────────────────

func (sm *SessionManager) Cleanup(maxAge time.Duration) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	now := time.Now()
	for id, session := range sm.sessions {
		if session.Status == SessionCompleted || session.Status == SessionAbandoned {
			if now.Sub(session.StartTime) > maxAge {
				delete(sm.sessions, id)
				sm.log.Debug("session cleaned up", "id", id)
			}
		}
	}
}
