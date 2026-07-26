-- ═════════════════════════════════════════════════════════════════════
-- FRONTLINE COMMANDO — WEAPON CAMOS IN CRATE DROPS
-- ═════════════════════════════════════════════════════════════════════
-- Adds weapon camos (skins) as potential drops from premium, seasonal,
-- and event crates. Camos are distributed by rarity tier matching their
-- unlock difficulty:
--
--   Premium crate:  rare → uncommon camos, epic → rare camos,
--                   legendary → epic/legendary camos
--   Seasonal crate: rare → rare camos, epic → epic camos,
--                   legendary → legendary/exotic camos
--   Event crate:    legendary → exotic/mythic camos
--
-- When a camo is pulled from a crate, the player's camo_progress is
-- marked as unlocked immediately (bypassing the challenge requirement).
-- Duplicate protection: pulling an already-owned camo grants credits
-- instead.
-- ═════════════════════════════════════════════════════════════════════

-- ─── PREMIUM CRATE — Add camos to rare, epic, legendary tiers ───────
-- Rare tier: add uncommon universal challenge camos (spray, tiger, woodland, urban, arctic)
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{1,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->1->'items' ||
    '[
      {"type": "camo", "id": "universal_spray"},
      {"type": "camo", "id": "universal_tiger"},
      {"type": "camo", "id": "universal_woodland"},
      {"type": "camo", "id": "universal_urban"},
      {"type": "camo", "id": "universal_arctic"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_premium' AND contains->1->>'rarity' = 'rare';

-- Epic tier: add rare universal camos (red_dragon, blue_streak, gold_leaf)
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{2,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->2->'items' ||
    '[
      {"type": "camo", "id": "universal_red_dragon"},
      {"type": "camo", "id": "universal_blue_streak"},
      {"type": "camo", "id": "universal_gold_leaf"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_premium' AND contains->2->>'rarity' = 'epic';

-- Legendary tier: add epic/legendary camos + purchase camos (midnight sun, blood diamond)
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{3,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->3->'items' ||
    '[
      {"type": "camo", "id": "universal_neon_viper"},
      {"type": "camo", "id": "universal_platinum"},
      {"type": "camo", "id": "midnight_sun"},
      {"type": "camo", "id": "blood_diamond"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_premium' AND contains->3->>'rarity' = 'legendary';

-- ─── SEASONAL CRATE — Premium camo drops ───────────────────────────
-- Rare tier: add rare/epic universal camos
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{0,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->0->'items' ||
    '[
      {"type": "camo", "id": "universal_red_dragon"},
      {"type": "camo", "id": "universal_gold_leaf"},
      {"type": "camo", "id": "winter_ops"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_seasonal' AND contains->0->>'rarity' = 'rare';

-- Epic tier: add epic/legendary camos
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{1,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->1->'items' ||
    '[
      {"type": "camo", "id": "universal_neon_viper"},
      {"type": "camo", "id": "universal_platinum"},
      {"type": "camo", "id": "midnight_sun"},
      {"type": "camo", "id": "cyberpunk_2077"},
      {"type": "camo", "id": "prestige_obsidian"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_seasonal' AND contains->1->>'rarity' = 'epic';

-- Legendary tier: add legendary/exotic camos + seasonal exclusive
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{2,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->2->'items' ||
    '[
      {"type": "camo", "id": "blood_diamond"},
      {"type": "camo", "id": "universal_dark_matter"},
      {"type": "camo", "id": "gold_mastery"},
      {"type": "camo", "id": "hellfire"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_seasonal' AND contains->2->>'rarity' = 'legendary';

-- Exotic tier: add mythic/prestige camos
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{3,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->3->'items' ||
    '[
      {"type": "camo", "id": "diamond_mastery"},
      {"type": "camo", "id": "icarus"},
      {"type": "camo", "id": "cyberpunk_2077"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_seasonal' AND contains->3->>'rarity' = 'exotic';

-- ─── EVENT CRATE — Add exclusive/high-tier camos ───────────────────
-- Epic tier: add premium and seasonal camos
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{1,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->1->'items' ||
    '[
      {"type": "camo", "id": "midnight_sun"},
      {"type": "camo", "id": "winter_ops"},
      {"type": "camo", "id": "universal_platinum"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_event' AND contains->1->>'rarity' = 'epic';

-- Legendary tier: add legendary/mastery camos
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{2,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->2->'items' ||
    '[
      {"type": "camo", "id": "blood_diamond"},
      {"type": "camo", "id": "gold_mastery"},
      {"type": "camo", "id": "hellfire"},
      {"type": "camo", "id": "universal_dark_matter"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_event' AND contains->2->>'rarity' = 'legendary';

-- Mythic tier: add diamond/exclusive camos
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{3,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->3->'items' ||
    '[
      {"type": "camo", "id": "diamond_mastery"},
      {"type": "camo", "id": "icarus"},
      {"type": "camo", "id": "cyberpunk_2077"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_event' AND contains->3->>'rarity' = 'mythic';

-- ═════════════════════════════════════════════════════════════════════
-- VERIFICATION: Query to check camos are in crates
-- ═════════════════════════════════════════════════════════════════════
-- Run this to verify:
-- SELECT id, name, contains::text FROM crate_defs
-- WHERE contains::text LIKE '%\"type\": \"camo\"%';
