package game

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Presence Tracking ──────────────────────────────────────────────────
// Manages player online/offline status for the friend system.
// Uses the player_sessions table for persistence.
// MarkOnline on WebSocket connect, MarkOffline on disconnect.

// ─── Mark Player Online ────────────────────────────────────────────────

// MarkOnline inserts a new active session record for the player.
// Any existing active sessions for the same player are expired first.
func MarkOnline(ctx context.Context, pool *pgxpool.Pool, playerID int64, ip, userAgent string) error {
	// Expire any stale active sessions for this player
	_, _ = pool.Exec(ctx, `
		UPDATE player_sessions
		SET is_active = FALSE, disconnected_at = now()
		WHERE player_id = $1 AND is_active = TRUE`,
		playerID)

	// Insert new session
	_, err := pool.Exec(ctx, `
		INSERT INTO player_sessions (player_id, ip_address, user_agent, is_active)
		VALUES ($1, NULLIF($2, ''), NULLIF($3, ''), TRUE)`,
		playerID, ip, userAgent)
	if err != nil {
		return err
	}

	return nil
}

// ─── Mark Player Offline ───────────────────────────────────────────────

// MarkOffline expires the player's active sessions.
func MarkOffline(ctx context.Context, pool *pgxpool.Pool, playerID int64) error {
	_, err := pool.Exec(ctx, `
		UPDATE player_sessions
		SET is_active = FALSE, disconnected_at = now()
		WHERE player_id = $1 AND is_active = TRUE`,
		playerID)
	if err != nil {
		return err
	}
	return nil
}

// ─── Check Online Status ───────────────────────────────────────────────

// IsOnline returns true if the player has any active session.
func IsOnline(ctx context.Context, pool *pgxpool.Pool, playerID int64) (bool, error) {
	var exists bool
	err := pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM player_sessions
			WHERE player_id = $1 AND is_active = TRUE
			AND last_heartbeat > now() - interval '5 minutes'
		)`, playerID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// ─── Get Online Players ────────────────────────────────────────────────

// GetOnlinePlayerIDs returns a set of player IDs that are currently online.
func GetOnlinePlayerIDs(ctx context.Context, pool *pgxpool.Pool, playerIDs []int64) (map[int64]bool, error) {
	if len(playerIDs) == 0 {
		return map[int64]bool{}, nil
	}

	rows, err := pool.Query(ctx, `
		SELECT DISTINCT player_id
		FROM player_sessions
		WHERE player_id = ANY($1)
		AND is_active = TRUE
		AND last_heartbeat > now() - interval '5 minutes'`,
		playerIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	online := make(map[int64]bool, len(playerIDs))
	for rows.Next() {
		var pid int64
		if err := rows.Scan(&pid); err != nil {
			return nil, err
		}
		online[pid] = true
	}
	return online, nil
}

// ─── Heartbeat ─────────────────────────────────────────────────────────

// UpdateHeartbeat refreshes the last_heartbeat timestamp for active sessions.
// Called periodically by connected clients via WebSocket.
func UpdateHeartbeat(ctx context.Context, pool *pgxpool.Pool, playerID int64) error {
	_, err := pool.Exec(ctx, `
		UPDATE player_sessions
		SET last_heartbeat = now()
		WHERE player_id = $1 AND is_active = TRUE`,
		playerID)
	return err
}

// ─── Cleanup Stale Sessions ────────────────────────────────────────────

// CleanupStaleSessions marks sessions as inactive if heartbeat is too old.
func CleanupStaleSessions(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	result, err := pool.Exec(ctx, `
		UPDATE player_sessions
		SET is_active = FALSE, disconnected_at = now()
		WHERE is_active = TRUE
		AND last_heartbeat < now() - interval '10 minutes'`)
	if err != nil {
		return 0, err
	}
	return int(result.RowsAffected()), nil
}
