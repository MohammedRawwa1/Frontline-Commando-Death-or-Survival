-- Gunsmith / Weapon Attachment System
-- Inspired by Call of Duty Gunsmith (6 slots, hidden stats, rarity tiers)

-- ═════════════════════════════════════════════════════════════════════
-- PLAYER WEAPON ATTACHMENTS
-- ═════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS weapon_attachments (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    weapon_inventory_id BIGINT NOT NULL REFERENCES player_inventory(id) ON DELETE CASCADE,
    slot TEXT NOT NULL CHECK (slot IN ('optic', 'barrel', 'underbarrel', 'magazine', 'perk', 'ammunition')),
    attachment_id TEXT NOT NULL REFERENCES attachment_defs(id),
    attached_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(player_id, weapon_inventory_id, slot)
);

-- ═════════════════════════════════════════════════════════════════════
-- SEED: OPTIC ATTACHMENTS (6)
-- ═════════════════════════════════════════════════════════════════════

INSERT INTO attachment_defs (id, name, slot, rarity, compatible_types, ads_speed_ms, sprint_to_fire_ms, accuracy_pct, stability_pct, recoil_pct, base_price, min_level, description) VALUES
('optic_red_dot', 'Red Dot Sight', 'optic', 'common', 'any', 0, 0, 8.0, 0.0, 0.0, 200, 1, 'Standard red dot. Clear sight picture for faster target acquisition.'),
('optic_holo', 'Holographic Sight', 'optic', 'uncommon', 'any', 10, 0, 12.0, 0.0, 0.0, 500, 5, 'Holographic reticle with wider field of view.'),
('optic_2x', '2x Scope', 'optic', 'uncommon', 'assault_rifle,smg', 30, 0, 15.0, 0.0, -3.0, 800, 8, 'Low-zoom scope for medium-range engagements.'),
('optic_4x', '4x ACOG', 'optic', 'rare', 'assault_rifle,sniper', 60, 0, 20.0, 5.0, -5.0, 2000, 15, 'ACOG scope for precision mid-range combat.'),
('optic_8x', '8x Sniper Scope', 'optic', 'epic', 'sniper', 120, 0, 25.0, 10.0, -8.0, 5000, 25, 'Long-range precision scope with mildot reticle.'),
('optic_thermal', 'Thermal Hybrid', 'optic', 'legendary', 'assault_rifle,sniper', 80, 0, 18.0, 5.0, -5.0, 12000, 40, 'Thermal imaging with hybrid switch. See enemies through smoke.')
ON CONFLICT (id) DO NOTHING;

-- ═════════════════════════════════════════════════════════════════════
-- SEED: BARREL ATTACHMENTS (6)
-- ═════════════════════════════════════════════════════════════════════

INSERT INTO attachment_defs (id, name, slot, rarity, compatible_types, ads_speed_ms, damage_pct, range_pct, accuracy_pct, stability_pct, recoil_pct, bullet_speed_pct, base_price, min_level, description) VALUES
('barrel_compensator', 'Muzzle Compensator', 'barrel', 'common', 'any', 0, 0.0, 0.0, 3.0, 0.0, -15.0, 0.0, 300, 1, 'Reduces vertical recoil for better sustained fire.'),
('barrel_suppressor', 'Suppressor', 'barrel', 'rare', 'any', 15, -5.0, -10.0, 5.0, 0.0, -5.0, -5.0, 2000, 10, 'Silences shots. Hides muzzle flash and minimap pings.'),
('barrel_long', 'Long Barrel', 'barrel', 'rare', 'assault_rifle,sniper', 25, 3.0, 20.0, 0.0, 5.0, -5.0, 10.0, 3500, 15, 'Extended barrel. Increases range and bullet velocity.'),
('barrel_short', 'Short Barrel', 'barrel', 'uncommon', 'assault_rifle,smg,shotgun', -20, -3.0, -15.0, -5.0, -5.0, 5.0, -10.0, 1500, 8, 'Compact barrel. Faster ADS but reduced range.'),
('barrel_choke', 'Full Choke', 'barrel', 'epic', 'shotgun', 0, 0.0, 10.0, 20.0, 0.0, -10.0, 0.0, 4000, 20, 'Tightens shotgun pellet spread. Better accuracy at range.'),
('barrel_heavy', 'Heavy Barrel', 'barrel', 'epic', 'assault_rifle,smg', 30, 8.0, 5.0, 5.0, 10.0, -12.0, 5.0, 6000, 30, 'Heavy-walled barrel. Better damage and stability at cost of handling.')
ON CONFLICT (id) DO NOTHING;

-- ═════════════════════════════════════════════════════════════════════
-- SEED: UNDERBARREL ATTACHMENTS (6)
-- ═════════════════════════════════════════════════════════════════════

INSERT INTO attachment_defs (id, name, slot, rarity, compatible_types, ads_speed_ms, sprint_to_fire_ms, accuracy_pct, stability_pct, recoil_pct, movement_speed_pct, base_price, min_level, description) VALUES
('underbarrel_foregrip', 'Foregrip', 'underbarrel', 'common', 'assault_rifle,smg', 0, 0, 5.0, 8.0, -10.0, 0.0, 400, 1, 'Vertical foregrip. Improves hip-fire accuracy and recoil control.'),
('underbarrel_angled', 'Angled Grip', 'underbarrel', 'uncommon', 'assault_rifle,smg', 0, -10, 3.0, 5.0, -8.0, 0.0, 800, 5, 'Angled foregrip. Faster sprint-to-fire transition.'),
('underbarrel_ranger', 'Ranger Grip', 'underbarrel', 'rare', 'assault_rifle', 10, 0, 8.0, 12.0, -12.0, -2.0, 2500, 15, 'Full-length grip. Maximum stability at cost of mobility.'),
('underbarrel_merc', 'Merc Foregrip', 'underbarrel', 'epic', 'smg,shotgun', -5, 0, 10.0, 15.0, -15.0, -1.0, 5000, 25, 'Heavy foregrip for SMGs and shotguns. Superior recoil control.'),
('underbarrel_bipod', 'Bipod', 'underbarrel', 'epic', 'sniper,assault_rifle', 50, 20, 20.0, 25.0, -20.0, -5.0, 4000, 20, 'Deployable bipod. Massive stability when prone or on cover.'),
('underbarrel_laser', 'Tactical Laser', 'underbarrel', 'legendary', 'any', -15, -8, 15.0, 5.0, -5.0, 2.0, 10000, 35, 'Visible laser. Improves hip-fire and handling but reveals position.')
ON CONFLICT (id) DO NOTHING;

-- ═════════════════════════════════════════════════════════════════════
-- SEED: MAGAZINE ATTACHMENTS (6)
-- ═════════════════════════════════════════════════════════════════════

INSERT INTO attachment_defs (id, name, slot, rarity, compatible_types, ads_speed_ms, sprint_to_fire_ms, movement_speed_pct, base_price, min_level, description) VALUES
('mag_extended', 'Extended Mag', 'magazine', 'common', 'any', 0, 0, -2.0, 500, 3, 'Extended magazine. More ammo per reload.'),
('mag_fast', 'Fast Mag', 'magazine', 'uncommon', 'any', -10, -5, 0.0, 800, 5, 'Quick-change magazine. Faster reload speed.'),
('mag_extended_fast', 'Extended Fast Mag', 'magazine', 'rare', 'any', 5, 0, -3.0, 2500, 12, 'Extended + faster reload. Best of both worlds.'),
('mag_drum', 'Drum Magazine', 'magazine', 'epic', 'assault_rifle,smg', 25, 10, -5.0, 6000, 28, 'High-capacity drum. Massive ammo pool, slower handling.'),
('mag_belt', 'Belt Feed', 'magazine', 'epic', 'assault_rifle', 35, 15, -8.0, 8000, 32, 'Belt-fed conversion. Continuous fire capability.'),
('mag_quick', 'Quickdraw Mag', 'magazine', 'legendary', 'any', -15, -10, 0.0, 12000, 40, 'Ultra-fast mag changes. Best handling in class.')
ON CONFLICT (id) DO NOTHING;

-- ═════════════════════════════════════════════════════════════════════
-- SEED: PERK ATTACHMENTS (6)
-- ═════════════════════════════════════════════════════════════════════

INSERT INTO attachment_defs (id, name, slot, rarity, compatible_types, ads_speed_ms, sprint_to_fire_ms, range_pct, accuracy_pct, movement_speed_pct, base_price, min_level, description) VALUES
('perk_sleight', 'Sleight of Hand', 'perk', 'uncommon', 'any', -20, -10, 0.0, 0.0, 0.0, 1000, 8, 'Faster reload and weapon switch.'),
('perk_focus', 'Tunnel Focus', 'perk', 'rare', 'sniper', -30, 0, 5.0, 10.0, 0.0, 3000, 18, 'Reduced flinch and increased hold breath time.'),
('perk_fmj', 'FMJ Rounds', 'perk', 'rare', 'any', 0, 0, 0.0, 0.0, 0.0, 2500, 15, 'Full metal jacket. Increased bullet penetration through cover.'),
('perk_lightweight', 'Lightweight', 'perk', 'epic', 'smg,pistol', -25, -15, 0.0, 0.0, 5.0, 5000, 22, 'Reduced weapon weight. Faster movement and ADS.'),
('perk_stabilizer', 'Stabilizer', 'perk', 'epic', 'assault_rifle', 0, 0, 5.0, 10.0, 0.0, 6000, 28, 'Integrated stabilizer. Reduced weapon sway and idle bounce.'),
('perk_frangible', 'Frangibile Rounds', 'perk', 'legendary', 'smg,shotgun,assault_rifle', 0, 0, 0.0, 0.0, 0.0, 14000, 45, 'Frangible ammunition. Increased damage to legs and reduced ricochet.')
ON CONFLICT (id) DO NOTHING;

-- ═════════════════════════════════════════════════════════════════════
-- SEED: AMMUNITION ATTACHMENTS (6)
-- ═════════════════════════════════════════════════════════════════════

INSERT INTO attachment_defs (id, name, slot, rarity, compatible_types, damage_pct, range_pct, bullet_speed_pct, base_price, min_level, description) VALUES
('ammo_hollow', 'Hollow Point', 'ammunition', 'uncommon', 'pistol,smg', 15.0, -10.0, -5.0, 1200, 8, 'Expanding rounds. Higher damage, reduced range.'),
('ammo_armor', 'Armor Piercing', 'ammunition', 'rare', 'assault_rifle,sniper', 5.0, 0.0, 10.0, 3000, 15, 'Tungsten-core rounds. Penetrates armor more effectively.'),
('ammo_incendiary', 'Incendiary', 'ammunition', 'epic', 'shotgun,sniper', 10.0, 0.0, -10.0, 6000, 25, 'Incendiary tracer rounds. Burns targets over time.'),
('ammo_subsonic', 'Subsonic', 'ammunition', 'epic', 'smg,sniper', -8.0, -15.0, -25.0, 7000, 28, 'Subsonic ammunition. Completely silent with suppressor. No damage drop at close range.'),
('ammo_premium', 'Premium Match', 'ammunition', 'legendary', 'assault_rifle,sniper', 8.0, 5.0, 15.0, 14000, 38, 'Match-grade ammunition. Superior ballistics across all ranges.'),
('ammo_overpressure', 'Overpressure', 'ammunition', 'legendary', 'assault_rifle,smg', 12.0, 10.0, 20.0, 18000, 45, 'High-pressure rounds. Significant damage and velocity boost at cost of weapon wear.')
ON CONFLICT (id) DO NOTHING;
