-- ═════════════════════════════════════════════════════════════════════
-- WAR CURRENCY SYSTEM — Dual-Currency Economy
-- ═════════════════════════════════════════════════════════════════════
-- war-cn (🪙 Coins)     — Soft currency, earned through gameplay
-- war-$$ (💎 Diamonds)  — Hard currency, purchased or rare rewards
--
-- Design inspired by: Call of Duty CP, PUBG UC, Free Fire Diamonds,
-- Genshin Impact Primogems, Warframe Platinum
-- ═════════════════════════════════════════════════════════════════════

-- ─── Player Wallet — unified view of both currencies ─────────────────
CREATE TABLE IF NOT EXISTS player_wallet (
    player_id           BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,

    -- war-cn 🪙 — Soft currency (earned through gameplay)
    war_cn              BIGINT NOT NULL DEFAULT 0 CHECK (war_cn >= 0),
    war_cn_total_earned BIGINT NOT NULL DEFAULT 0 CHECK (war_cn_total_earned >= 0),
    war_cn_total_spent  BIGINT NOT NULL DEFAULT 0 CHECK (war_cn_total_spent >= 0),

    -- war-$$ 💎 — Hard/premium currency (purchased or rare rewards)
    war_$$              BIGINT NOT NULL DEFAULT 0 CHECK (war_$$ >= 0),
    war_$$_total_earned BIGINT NOT NULL DEFAULT 0 CHECK (war_$$_total_earned >= 0),
    war_$$_total_spent  BIGINT NOT NULL DEFAULT 0 CHECK (war_$$_total_spent >= 0),

    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ─── Shop Items — items purchasable with either currency ──────────────
CREATE TABLE IF NOT EXISTS shop_defs (
    id                  TEXT PRIMARY KEY,
    name                TEXT NOT NULL,
    description         TEXT NOT NULL DEFAULT '',
    category            TEXT NOT NULL DEFAULT 'featured',
        -- categories: featured, weapons, attachments, armor, cosmetics,
        --             bundles, crates, boosts, materials, daily_deals

    item_type           TEXT NOT NULL,
        -- types: weapon, attachment, armor, cosmetic, crate, boost,
        --        material, blueprint, xp_boost, emote, skin, charm

    item_id             TEXT NOT NULL,
    item_quantity       INT NOT NULL DEFAULT 1,

    -- Pricing (at least one must be > 0)
    price_cn            BIGINT NOT NULL DEFAULT 0 CHECK (price_cn >= 0),
    price_$$            BIGINT NOT NULL DEFAULT 0 CHECK (price_$$ >= 0),

    -- Level gating
    min_level           INT NOT NULL DEFAULT 1 CHECK (min_level >= 1),

    -- Daily rotation
    is_daily            BOOLEAN NOT NULL DEFAULT FALSE,
    daily_end_at        TIMESTAMPTZ,

    -- Featured/Bundle
    is_featured         BOOLEAN NOT NULL DEFAULT FALSE,
    is_bundle           BOOLEAN NOT NULL DEFAULT FALSE,

    -- Discount (0 = no discount, 1-99 = % off)
    discount_pct        INT NOT NULL DEFAULT 0 CHECK (discount_pct BETWEEN 0 AND 99),

    -- Purchase limit (0 = unlimited)
    purchase_limit      INT NOT NULL DEFAULT 0,
    limit_per_player    INT NOT NULL DEFAULT 0, -- 0 = unlimited per player

    -- Display info
    image_url           TEXT NOT NULL DEFAULT '',
    rarity              TEXT NOT NULL DEFAULT 'common',
        -- common, uncommon, rare, epic, legendary

    sort_order          INT NOT NULL DEFAULT 0,
    active              BOOLEAN NOT NULL DEFAULT TRUE,

    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_shop_defs_category ON shop_defs(category, sort_order);
CREATE INDEX IF NOT EXISTS idx_shop_defs_daily ON shop_defs(is_daily, daily_end_at);
CREATE INDEX IF NOT EXISTS idx_shop_defs_featured ON shop_defs(is_featured) WHERE is_featured = TRUE;
CREATE INDEX IF NOT EXISTS idx_shop_defs_active ON shop_defs(active) WHERE active = TRUE;

-- ─── Purchase History — track all transactions ──────────────────────
CREATE TABLE IF NOT EXISTS purchase_history (
    id                  BIGSERIAL PRIMARY KEY,
    player_id           BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    shop_item_id        TEXT NOT NULL REFERENCES shop_defs(id),
    item_type           TEXT NOT NULL,
    item_id             TEXT NOT NULL,
    item_quantity       INT NOT NULL DEFAULT 1,

    -- What was paid
    currency_type       TEXT NOT NULL CHECK (currency_type IN ('war-cn', 'war-$$')),
    price_paid          BIGINT NOT NULL CHECK (price_paid >= 0),

    -- Player level at time of purchase
    player_level        INT NOT NULL DEFAULT 1,

    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_purchase_history_player ON purchase_history(player_id, created_at DESC);

-- ─── Daily Deal Rotation Tracking — prevent refresh abuse ──────────
CREATE TABLE IF NOT EXISTS daily_deal_state (
    player_id           BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    last_refresh_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    refresh_count       INT NOT NULL DEFAULT 0
);

-- ═════════════════════════════════════════════════════════════════════
-- SEED DATA — Initial Shop Catalog
-- ═════════════════════════════════════════════════════════════════════

-- ─── FEATURED ITEMS ──────────────────────────────────────────────────
INSERT INTO shop_defs (id, name, description, category, item_type, item_id, item_quantity,
                       price_cn, price_$$, min_level, is_featured, rarity, sort_order)
VALUES
    -- Daily Coin Bundle
    ('daily_cn_500',     '🪙 Coin Stash',      '500 Coins — daily allowance',        'daily_deals', 'currency', 'war-cn', 500,   0, 300, 1, TRUE, 'common', 1),
    ('daily_cn_1200',    '🪙 Coin Reserve',    '1,200 Coins',                        'daily_deals', 'currency', 'war-cn', 1200,  0, 600, 1, TRUE, 'uncommon', 2),
    ('daily_cn_2500',    '🪙 Coin Cache',      '2,500 Coins + 5 Scrap Metal',        'daily_deals', 'currency', 'war-cn', 2500,  0, 1000, 1, TRUE, 'rare', 3),

    -- Featured Weapons
    ('feat_m4',          'M4 Carbine',         'Legendary all-rounder assault rifle', 'featured',    'weapon',   'ar_m4', 1,      0, 500, 1, TRUE, 'legendary', 10),
    ('feat_hk416',       'HK416',              'Rare precision rifle',               'featured',    'weapon',   'ar_hk416', 1,    8000, 0, 5, TRUE, 'rare', 11),
    ('feat_vector',      'Vector .45',         'Epic SMG with 1200 RPM fire rate',    'featured',    'weapon',   'smg_vector', 1,  0, 50, 8, TRUE, 'epic', 12),

    -- Crate Deals
    ('feat_std_crate',   'Standard Supply Crate', 'Common-Uncommon loot',            'featured',    'crate',    'standard', 1,   400, 0, 1, TRUE, 'common', 20),
    ('feat_prem_crate',  'Premium Arsenal Crate', 'Uncommon-Legendary loot',          'featured',    'crate',    'premium', 1,     0, 80, 5, TRUE, 'epic', 21),

    -- XP Boosts
    ('feat_xp_1h',       'Double XP — 1 Hour',  'Double all XP earned for 1 hour',   'featured',    'boost',    'xp_boost', 1,   2000, 0, 5, TRUE, 'rare', 30),
    ('feat_xp_24h',      'Double XP — 24 Hours','Double all XP for a full day',      'featured',    'boost',    'xp_boost', 1,   0, 100, 10, TRUE, 'epic', 31);

-- ─── WEAPONS SHOP ────────────────────────────────────────────────────
INSERT INTO shop_defs (id, name, description, category, item_type, item_id, item_quantity,
                       price_cn, price_$$, min_level, rarity, sort_order)
VALUES
    -- Pistols
    ('wp_pist_glock',    'Glock 17',           'Standard-issue sidearm',             'weapons',  'weapon', 'pist_glock', 1,    500, 0, 1, 'common', 100),
    ('wp_pist_desert',   'Desert Eagle',       'High-caliber hand cannon',           'weapons',  'weapon', 'pist_desert', 1,   2500, 10, 8, 'rare', 101),

    -- Assault Rifles
    ('wp_ar_m4',         'M4 Carbine',         'Reliable all-rounder AR',            'weapons',  'weapon', 'ar_m4', 1,        3000, 0, 1, 'common', 200),
    ('wp_ar_hk416',      'HK416',              'Precision-engineered rifle',         'weapons',  'weapon', 'ar_hk416', 1,     8000, 0, 5, 'rare', 201),
    ('wp_ar_beowulf',    'Beowulf AR',         'Heavy-hitting battle rifle',          'weapons',  'weapon', 'ar_beowulf', 1,   15000, 60, 15, 'epic', 202),

    -- SMGs
    ('wp_smg_mp5',       'MP5',                'Classic close-quarters SMG',         'weapons',  'weapon', 'smg_mp5', 1,       4000, 0, 3, 'common', 300),
    ('wp_smg_vector',    'Vector .45',         'Ultra-high fire rate SMG',           'weapons',  'weapon', 'smg_vector', 1,    10000, 50, 10, 'epic', 301),

    -- Shotguns
    ('wp_shot_mossberg', 'Mossberg 500',       'Pump-action devastation',            'weapons',  'weapon', 'shot_mossberg', 1, 5000, 0, 5, 'common', 400),
    ('wp_shot_aa12',     'AA-12',              'Full-auto shotgun mayhem',            'weapons',  'weapon', 'shot_aa12', 1,     18000, 100, 20, 'legendary', 401),

    -- Snipers
    ('wp_sniper_l96',    'L96 Arctic',         'Bolt-action precision rifle',        'weapons',  'weapon', 'sniper_l96', 1,     8000, 0, 8, 'rare', 500),
    ('wp_sniper_amr',    'AMR .50 Cal',        'Anti-mater rifle — one shot, one kill','weapons','weapon', 'sniper_amr', 1,      20000, 150, 25, 'legendary', 501),

    -- RPG
    ('wp_rpg_rpg7',      'RPG-7',              'Rocket-propelled devastation',       'weapons',  'weapon', 'rpg_rpg7', 1,      12000, 80, 15, 'epic', 600),

    -- Melee
    ('wp_melee_combat',  'Combat Knife',       'Silent but deadly',                  'weapons',  'weapon', 'melee_combat', 1,   800, 0, 1, 'common', 700);

-- ─── ATTACHMENTS SHOP ───────────────────────────────────────────────
INSERT INTO shop_defs (id, name, description, category, item_type, item_id, item_quantity,
                       price_cn, price_$$, min_level, rarity, sort_order)
VALUES
    -- Optics
    ('att_optic_red_dot',  'Red Dot Sight',        'Precision reflex sight',          'attachments', 'attachment', 'optic_red_dot', 1,  800, 0, 1, 'common', 1000),
    ('att_optic_holo',     'Holographic Sight',    'Tactical holographic reticle',    'attachments', 'attachment', 'optic_holo', 1,      1200, 5, 3, 'uncommon', 1001),
    ('att_optic_4x',       '4x ACOG Scope',        'Medium-range magnified optic',    'attachments', 'attachment', 'optic_4x', 1,         2500, 15, 8, 'rare', 1002),
    ('att_optic_thermal',  'Thermal Scope',        'Heat-vision targeting',           'attachments', 'attachment', 'optic_thermal', 1,     8000, 50, 15, 'epic', 1003),

    -- Barrels
    ('att_barrel_comp',    'Compensator',          'Reduces vertical recoil',         'attachments', 'attachment', 'barrel_compensator', 1, 1500, 0, 3, 'uncommon', 1100),
    ('att_barrel_supp',    'Suppressor',           'Silences shots, hides position',  'attachments', 'attachment', 'barrel_suppressor', 1,   3000, 20, 8, 'rare', 1101),
    ('att_barrel_long',    'Long Barrel',          'Increases range at cost of handling','attachments','attachment','barrel_long', 1,      2000, 10, 5, 'rare', 1102),

    -- Underbarrel
    ('att_und_foregrip',   'Foregrip',             'Improved recoil control',         'attachments', 'attachment', 'underbarrel_foregrip', 1, 1200, 0, 3, 'uncommon', 1200),
    ('att_und_ranger',     'Ranger Grip',          'Balance of recoil + aim stability','attachments','attachment','underbarrel_ranger', 1,  2000, 10, 8, 'rare', 1201),
    ('att_und_laser',      'Tactical Laser',       'Improves hip-fire accuracy',      'attachments', 'attachment', 'underbarrel_laser', 1,   4000, 30, 12, 'epic', 1202),

    -- Magazines
    ('att_mag_ext',        'Extended Mag',         '+50% ammo capacity',              'attachments', 'attachment', 'mag_extended', 1,      1500, 0, 5, 'rare', 1300),
    ('att_mag_quick',      'Quickdraw Mag',        'Faster reload speed',             'attachments', 'attachment', 'mag_quick', 1,          2000, 10, 8, 'rare', 1301),
    ('att_mag_ext_fast',   'Extended + Fast',      'Best of both worlds',             'attachments', 'attachment', 'mag_extended_fast', 1, 5000, 40, 15, 'epic', 1302);

-- ─── ARMOR SHOP ──────────────────────────────────────────────────────
INSERT INTO shop_defs (id, name, description, category, item_type, item_id, item_quantity,
                       price_cn, price_$$, min_level, rarity, sort_order)
VALUES
    ('arm_helm_light',     'Light Helmet',         'Basic head protection',           'armor', 'armor', 'helm_light', 1,     500, 0, 1, 'common', 2000),
    ('arm_helm_tac',       'Tactical Helmet',      'Advanced head protection',        'armor', 'armor', 'helm_tactical', 1,  2500, 15, 8, 'rare', 2001),
    ('arm_helm_exec',      'Exodus Helmet',        'Elite head protection + bonus',   'armor', 'armor', 'helm_exec', 1,       8000, 60, 18, 'legendary', 2002),
    ('arm_vest_light',     'Light Vest',           'Basic body armor',                'armor', 'armor', 'vest_light', 1,      800, 0, 1, 'common', 2100),
    ('arm_vest_tac',       'Tactical Vest',        'Advanced body armor',             'armor', 'armor', 'vest_tactical', 1,   3500, 20, 8, 'rare', 2101),
    ('arm_vest_exec',      'Exodus Vest',          'Elite body armor + bonus',        'armor', 'armor', 'vest_exec', 1,        10000, 80, 18, 'legendary', 2102);

-- ─── BUNDLES ─────────────────────────────────────────────────────────
INSERT INTO shop_defs (id, name, description, category, item_type, item_id, item_quantity,
                       price_cn, price_$$, min_level, is_bundle, rarity, sort_order, discount_pct)
VALUES
    ('bundle_starter',     '🔰 Starter Pack',     'Kickstart your arsenal: M4 + Red Dot + 500 Coins',
                        'bundles', 'bundle', 'bundle_starter', 1, 0, 50, 1, TRUE, 'epic', 3000, 60),
    ('bundle_operator',    '⚡ Operator Bundle',   'HK416 + Foregrip + Compensator + 1,200 Coins + XP Boost',
                        'bundles', 'bundle', 'bundle_operator', 1, 0, 150, 5, TRUE, 'legendary', 3001, 40),
    ('bundle_elite',       '👑 Elite Arsenal',    'Beowulf + Vector + Thermal + Extended+Fast Mag + 5,000 Coins',
                        'bundles', 'bundle', 'bundle_elite', 1, 0, 500, 15, TRUE, 'legendary', 3002, 30);

-- ─── BOOSTS SHOP ────────────────────────────────────────────────────
INSERT INTO shop_defs (id, name, description, category, item_type, item_id, item_quantity,
                       price_cn, price_$$, min_level, rarity, sort_order)
VALUES
    ('boost_xp_1h',        'XP Boost — 1 Hour',   '+50% XP for 1 hour of gameplay',   'boosts', 'boost', 'xp_boost', 1,      1000, 0, 3, 'uncommon', 4000),
    ('boost_xp_24h',       'XP Boost — 24 Hours', '+50% XP for full day',             'boosts', 'boost', 'xp_boost', 1,      5000, 40, 10, 'rare', 4001),
    ('boost_cn_24h',       'Coin Boost — 24 Hours','+25% coins earned for 24 hours',  'boosts', 'boost', 'coin_boost', 1,    0, 30, 8, 'rare', 4002),
    ('boost_wpn_xp_1h',    'Weapon XP — 1 Hour',  'Double weapon XP for 1 hour',      'boosts', 'boost', 'weapon_xp_boost', 1, 2000, 15, 5, 'uncommon', 4003);

-- ─── MATERIALS SHOP ──────────────────────────────────────────────────
INSERT INTO shop_defs (id, name, description, category, item_type, item_id, item_quantity,
                       price_cn, price_$$, min_level, rarity, sort_order)
VALUES
    ('mat_scrap_10',       'Scrap Metal ×10',     'Common crafting material',         'materials', 'material', 'scrap_metal', 10,  500, 0, 1, 'common', 5000),
    ('mat_scrap_50',       'Scrap Metal ×50',     'Bulk crafting material',           'materials', 'material', 'scrap_metal', 50,  2000, 10, 3, 'uncommon', 5001),
    ('mat_titanium_5',     'Titanium Alloy ×5',   'Rare crafting component',          'materials', 'material', 'titanium_alloy', 5, 0, 20, 10, 'rare', 5002);

-- ─── MIGRATE EXISTING ECONOMY DATA ───────────────────────────────────
-- Copy existing credits/premium_currency data to new wallet system
INSERT INTO player_wallet (player_id, war_cn, war_cn_total_earned, war_cn_total_spent,
                           war_$$, war_$$_total_earned, war_$$_total_spent)
SELECT
    e.player_id,
    e.credits,              e.total_credits_earned,  e.total_credits_spent,
    e.premium_currency,     e.premium_currency,      0
FROM economy e
ON CONFLICT (player_id) DO UPDATE SET
    war_cn              = EXCLUDED.war_cn,
    war_cn_total_earned = EXCLUDED.war_cn_total_earned,
    war_cn_total_spent  = EXCLUDED.war_cn_total_spent,
    war_$$              = EXCLUDED.war_$$;
