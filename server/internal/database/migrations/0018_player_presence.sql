-- Online presence tracking for friend system.
-- Tracks when players connect/disconnect so friends can see online status.
-- Cleanup of stale sessions happens on connect (same player) or via periodic cleanup.

CREATE TABLE IF NOT EXISTS player_sessions (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    session_token TEXT NOT NULL DEFAULT '',
    ip_address TEXT,
    user_agent TEXT,
    connected_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_heartbeat TIMESTAMPTZ NOT NULL DEFAULT now(),
    disconnected_at TIMESTAMPTZ,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE INDEX IF NOT EXISTS idx_player_sessions_active
    ON player_sessions (player_id, is_active)
    WHERE is_active = TRUE;

CREATE INDEX IF NOT EXISTS idx_player_sessions_heartbeat
    ON player_sessions (last_heartbeat)
    WHERE is_active = TRUE;
