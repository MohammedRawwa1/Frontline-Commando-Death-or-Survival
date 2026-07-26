-- ═════════════════════════════════════════════════════════════════════
-- FRONTLINE COMMANDO — MIGRATION 0025
-- Achievements + Daily Login Calendar + Clan Wars V2
-- ═════════════════════════════════════════════════════════════════════

-- ─── Achievements ──────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS player_achievements (
    player_id       BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    achievement_id  TEXT NOT NULL,
    progress        INT NOT NULL DEFAULT 0,
    max_progress    INT NOT NULL DEFAULT 1,
    unlocked        BOOLEAN NOT NULL DEFAULT FALSE,
    unlocked_at     TIMESTAMPTZ,
    PRIMARY KEY (player_id, achievement_id)
);

CREATE INDEX IF NOT EXISTS idx_player_achievements_unlocked
    ON player_achievements(player_id, unlocked);

CREATE TABLE IF NOT EXISTS player_titles (
    id          BIGSERIAL PRIMARY KEY,
    player_id   BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    equipped    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (player_id, title)
);

CREATE INDEX IF NOT EXISTS idx_player_titles_player
    ON player_titles(player_id);

-- ─── Daily Login Calendar ─────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS player_login_calendar (
    player_id           BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    last_login_date     TEXT NOT NULL DEFAULT '',  -- YYYY-MM-DD
    current_streak      INT NOT NULL DEFAULT 0,
    best_streak         INT NOT NULL DEFAULT 0,
    total_logins        INT NOT NULL DEFAULT 0,
    calendar_day        INT NOT NULL DEFAULT 0,    -- 1-30
    last_claimed_day    INT NOT NULL DEFAULT 0,    -- last claimed calendar day
    last_claimed_at     TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ─── Clan Wars V2 ─────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS clan_war_seasons (
    id          BIGSERIAL PRIMARY KEY,
    season_num  INT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'ended')),
    starts_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    ends_at     TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_clan_war_seasons_status
    ON clan_war_seasons(status);

CREATE TABLE IF NOT EXISTS clan_war_ratings (
    clan_id         BIGINT PRIMARY KEY REFERENCES clans(id) ON DELETE CASCADE,
    rating          INT NOT NULL DEFAULT 1500 CHECK (rating >= 0),
    wins            INT NOT NULL DEFAULT 0,
    losses          INT NOT NULL DEFAULT 0,
    draws           INT NOT NULL DEFAULT 0,
    current_streak  INT NOT NULL DEFAULT 0,
    best_rating     INT NOT NULL DEFAULT 1500,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS clan_wars_v2 (
    id              BIGSERIAL PRIMARY KEY,
    season_id       BIGINT NOT NULL REFERENCES clan_war_seasons(id) ON DELETE CASCADE,
    clan_a_id       BIGINT NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
    clan_b_id       BIGINT NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
    status          TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'active', 'completed', 'cancelled', 'expired')),
    score_a         INT NOT NULL DEFAULT 0,
    score_b         INT NOT NULL DEFAULT 0,
    war_rating_a    INT NOT NULL DEFAULT 1500,
    war_rating_b    INT NOT NULL DEFAULT 1500,
    rating_delta_a  INT NOT NULL DEFAULT 0,
    rating_delta_b  INT NOT NULL DEFAULT 0,
    prepared_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at      TIMESTAMPTZ,
    ended_at        TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_clan_wars_v2_clan_a
    ON clan_wars_v2(clan_a_id, status);
CREATE INDEX IF NOT EXISTS idx_clan_wars_v2_clan_b
    ON clan_wars_v2(clan_b_id, status);
CREATE INDEX IF NOT EXISTS idx_clan_wars_v2_season
    ON clan_wars_v2(season_id);

CREATE TABLE IF NOT EXISTS clan_war_participants (
    id              BIGSERIAL PRIMARY KEY,
    war_id          BIGINT NOT NULL REFERENCES clan_wars_v2(id) ON DELETE CASCADE,
    player_id       BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    kills           INT NOT NULL DEFAULT 0,
    deaths          INT NOT NULL DEFAULT 0,
    score           INT NOT NULL DEFAULT 0,
    participated    BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (war_id, player_id)
);

CREATE INDEX IF NOT EXISTS idx_clan_war_participants_war
    ON clan_war_participants(war_id);
