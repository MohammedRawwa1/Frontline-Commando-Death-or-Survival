-- ═════════════════════════════════════════════════════════════════════
-- FRONTLINE COMMANDO — GENERATIONAL LINEAGE SYSTEM
-- ═════════════════════════════════════════════════════════════════════
-- Tracks every soldier a player has commanded across the historical
-- campaign (1800-2026). Each generation's deeds echo forward as
-- stat bonuses, faster weapon unlocks, and narrative callbacks.
--
-- A player's death is game over for that soldier. But their legacy
-- lives on in future generations.
-- ═════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS player_lineage (
    player_id     BIGINT       NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    generation    INT          NOT NULL,  -- 1 = first soldier, 2 = second, etc.
    era           VARCHAR(32)  NOT NULL,  -- napoleonic, civil_war, wwi, wwii, etc.
    soldier_name  VARCHAR(128) NOT NULL,  -- generated name for this soldier
    rank          VARCHAR(32)  NOT NULL DEFAULT 'Private',
    final_rep     INT          NOT NULL DEFAULT 0,
    intel_found   INT          NOT NULL DEFAULT 0,
    battles_fought INT         NOT NULL DEFAULT 0,
    enemies_killed INT         NOT NULL DEFAULT 0,
    ending        VARCHAR(16)  NOT NULL DEFAULT 'death',  -- survival, pyrrhic, death
    preferred_weapon VARCHAR(64) DEFAULT '',
    died_at_node  VARCHAR(64)  DEFAULT '',
    died_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    echo_message  TEXT         DEFAULT '',
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),

    PRIMARY KEY (player_id, generation)
);

-- Index for fast lineage loading per player
CREATE INDEX IF NOT EXISTS idx_player_lineage_player ON player_lineage(player_id);

-- Index for sorting by generation (most recent first)
CREATE INDEX IF NOT EXISTS idx_player_lineage_gen ON player_lineage(player_id, generation DESC);
