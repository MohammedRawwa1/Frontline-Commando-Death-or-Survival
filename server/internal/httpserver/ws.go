package httpserver

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/jackc/pgx/v5/pgxpool"
	"frontline/server/internal/game"
)

// ─── WebSocket Hub ─────────────────────────────────────────────────────

type WSMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type WSClient struct {
	conn      *websocket.Conn
	playerID  int64
	sessionID int64
	mu        sync.Mutex
}

type WSHub struct {
	clients       map[int64]map[int64]*WSClient // sessionID -> playerID -> client
	lobbyClients  map[int64]map[int64]*WSClient // lobbyID -> playerID -> client (for lobby real-time updates)
	sessionMgr    *game.SessionManager
	bm            *game.BotManager
	dm            *game.DeployableManager
	tm            *game.TacticalManager
	log           *slog.Logger
	mu            sync.RWMutex
	pool          *pgxpool.Pool // for wallet operations in purchase_upgrade
}

func NewWSHub(sm *game.SessionManager, bm *game.BotManager, log *slog.Logger, dm *game.DeployableManager, tm *game.TacticalManager, pool *pgxpool.Pool) *WSHub {
	h := &WSHub{
		clients:       make(map[int64]map[int64]*WSClient),
		lobbyClients:  make(map[int64]map[int64]*WSClient),
		sessionMgr:    sm,
		bm:            bm,
		dm:            dm,
		tm:            tm,
		log:           log,
		pool:          pool,
	}
	// Register wallet push callback — when players earn rewards in sessions,
	// the SessionManager calls here and we forward to their WebSocket connection.
	sm.SetWalletCallback(func(playerID int64, payload *game.WalletUpdatePayload) {
		h.BroadcastWalletUpdate(playerID, payload)
	})
	return h
}

// ─── WebSocket Handler ─────────────────────────────────────────────────

func (h *WSHub) HandleWebSocket(w http.ResponseWriter, r *http.Request, p *Player) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // TLS handled upstream
	})
	if err != nil {
		h.log.Error("websocket accept failed", "err", err)
		return
	}
	defer conn.Close(websocket.StatusNormalClosure, "connection closed")

	// Wait for session join message
	_, msg, err := conn.Read(r.Context())
	if err != nil {
		return
	}

	var joinMsg struct {
		Type      string `json:"type"`
		SessionID int64  `json:"session_id"`
	}
	if err := json.Unmarshal(msg, &joinMsg); err != nil || joinMsg.Type != "join_session" {
		wsjson.Write(r.Context(), conn, map[string]string{"error": "expected join_session message"})
		return
	}

	// Join the session (creates if not exists)
	session := h.sessionMgr.GetSession(joinMsg.SessionID)
	if session == nil {
		session = h.sessionMgr.CreateSession(game.SessionPVP, "crossfire", 8, 2)
	}

	if err := h.sessionMgr.JoinSession(session.ID, p.ID, p.Username); err != nil {
		wsjson.Write(r.Context(), conn, map[string]string{"error": err.Error()})
		return
	}

	client := &WSClient{
		conn:      conn,
		playerID:  p.ID,
		sessionID: session.ID,
	}

	h.addClient(session.ID, client)
	defer h.removeClient(session.ID, client)

	// Set broadcast callback on session
	session.BroadcastFunc = func(sessionID int64, state *game.SessionState) error {
		return h.broadcast(sessionID, "game_state", state)
	}

	// Start the session if pending
	// For co-op PvE, start immediately with 1 player; for PvP, wait for 2
	if session.Status == game.SessionPending && len(session.Players) >= 1 && session.Type == game.SessionPVE {
		_ = h.sessionMgr.StartSession(session.ID)
	} else if session.Status == game.SessionPending && len(session.Players) >= 2 {
		_ = h.sessionMgr.StartSession(session.ID)
		// Fill with bots if not enough real players
		realPlayers := 0
		for _, p := range session.Players {
			if p.PlayerID < 1000000 { // bot IDs start at 1000000
				realPlayers++
			}
		}
		if realPlayers < 2 {
			h.bm.SpawnBots(session.ID, 2-realPlayers, game.BotRegular)
		}
	}

	// ─── Mark player online for presence tracking ────────────────
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.RemoteAddr
	}
	userAgent := r.Header.Get("User-Agent")
	if h.pool != nil {
		_ = game.MarkOnline(r.Context(), h.pool, p.ID, ip, userAgent)
	}

	// Send initial state
	sessionState := session.ToState(-1)
	h.sendToPlayer(session.ID, p.ID, "game_state", sessionState)

	// Read loop
	for {
		_, data, err := conn.Read(r.Context())
		if err != nil {
			break
		}
		h.handleMessage(p.ID, session.ID, data, conn)
	}
}

func (h *WSHub) handleMessage(playerID, sessionID int64, data []byte, conn *websocket.Conn) {
	var msg WSMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return
	}

	switch msg.Type {
	case "move":
		// Parse into map so processMove can decode it
		var moveData map[string]any
		if err := json.Unmarshal(msg.Payload, &moveData); err == nil {
			h.sessionMgr.ProcessAction(nil, game.PlayerAction{
				SessionID: sessionID,
				PlayerID:  playerID,
				Type:      "move",
				Data:      moveData,
			})
		}
	case "shoot":
		var shootData map[string]any
		if err := json.Unmarshal(msg.Payload, &shootData); err == nil {
			h.sessionMgr.ProcessAction(nil, game.PlayerAction{
				SessionID: sessionID,
				PlayerID:  playerID,
				Type:      "shoot",
				Data:      shootData,
			})
		}
	case "deploy":
		// Deploy equipment (sentry turret, ammo box, portable shield)
		var deployData struct {
			EquipmentType string    `json:"equipment_type"`
			TargetX       float64   `json:"target_x"`
			TargetY       float64   `json:"target_y"`
		}
		if err := json.Unmarshal(msg.Payload, &deployData); err == nil && deployData.EquipmentType != "" {
			h.handleDeploy(sessionID, playerID, deployData.EquipmentType, [2]float64{deployData.TargetX, deployData.TargetY})
		}
	case "use_grenade":
		// Use tactical grenade (smoke, gas, flashbang, frag)
		var nadeData struct {
			GrenadeType string    `json:"grenade_type"`
			TargetX     float64   `json:"target_x"`
			TargetY     float64   `json:"target_y"`
		}
		if err := json.Unmarshal(msg.Payload, &nadeData); err == nil && nadeData.GrenadeType != "" {
			h.handleTacticalGrenade(sessionID, playerID, nadeData.GrenadeType, [2]float64{nadeData.TargetX, nadeData.TargetY})
		}
	case "chat":
		var chatData struct {
			Channel string `json:"channel"`
			Content string `json:"content"`
			Team    int    `json:"team,omitempty"`
		}
		if err := json.Unmarshal(msg.Payload, &chatData); err == nil && chatData.Content != "" {
			// Send via ChatManager if available (stored on http.Server, not WSHub directly)
			// For now, forward to broadcast as a chat message
			h.broadcast(sessionID, "chat", map[string]any{
				"sender_id": playerID,
				"content":   chatData.Content,
				"channel":   chatData.Channel,
				"team":      chatData.Team,
			})
		}
	case "voice_update":
		var voiceData struct {
			MicEnabled bool `json:"mic_enabled"`
		}
		if err := json.Unmarshal(msg.Payload, &voiceData); err == nil {
			h.broadcast(sessionID, "voice_update", map[string]any{
				"player_id":   playerID,
				"mic_enabled": voiceData.MicEnabled,
			})
		}
	case "voice_offer":
		var offerData struct {
			TargetID int64  `json:"target_id"`
			SDP      string `json:"sdp"`
		}
		if err := json.Unmarshal(msg.Payload, &offerData); err == nil {
			h.sendToPlayer(sessionID, offerData.TargetID, "voice_offer", map[string]any{
				"sender_id": playerID,
				"sdp":       offerData.SDP,
			})
		}
	case "voice_answer":
		var answerData struct {
			TargetID int64  `json:"target_id"`
			SDP      string `json:"sdp"`
		}
		if err := json.Unmarshal(msg.Payload, &answerData); err == nil {
			h.sendToPlayer(sessionID, answerData.TargetID, "voice_answer", map[string]any{
				"sender_id": playerID,
				"sdp":       answerData.SDP,
			})
		}
	case "voice_ice":
		var iceData struct {
			TargetID  int64  `json:"target_id"`
			Candidate string `json:"candidate"`
		}
		if err := json.Unmarshal(msg.Payload, &iceData); err == nil {
			h.sendToPlayer(sessionID, iceData.TargetID, "voice_ice", map[string]any{
				"sender_id": playerID,
				"candidate": iceData.Candidate,
			})
		}
	case "purchase_upgrade":
		// Purchase a vehicle upgrade (engine, armor, tires) using war_cn.
		// Validates balance, deducts coins, pushes wallet update, and sends confirmation.
		var upgradeData struct {
			VehicleID   string `json:"vehicle_id"`
			UpgradeType string `json:"upgrade_type"`
			Cost        int64  `json:"cost"`
		}
		if err := json.Unmarshal(msg.Payload, &upgradeData); err == nil && upgradeData.UpgradeType != "" && upgradeData.Cost > 0 {
			ctx := context.Background()
			// Check balance
			balance, err := game.GetCoinBalance(ctx, h.pool, playerID)
			if err != nil || balance < upgradeData.Cost {
				h.sendToPlayer(sessionID, playerID, "upgrade_failed", map[string]any{
					"reason": "insufficient_funds",
					"cost":   upgradeData.Cost,
					"balance": balance,
				})
				break
			}
			// Deduct coins
			if err := game.SpendCoins(ctx, h.pool, playerID, upgradeData.Cost); err != nil {
				h.sendToPlayer(sessionID, playerID, "upgrade_failed", map[string]any{
					"reason": "spend_failed",
					"error":  err.Error(),
				})
				break
			}
			// Push wallet update
			w, err := game.GetWallet(ctx, h.pool, playerID)
			if err == nil {
				payload := game.BuildWalletUpdate(w, "vehicle_upgrade")
				payload.CoinsDelta = -upgradeData.Cost
				h.BroadcastWalletUpdate(playerID, payload)
			}
			// Send success confirmation
			h.sendToPlayer(sessionID, playerID, "upgrade_success", map[string]any{
				"vehicle_id":   upgradeData.VehicleID,
				"upgrade_type": upgradeData.UpgradeType,
				"cost":         upgradeData.Cost,
			})
			h.log.Info("vehicle upgrade purchased", "player_id", playerID,
				"vehicle_id", upgradeData.VehicleID, "type", upgradeData.UpgradeType, "cost", upgradeData.Cost)
		}
	case "leave":
		h.sessionMgr.LeaveSession(sessionID, playerID)
	case "join_lobby":
		var lobbyJoinData struct {
			LobbyID int64 `json:"lobby_id"`
		}
		if err := json.Unmarshal(msg.Payload, &lobbyJoinData); err == nil && lobbyJoinData.LobbyID > 0 {
			lobbyClient := &WSClient{
				conn:      conn,
				playerID:  playerID,
				sessionID: 0,
			}
			h.AddLobbyClient(lobbyJoinData.LobbyID, lobbyClient)
			h.log.Debug("player joined lobby websocket", "lobby_id", lobbyJoinData.LobbyID, "player_id", playerID)
		}
	case "leave_lobby":
		var lobbyLeaveData struct {
			LobbyID int64 `json:"lobby_id"`
		}
		if err := json.Unmarshal(msg.Payload, &lobbyLeaveData); err == nil {
			h.RemoveLobbyClient(lobbyLeaveData.LobbyID, playerID)
		}
	}
}

// ─── Client Management ─────────────────────────────────────────────────

func (h *WSHub) addClient(sessionID int64, c *WSClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[sessionID] == nil {
		h.clients[sessionID] = make(map[int64]*WSClient)
	}
	h.clients[sessionID][c.playerID] = c
}

func (h *WSHub) removeClient(sessionID int64, c *WSClient) {
	h.mu.Lock()
	if clients, ok := h.clients[sessionID]; ok {
		delete(clients, c.playerID)
		if len(clients) == 0 {
			delete(h.clients, sessionID)
		}
	}
	h.mu.Unlock()

	// ─── Mark player offline for presence tracking ────────────────
	// Release lock before DB call to avoid blocking WebSocket operations
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if h.pool != nil {
		_ = game.MarkOffline(ctx, h.pool, c.playerID)
	}
}

func (h *WSHub) broadcast(sessionID int64, msgType string, data any) error {
	h.mu.RLock()
	clients := h.clients[sessionID]
	h.mu.RUnlock()

	msg := map[string]any{"type": msgType, "payload": data}
	for _, c := range clients {
		c.mu.Lock()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		err := wsjson.Write(ctx, c.conn, msg)
		cancel()
		c.mu.Unlock()
		if err != nil {
			h.log.Error("broadcast failed", "player_id", c.playerID, "err", err)
		}
	}
	return nil
}

func (h *WSHub) sendToPlayer(sessionID, playerID int64, msgType string, data any) {
	h.mu.RLock()
	clients := h.clients[sessionID]
	client := clients[playerID]
	h.mu.RUnlock()
	if client == nil {
		return
	}
	msg := map[string]any{"type": msgType, "payload": data}
	client.mu.Lock()
	defer client.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = wsjson.Write(ctx, client.conn, msg)
}

// ─── Wallet Broadcast ─────────────────────────────────────────────────

// BroadcastWalletUpdate pushes a wallet_update message to all sessions the player is in.
// This is called by the SessionManager's wallet callback when rewards are earned,
// and by the Server's pushWalletUpdate helper for survival/mission rewards.
// ─── Deploy Equipment Handler ───────────────────────────────────────

// handleDeploy processes a player's request to deploy equipment (sentry, ammo box, shield).
func (h *WSHub) handleDeploy(sessionID, playerID int64, equipType string, pos [2]float64) {
	session := h.sessionMgr.GetSession(sessionID)
	if session == nil || h.dm == nil {
		return
	}

	// Look up equipment type
	var dType game.DeployableType
	switch equipType {
	case "sentry_turret":
		dType = game.DeploySentry
	case "ammo_box":
		dType = game.DeployAmmoBox
	case "portable_shield":
		dType = game.DeployShield
	default:
		return
	}

	// Deploy the equipment directly via DeployableManager
	// Team and owner determined from session player data
	sessionPlayers := make(map[int64]*game.SessionPlayer)
	session.RLockPlayers(func(players map[int64]*game.SessionPlayer) {
		for k, v := range players {
			sessionPlayers[k] = v
		}
	})

	player, exists := sessionPlayers[playerID]
	if !exists || !player.Alive {
		return
	}

	_, _ = h.dm.Deploy(playerID, sessionID, dType, pos, player.Team, player.Username)
	h.log.Debug("deployed equipment", "player_id", playerID, "type", equipType)
}

// ─── Tactical Grenade Handler ─────────────────────────────────────────

// handleTacticalGrenade processes a player's tactical grenade throw.
// Creates tactical zones (gas, smoke) or damage (frag) based on grenade type.
func (h *WSHub) handleTacticalGrenade(sessionID, playerID int64, grenadeType string, targetPos [2]float64) {
	if h.tm == nil {
		return
	}

	switch grenadeType {
	case "grenade_smoke":
		// Create smoke zone: 15m radius, 15s duration
		h.tm.DeploySmoke(targetPos, 150, 15000)
		h.log.Debug("smoke grenade deployed", "player_id", playerID)
	case "grenade_molotov":
		// Create gas/fire zone: 10m radius, 10s duration, 15 DPS
		h.tm.DeployGas(targetPos, 100, 10000, 15)
		h.log.Debug("molotov deployed", "player_id", playerID)
	case "grenade_frag":
		// Frag grenades deal damage via existing combat system
		// Apply area damage to all enemies within 12m
		session := h.sessionMgr.GetSession(sessionID)
		if session != nil {
			session.RLockPlayers(func(players map[int64]*game.SessionPlayer) {
				for _, p := range players {
					if p.PlayerID >= 1000000 && p.Alive {
						dx := p.Position[0] - targetPos[0]
						dy := p.Position[1] - targetPos[1]
						dist := dx*dx + dy*dy
						if dist < float64(120*120) {
							p.Health -= 80
							if p.Health <= 0 {
								p.Alive = false
								p.Health = 0
							}
						}
					}
				}
			})
		}
		h.log.Debug("frag thrown", "player_id", playerID)
	default:
		h.log.Debug("unknown grenade type", "type", grenadeType)
	}
}

// ─── Lobby WebSocket Broadcasting ─────────────────────────────────────

// BroadcastToLobby sends a message to all WebSocket clients connected to a lobby.
func (h *WSHub) BroadcastToLobby(lobbyID int64, msgType string, data any) {
	h.mu.RLock()
	clients := h.lobbyClients[lobbyID]
	h.mu.RUnlock()

	msg := map[string]any{"type": msgType, "payload": data}
	for _, c := range clients {
		c.mu.Lock()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		err := wsjson.Write(ctx, c.conn, msg)
		cancel()
		c.mu.Unlock()
		if err != nil {
			h.log.Error("lobby broadcast failed", "lobby_id", lobbyID, "player_id", c.playerID, "err", err)
		}
	}
}

// AddLobbyClient registers a WebSocket client for real-time lobby updates.
func (h *WSHub) AddLobbyClient(lobbyID int64, c *WSClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.lobbyClients[lobbyID] == nil {
		h.lobbyClients[lobbyID] = make(map[int64]*WSClient)
	}
	h.lobbyClients[lobbyID][c.playerID] = c
}

// RemoveLobbyClient removes a WebSocket client from lobby tracking.
func (h *WSHub) RemoveLobbyClient(lobbyID, playerID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if clients, ok := h.lobbyClients[lobbyID]; ok {
		delete(clients, playerID)
		if len(clients) == 0 {
			delete(h.lobbyClients, lobbyID)
		}
	}
}

func (h *WSHub) BroadcastWalletUpdate(playerID int64, payload *game.WalletUpdatePayload) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	msg := map[string]any{"type": "wallet_update", "payload": payload}

	// Search all sessions for this player's connection
	for _, clients := range h.clients {
		if c, ok := clients[playerID]; ok {
			c.mu.Lock()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			err := wsjson.Write(ctx, c.conn, msg)
			cancel()
			c.mu.Unlock()
			if err != nil {
				h.log.Error("wallet push failed", "player_id", playerID, "err", err)
			}
		}
	}
}
