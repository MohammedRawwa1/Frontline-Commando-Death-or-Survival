-- Service record, war chronicle, and emotional milestone tracking.
-- These tables make the player's journey feel meaningful.

-- ═════════════════════════════════════════════════════════════════════
-- WAR CHRONICLE — Notable career moments
-- ═════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS war_chronicle (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    event_type TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    detail TEXT NOT NULL DEFAULT '',
    achieved_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_war_chronicle_player ON war_chronicle(player_id, achieved_at DESC);

-- ═════════════════════════════════════════════════════════════════════
-- GAME MATCHES — Match history table
-- ═════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS game_matches (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    session_id BIGINT,
    kills INT NOT NULL DEFAULT 0,
    deaths INT NOT NULL DEFAULT 0,
    assists INT NOT NULL DEFAULT 0,
    headshots INT NOT NULL DEFAULT 0,
    score INT NOT NULL DEFAULT 0,
    won BOOLEAN NOT NULL DEFAULT FALSE,
    duration_ms BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_game_matches_player ON game_matches(player_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_game_matches_session ON game_matches(session_id);

-- ═════════════════════════════════════════════════════════════════════
-- Add match tracking columns to game_matches (legacy guard)
-- ═════════════════════════════════════════════════════════════════════

ALTER TABLE game_matches ADD COLUMN IF NOT EXISTS headshots INT NOT NULL DEFAULT 0;
ALTER TABLE game_matches ADD COLUMN IF NOT EXISTS won BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE game_matches ADD COLUMN IF NOT EXISTS duration_ms BIGINT NOT NULL DEFAULT 0;
ALTER TABLE game_matches ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
