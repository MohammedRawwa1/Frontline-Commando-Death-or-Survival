-- Story mode: campaign state, decision log, and Spec Ops survival runs.
CREATE TABLE IF NOT EXISTS story_states (
    player_id BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    node_id TEXT NOT NULL,
    reputation INT NOT NULL DEFAULT 0,
    squad_alive TEXT NOT NULL DEFAULT 'ghost,viper,doc',
    intel TEXT NOT NULL DEFAULT '',
    difficulty TEXT NOT NULL DEFAULT 'regular'
        CHECK (difficulty IN ('recruit', 'regular', 'hardened', 'veteran')),
    ended BOOLEAN NOT NULL DEFAULT FALSE,
    ending TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS story_log (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    node_id TEXT NOT NULL,
    choice_id TEXT NOT NULL,
    timed_out BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_story_log_player ON story_log (player_id, created_at);

CREATE TABLE IF NOT EXISTS survival_runs (
    player_id BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    active BOOLEAN NOT NULL DEFAULT FALSE,
    wave INT NOT NULL DEFAULT 0,
    loadout TEXT NOT NULL DEFAULT 'assault'
        CHECK (loadout IN ('assault', 'stealth', 'demolitions')),
    best_wave INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
