-- Vehicle upgrade definitions: per-level costs and stat modifiers for each vehicle type.
-- Mirrors the in-memory upgrade system in client/web/js/vehicles.js.
-- Uses ON CONFLICT DO NOTHING so it's safe to re-run.

CREATE TABLE IF NOT EXISTS vehicle_upgrade_defs (
    id          TEXT PRIMARY KEY,
    vehicle_id  TEXT NOT NULL,
    upgrade_type TEXT NOT NULL CHECK (upgrade_type IN ('engine', 'armor', 'tires')),
    max_level   INT NOT NULL DEFAULT 5 CHECK (max_level BETWEEN 1 AND 10),
    base_cost   INT NOT NULL DEFAULT 200 CHECK (base_cost >= 50),
    cost_mult   REAL NOT NULL DEFAULT 1.5,
    -- Stat modifiers per level (applied cumulatively)
    speed_pct   REAL NOT NULL DEFAULT 0,
    accel_pct   REAL NOT NULL DEFAULT 0,
    armor_bonus INT NOT NULL DEFAULT 0,
    hp_pct      REAL NOT NULL DEFAULT 0,
    handling_bonus INT NOT NULL DEFAULT 0,
    braking_bonus INT NOT NULL DEFAULT 0,
    fuel_pct    REAL NOT NULL DEFAULT 0, -- negative = more fuel consumption
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Index for looking up upgrades by vehicle
CREATE INDEX IF NOT EXISTS idx_vehicle_upgrade_vehicle
    ON vehicle_upgrade_defs (vehicle_id);

-- Player vehicle upgrade state (which upgrades have been purchased)
CREATE TABLE IF NOT EXISTS player_vehicle_upgrades (
    player_id   BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    vehicle_id  TEXT NOT NULL,
    upgrade_type TEXT NOT NULL CHECK (upgrade_type IN ('engine', 'armor', 'tires')),
    current_level INT NOT NULL DEFAULT 0 CHECK (current_level >= 0),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (player_id, vehicle_id, upgrade_type)
);

-- ═════════════════════════════════════════════════════════════════════
-- SEED DATA: Vehicle Upgrade Definitions
-- ═════════════════════════════════════════════════════════════════════

-- Sedan upgrades
INSERT INTO vehicle_upgrade_defs (id, vehicle_id, upgrade_type, max_level, base_cost, cost_mult,
    speed_pct, accel_pct, armor_bonus, hp_pct, handling_bonus, braking_bonus, fuel_pct, description)
VALUES
('sedan_engine', 'sedan_standard', 'engine', 5, 200, 1.5,
    8, 12, 0, 0, 0, 0, -3, 'Speed +8%/lvl · Accel +12%/lvl'),
('sedan_armor', 'sedan_standard', 'armor', 5, 300, 1.6,
    0, 0, 1, 20, 0, 0, 0, 'HP +20%/lvl · Armor +1/lvl'),
('sedan_tires', 'sedan_standard', 'tires', 5, 150, 1.4,
    0, 0, 0, 0, 1, 1, 0, 'Handling +1/lvl · Braking +1/lvl')
ON CONFLICT (id) DO NOTHING;

-- Sport car upgrades
INSERT INTO vehicle_upgrade_defs (id, vehicle_id, upgrade_type, max_level, base_cost, cost_mult,
    speed_pct, accel_pct, armor_bonus, hp_pct, handling_bonus, braking_bonus, fuel_pct, description)
VALUES
('sport_engine', 'sport_muscle', 'engine', 5, 350, 1.6,
    10, 15, 0, 0, 0, 0, -5, 'Speed +10%/lvl · Accel +15%/lvl'),
('sport_armor', 'sport_muscle', 'armor', 3, 400, 1.5,
    0, 0, 1, 15, 0, 0, 0, 'HP +15%/lvl · Armor +1/lvl'),
('sport_tires', 'sport_muscle', 'tires', 5, 250, 1.5,
    0, 0, 0, 0, 2, 2, 0, 'Handling +2/lvl · Braking +2/lvl')
ON CONFLICT (id) DO NOTHING;

-- Armored SUV upgrades
INSERT INTO vehicle_upgrade_defs (id, vehicle_id, upgrade_type, max_level, base_cost, cost_mult,
    speed_pct, accel_pct, armor_bonus, hp_pct, handling_bonus, braking_bonus, fuel_pct, description)
VALUES
('suv_engine', 'suv_armored', 'engine', 4, 400, 1.5,
    6, 8, 0, 0, 0, 0, -4, 'Speed +6%/lvl · Accel +8%/lvl'),
('suv_armor', 'suv_armored', 'armor', 5, 500, 1.6,
    0, 0, 2, 25, 0, 0, 0, 'HP +25%/lvl · Armor +2/lvl'),
('suv_tires', 'suv_armored', 'tires', 3, 300, 1.4,
    0, 0, 0, 0, 1, 1, 0, 'Handling +1/lvl · Braking +1/lvl')
ON CONFLICT (id) DO NOTHING;

-- Military Jeep upgrades
INSERT INTO vehicle_upgrade_defs (id, vehicle_id, upgrade_type, max_level, base_cost, cost_mult,
    speed_pct, accel_pct, armor_bonus, hp_pct, handling_bonus, braking_bonus, fuel_pct, description)
VALUES
('jeep_engine', 'jeep_military', 'engine', 4, 350, 1.5,
    7, 10, 0, 0, 0, 0, -3, 'Speed +7%/lvl · Accel +10%/lvl'),
('jeep_armor', 'jeep_military', 'armor', 5, 450, 1.6,
    0, 0, 2, 20, 0, 0, 0, 'HP +20%/lvl · Armor +2/lvl'),
('jeep_tires', 'jeep_military', 'tires', 4, 250, 1.4,
    0, 0, 0, 0, 1, 2, 0, 'Handling +1/lvl · Braking +2/lvl')
ON CONFLICT (id) DO NOTHING;

-- Truck upgrades
INSERT INTO vehicle_upgrade_defs (id, vehicle_id, upgrade_type, max_level, base_cost, cost_mult,
    speed_pct, accel_pct, armor_bonus, hp_pct, handling_bonus, braking_bonus, fuel_pct, description)
VALUES
('truck_engine', 'truck_civilian', 'engine', 3, 500, 1.5,
    5, 7, 0, 0, 0, 0, -6, 'Speed +5%/lvl · Accel +7%/lvl'),
('truck_armor', 'truck_civilian', 'armor', 5, 600, 1.6,
    0, 0, 2, 30, 0, 0, 0, 'HP +30%/lvl · Armor +2/lvl'),
('truck_tires', 'truck_civilian', 'tires', 3, 200, 1.4,
    0, 0, 0, 0, 1, 1, 0, 'Handling +1/lvl · Braking +1/lvl')
ON CONFLICT (id) DO NOTHING;

-- Helicopter upgrades
INSERT INTO vehicle_upgrade_defs (id, vehicle_id, upgrade_type, max_level, base_cost, cost_mult,
    speed_pct, accel_pct, armor_bonus, hp_pct, handling_bonus, braking_bonus, fuel_pct, description)
VALUES
('heli_engine', 'helicopter_civ', 'engine', 5, 600, 1.6,
    12, 15, 0, 0, 0, 0, -4, 'Speed +12%/lvl · Accel +15%/lvl'),
('heli_armor', 'helicopter_civ', 'armor', 3, 500, 1.5,
    0, 0, 1, 15, 0, 0, 0, 'HP +15%/lvl · Armor +1/lvl'),
('heli_tires', 'helicopter_civ', 'tires', 2, 400, 1.4,
    0, 0, 0, 0, 1, 1, 0, 'Handling +1/lvl · Braking +1/lvl')
ON CONFLICT (id) DO NOTHING;

-- Attack Helicopter upgrades
INSERT INTO vehicle_upgrade_defs (id, vehicle_id, upgrade_type, max_level, base_cost, cost_mult,
    speed_pct, accel_pct, armor_bonus, hp_pct, handling_bonus, braking_bonus, fuel_pct, description)
VALUES
('attackheli_engine', 'helicopter_attack', 'engine', 5, 800, 1.7,
    10, 12, 0, 0, 0, 0, -5, 'Speed +10%/lvl · Accel +12%/lvl'),
('attackheli_armor', 'helicopter_attack', 'armor', 4, 700, 1.6,
    0, 0, 2, 20, 0, 0, 0, 'HP +20%/lvl · Armor +2/lvl'),
('attackheli_tires', 'helicopter_attack', 'tires', 2, 500, 1.5,
    0, 0, 0, 0, 1, 1, 0, 'Handling +1/lvl · Braking +1/lvl')
ON CONFLICT (id) DO NOTHING;

-- Tank upgrades
INSERT INTO vehicle_upgrade_defs (id, vehicle_id, upgrade_type, max_level, base_cost, cost_mult,
    speed_pct, accel_pct, armor_bonus, hp_pct, handling_bonus, braking_bonus, fuel_pct, description)
VALUES
('tank_engine', 'tank_military', 'engine', 3, 1000, 1.6,
    5, 6, 0, 0, 0, 0, -8, 'Speed +5%/lvl · Accel +6%/lvl'),
('tank_armor', 'tank_military', 'armor', 5, 1200, 1.7,
    0, 0, 3, 30, 0, 0, 0, 'HP +30%/lvl · Armor +3/lvl'),
('tank_tires', 'tank_military', 'tires', 2, 600, 1.5,
    0, 0, 0, 0, 1, 1, 0, 'Handling +1/lvl · Braking +1/lvl')
ON CONFLICT (id) DO NOTHING;

-- Motorcycle upgrades
INSERT INTO vehicle_upgrade_defs (id, vehicle_id, upgrade_type, max_level, base_cost, cost_mult,
    speed_pct, accel_pct, armor_bonus, hp_pct, handling_bonus, braking_bonus, fuel_pct, description)
VALUES
('bike_engine', 'motorcycle_sport', 'engine', 5, 300, 1.6,
    15, 18, 0, 0, 0, 0, -4, 'Speed +15%/lvl · Accel +18%/lvl'),
('bike_armor', 'motorcycle_sport', 'armor', 2, 250, 1.5,
    0, 0, 1, 10, 0, 0, 0, 'HP +10%/lvl · Armor +1/lvl'),
('bike_tires', 'motorcycle_sport', 'tires', 5, 200, 1.4,
    0, 0, 0, 0, 2, 2, 0, 'Handling +2/lvl · Braking +2/lvl')
ON CONFLICT (id) DO NOTHING;
