// Package httpserver wires routes, middleware, and handlers.
package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"frontline/server/internal/auth"
	"frontline/server/internal/config"
	"frontline/server/internal/game"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Server struct {
	cfg        *config.Config
	pool       *pgxpool.Pool
	rdb        *redis.Client
	log        *slog.Logger
	limiter    *auth.RateLimiter
	mm         *game.Matchmaker
	sessionMgr *game.SessionManager
	wsHub      *WSHub
	bm         *game.BotManager
	dm         *game.DeployableManager
	tm         *game.TacticalManager
	chatMgr    *game.ChatManager
	lobbyMgr   *game.LobbyManager
	radMgr     *game.RadiationManager
	casinoMgr  *game.CasinoManager
	gmModeMgr  *game.GameModeManager

	// sessionBindings ties JWT tokens to IP+UserAgent to prevent token theft.
	// Created once in New(); nil = binding validation disabled (dev).
	sessionBindings *game.SessionBindingStore

	// endpointLimiter provides per-endpoint rate limiting with burst protection.
	// Created once in New() and reused across all requests.
	endpointLimiter *endpointRateLimiter

	// walletPushFn pushes wallet_update messages via WebSocket to the player.
	// Set by WSHub after creation. Falls back to no-op if not set.
	walletPushFn game.WalletUpdateFn
}

// pushWalletUpdate is a convenience helper that fetches the player's current wallet
// and pushes an update via WebSocket with the given reason and optional deltas.
func (s *Server) pushWalletUpdate(ctx context.Context, playerID int64, reason string, coinsDelta, diamondsDelta int64) {
	if s.walletPushFn == nil {
		return
	}
	w, err := game.GetWallet(ctx, s.pool, playerID)
	if err != nil {
		return
	}
	payload := game.BuildWalletUpdate(w, reason)
	payload.CoinsDelta = coinsDelta
	payload.DiamondsDelta = diamondsDelta
	s.walletPushFn(playerID, payload)
}

func New(cfg *config.Config, pool *pgxpool.Pool, rdb *redis.Client, log *slog.Logger, sessionMgr *game.SessionManager, wsHub *WSHub, bm *game.BotManager, dm *game.DeployableManager, tm *game.TacticalManager, chatMgr *game.ChatManager, lobbyMgr *game.LobbyManager) http.Handler {
	s := &Server{
		cfg:             cfg,
		pool:            pool,
		rdb:             rdb,
		log:             log,
		limiter:         auth.NewRateLimiter(rdb, 10, time.Minute),
		mm:              game.NewMatchmaker(rdb),
		sessionMgr:      sessionMgr,
		wsHub:           wsHub,
		bm:              bm,
		dm:              dm,
		tm:              tm,
		chatMgr:         chatMgr,
		lobbyMgr:        lobbyMgr,
		endpointLimiter: NewEndpointRateLimiter(),
	}

	// Initialize audit logging for the anti-cheat tracking.
	game.InitAudit(log)

	// Register nuclear killstreak variants (ICBM, Neutron Bomb, Dirty Bomb)
	game.RegisterNuclearKillstreaks()

	// Initialize radiation manager for nuclear zone tracking
	s.radMgr = game.NewRadiationManager()

	// Initialize casino manager for gambling
	s.casinoMgr = game.NewCasinoManager()

	// Initialize game mode manager for custom modes
	s.gmModeMgr = game.NewGameModeManager()

	mux := http.NewServeMux()
	// Public endpoints
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("POST /auth/register", s.handleRegister)
	mux.HandleFunc("POST /auth/token", s.handleToken)

	// WebSocket (handles auth inline)
	mux.HandleFunc("GET /ws", s.handleWebSocket)

	// Authenticated endpoints — everything below is deny-by-default (OWASP A01).
	mux.Handle("GET /players/me", s.authenticated(s.handleMe))

	// Progression
	mux.Handle("POST /progression/events", s.authenticated(s.handleProgression))
	mux.Handle("POST /telemetry", s.authenticated(s.handleTelemetry))

	// Matchmaking
	mux.Handle("POST /matchmaking/queue", s.authenticated(s.handleMatchmakingJoin))
	mux.Handle("GET /matchmaking/status", s.authenticated(s.handleMatchmakingStatus))

	// Story campaign
	mux.Handle("GET /story/state", s.authenticated(s.handleStoryState))
	mux.Handle("POST /story/choice", s.authenticated(s.handleStoryChoice))
	mux.Handle("POST /story/restart", s.authenticated(s.handleStoryRestart))
	mux.Handle("GET /story/weapons", s.authenticated(s.handleStoryWeaponReqs))
	mux.Handle("GET /story/nodes", s.authenticated(s.handleStoryNodeList))
	mux.Handle("GET /story/progress", s.authenticated(s.handleStoryProgress))

	// Survival
	mux.Handle("GET /survival/state", s.authenticated(s.handleSurvivalState))
	mux.Handle("POST /survival/start", s.authenticated(s.handleSurvivalStart))
	mux.Handle("POST /survival/wave", s.authenticated(s.handleSurvivalWave))
	mux.Handle("POST /survival/boss-complete", s.authenticated(s.handleSurvivalBossComplete))

	// Shop & Economy — Dual Currency (war-cn 🪙 / war-$$ 💎)
	mux.Handle("GET /shop/items", s.authenticated(s.handleShopItems))
	mux.Handle("POST /shop/buy", s.authenticated(s.handleShopBuy))
	mux.Handle("GET /shop/featured", s.authenticated(s.handleShopFeatured))
	mux.Handle("GET /shop/daily", s.authenticated(s.handleShopDailyDeals))
	mux.Handle("GET /shop/categories", s.authenticated(s.handleShopCategories))
	mux.Handle("GET /economy/wallet", s.authenticated(s.handleWalletView))
	mux.Handle("POST /economy/exchange", s.authenticated(s.handleExchangeCurrency))
	mux.Handle("GET /economy/history", s.authenticated(s.handlePurchaseHistory))

	// Inventory
	mux.Handle("GET /inventory", s.authenticated(s.handleInventory))
	mux.Handle("POST /inventory/equip", s.authenticated(s.handleInventoryEquip))
	mux.Handle("POST /inventory/unequip", s.authenticated(s.handleInventoryUnequip))

	// Clans
	mux.Handle("POST /clans/create", s.authenticated(s.handleClanCreate))
	mux.Handle("GET /clans/mine", s.authenticated(s.handleClanMine))
	mux.Handle("POST /clans/join", s.authenticated(s.handleClanJoin))
	mux.Handle("POST /clans/leave", s.authenticated(s.handleClanLeave))
	mux.Handle("GET /clans/members", s.authenticated(s.handleClanMembers))
	mux.Handle("POST /clans/request-join", s.authenticated(s.handleClanRequestJoin))
	mux.Handle("GET /clans/join-requests", s.authenticated(s.handleClanJoinRequests))
	mux.Handle("POST /clans/respond-join", s.authenticated(s.handleClanRespondJoin))
	mux.Handle("POST /clans/change-role", s.authenticated(s.handleClanChangeRole))
	mux.Handle("POST /clans/kick", s.authenticated(s.handleClanKick))
	mux.Handle("GET /clans/search", s.authenticated(s.handleClanSearch))
	mux.Handle("GET /clans/perks", s.authenticated(s.handleClanPerks))
	mux.Handle("GET /clans/leaderboard", s.authenticated(s.handleClanLeaderboard))
	mux.Handle("GET /clans/active-members", s.authenticated(s.handleClanActiveMembers))

	// Chat
	mux.Handle("POST /chat/send", s.authenticated(s.handleChatSend))
	mux.Handle("GET /chat/history", s.authenticated(s.handleChatHistory))

	// Voice
	mux.Handle("POST /voice/offer", s.authenticated(s.handleVoiceOffer))
	mux.Handle("POST /voice/answer", s.authenticated(s.handleVoiceAnswer))
	mux.Handle("POST /voice/ice-candidate", s.authenticated(s.handleVoiceICECandidate))

	// Leaderboard
	mux.Handle("GET /leaderboard", s.authenticated(s.handleLeaderboard))

	// Crates / Lootboxes
	mux.Handle("GET /crates", s.authenticated(s.handleCratesList))
	mux.Handle("POST /crates/buy", s.authenticated(s.handleCrateBuy))
	mux.Handle("POST /crates/open", s.authenticated(s.handleCrateOpen))
	mux.Handle("GET /crates/history", s.authenticated(s.handleCrateHistory))

	// Gunsmith / Attachments
	mux.Handle("GET /attachments", s.authenticated(s.handleAttachmentsList))
	mux.Handle("GET /attachments/weapon", s.authenticated(s.handleAttachmentsForWeapon))
	mux.Handle("POST /attachments/attach", s.authenticated(s.handleAttachAttachment))
	mux.Handle("POST /attachments/detach", s.authenticated(s.handleDetachAttachment))
	mux.Handle("POST /attachments/tune", s.authenticated(s.handleAttachmentsTune))

	// Prestige
	mux.Handle("GET /prestige", s.authenticated(s.handlePrestigeGet))
	mux.Handle("GET /prestige/rewards", s.authenticated(s.handlePrestigeRewards))
	mux.Handle("POST /prestige/activate", s.authenticated(s.handlePrestigeActivate))

	// Weapon Mastery
	mux.Handle("GET /mastery/weapon", s.authenticated(s.handleMasteryWeapon))
	mux.Handle("GET /mastery/progress", s.authenticated(s.handleMasteryProgress))

	// Battle Pass
	mux.Handle("GET /battle-pass/status", s.authenticated(s.handleBattlePassStatus))
	mux.Handle("POST /battle-pass/claim", s.authenticated(s.handleBattlePassClaim))

	// Service Record / War Chronicle
	mux.Handle("GET /service-record", s.authenticated(s.handleServiceRecord))
	mux.Handle("GET /war-chronicle", s.authenticated(s.handleWarChronicle))
	mux.Handle("GET /memorial", s.authenticated(s.handleMemorial))
	mux.Handle("GET /commendations", s.authenticated(s.handleCommendations))

	// Killstreaks
	mux.Handle("GET /killstreaks", s.authenticated(s.handleKillstreaksList))
	mux.Handle("POST /killstreaks/activate", s.authenticated(s.handleKillstreakActivate))

	// Missions
	mux.Handle("GET /missions", s.authenticated(s.handleMissionsList))
	mux.Handle("POST /missions/claim", s.authenticated(s.handleMissionsClaim))
	mux.Handle("POST /missions/refresh", s.authenticated(s.handleMissionsRefresh))

	// Game Sessions
	mux.Handle("POST /sessions/create", s.authenticated(s.handleSessionCreate))
	mux.Handle("POST /sessions/join", s.authenticated(s.handleSessionJoin))

	// Encounters
	mux.Handle("POST /encounters/spawn", s.authenticated(s.handleEncounterSpawn))
	mux.Handle("GET /encounters/state", s.authenticated(s.handleEncounterState))

	// Deployable Equipment
	mux.Handle("GET /deployables", s.authenticated(s.handleDeployablesList))
	mux.Handle("GET /tactical", s.authenticated(s.handleTacticalState))

	// Ranked Seasons
	mux.Handle("GET /ranked/status", s.authenticated(s.handleRankedStatus))
	mux.Handle("GET /ranked/leaderboard", s.authenticated(s.handleRankedLeaderboard))
	mux.Handle("GET /ranked/history", s.authenticated(s.handleRankedHistory))
	mux.Handle("GET /ranked/rewards", s.authenticated(s.handleRankedRewards))
	mux.Handle("GET /ranked/seasons", s.authenticated(s.handleRankedSeasonHistory))
	mux.Handle("GET /ranked/tiers", s.authenticated(s.handleRankedTierBreakdown))
	mux.Handle("POST /ranked/match", s.authenticated(s.handleRankedMatch))

	// Weapon Camos / Skins
	mux.Handle("GET /camos", s.authenticated(s.handleCamoList))
	mux.Handle("GET /camos/progress", s.authenticated(s.handleCamoProgress))
	mux.Handle("POST /camos/equip", s.authenticated(s.handleCamoEquip))
	mux.Handle("GET /camos/weapon", s.authenticated(s.handleCamoWeapon))
	mux.Handle("POST /camos/progress/increment", s.authenticated(s.handleCamoProgressIncrement))

	// Vehicle Upgrades
	mux.Handle("GET /vehicles/upgrades", s.authenticated(s.handleVehicleUpgradesList))
	mux.Handle("POST /vehicles/upgrade/buy", s.authenticated(s.handleVehicleUpgradeBuy))

	// Friend System
	mux.Handle("POST /friends/request", s.authenticated(s.handleFriendSendRequest))
	mux.Handle("POST /friends/accept", s.authenticated(s.handleFriendAccept))
	mux.Handle("POST /friends/decline", s.authenticated(s.handleFriendDecline))
	mux.Handle("POST /friends/remove", s.authenticated(s.handleFriendRemove))
	mux.Handle("POST /friends/block", s.authenticated(s.handleFriendBlock))
	mux.Handle("GET /friends/list", s.authenticated(s.handleFriendList))
	mux.Handle("GET /friends/requests", s.authenticated(s.handleFriendRequestsList))
	mux.Handle("GET /friends/search", s.authenticated(s.handleFriendSearch))
	mux.Handle("POST /friends/lobby-invite", s.authenticated(s.handleFriendLobbyInvite))
	mux.Handle("POST /friends/lobby-invite-respond", s.authenticated(s.handleFriendLobbyInviteRespond))
	mux.Handle("GET /friends/lobby-invites", s.authenticated(s.handleFriendLobbyInvitesList))

	// Moderation — Reports & Bans
	mux.Handle("POST /reports/submit", s.authenticated(s.handleReportSubmit))
	mux.Handle("GET /reports/reasons", s.authenticated(s.handleReportReasons))
	mux.Handle("GET /reports/list", s.authenticated(s.handleReportsList))
	mux.Handle("GET /reports/ban-status", s.authenticated(s.handleBanStatus))
	mux.Handle("POST /reports/ban-issue", s.authenticated(s.handleBanIssue))
	mux.Handle("POST /reports/ban-revoke", s.authenticated(s.handleBanRevoke))
	mux.Handle("GET /reports/sanctions", s.authenticated(s.handleSanctionsList))

	// Lobby routes
	mux.Handle("POST /lobby/create", s.authenticated(s.handleLobbyCreate))
	mux.Handle("GET /lobby/list", s.authenticated(s.handleLobbyList))
	mux.Handle("POST /lobby/join", s.authenticated(s.handleLobbyJoin))
	mux.Handle("POST /lobby/leave", s.authenticated(s.handleLobbyLeave))
	mux.Handle("POST /lobby/ready", s.authenticated(s.handleLobbyReady))
	mux.Handle("POST /lobby/team", s.authenticated(s.handleLobbySetTeam))
	mux.Handle("POST /lobby/vote", s.authenticated(s.handleLobbyVoteMap))
	mux.Handle("POST /lobby/start", s.authenticated(s.handleLobbyStart))
	mux.Handle("GET /lobby/state", s.authenticated(s.handleLobbyState))

	// ─── ZOMBIE SURVIVAL ─────────────────────────────────────────
	mux.Handle("GET /zombie/state", s.authenticated(s.handleZombieSurvivalState))
	mux.Handle("POST /zombie/start", s.authenticated(s.handleZombieSurvivalStart))
	mux.Handle("POST /zombie/wave", s.authenticated(s.handleZombieSurvivalWave))
	mux.Handle("GET /zombie/stats", s.authenticated(s.handleZombieGlobalStats))
	mux.Handle("GET /zombie/presets", s.authenticated(s.handleZombiePresets))

	// ─── NUCLEAR WEAPONS ─────────────────────────────────────────
	mux.Handle("GET /nuclear/variants", s.authenticated(s.handleNuclearVariants))
	mux.Handle("GET /nuclear/zones", s.authenticated(s.handleRadiationZones))

	// ─── PREMIUM SUBSCRIPTIONS ───────────────────────────────────
	mux.Handle("GET /subscription/status", s.authenticated(s.handleSubscriptionStatus))
	mux.Handle("GET /subscription/tiers", s.authenticated(s.handleSubscriptionTiers))
	mux.Handle("POST /subscription/subscribe", s.authenticated(s.handleSubscriptionSubscribe))
	mux.Handle("POST /subscription/cancel", s.authenticated(s.handleSubscriptionCancel))
	mux.Handle("POST /subscription/daily", s.authenticated(s.handleSubscriptionDaily))
	mux.Handle("POST /subscription/crate", s.authenticated(s.handleSubscriptionCrate))

	// ─── MAPS ─────────────────────────────────────────────────────
	mux.Handle("GET /maps", s.authenticated(s.handleMapsList))

	// ─── GAME MODES ──────────────────────────────────────────────
	mux.Handle("GET /gamemodes", s.authenticated(s.handleGameModesList))
	mux.Handle("GET /gamemodes/config", s.authenticated(s.handleGameModeConfig))

	// ─── CASINO / GAMBLING ───────────────────────────────────────
	mux.Handle("GET /casino/status", s.authenticated(s.handleCasinoStatus))
	mux.Handle("POST /casino/coinflip", s.authenticated(s.handleCasinoCoinFlip))
	mux.Handle("POST /casino/dice", s.authenticated(s.handleCasinoDiceRoll))
	mux.Handle("POST /casino/slots", s.authenticated(s.handleCasinoSlots))
	mux.Handle("POST /casino/jackpot", s.authenticated(s.handleCasinoJackpot))
	mux.Handle("GET /casino/jackpot/history", s.authenticated(s.handleCasinoJackpotHistory))

	// ─── LOBBY MAPS UPDATE ───────────────────────────────────────
	mux.Handle("POST /lobby/maps", s.authenticated(s.handleLobbyUpdateMaps))

	// ─── ACHIEVEMENTS ────────────────────────────────────────────
	mux.Handle("GET /achievements", s.authenticated(s.handleAchievementsList))
	mux.Handle("GET /achievements/mine", s.authenticated(s.handleAchievementsMyProgress))
	mux.Handle("GET /achievements/summary", s.authenticated(s.handleAchievementsSummary))

	// ─── DAILY LOGIN CALENDAR ────────────────────────────────────
	mux.Handle("GET /daily/status", s.authenticated(s.handleDailyLoginStatus))
	mux.Handle("POST /daily/claim", s.authenticated(s.handleDailyLoginClaim))
	mux.Handle("GET /daily/streak", s.authenticated(s.handleDailyLoginStreak))

	// ─── CLAN WARS V2 ────────────────────────────────────────────
	mux.Handle("GET /clan-wars/opponent", s.authenticated(s.handleClanWarFindOpponent))
	mux.Handle("POST /clan-wars/declare", s.authenticated(s.handleClanWarDeclare))
	mux.Handle("POST /clan-wars/accept", s.authenticated(s.handleClanWarAccept))
	mux.Handle("GET /clan-wars/status", s.authenticated(s.handleClanWarStatus))
	mux.Handle("POST /clan-wars/complete", s.authenticated(s.handleClanWarComplete))
	mux.Handle("GET /clan-wars/history", s.authenticated(s.handleClanWarHistory))
	mux.Handle("GET /clan-wars/leaderboard", s.authenticated(s.handleClanWarLeaderboard))

	// Wire wallet push callback to route via WebSocket hub
	s.walletPushFn = func(playerID int64, payload *game.WalletUpdatePayload) {
		if s.wsHub != nil {
			s.wsHub.BroadcastWalletUpdate(playerID, payload)
		}
	}

	// Middleware stack (applied outside-in):
	//   securityHeaders → requestLog → rateLimitByIP → validateRequest → mux
	// This means ALL 200+ routes are rate-limited and validated.
	// Middleware stack (applied outside-in):
	//   securityHeaders → requestLog → validateRequest → rateLimitByIP → mux
	// validateRequest wraps BEFORE rateLimitByIP so malformed requests (wrong
	// Content-Type, body too large, script injection) are rejected WITHOUT
	// consuming rate-limit tokens — protecting legitimate users.
	return securityHeaders(requestLog(log, validateRequest(s.rateLimitByIP(mux))))
}
