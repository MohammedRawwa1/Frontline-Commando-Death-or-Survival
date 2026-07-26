// Frontline Commando: Death or Survival - Game API entrypoint.
//
// Production stack: Go + PostgreSQL (durable player/economy data) + Redis
// (rate limiting, matchmaking queues, game sessions), mirroring how live-service mobile
// games run their backend fleets.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"frontline/server/internal/config"
	"frontline/server/internal/database"
	"frontline/server/internal/game"
	"frontline/server/internal/httpserver"

	"github.com/redis/go-redis/v9"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config load failed", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database connect failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		logger.Error("migrations failed", "err", err)
		os.Exit(1)
	}

	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		logger.Error("redis url invalid", "err", err)
		os.Exit(1)
	}
	rdb := redis.NewClient(opts)
	defer rdb.Close()

	// ─── Game Systems ────────────────────────────────────────────────

	sessionMgr := game.NewSessionManager(logger, pool)
	bm := game.NewBotManager(sessionMgr)
	dm := game.NewDeployableManager(sessionMgr)
	tm := game.NewTacticalManager()
	chatMgr := game.NewChatManager(logger)
	lobbyMgr := game.NewLobbyManager(logger)
	wsHub := httpserver.NewWSHub(sessionMgr, bm, logger, dm, tm, pool)

	// Store managers on session manager for tick loop access
	sessionMgr.SetDeployableManager(dm)
	sessionMgr.SetTacticalManager(tm)

	// Start bot AI loop
	bm.StartBotLoop()

	// Start session cleanup goroutine (every 5 minutes, clean sessions older than 1 hour)
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				sessionMgr.Cleanup(1 * time.Hour)
			}
		}
	}()

	// Start deployable cleanup goroutine
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				// Deployables naturally expire via TickDeployables in session loop
			}
		}
	}()

	// Start presence cleanup goroutine (every 2 minutes, expire stale sessions)
	go func() {
		ticker := time.NewTicker(2 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				n, err := game.CleanupStaleSessions(ctx, pool)
				if err != nil {
					logger.Debug("presence cleanup failed", "err", err)
				} else if n > 0 {
					logger.Debug("cleaned up stale presence sessions", "count", n)
				}
			}
		}
	}()

	// ─── HTTP Server ─────────────────────────────────────────────────

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpserver.New(cfg, pool, rdb, logger, sessionMgr, wsHub, bm, dm, tm, chatMgr, lobbyMgr),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	logger.Info("api listening", "addr", cfg.Addr, "env", cfg.Env)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server failed", "err", err)
		os.Exit(1)
	}
}
