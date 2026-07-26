-- Weapons, equipment, inventory, economy, and crafting tables.
-- Server-authoritative: client never owns item definitions, only references.

CREATE TABLE IF NOT EXISTS weapon_defs (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('assault_rifle', 'smg', 'shotgun', 'sniper', 'pistol', 'rpg', 'melee')),
    rarity TEXT NOT NULL CHECK (rarity IN ('common', 'uncommon', 'rare', 'epic', 'legendary')),
    damage INT NOT NULL CHECK (damage BETWEEN 1 AND 500),
    fire_rate INT NOT NULL CHECK (fire_rate BETWEEN 1 AND 1000),   -- rounds per minute
    mag_size INT NOT NULL CHECK (mag_size BETWEEN 1 AND 200),
    reload_ms INT NOT NULL CHECK (reload_ms BETWEEN 500 AND 10000),
    range INT NOT NULL CHECK (range BETWEEN 10 AND 1000),
    accuracy REAL NOT NULL CHECK (accuracy BETWEEN 0.0 AND 1.0),
    weight REAL NOT NULL CHECK (weight BETWEEN 0.1 AND 50.0),
    base_price INT NOT NULL DEFAULT 0 CHECK (base_price >= 0),
    min_level INT NOT NULL DEFAULT 1 CHECK (min_level BETWEEN 1 AND 100),
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS armor_defs (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    slot TEXT NOT NULL CHECK (slot IN ('helmet', 'vest', 'gloves', 'boots')),
    rarity TEXT NOT NULL CHECK (rarity IN ('common', 'uncommon', 'rare', 'epic', 'legendary')),
    defense INT NOT NULL CHECK (defense BETWEEN 1 AND 200),
    weight REAL NOT NULL CHECK (weight BETWEEN 0.1 AND 30.0),
    base_price INT NOT NULL DEFAULT 0 CHECK (base_price >= 0),
    min_level INT NOT NULL DEFAULT 1 CHECK (min_level BETWEEN 1 AND 100),
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS player_inventory (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    item_type TEXT NOT NULL CHECK (item_type IN ('weapon', 'armor', 'consumable', 'material', 'key')),
    item_id TEXT NOT NULL,
    quantity INT NOT NULL DEFAULT 1 CHECK (quantity > 0),
    equipped BOOLEAN NOT NULL DEFAULT FALSE,
    durability INT NOT NULL DEFAULT 100 CHECK (durability BETWEEN 0 AND 100),
    acquired_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(player_id, item_type, item_id)
);

CREATE TABLE IF NOT EXISTS player_equipment (
    player_id BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    weapon_slot TEXT REFERENCES weapon_defs(id),
    helmet_slot TEXT REFERENCES armor_defs(id),
    vest_slot TEXT REFERENCES armor_defs(id),
    gloves_slot TEXT REFERENCES armor_defs(id),
    boots_slot TEXT REFERENCES armor_defs(id),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS economy (
    player_id BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    credits INT NOT NULL DEFAULT 0 CHECK (credits >= 0),
    premium_currency INT NOT NULL DEFAULT 0 CHECK (premium_currency >= 0),
    total_credits_earned INT NOT NULL DEFAULT 0 CHECK (total_credits_earned >= 0),
    total_credits_spent INT NOT NULL DEFAULT 0 CHECK (total_credits_spent >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS crafting_recipes (
    id TEXT PRIMARY KEY,
    output_item_type TEXT NOT NULL,
    output_item_id TEXT NOT NULL,
    output_quantity INT NOT NULL DEFAULT 1 CHECK (output_quantity > 0),
    required_level INT NOT NULL DEFAULT 1 CHECK (required_level BETWEEN 1 AND 100),
    craft_time_ms INT NOT NULL DEFAULT 5000 CHECK (craft_time_ms > 0),
    credits_cost INT NOT NULL DEFAULT 0 CHECK (credits_cost >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS crafting_recipe_materials (
    recipe_id TEXT NOT NULL REFERENCES crafting_recipes(id) ON DELETE CASCADE,
    material_type TEXT NOT NULL,
    material_id TEXT NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (recipe_id, material_id)
);
