-- Prestige, mastery, missions, killstreaks, attachments, crates, battle pass, and exotics.
-- Inspired by Call of Duty, Destiny 2, Warframe, and PUBG Mobile.

-- ═════════════════════════════════════════════════════════════════════
-- PRESTIGE SYSTEM
-- ═════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS player_prestige (
    player_id BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    prestige_level INT NOT NULL DEFAULT 0 CHECK (prestige_level BETWEEN 0 AND 10),
    total_xp_earned BIGINT NOT NULL DEFAULT 0 CHECK (total_xp_earned >= 0),
    total_prestiges INT NOT NULL DEFAULT 0 CHECK (total_prestiges >= 0),
    last_prestige_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS prestige_rewards (
    prestige_level INT PRIMARY KEY CHECK (prestige_level BETWEEN 1 AND 10),
    title TEXT NOT NULL,
    icon TEXT NOT NULL DEFAULT '',
    bonus_xp_pct INT NOT NULL DEFAULT 0 CHECK (bonus_xp_pct BETWEEN 0 AND 50),
    bonus_credits_pct INT NOT NULL DEFAULT 0 CHECK (bonus_credits_pct BETWEEN 0 AND 50),
    reward_item_type TEXT,
    reward_item_id TEXT,
    reward_quantity INT NOT NULL DEFAULT 0
);

-- ═════════════════════════════════════════════════════════════════════
-- WEAPON MASTERY
-- ═════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS weapon_mastery (
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    weapon_id TEXT NOT NULL,
    level INT NOT NULL DEFAULT 1 CHECK (level BETWEEN 1 AND 100),
    xp INT NOT NULL DEFAULT 0 CHECK (xp >= 0),
    kills INT NOT NULL DEFAULT 0 CHECK (kills >= 0),
    headshots INT NOT NULL DEFAULT 0 CHECK (headshots >= 0),
    unlocked_camos TEXT NOT NULL DEFAULT '',      -- comma-separated camo IDs
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (player_id, weapon_id)
);

CREATE TABLE IF NOT EXISTS camo_defs (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    weapon_type TEXT NOT NULL DEFAULT 'any',
    rarity TEXT NOT NULL DEFAULT 'common'
        CHECK (rarity IN ('common', 'uncommon', 'rare', 'epic', 'legendary', 'mastery')),
    requirement_type TEXT NOT NULL,
        -- 'kills', 'headshots', 'longshots', 'double_kills', 'bloodthirsty', 'point_blank', 'hipfire'
    requirement_count INT NOT NULL CHECK (requirement_count > 0),
    required_weapon_level INT NOT NULL DEFAULT 1 CHECK (required_weapon_level BETWEEN 1 AND 100),
    unlock_chain TEXT NOT NULL DEFAULT '',         -- camo ID that must be unlocked first
    description TEXT NOT NULL DEFAULT ''
);

-- ═════════════════════════════════════════════════════════════════════
-- BATTLE PASS
-- ═════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS battle_pass_seasons (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    season_number INT NOT NULL UNIQUE,
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS battle_pass_tiers (
    id SERIAL PRIMARY KEY,
    season_id INT NOT NULL REFERENCES battle_pass_seasons(id) ON DELETE CASCADE,
    tier INT NOT NULL CHECK (tier BETWEEN 1 AND 100),
    xp_required INT NOT NULL DEFAULT 10000,
    free_item_type TEXT,
    free_item_id TEXT,
    free_item_quantity INT NOT NULL DEFAULT 1,
    premium_item_type TEXT,
    premium_item_id TEXT,
    premium_item_quantity INT NOT NULL DEFAULT 1,
    UNIQUE(season_id, tier)
);

CREATE TABLE IF NOT EXISTS player_battle_pass (
    player_id BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    season_id INT NOT NULL REFERENCES battle_pass_seasons(id),
    tier INT NOT NULL DEFAULT 1 CHECK (tier BETWEEN 1 AND 100),
    xp INT NOT NULL DEFAULT 0 CHECK (xp >= 0),
    has_premium BOOLEAN NOT NULL DEFAULT FALSE,
    claimed_tiers TEXT NOT NULL DEFAULT '',       -- comma-separated claimed tier numbers
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ═════════════════════════════════════════════════════════════════════
-- MISSIONS & CHALLENGES
-- ═════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS mission_defs (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('daily', 'weekly', 'seasonal', 'event')),
    requirement_type TEXT NOT NULL,
        -- 'kills', 'wins', 'damage', 'matches', 'headshots', 'killstreak', 'xp_earned', 'credits_earned'
    requirement_count INT NOT NULL CHECK (requirement_count > 0),
    min_level INT NOT NULL DEFAULT 1,
    reward_type TEXT NOT NULL,
    reward_id TEXT NOT NULL DEFAULT 'xp',
    reward_quantity INT NOT NULL DEFAULT 100,
    battle_pass_xp INT NOT NULL DEFAULT 500,
    expires_in_hours INT NOT NULL DEFAULT 24,
    faction TEXT NOT NULL DEFAULT 'any'
        CHECK (faction IN ('any', 'iron_wolves', 'shadow_syndicate', 'crimson_dawn'))
);

CREATE TABLE IF NOT EXISTS player_missions (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    mission_id TEXT NOT NULL REFERENCES mission_defs(id),
    progress INT NOT NULL DEFAULT 0 CHECK (progress >= 0),
    completed BOOLEAN NOT NULL DEFAULT FALSE,
    claimed BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at TIMESTAMPTZ NOT NULL,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(player_id, mission_id)
);

-- ═════════════════════════════════════════════════════════════════════
-- KILLSTREAKS / SCORESTREAKS
-- ═════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS killstreak_defs (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('intel', 'offensive', 'defensive', 'special')),
    score_required INT NOT NULL CHECK (score_required BETWEEN 100 AND 10000),
    cooldown_sec INT NOT NULL DEFAULT 60,
    duration_sec INT NOT NULL DEFAULT 30,
    description TEXT NOT NULL DEFAULT '',
    min_level INT NOT NULL DEFAULT 1
);

-- ═════════════════════════════════════════════════════════════════════
-- WEAPON ATTACHMENTS
-- ═════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS attachment_defs (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    slot TEXT NOT NULL CHECK (slot IN ('optic', 'barrel', 'underbarrel', 'magazine', 'perk', 'ammunition')),
    rarity TEXT NOT NULL DEFAULT 'common' CHECK (rarity IN ('common', 'uncommon', 'rare', 'epic', 'legendary')),
    compatible_types TEXT NOT NULL DEFAULT 'any',   -- comma-separated weapon types
    -- Stat modifiers (hidden from simplified UI)
    ads_speed_ms INT NOT NULL DEFAULT 0,
    sprint_to_fire_ms INT NOT NULL DEFAULT 0,
    damage_pct REAL NOT NULL DEFAULT 0.0,
    range_pct REAL NOT NULL DEFAULT 0.0,
    accuracy_pct REAL NOT NULL DEFAULT 0.0,
    stability_pct REAL NOT NULL DEFAULT 0.0,
    recoil_pct REAL NOT NULL DEFAULT 0.0,
    bullet_speed_pct REAL NOT NULL DEFAULT 0.0,
    movement_speed_pct REAL NOT NULL DEFAULT 0.0,
    base_price INT NOT NULL DEFAULT 0,
    min_level INT NOT NULL DEFAULT 1,
    description TEXT NOT NULL DEFAULT ''
);

-- ═════════════════════════════════════════════════════════════════════
-- EXOTIC / SPECIAL WEAPONS
-- ═════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS exotic_weapon_defs (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    base_weapon_id TEXT NOT NULL REFERENCES weapon_defs(id),
    rarity TEXT NOT NULL DEFAULT 'exotic' CHECK (rarity IN ('exotic', 'mythic', 'heirloom')),
    damage_bonus INT NOT NULL DEFAULT 0,
    perk_id TEXT NOT NULL,
    perk_name TEXT NOT NULL,
    perk_description TEXT NOT NULL,
    perk_type TEXT NOT NULL CHECK (perk_type IN ('passive', 'active', 'on_kill', 'on_damage', 'on_reload', 'unique')),
    perk_value REAL NOT NULL DEFAULT 0.0,
    visual_effect TEXT NOT NULL DEFAULT '',
    acquisition_type TEXT NOT NULL CHECK (acquisition_type IN ('crafting', 'rare_drop', 'challenge', 'battle_pass', 'event')),
    acquisition_details TEXT NOT NULL DEFAULT '',
    base_price INT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS player_exotics (
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    exotic_id TEXT NOT NULL REFERENCES exotic_weapon_defs(id),
    acquired_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (player_id, exotic_id)
);

-- ═════════════════════════════════════════════════════════════════════
-- LOOT CRATES
-- ═════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS crate_defs (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('standard', 'premium', 'event', 'seasonal')),
    price_credits INT NOT NULL DEFAULT 0,
    price_premium INT NOT NULL DEFAULT 0,
    contains TEXT NOT NULL DEFAULT '[]',  -- JSON: possible items with weights (cast to jsonb by later migrations)
    pity_rare INT NOT NULL DEFAULT 0,     -- guaranteed rare+ after X opens
    pity_epic INT NOT NULL DEFAULT 0,     -- guaranteed epic+ after X opens
    pity_legendary INT NOT NULL DEFAULT 0, -- guaranteed legendary after X opens
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS crate_opens (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    crate_id TEXT NOT NULL REFERENCES crate_defs(id),
    item_type TEXT NOT NULL,
    item_id TEXT NOT NULL,
    rarity TEXT NOT NULL,
    opened_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS player_crate_pity (
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    crate_id TEXT NOT NULL REFERENCES crate_defs(id),
    opens_since_rare INT NOT NULL DEFAULT 0,
    opens_since_epic INT NOT NULL DEFAULT 0,
    opens_since_legendary INT NOT NULL DEFAULT 0,
    PRIMARY KEY (player_id, crate_id)
);
