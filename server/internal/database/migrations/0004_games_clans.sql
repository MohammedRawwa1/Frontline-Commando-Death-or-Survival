-- Game sessions, PvP match history, MMR ratings, leaderboards, and clans.

CREATE TABLE IF NOT EXISTS game_sessions (
    id BIGSERIAL PRIMARY KEY,
    session_type TEXT NOT NULL CHECK (session_type IN ('pvp', 'pve', 'survival', 'story')),
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'active', 'completed', 'abandoned')),
    map_id TEXT NOT NULL DEFAULT 'crossfire',
    max_players INT NOT NULL DEFAULT 4 CHECK (max_players BETWEEN 2 AND 32),
    team_count INT NOT NULL DEFAULT 2 CHECK (team_count BETWEEN 1 AND 4),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at TIMESTAMPTZ,
    ended_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS game_players (
    id BIGSERIAL PRIMARY KEY,
    session_id BIGINT NOT NULL REFERENCES game_sessions(id) ON DELETE CASCADE,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    team INT NOT NULL DEFAULT 0 CHECK (team >= 0),
    score INT NOT NULL DEFAULT 0 CHECK (score >= 0),
    kills INT NOT NULL DEFAULT 0 CHECK (kills >= 0),
    deaths INT NOT NULL DEFAULT 0 CHECK (deaths >= 0),
    assists INT NOT NULL DEFAULT 0 CHECK (assists >= 0),
    damage_dealt INT NOT NULL DEFAULT 0 CHECK (damage_dealt >= 0),
    damage_taken INT NOT NULL DEFAULT 0 CHECK (damage_taken >= 0),
    survived BOOLEAN NOT NULL DEFAULT FALSE,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(session_id, player_id)
);

CREATE TABLE IF NOT EXISTS player_ratings (
    player_id BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    rating REAL NOT NULL DEFAULT 1500.0 CHECK (rating BETWEEN 0 AND 3000),
    rd REAL NOT NULL DEFAULT 350.0 CHECK (rd BETWEEN 0 AND 500),        -- rating deviation
    volatility REAL NOT NULL DEFAULT 0.06 CHECK (volatility >= 0.01),    -- Glicko-2 volatility
    matches_played INT NOT NULL DEFAULT 0 CHECK (matches_played >= 0),
    wins INT NOT NULL DEFAULT 0 CHECK (wins >= 0),
    losses INT NOT NULL DEFAULT 0 CHECK (losses >= 0),
    draws INT NOT NULL DEFAULT 0 CHECK (draws >= 0),
    kill_death_ratio REAL NOT NULL DEFAULT 1.0,
    win_streak INT NOT NULL DEFAULT 0,
    best_rating REAL NOT NULL DEFAULT 1500.0,
    last_match_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS leaderboard_history (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    rating REAL NOT NULL,
    rank INT NOT NULL,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_leaderboard_rating ON leaderboard_history (recorded_at, rating DESC);

CREATE TABLE IF NOT EXISTS clans (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE CHECK (length(name) BETWEEN 3 AND 24),
    tag TEXT NOT NULL UNIQUE CHECK (length(tag) BETWEEN 2 AND 6),
    description TEXT NOT NULL DEFAULT '',
    leader_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    level INT NOT NULL DEFAULT 1 CHECK (level BETWEEN 1 AND 50),
    xp INT NOT NULL DEFAULT 0 CHECK (xp >= 0),
    member_count INT NOT NULL DEFAULT 1 CHECK (member_count BETWEEN 1 AND 100),
    banner_color TEXT NOT NULL DEFAULT '#e0563a',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS clan_members (
    clan_id BIGINT NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    role TEXT NOT NULL DEFAULT 'member' CHECK (role IN ('leader', 'officer', 'member', 'recruit')),
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (clan_id, player_id)
);

CREATE TABLE IF NOT EXISTS clan_wars (
    id BIGSERIAL PRIMARY KEY,
    clan_a_id BIGINT NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
    clan_b_id BIGINT NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'active', 'completed', 'cancelled')),
    score_a INT NOT NULL DEFAULT 0,
    score_b INT NOT NULL DEFAULT 0,
    started_at TIMESTAMPTZ,
    ended_at TIMESTAMPTZ
);
