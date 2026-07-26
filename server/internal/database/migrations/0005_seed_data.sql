-- Seed data: weapons, armor, crafting recipes.
-- Mirrors the in-memory presets in server/internal/game/weapons.go.
-- Uses ON CONFLICT DO NOTHING so it's safe to re-run.

-- First, widen the fire_rate constraint to accommodate high-RPM weapons.
ALTER TABLE weapon_defs DROP CONSTRAINT IF EXISTS weapon_defs_fire_rate_check;
ALTER TABLE weapon_defs ADD CONSTRAINT weapon_defs_fire_rate_check
    CHECK (fire_rate BETWEEN 1 AND 2000);

-- ═════════════════════════════════════════════════════════════════════
-- WEAPONS
-- ═════════════════════════════════════════════════════════════════════

INSERT INTO weapon_defs (id, name, type, rarity, damage, fire_rate, mag_size, reload_ms, range, accuracy, weight, base_price, min_level, description) VALUES
('ar_m4', 'M4 Carbine', 'assault_rifle', 'common', 28, 700, 30, 2500, 400, 0.85, 3.5, 500, 1, 'Standard-issue assault rifle. Reliable in any condition.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO weapon_defs (id, name, type, rarity, damage, fire_rate, mag_size, reload_ms, range, accuracy, weight, base_price, min_level, description) VALUES
('ar_hk416', 'HK416', 'assault_rifle', 'rare', 32, 750, 30, 2200, 450, 0.90, 3.6, 2500, 10, 'Precision-engineered German assault rifle.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO weapon_defs (id, name, type, rarity, damage, fire_rate, mag_size, reload_ms, range, accuracy, weight, base_price, min_level, description) VALUES
('ar_beowulf', 'Beowulf AR', 'assault_rifle', 'epic', 40, 650, 25, 2400, 500, 0.88, 4.0, 8000, 25, 'Heavy-hitting battle rifle with armor-piercing rounds.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO weapon_defs (id, name, type, rarity, damage, fire_rate, mag_size, reload_ms, range, accuracy, weight, base_price, min_level, description) VALUES
('smg_mp5', 'MP5', 'smg', 'common', 22, 800, 30, 2000, 200, 0.80, 2.7, 400, 1, 'Compact SMG ideal for close quarters.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO weapon_defs (id, name, type, rarity, damage, fire_rate, mag_size, reload_ms, range, accuracy, weight, base_price, min_level, description) VALUES
('smg_vector', 'Vector .45', 'smg', 'epic', 26, 1200, 25, 1800, 250, 0.85, 2.5, 6000, 20, 'Extremely high fire rate with superior handling.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO weapon_defs (id, name, type, rarity, damage, fire_rate, mag_size, reload_ms, range, accuracy, weight, base_price, min_level, description) VALUES
('shot_mossberg', 'Mossberg 500', 'shotgun', 'common', 80, 60, 6, 3500, 50, 0.40, 3.2, 600, 1, 'Pump-action shotgun. Devastating at close range.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO weapon_defs (id, name, type, rarity, damage, fire_rate, mag_size, reload_ms, range, accuracy, weight, base_price, min_level, description) VALUES
('shot_aa12', 'AA-12', 'shotgun', 'legendary', 68, 300, 20, 4000, 60, 0.35, 5.0, 15000, 40, 'Fully automatic shotgun with drum magazine.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO weapon_defs (id, name, type, rarity, damage, fire_rate, mag_size, reload_ms, range, accuracy, weight, base_price, min_level, description) VALUES
('sniper_l96', 'L96 Arctic', 'sniper', 'rare', 120, 40, 5, 4000, 800, 0.98, 6.5, 5000, 15, 'Bolt-action sniper rifle. One shot, one kill.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO weapon_defs (id, name, type, rarity, damage, fire_rate, mag_size, reload_ms, range, accuracy, weight, base_price, min_level, description) VALUES
('sniper_amr', 'AMR .50 Cal', 'sniper', 'legendary', 200, 30, 3, 5000, 1000, 0.99, 12.0, 20000, 50, 'Anti-materiel rifle. Penetrates cover and armor.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO weapon_defs (id, name, type, rarity, damage, fire_rate, mag_size, reload_ms, range, accuracy, weight, base_price, min_level, description) VALUES
('pist_glock', 'Glock 17', 'pistol', 'common', 18, 400, 17, 1500, 100, 0.75, 0.6, 200, 1, 'Light sidearm. Better than nothing.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO weapon_defs (id, name, type, rarity, damage, fire_rate, mag_size, reload_ms, range, accuracy, weight, base_price, min_level, description) VALUES
('pist_desert', 'Desert Eagle', 'pistol', 'epic', 55, 200, 7, 2000, 150, 0.82, 2.0, 4000, 10, 'High-caliber hand cannon.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO weapon_defs (id, name, type, rarity, damage, fire_rate, mag_size, reload_ms, range, accuracy, weight, base_price, min_level, description) VALUES
('rpg_rpg7', 'RPG-7', 'rpg', 'rare', 350, 5, 1, 8000, 300, 0.60, 8.0, 7500, 30, 'Rocket-propelled grenade launcher. Area denial.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO weapon_defs (id, name, type, rarity, damage, fire_rate, mag_size, reload_ms, range, accuracy, weight, base_price, min_level, description) VALUES
('melee_combat', 'Combat Knife', 'melee', 'common', 40, 200, 1, 500, 10, 1.0, 0.3, 50, 1, 'Standard-issue combat knife. Silent and deadly.')
ON CONFLICT (id) DO NOTHING;

-- ═════════════════════════════════════════════════════════════════════
-- ARMOR
-- ═════════════════════════════════════════════════════════════════════

INSERT INTO armor_defs (id, name, slot, rarity, defense, weight, base_price, min_level, description) VALUES
('helm_light', 'Light Helmet', 'helmet', 'common', 10, 1.0, 200, 1, 'Basic ballistic helmet.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO armor_defs (id, name, slot, rarity, defense, weight, base_price, min_level, description) VALUES
('helm_tactical', 'Tactical Helmet', 'helmet', 'rare', 25, 1.5, 2000, 10, 'Integrated comms and night vision mount.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO armor_defs (id, name, slot, rarity, defense, weight, base_price, min_level, description) VALUES
('helm_exec', 'Exodus Helmet', 'helmet', 'legendary', 45, 2.0, 10000, 35, 'Top-tier ballistic and energy protection.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO armor_defs (id, name, slot, rarity, defense, weight, base_price, min_level, description) VALUES
('vest_light', 'Light Vest', 'vest', 'common', 20, 3.0, 400, 1, 'Basic ceramic plate carrier.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO armor_defs (id, name, slot, rarity, defense, weight, base_price, min_level, description) VALUES
('vest_tactical', 'Tactical Vest', 'vest', 'rare', 45, 5.0, 4000, 15, 'Modular vest with extra pouches.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO armor_defs (id, name, slot, rarity, defense, weight, base_price, min_level, description) VALUES
('vest_exec', 'Exodus Vest', 'vest', 'legendary', 80, 7.0, 18000, 40, 'Reactive armor with energy dispersion.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO armor_defs (id, name, slot, rarity, defense, weight, base_price, min_level, description) VALUES
('gloves_tac', 'Tactical Gloves', 'gloves', 'uncommon', 5, 0.3, 150, 1, 'Improved weapon handling.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO armor_defs (id, name, slot, rarity, defense, weight, base_price, min_level, description) VALUES
('gloves_exec', 'Exodus Gloves', 'gloves', 'epic', 12, 0.4, 3000, 20, 'Smart fabric with impact dispersion.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO armor_defs (id, name, slot, rarity, defense, weight, base_price, min_level, description) VALUES
('boots_combat', 'Combat Boots', 'boots', 'common', 8, 2.0, 100, 1, 'Standard-issue combat footwear.')
ON CONFLICT (id) DO NOTHING;

INSERT INTO armor_defs (id, name, slot, rarity, defense, weight, base_price, min_level, description) VALUES
('boots_exec', 'Exodus Boots', 'boots', 'legendary', 20, 1.5, 8000, 30, 'Lightweight with shock absorption.')
ON CONFLICT (id) DO NOTHING;

-- ═════════════════════════════════════════════════════════════════════
-- CRAFTING RECIPES
-- ═════════════════════════════════════════════════════════════════════

-- Weapon crafting: upgrade paths using scrap_metal
INSERT INTO crafting_recipes (id, output_item_type, output_item_id, output_quantity, required_level, craft_time_ms, credits_cost) VALUES
('craft_mp5', 'weapon', 'smg_mp5', 1, 1, 10000, 100)
ON CONFLICT (id) DO NOTHING;

INSERT INTO crafting_recipe_materials (recipe_id, material_type, material_id, quantity) VALUES
('craft_mp5', 'material', 'scrap_metal', 5)
ON CONFLICT (recipe_id, material_id) DO NOTHING;

INSERT INTO crafting_recipes (id, output_item_type, output_item_id, output_quantity, required_level, craft_time_ms, credits_cost) VALUES
('craft_m4', 'weapon', 'ar_m4', 1, 5, 15000, 200)
ON CONFLICT (id) DO NOTHING;

INSERT INTO crafting_recipe_materials (recipe_id, material_type, material_id, quantity) VALUES
('craft_m4', 'material', 'scrap_metal', 10)
ON CONFLICT (recipe_id, material_id) DO NOTHING;

INSERT INTO crafting_recipes (id, output_item_type, output_item_id, output_quantity, required_level, craft_time_ms, credits_cost) VALUES
('craft_hk416', 'weapon', 'ar_hk416', 1, 10, 30000, 500)
ON CONFLICT (id) DO NOTHING;

INSERT INTO crafting_recipe_materials (recipe_id, material_type, material_id, quantity) VALUES
('craft_hk416', 'material', 'scrap_metal', 25)
ON CONFLICT (recipe_id, material_id) DO NOTHING;

INSERT INTO crafting_recipes (id, output_item_type, output_item_id, output_quantity, required_level, craft_time_ms, credits_cost) VALUES
('craft_beowulf', 'weapon', 'ar_beowulf', 1, 25, 60000, 2000)
ON CONFLICT (id) DO NOTHING;

INSERT INTO crafting_recipe_materials (recipe_id, material_type, material_id, quantity) VALUES
('craft_beowulf', 'material', 'scrap_metal', 60)
ON CONFLICT (recipe_id, material_id) DO NOTHING;

INSERT INTO crafting_recipes (id, output_item_type, output_item_id, output_quantity, required_level, craft_time_ms, credits_cost) VALUES
('craft_vector', 'weapon', 'smg_vector', 1, 20, 45000, 1500)
ON CONFLICT (id) DO NOTHING;

INSERT INTO crafting_recipe_materials (recipe_id, material_type, material_id, quantity) VALUES
('craft_vector', 'material', 'scrap_metal', 45)
ON CONFLICT (recipe_id, material_id) DO NOTHING;

INSERT INTO crafting_recipes (id, output_item_type, output_item_id, output_quantity, required_level, craft_time_ms, credits_cost) VALUES
('craft_l96', 'weapon', 'sniper_l96', 1, 15, 35000, 1000)
ON CONFLICT (id) DO NOTHING;

INSERT INTO crafting_recipe_materials (recipe_id, material_type, material_id, quantity) VALUES
('craft_l96', 'material', 'scrap_metal', 30)
ON CONFLICT (recipe_id, material_id) DO NOTHING;

INSERT INTO crafting_recipes (id, output_item_type, output_item_id, output_quantity, required_level, craft_time_ms, credits_cost) VALUES
('craft_aa12', 'weapon', 'shot_aa12', 1, 40, 90000, 5000)
ON CONFLICT (id) DO NOTHING;

INSERT INTO crafting_recipe_materials (recipe_id, material_type, material_id, quantity) VALUES
('craft_aa12', 'material', 'scrap_metal', 100)
ON CONFLICT (recipe_id, material_id) DO NOTHING;

INSERT INTO crafting_recipes (id, output_item_type, output_item_id, output_quantity, required_level, craft_time_ms, credits_cost) VALUES
('craft_amr', 'weapon', 'sniper_amr', 1, 50, 120000, 8000)
ON CONFLICT (id) DO NOTHING;

INSERT INTO crafting_recipe_materials (recipe_id, material_type, material_id, quantity) VALUES
('craft_amr', 'material', 'scrap_metal', 150)
ON CONFLICT (recipe_id, material_id) DO NOTHING;

-- Armor crafting recipes
INSERT INTO crafting_recipes (id, output_item_type, output_item_id, output_quantity, required_level, craft_time_ms, credits_cost) VALUES
('craft_helm_tactical', 'armor', 'helm_tactical', 1, 10, 20000, 500)
ON CONFLICT (id) DO NOTHING;

INSERT INTO crafting_recipe_materials (recipe_id, material_type, material_id, quantity) VALUES
('craft_helm_tactical', 'material', 'scrap_metal', 20)
ON CONFLICT (recipe_id, material_id) DO NOTHING;

INSERT INTO crafting_recipes (id, output_item_type, output_item_id, output_quantity, required_level, craft_time_ms, credits_cost) VALUES
('craft_vest_tactical', 'armor', 'vest_tactical', 1, 15, 30000, 1000)
ON CONFLICT (id) DO NOTHING;

INSERT INTO crafting_recipe_materials (recipe_id, material_type, material_id, quantity) VALUES
('craft_vest_tactical', 'material', 'scrap_metal', 35)
ON CONFLICT (recipe_id, material_id) DO NOTHING;

INSERT INTO crafting_recipes (id, output_item_type, output_item_id, output_quantity, required_level, craft_time_ms, credits_cost) VALUES
('craft_boots_exec', 'armor', 'boots_exec', 1, 30, 50000, 2500)
ON CONFLICT (id) DO NOTHING;

INSERT INTO crafting_recipe_materials (recipe_id, material_type, material_id, quantity) VALUES
('craft_boots_exec', 'material', 'scrap_metal', 50)
ON CONFLICT (recipe_id, material_id) DO NOTHING;

-- Ammo crafting (consumable)
INSERT INTO crafting_recipes (id, output_item_type, output_item_id, output_quantity, required_level, craft_time_ms, credits_cost) VALUES
('craft_ammo', 'consumable', 'ammo_pack', 30, 1, 5000, 50)
ON CONFLICT (id) DO NOTHING;

INSERT INTO crafting_recipe_materials (recipe_id, material_type, material_id, quantity) VALUES
('craft_ammo', 'material', 'scrap_metal', 3)
ON CONFLICT (recipe_id, material_id) DO NOTHING;
