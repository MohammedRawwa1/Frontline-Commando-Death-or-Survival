-- ═════════════════════════════════════════════════════════════════════
-- FRONTLINE COMMANDO — WEAPON CAMOS IN SHOP
-- ═════════════════════════════════════════════════════════════════════
-- Adds purchase/prestige/seasonal camos as direct-purchase items in the
-- shop so players can buy them with war-cn (🪙) or war-$$ (💎) instead
-- of relying on crate RNG.
--
-- Design principles:
--   - Purchase camos:   2000-5000 war-cn or 20-50 war-$$
--   - Seasonal camos:   7500 war-cn or 75 war-$$
--   - Mastery skip:     15000 war-cn or 150 war-$$ (grind alternative)
--   - Prestige camos:   10000 war-cn or 100 war-$$ (prestige gate)
-- ═════════════════════════════════════════════════════════════════════

-- Purchase / Premium Camos (available directly in shop)
INSERT INTO shop_defs (id, name, description, category, item_type, item_id, item_quantity,
    price_cn, price_$$, min_level, is_featured, rarity, sort_order, active)
VALUES
-- 🪙 Purchase Camos (mid-tier, reasonable prices)
('camo_midnight_sun', 'Midnight Sun', 'Deep blue with violet shimmer — night ops finish',
 'camos', 'camo', 'midnight_sun', 1, 3000, 30, 10, TRUE, 'epic', 10, TRUE),

('camo_blood_diamond', 'Blood Diamond', 'Crimson red with diamond-chip sparkle',
 'camos', 'camo', 'blood_diamond', 1, 3500, 35, 12, TRUE, 'epic', 20, TRUE),

('camo_neon_dynasty', 'Neon Dynasty', 'Cyberpunk magenta-cyan shift — futuristic finish',
 'camos', 'camo', 'cyberpunk_2077', 1, 5000, 50, 15, TRUE, 'exotic', 30, TRUE),

('camo_winter_ops', 'Winter Ops', 'Arctic blue-white digital camouflage',
 'camos', 'camo', 'winter_ops', 1, 2500, 25, 8, FALSE, 'rare', 40, TRUE),

('camo_hellfire', 'Hellfire', 'Burning orange-red with ember particles',
 'camos', 'camo', 'hellfire', 1, 7500, 75, 20, FALSE, 'exotic', 50, TRUE),

-- 💎 Premium-Only Camos (diamond currency)
('camo_obsidian', 'Obsidian Prestige', 'Deep black with subtle purple undertones — prestige exclusive',
 'camos', 'camo', 'obsidian', 1, 0, 100, 25, TRUE, 'mythic', 60, TRUE),

('camo_icarus', 'Icarus Prestige', 'Golden-orange wings motif — prestige 10 exclusive',
 'camos', 'camo', 'icarus', 1, 0, 150, 30, TRUE, 'mythic', 70, TRUE),

-- 🏆 Mastery Camos (grind alternative — skip the challenge)
('camo_gold_skip', 'Gold Mastery Token', 'Instantly unlock Gold camo — bypass headshot challenge',
 'camos', 'camo', 'gold_mastery', 1, 15000, 150, 25, FALSE, 'legendary', 80, TRUE),

('camo_diamond_skip', 'Diamond Mastery Token', 'Instantly unlock Diamond camo — bypass longshot challenge',
 'camos', 'camo', 'diamond_mastery', 1, 25000, 250, 35, FALSE, 'exotic', 90, TRUE),

-- 🌟 Purchase Camos (top-tier visual effects)
('camo_dark_matter_shop', 'Dark Matter Protocol', 'Void-black with animated purple nebula — ultimate prestige',
 'camos', 'camo', 'universal_dark_matter', 1, 50000, 500, 50, FALSE, 'mythic', 100, TRUE);

-- ═════════════════════════════════════════════════════════════════════
-- VERIFICATION: Query to check camos in shop
-- ═════════════════════════════════════════════════════════════════════
-- SELECT id, name, price_cn, price_$$, rarity, sort_order
-- FROM shop_defs WHERE category = 'camos' ORDER BY sort_order;
