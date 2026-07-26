-- Ranked Seasons & Competitive Matchmaking
-- Tiers: Bronze=0, Silver=1, Gold=2, Platinum=3, Diamond=4, Master=5, Legend=6
-- SR ranges: Bronze 0-999, Silver 1000-1499, Gold 1500-1999, Plat 2000-2499,
-- Diamond 2500-2999, Master 3000-3499, Legend 3500+
--
-- Note: ranked_seasons and player_ranked tables were initially created in
-- 0012_seasons.sql. This migration adds missing columns and creates the
-- ranked_matches table.

-- Add missing columns to ranked_seasons (already exists from 0012_seasons.sql)
ALTER TABLE ranked_seasons ADD COLUMN IF NOT EXISTS season_name TEXT;
ALTER TABLE ranked_seasons ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE ranked_seasons ADD COLUMN IF NOT EXISTS min_placements INT NOT NULL DEFAULT 5;
ALTER TABLE ranked_seasons ADD COLUMN IF NOT EXISTS placement_sr INT NOT NULL DEFAULT 1000;

-- Add missing columns to player_ranked (already exists from 0012_seasons.sql)
ALTER TABLE player_ranked ADD COLUMN IF NOT EXISTS skill_rating INT NOT NULL DEFAULT 1000 CHECK (skill_rating >= 0);
ALTER TABLE player_ranked ADD COLUMN IF NOT EXISTS kills INT NOT NULL DEFAULT 0;
ALTER TABLE player_ranked ADD COLUMN IF NOT EXISTS deaths INT NOT NULL DEFAULT 0;
ALTER TABLE player_ranked ADD COLUMN IF NOT EXISTS assists INT NOT NULL DEFAULT 0;
ALTER TABLE player_ranked ADD COLUMN IF NOT EXISTS peak_tier INT NOT NULL DEFAULT 0;
ALTER TABLE player_ranked ADD COLUMN IF NOT EXISTS placements_remaining INT NOT NULL DEFAULT 5;
ALTER TABLE player_ranked ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- Create indexes on the existing table
CREATE INDEX IF NOT EXISTS idx_player_ranked_sr ON player_ranked (season_id, skill_rating DESC);
CREATE INDEX IF NOT EXISTS idx_player_ranked_player ON player_ranked (player_id, season_id);

-- ranked_matches (NEW table)
CREATE TABLE IF NOT EXISTS ranked_matches (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    season_id BIGINT NOT NULL REFERENCES ranked_seasons(id) ON DELETE CASCADE,
    result TEXT NOT NULL CHECK (result IN ('win', 'loss', 'draw')),
    sr_change INT NOT NULL DEFAULT 0,              -- positive=gain, negative=loss
    new_sr INT NOT NULL,
    opponent_sr INT NOT NULL DEFAULT 1500,
    kills INT NOT NULL DEFAULT 0,
    deaths INT NOT NULL DEFAULT 0,
    assists INT NOT NULL DEFAULT 0,
    was_placement BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ranked_matches_player ON ranked_matches (player_id, season_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ranked_matches_created ON ranked_matches (created_at DESC);
