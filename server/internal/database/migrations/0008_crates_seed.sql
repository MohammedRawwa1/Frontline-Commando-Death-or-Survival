-- Seed loot crates with weighted drop tables and pity mechanics.
-- Pity system inspired by Genshin Impact / Call of Duty Mobile.

-- ═════════════════════════════════════════════════════════════════════
-- STANDARD CRATE (500 credits)
-- Basic crate with common loot and small chances at higher rarities.
-- Pity: rare at 10, epic at 25, legendary at 50
-- ═════════════════════════════════════════════════════════════════════

INSERT INTO crate_defs (id, name, type, price_credits, contains, pity_rare, pity_epic, pity_legendary) VALUES
('crate_standard', 'Standard Supply Drop', 'standard', 500,
'[
  {"rarity": "common", "weight": 50, "items": [{"type": "credits", "id": "credits", "qty": [50, 150]}, {"type": "material", "id": "scrap_metal", "qty": [2, 5]}, {"type": "weapon", "id": "ar_m4"}, {"type": "weapon", "id": "smg_mp5"}, {"type": "armor", "id": "helm_light"}, {"type": "armor", "id": "vest_light"}]},
  {"rarity": "uncommon", "weight": 30, "items": [{"type": "credits", "id": "credits", "qty": [150, 300]}, {"type": "material", "id": "scrap_metal", "qty": [5, 10]}, {"type": "attachment", "id": "optic_red_dot"}, {"type": "attachment", "id": "barrel_compensator"}, {"type": "attachment", "id": "underbarrel_foregrip"}, {"type": "armor", "id": "gloves_tac"}]},
  {"rarity": "rare", "weight": 15, "items": [{"type": "credits", "id": "credits", "qty": [300, 600]}, {"type": "weapon", "id": "ar_hk416"}, {"type": "weapon", "id": "sniper_l96"}, {"type": "attachment", "id": "optic_4x"}, {"type": "attachment", "id": "barrel_suppressor"}, {"type": "armor", "id": "helm_tactical"}, {"type": "armor", "id": "vest_tactical"}]},
  {"rarity": "epic", "weight": 4, "items": [{"type": "credits", "id": "credits", "qty": [600, 1200]}, {"type": "weapon", "id": "ar_beowulf"}, {"type": "weapon", "id": "smg_vector"}, {"type": "weapon", "id": "pist_desert"}, {"type": "attachment", "id": "optic_thermal"}, {"type": "attachment", "id": "barrel_heavy"}, {"type": "armor", "id": "gloves_exec"}]},
  {"rarity": "legendary", "weight": 1, "items": [{"type": "credits", "id": "credits", "qty": [1500, 3000]}, {"type": "weapon", "id": "shot_aa12"}, {"type": "weapon", "id": "sniper_amr"}, {"type": "weapon", "id": "rpg_rpg7"}, {"type": "attachment", "id": "mag_quick"}, {"type": "attachment", "id": "ammo_premium"}, {"type": "armor", "id": "helm_exec"}, {"type": "armor", "id": "vest_exec"}]}
]'::jsonb,
10, 25, 50)
ON CONFLICT (id) DO NOTHING;

-- ═════════════════════════════════════════════════════════════════════
-- PREMIUM CRATE (2000 credits)
-- Higher-tier crate with boosted epic/legendary rates.
-- Pity: epic at 10, legendary at 20
-- ═════════════════════════════════════════════════════════════════════

INSERT INTO crate_defs (id, name, type, price_credits, contains, pity_epic, pity_legendary) VALUES
('crate_premium', 'Premium Armory Crate', 'premium', 2000,
'[
  {"rarity": "uncommon", "weight": 40, "items": [{"type": "credits", "id": "credits", "qty": [200, 500]}, {"type": "material", "id": "scrap_metal", "qty": [8, 15]}, {"type": "attachment", "id": "optic_holo"}, {"type": "attachment", "id": "barrel_long"}, {"type": "attachment", "id": "mag_extended_fast"}, {"type": "armor", "id": "boots_combat"}]},
  {"rarity": "rare", "weight": 35, "items": [{"type": "credits", "id": "credits", "qty": [500, 1000]}, {"type": "weapon", "id": "ar_hk416"}, {"type": "weapon", "id": "sniper_l96"}, {"type": "attachment", "id": "underbarrel_ranger"}, {"type": "attachment", "id": "perk_focus"}, {"type": "ammunition", "id": "ammo_armor"}, {"type": "armor", "id": "helm_tactical"}]},
  {"rarity": "epic", "weight": 18, "items": [{"type": "credits", "id": "credits", "qty": [1000, 2000]}, {"type": "weapon", "id": "ar_beowulf"}, {"type": "weapon", "id": "smg_vector"}, {"type": "attachment", "id": "underbarrel_merc"}, {"type": "attachment", "id": "barrel_choke"}, {"type": "attachment", "id": "perk_lightweight"}, {"type": "armor", "id": "gloves_exec"}]},
  {"rarity": "legendary", "weight": 7, "items": [{"type": "credits", "id": "credits", "qty": [2000, 5000]}, {"type": "weapon", "id": "sniper_amr"}, {"type": "weapon", "id": "shot_aa12"}, {"type": "attachment", "id": "underbarrel_laser"}, {"type": "attachment", "id": "ammo_overpressure"}, {"type": "perk", "id": "perk_frangible"}, {"type": "armor", "id": "boots_exec"}]}
]'::jsonb,
10, 20)
ON CONFLICT (id) DO NOTHING;

-- ═════════════════════════════════════════════════════════════════════
-- SEASONAL CRATE (5000 credits or 50 premium)
-- Time-limited crate with exclusive cosmetics and weapons.
-- Pity: epic at 5, legendary at 10
-- ═════════════════════════════════════════════════════════════════════

INSERT INTO crate_defs (id, name, type, price_credits, price_premium, contains, pity_epic, pity_legendary) VALUES
('crate_seasonal', 'Seasonal War Chest', 'seasonal', 5000, 50,
'[
  {"rarity": "rare", "weight": 40, "items": [{"type": "credits", "id": "credits", "qty": [1000, 2000]}, {"type": "material", "id": "scrap_metal", "qty": [15, 25]}, {"type": "attachment", "id": "optic_thermal"}, {"type": "attachment", "id": "mag_drum"}, {"type": "attachment", "id": "perk_stabilizer"}, {"type": "ammunition", "id": "ammo_incendiary"}]},
  {"rarity": "epic", "weight": 35, "items": [{"type": "credits", "id": "credits", "qty": [2000, 4000]}, {"type": "weapon", "id": "ar_beowulf"}, {"type": "weapon", "id": "smg_vector"}, {"type": "attachment", "id": "barrel_heavy"}, {"type": "attachment", "id": "underbarrel_laser"}, {"type": "ammunition", "id": "ammo_premium"}, {"type": "armor", "id": "helm_exec"}]},
  {"rarity": "legendary", "weight": 20, "items": [{"type": "credits", "id": "credits", "qty": [4000, 8000]}, {"type": "weapon", "id": "sniper_amr"}, {"type": "weapon", "id": "shot_aa12"}, {"type": "attachment", "id": "ammo_overpressure"}, {"type": "armor", "id": "vest_exec"}, {"type": "armor", "id": "boots_exec"}]},
  {"rarity": "exotic", "weight": 5, "items": [{"type": "exotic", "id": "ex_gilded"}, {"type": "exotic", "id": "ex_shadow"}, {"type": "exotic", "id": "ex_permafrost"}]}
]'::jsonb,
5, 10)
ON CONFLICT (id) DO NOTHING;

-- ═════════════════════════════════════════════════════════════════════
-- EVENT CRATE (free / earned through gameplay, 0 credits)
-- Special limited-time crate from events. Contains mythic+ weapons.
-- Pity: epic at 3, legendary at 7
-- ═════════════════════════════════════════════════════════════════════

INSERT INTO crate_defs (id, name, type, price_credits, contains, pity_epic, pity_legendary) VALUES
('crate_event', 'Operation Phoenix Crate', 'event', 0,
'[
  {"rarity": "rare", "weight": 45, "items": [{"type": "credits", "id": "credits", "qty": [500, 1500]}, {"type": "material", "id": "scrap_metal", "qty": [10, 20]}, {"type": "attachment", "id": "mag_quick"}, {"type": "attachment", "id": "perk_sleight"}, {"type": "ammunition", "id": "ammo_hollow"}]},
  {"rarity": "epic", "weight": 30, "items": [{"type": "credits", "id": "credits", "qty": [1500, 3000]}, {"type": "weapon", "id": "ar_beowulf"}, {"type": "weapon", "id": "pist_desert"}, {"type": "attachment", "id": "underbarrel_bipod"}, {"type": "attachment", "id": "perk_stabilizer"}, {"type": "armor", "id": "helm_exec"}]},
  {"rarity": "legendary", "weight": 20, "items": [{"type": "credits", "id": "credits", "qty": [3000, 6000]}, {"type": "weapon", "id": "sniper_amr"}, {"type": "weapon", "id": "rpg_rpg7"}, {"type": "attachment", "id": "ammo_premium"}, {"type": "armor", "id": "vest_exec"}]},
  {"rarity": "mythic", "weight": 5, "items": [{"type": "exotic", "id": "myth_stormfront"}, {"type": "exotic", "id": "myth_nova"}, {"type": "exotic", "id": "myth_soulreaver"}, {"type": "exotic", "id": "myth_archangel"}]}
]'::jsonb,
3, 7)
ON CONFLICT (id) DO NOTHING;
