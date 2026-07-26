-- ═══════════════════════════════════════════════════════════════════
-- FRONTLINE COMMANDO — Weapon Camos / Skins System
-- ═══════════════════════════════════════════════════════════════════
-- COD-style camo grinding: each weapon has mastery camos unlocked
-- by completing challenges (headshots, longshots, kills, etc.).
-- Gold → Diamond → Damascus → Dark Matter progression per weapon.
-- Global mastery: Obsidian, Platinum for all-weapon completion.
-- ═══════════════════════════════════════════════════════════════════

BEGIN;

-- ─── Camo Definitions ──────────────────────────────────────────────
-- Defines every camo in the game, what weapon(s) it applies to,
-- and how it's unlocked. Challenge-based camos track progress;
-- purchase camos are directly bought from the shop.
--
-- Drop the old camo_defs table (created in 0006_prestige_mastery.sql with
-- an older schema: weapon_type instead of weapon_id) and recreate it.
DROP TABLE IF EXISTS camo_defs CASCADE;

CREATE TABLE camo_defs (
    id              TEXT PRIMARY KEY,          -- e.g., "m4_gold", "ar_diamond"
    weapon_id       TEXT NOT NULL DEFAULT '*', -- specific weapon ID or '*' for global
    category        TEXT NOT NULL DEFAULT 'challenge', -- challenge | purchase | mastery | prestige
    name            TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    rarity          TEXT NOT NULL DEFAULT 'rare', -- common → legendary → exotic → mythic
    icon_emoji      TEXT NOT NULL DEFAULT '🎨',
    sort_order      INT NOT NULL DEFAULT 0,

    -- ── Challenge Unlock Conditions ──
    -- For challenge camos: the task and count needed.
    -- NULL = not challenge-based (purchased or granted).
    challenge_type  TEXT,  -- headshots | longshot_kills | kills | no_scope_kills | crouch_kills | hipfire_kills | revenge_kills | bloodthirsty | nuke | kills_while_ads | sliding_kills | wallbang_kills | multi_kills | killstreak_5 | killstreak_10 | kills_without_dying | wins | match_completions | equipment_kills | objective_score
    challenge_count INT,   -- how many needed (e.g., 100 headshots)
    challenge_stat  TEXT,  -- optional stat to track: default is the challenge_type count

    -- ── Prestige / Mastery Tiers ──
    -- For mastery camos: parent camo that must be unlocked first.
    requires_camo   TEXT REFERENCES camo_defs(id),

    -- ── Purchase Camos ──
    -- For purchase camos: price in diamonds.
    price_$$        INT DEFAULT 0,
    price_cn        INT DEFAULT 0,

    -- ── Visual Properties ──
    pattern_type    TEXT DEFAULT 'solid',     -- solid | gradient | animated | metallic | digital | woodland
    primary_color   TEXT DEFAULT '#d4a844',   -- hex color
    secondary_color TEXT DEFAULT '#000000',
    animated        BOOLEAN DEFAULT FALSE,
    particle_effect TEXT,                     -- sparkle | flame | smoke | electric | frost

    -- ── Display ──
    faction         TEXT,  -- iron_wolves | shadow_syndicate | unaligned | null
    season          TEXT,  -- season ID if seasonal/limited

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ─── Player Camo Unlock Progress ────────────────────────────────────
-- Tracks challenge progress for every camo per player.
-- When `unlocked` is true, the camo is available to equip.

CREATE TABLE IF NOT EXISTS player_camo_progress (
    id              BIGSERIAL PRIMARY KEY,
    player_id       BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    camo_id         TEXT NOT NULL REFERENCES camo_defs(id),
    current         INT NOT NULL DEFAULT 0,   -- current challenge progress
    target          INT NOT NULL DEFAULT 1,   -- needed to unlock
    unlocked        BOOLEAN NOT NULL DEFAULT FALSE,
    unlocked_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(player_id, camo_id)
);

-- ─── Player Equipped Camos ─────────────────────────────────────────
-- Which camo is equipped on which weapon inventory slot.
-- A player can have at most one camo per weapon.

CREATE TABLE IF NOT EXISTS player_equipped_camos (
    id              BIGSERIAL PRIMARY KEY,
    player_id       BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    weapon_id       TEXT NOT NULL,            -- weapon def ID (e.g., "ar_m4")
    camo_id         TEXT NOT NULL REFERENCES camo_defs(id),
    equipped_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(player_id, weapon_id)
);

-- ─── Indexes ────────────────────────────────────────────────────────

CREATE INDEX IF NOT EXISTS idx_camo_progress_player ON player_camo_progress(player_id);
CREATE INDEX IF NOT EXISTS idx_camo_progress_camo ON player_camo_progress(camo_id);
CREATE INDEX IF NOT EXISTS idx_camo_equipped_player ON player_equipped_camos(player_id);
CREATE INDEX IF NOT EXISTS idx_camo_equipped_weapon ON player_equipped_camos(weapon_id);

END;

-- ═══════════════════════════════════════════════════════════════════
-- SEED: Base Camo Definitions (COD-inspired grind)
-- ═══════════════════════════════════════════════════════════════════

BEGIN;

INSERT INTO camo_defs (id, weapon_id, category, name, description, rarity, icon_emoji, sort_order, challenge_type, challenge_count, pattern_type, primary_color, secondary_color) VALUES

-- ── Universal Challenge Camos (available on all weapons) ─────────

-- Tier 1: Basic (all weapons)
('universal_spray',      '*', 'challenge', 'Spray Paint',        'Rustic battlefield spray — earned by getting 50 kills.',              'common',    '🎨', 1,  'kills', 50,  'solid',    '#5a6a7c', '#2a3038'),
('universal_tiger',      '*', 'challenge', 'Tiger Stripe',       'Classic tiger stripe camo — 100 kills with the weapon.',             'uncommon',  '🎨', 2,  'kills', 100, 'digital',  '#b8860b', '#2a1a00'),
('universal_woodland',   '*', 'challenge', 'Woodland',           'Forest warfare camo — 50 hipfire kills.',                           'uncommon',  '🎨', 3,  'hipfire_kills', 50, 'woodland', '#2d5a27', '#1a3015'),
('universal_urban',      '*', 'challenge', 'Urban Digital',      'City combat digital camo — 30 crouch kills.',                       'rare',      '🎨', 4,  'crouch_kills', 30, 'digital',  '#667788', '#334455'),
('universal_arctic',     '*', 'challenge', 'Arctic White',       'Snow camouflage — 20 longshot kills.',                              'rare',      '🎨', 5,  'longshot_kills', 20, 'solid',   '#d0d8e0', '#8090a0'),

-- Tier 2: Advanced (universal grind)
('universal_red_dragon',  '*', 'challenge', 'Red Dragon',       'Crimson dragon scale pattern — 30 kills while ADS.',                 'rare',      '🎨', 6,  'kills_while_ads', 30, 'metallic','#cc2233', '#661122'),
('universal_blue_streak', '*', 'challenge', 'Blue Streak',      'Electric blue racing stripes — 15 revenge kills.',                  'epic',      '🎨', 7,  'revenge_kills', 15, 'gradient','#2266ff', '#001155'),
('universal_neon_viper',  '*', 'challenge', 'Neon Viper',       'Toxic green neon — 10 bloodthirsty medals (5 kills without dying).','epic',      '🎨', 8,  'bloodthirsty', 10, 'animated','#00ff66', '#003311'),
('universal_gold_leaf',   '*', 'challenge', 'Gold Leaf',        'Elegant gold filigree — 500 total kills with the weapon.',          'epic',      '🎨', 9,  'kills', 500, 'metallic','#d4a844', '#443300'),

-- Tier 3: Mastery (per-weapon completion required)
('universal_platinum',   '*', 'challenge', 'Platinum',          'Mastered every camo on this weapon. Pure platinum finish.',          'legendary', '🎨', 10, 'kills', 1000,'metallic','#e0e8f0', '#8899aa'),
('universal_dark_matter', '*', 'challenge', 'Dark Matter',      'The void itself. Complete Platinum on every weapon in a category.', 'exotic',    '🎨', 11, 'kills', 2500,'animated','#000022', '#8800ff'),

-- ── Per-Weapon Mastery Camos
('gold_mastery',          '*', 'mastery',  'Gold',             'Mastercraft gold — proof of expertise. Headshot mastery.',           'legendary', '👑', 12, 'headshots', 100,'metallic','#ffd700', '#8b6914'),
('diamond_mastery',       '*', 'mastery',  'Diamond',          'Brilliant diamond encrusted — Gold completed on all weapons.',        'exotic',    '💎', 13, 'kills', 5000,'animated','#88ccff', '#004488'),

-- ── Prestige / Legacy Camos
('obsidian',              '*', 'prestige', 'Obsidian',          'Volcanic glass — Prestige 5 reward. Impenetrable darkness.',          'exotic',    '🪨', 20, NULL, NULL, 'metallic','#111118', '#444466'),
('icarus',                '*', 'prestige', 'Icarus',           'Solar flare — Prestige 10 reward. Legendary status.',                 'mythic',    '🔥', 21, NULL, NULL, 'animated','#ff6600', '#ff0033'),

-- ── Purchase Camos (premium shop)
('midnight_sun',          '*', 'purchase', 'Midnight Sun',      'Celestial aurora borealis pattern. Premium diamond camo.',            'legendary', '🌌', 30, NULL, NULL, 'gradient','#0044ff', '#ff00ff'),
('blood_diamond',         '*', 'purchase', 'Blood Diamond',     'Crimson crystal — forged in conflict. Premium.',                      'legendary', '🔴', 31, NULL, NULL, 'metallic','#cc0044', '#220011'),
('cyberpunk_2077',        '*', 'purchase', 'Neon Dynasty',      'Cyberpunk digital nightmare. Premium animated camo.',                 'exotic',    '💜', 32, NULL, NULL, 'animated','#ff00ff', '#00ffff'),

-- ── Seasonal / Event Camos
('winter_ops',            '*', 'challenge', 'Winter Ops',       'Seasonal arctic digital — 15 sliding kills.',                        'rare',      '❄️', 40, 'sliding_kills', 15, 'digital','#c0d8ff', '#406080'),
('hellfire',              '*', 'challenge', 'Hellfire',         'Molten fury — 5 nuke medals.',                                       'exotic',    '🔥', 41, 'nuke', 5, 'animated','#ff4400', '#ff0000')

ON CONFLICT (id) DO NOTHING;

-- Update animated and particle_effect for premium/prestige camos
UPDATE camo_defs SET animated = TRUE, particle_effect = 'flame' WHERE id = 'icarus';
UPDATE camo_defs SET animated = TRUE, particle_effect = 'sparkle' WHERE id = 'midnight_sun';
UPDATE camo_defs SET animated = TRUE, particle_effect = 'sparkle' WHERE id = 'blood_diamond';
UPDATE camo_defs SET animated = TRUE, particle_effect = 'electric' WHERE id = 'cyberpunk_2077';
UPDATE camo_defs SET animated = TRUE, particle_effect = 'flame' WHERE id = 'hellfire';

END;
