-- ════════════════════════════════════════════════════════════════════
-- RANKED SEASONS — Bronze→Legend SR tiers, placements, decay, rewards
-- ════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS ranked_seasons (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    season_number INT NOT NULL UNIQUE,
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    active BOOLEAN NOT NULL DEFAULT FALSE,
    min_sr INT NOT NULL DEFAULT 0,
    max_sr INT NOT NULL DEFAULT 5000,
    placement_match_count INT NOT NULL DEFAULT 5,
    soft_reset_sr INT NOT NULL DEFAULT 1000,
    decay_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    decay_delay_days INT NOT NULL DEFAULT 7,
    decay_daily_sr INT NOT NULL DEFAULT 25,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS player_ranked (
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    season_id BIGINT NOT NULL REFERENCES ranked_seasons(id) ON DELETE CASCADE,
    sr INT NOT NULL DEFAULT 0 CHECK (sr >= 0),
    peak_sr INT NOT NULL DEFAULT 0 CHECK (peak_sr >= 0),
    tier TEXT NOT NULL DEFAULT 'unranked'
        CHECK (tier IN ('unranked', 'bronze', 'silver', 'gold', 'platinum', 'diamond', 'masters', 'grandmaster', 'legend')),
    division INT NOT NULL DEFAULT 1 CHECK (division BETWEEN 1 AND 5),
    placement_matches_played INT NOT NULL DEFAULT 0,
    placement_matches_required INT NOT NULL DEFAULT 5,
    matches_played INT NOT NULL DEFAULT 0,
    wins INT NOT NULL DEFAULT 0,
    losses INT NOT NULL DEFAULT 0,
    draws INT NOT NULL DEFAULT 0,
    win_streak INT NOT NULL DEFAULT 0,
    best_win_streak INT NOT NULL DEFAULT 0,
    kd_ratio DECIMAL(5,2) NOT NULL DEFAULT 0,
    last_match_at TIMESTAMPTZ,
    decay_started_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (player_id, season_id)
);

CREATE TABLE IF NOT EXISTS player_ranked_history (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    season_id BIGINT NOT NULL REFERENCES ranked_seasons(id) ON DELETE CASCADE,
    match_id TEXT NOT NULL,
    sr_change INT NOT NULL,
    sr_before INT NOT NULL,
    sr_after INT NOT NULL,
    tier_before TEXT NOT NULL,
    tier_after TEXT NOT NULL,
    result TEXT NOT NULL CHECK (result IN ('win', 'loss', 'draw')),  
    kills INT NOT NULL DEFAULT 0,
    deaths INT NOT NULL DEFAULT 0,
    assists INT NOT NULL DEFAULT 0,
    opponent_rating INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ranked_history_player ON player_ranked_history (player_id, season_id);

CREATE TABLE IF NOT EXISTS seasonal_rewards (
    id BIGSERIAL PRIMARY KEY,
    season_id BIGINT NOT NULL REFERENCES ranked_seasons(id) ON DELETE CASCADE,
    tier TEXT NOT NULL
        CHECK (tier IN ('bronze', 'silver', 'gold', 'platinum', 'diamond', 'masters', 'grandmaster', 'legend')),
    title TEXT NOT NULL,
    icon TEXT NOT NULL DEFAULT '',
    credits INT NOT NULL DEFAULT 0,
    crate_id TEXT NOT NULL DEFAULT '',
    xp_bonus INT NOT NULL DEFAULT 0,
    description TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS leaderboard_snapshots (
    id BIGSERIAL PRIMARY KEY,
    season_id BIGINT NOT NULL REFERENCES ranked_seasons(id) ON DELETE CASCADE,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    sr INT NOT NULL,
    rank INT NOT NULL,
    snapshot_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_lb_snapshots_season ON leaderboard_snapshots (season_id, rank);

INSERT INTO ranked_seasons (name, season_number, start_date, end_date, active, 
                            placement_match_count, soft_reset_sr, decay_enabled, 
                            decay_delay_days, decay_daily_sr)
VALUES ('Season of the Wolf', 1, now(), now() + interval '90 days', TRUE,
        5, 1000, TRUE, 7, 25);

-- Rewards for each tier (use subquery to avoid hardcoded season_id)
INSERT INTO seasonal_rewards (season_id, tier, title, icon, credits, crate_id, xp_bonus, description)
SELECT rs.id, data.tier, data.title, data.icon, data.credits, data.crate_id, data.xp_bonus, data.description
FROM ranked_seasons rs
CROSS JOIN (VALUES
    ('bronze'::TEXT,   'Season 1 — Bronze Veteran'::TEXT,   '🥉'::TEXT, 5000::INT,  'standard'::TEXT,   500::INT,  'Reached Bronze in Season of the Wolf'::TEXT),
    ('silver'::TEXT,   'Season 1 — Silver Soldier'::TEXT,   '🥈'::TEXT, 10000::INT, 'standard'::TEXT,   1000::INT, 'Reached Silver in Season of the Wolf'::TEXT),
    ('gold'::TEXT,     'Season 1 — Gold Warrior'::TEXT,     '🥇'::TEXT, 20000::INT, 'rare'::TEXT,       2000::INT, 'Reached Gold in Season of the Wolf'::TEXT),
    ('platinum'::TEXT, 'Season 1 — Platinum Elite'::TEXT,   '🏅'::TEXT, 35000::INT, 'rare'::TEXT,       3500::INT, 'Reached Platinum in Season of the Wolf'::TEXT),
    ('diamond'::TEXT,  'Season 1 — Diamond Ace'::TEXT,      '💎'::TEXT, 50000::INT, 'epic'::TEXT,       5000::INT, 'Reached Diamond in Season of the Wolf'::TEXT),
    ('masters'::TEXT,  'Season 1 — Master Tactician'::TEXT, '⭐'::TEXT, 75000::INT, 'epic'::TEXT,       7500::INT, 'Reached Masters in Season of the Wolf'::TEXT),
    ('grandmaster'::TEXT, 'Season 1 — Grandmaster'::TEXT,   '👑'::TEXT, 100000::INT,'legendary'::TEXT,  10000::INT,'Reached Grandmaster in Season of the Wolf'::TEXT),
    ('legend'::TEXT,   'Season 1 — Legend'::TEXT,           '🔥'::TEXT, 150000::INT,'legendary'::TEXT,  15000::INT,'Reached Legend in Season of the Wolf (Top 500)'::TEXT)
) AS data(tier, title, icon, credits, crate_id, xp_bonus, description)
WHERE rs.season_number = 1;
