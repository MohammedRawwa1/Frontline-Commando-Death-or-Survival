-- Initial schema: players, progression, telemetry.
-- Integrity is enforced at the database level too (defense in depth).
CREATE TABLE IF NOT EXISTS players (
    id BIGSERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    faction TEXT NOT NULL DEFAULT 'unaligned'
        CHECK (faction IN ('iron_wolves', 'shadow_syndicate', 'crimson_dawn', 'unaligned')),
    level INT NOT NULL DEFAULT 1 CHECK (level BETWEEN 1 AND 100),
    xp INT NOT NULL DEFAULT 0 CHECK (xp >= 0),
    two_factor_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS progression_events (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    event_type TEXT NOT NULL CHECK (event_type IN ('mission_complete', 'loot_drop', 'craft')),
    xp_awarded INT NOT NULL CHECK (xp_awarded >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_progression_player_time
    ON progression_events (player_id, created_at);

CREATE TABLE IF NOT EXISTS telemetry_events (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    category TEXT NOT NULL CHECK (category IN ('gameplay', 'performance', 'economy')),
    name TEXT NOT NULL,
    value DOUBLE PRECISION NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_telemetry_player_time
    ON telemetry_events (player_id, created_at);
