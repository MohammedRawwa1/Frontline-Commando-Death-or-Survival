-- ═════════════════════════════════════════════════════════════════════
-- FRONTLINE COMMANDO — HEAVY WEAPONS IN CRATE DROPS
-- ═════════════════════════════════════════════════════════════════════
-- Adds LMGs (M249, M60, Negev), DMRs (SVD, MK14, M110), and launchers
-- (AT4, Javelin, Stinger) to premium and seasonal crate drop tables
-- as epic/legendary tier loot.
--
-- Design:
--   Standard crate:    rare/epic LMGs + DMRs (level 12+ weapons)
--   Premium crate:     epic/legendary LMGs + DMRs + launchers
--   Seasonal crate:    legendary LMGs + DMRs + launchers (heavy focus)
--   Event crate:       legendary+ heavy weapons (mythic-tier)
-- ═════════════════════════════════════════════════════════════════════

-- ─── Ensure contains column is JSONB for JSON operations ────────────
ALTER TABLE crate_defs ALTER COLUMN contains DROP DEFAULT;
ALTER TABLE crate_defs ALTER COLUMN contains TYPE JSONB USING contains::jsonb;
ALTER TABLE crate_defs ALTER COLUMN contains SET DEFAULT '[]'::jsonb;

-- ─── STANDARD CRATE — Add LMGs (rare) and DMRs (rare/epic) ────────────
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{2,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->2->'items' ||
    '[
      {"type": "weapon", "id": "lmg_m249"},
      {"type": "weapon", "id": "dmr_svds"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_standard' AND contains->2->>'rarity' = 'rare';

-- Add M60 (epic) to standard crate's epic tier
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{3,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->3->'items' ||
    '[
      {"type": "weapon", "id": "lmg_m60"},
      {"type": "weapon", "id": "dmr_mk14"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_standard' AND contains->3->>'rarity' = 'epic';

-- Add Negev NG7 and M110 SASS (legendary) to standard crate's legendary tier
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{4,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->4->'items' ||
    '[
      {"type": "weapon", "id": "lmg_negev"},
      {"type": "weapon", "id": "dmr_m110"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_standard' AND contains->4->>'rarity' = 'legendary';

-- ─── PREMIUM CRATE — Add all heavy weapons to appropriate tiers ───────
-- Add dmr_svds (rare) to premium crate's rare tier
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{1,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->1->'items' ||
    '[
      {"type": "weapon", "id": "dmr_svds"},
      {"type": "weapon", "id": "lmg_m249"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_premium' AND contains->1->>'rarity' = 'rare';

-- Add epic heavy weapons to premium crate's epic tier (M60, MK14, AT4)
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{2,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->2->'items' ||
    '[
      {"type": "weapon", "id": "lmg_m60"},
      {"type": "weapon", "id": "dmr_mk14"},
      {"type": "weapon", "id": "launcher_at4"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_premium' AND contains->2->>'rarity' = 'epic';

-- Add legendary heavy weapons to premium crate's legendary tier (Negev, M110, Javelin, Stinger)
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{3,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->3->'items' ||
    '[
      {"type": "weapon", "id": "lmg_negev"},
      {"type": "weapon", "id": "dmr_m110"},
      {"type": "weapon", "id": "launcher_javelin"},
      {"type": "weapon", "id": "launcher_stinger"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_premium' AND contains->3->>'rarity' = 'legendary';

-- ─── SEASONAL CRATE — Heavy weapon focus ─────────────────────────────
-- Add epic heavy weapons (M60, MK14, AT4) + PMV deployable
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{1,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->1->'items' ||
    '[
      {"type": "weapon", "id": "lmg_m60"},
      {"type": "weapon", "id": "dmr_mk14"},
      {"type": "weapon", "id": "launcher_at4"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_seasonal' AND contains->1->>'rarity' = 'epic';

-- Add legendary heavy weapons (Negev, M110, Javelin, Stinger)
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{2,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->2->'items' ||
    '[
      {"type": "weapon", "id": "lmg_negev"},
      {"type": "weapon", "id": "dmr_m110"},
      {"type": "weapon", "id": "launcher_javelin"},
      {"type": "weapon", "id": "launcher_stinger"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_seasonal' AND contains->2->>'rarity' = 'legendary';

-- ─── EVENT CRATE — Add top-tier heavy weapons as mythic-tier drops ────
-- Add Negev, M110, Javelin, Stinger, Railgun to event crate's legendary
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{2,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->2->'items' ||
    '[
      {"type": "weapon", "id": "lmg_negev"},
      {"type": "weapon", "id": "dmr_m110"},
      {"type": "weapon", "id": "launcher_javelin"},
      {"type": "weapon", "id": "launcher_stinger"},
      {"type": "weapon", "id": "railgun_volta"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_event' AND contains->2->>'rarity' = 'legendary';

-- Add EMRG-1 Railgun (mythic-tier heavy weapon) to event crate's mythic tier
UPDATE crate_defs SET contains = jsonb_set(
  contains,
  '{3,items}',
  (SELECT jsonb_agg(DISTINCT j) FROM jsonb_array_elements(
    contains->3->'items' ||
    '[
      {"type": "weapon", "id": "railgun_arc"}
    ]'::jsonb
  ) j)
)
WHERE id = 'crate_event' AND contains->3->>'rarity' = 'mythic';

-- ═════════════════════════════════════════════════════════════════════
-- VERIFICATION: Query to check heavy weapons are in crates
-- ═════════════════════════════════════════════════════════════════════
-- Run this to verify:
-- SELECT id, name, contains::text FROM crate_defs
-- WHERE contains::text LIKE '%lmg_%' OR contains::text LIKE '%dmr_%' OR contains::text LIKE '%launcher_%';
