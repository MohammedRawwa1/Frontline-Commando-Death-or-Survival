// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — OPEN WORLD MAP SYSTEM
// ═════════════════════════════════════════════════════════════════════
// GTA V-style open world:
//   — 8 districts with unique themes, density, and threat levels
//   — Dynamic events (random encounters, crimes, police chases)
//   — NPC schedules (day/night cycles, activity patterns)
//   — POI system (safe houses, shops, mission start points, garages)
//   — Fog of war (discovered vs unexplored areas)
//   — World streaming (load/unload sectors based on distance)
// ═════════════════════════════════════════════════════════════════════

import { spriteGen } from "./sprite-gen.js";

export const DISTRICT = {
  DOWNTOWN:     'downtown',
  INDUSTRIAL:   'industrial',
  DOCKS:        'docks',
  SUBURBAN:     'suburban',
  MILITARY:     'military',
  FOREST:       'forest',
  HIGHLANDS:    'highlands',
  AIRPORT:      'airport',
};

// ─── District Definitions ─────────────────────────────────────────

const DISTRICT_DEFS = {
  [DISTRICT.DOWNTOWN]: {
    name: 'Downtown Core',       label: '⚠️ HIGH ACTIVITY',
    threatLevel: 3, density: 'high',  color: '#445566',
    bgColor: '#2a3038', icon: '🏙️',
    description: 'Dense urban zone — skyscrapers, alleys, subway',
    events: ['bank_robbery', 'gang_shootout', 'hostage_situation', 'car_chase'],
    npcActivity: 'busy', trafficDensity: 0.8, policePresence: 0.6,
    buildings: 40, poiTypes: ['shop', 'safe_house', 'mission'],
  },
  [DISTRICT.INDUSTRIAL]: {
    name: 'Industrial Zone',     label: '⚙️ FACTORY DISTRICT',
    threatLevel: 2, density: 'medium', color: '#665544',
    bgColor: '#3a3530', icon: '🏭',
    description: 'Warehouses, factories, shipping yards',
    events: ['warehouse_raid', 'convoy_intercept', 'smuggler_den'],
    npcActivity: 'moderate', trafficDensity: 0.4, policePresence: 0.3,
    buildings: 25, poiTypes: ['garage', 'black_market', 'mission'],
  },
  [DISTRICT.DOCKS]: {
    name: 'Docks & Harbor',      label: '🚢 WATERFRONT',
    threatLevel: 3, density: 'medium', color: '#446688',
    bgColor: '#2a3848', icon: '⚓',
    description: 'Container terminals, shipyard, fishing piers',
    events: ['container_raid', 'boat_chase', 'underwater_cache'],
    npcActivity: 'moderate', trafficDensity: 0.3, policePresence: 0.4,
    buildings: 15, poiTypes: ['black_market', 'safe_house', 'mission'],
  },
  [DISTRICT.SUBURBAN]: {
    name: 'Suburban Hills',      label: '🏡 RESIDENTIAL',
    threatLevel: 1, density: 'low', color: '#668855',
    bgColor: '#304030', icon: '🏘️',
    description: 'Residential neighborhoods, parks, schools',
    events: ['house_robbery', 'car_theft', 'neighbor_dispute'],
    npcActivity: 'calm', trafficDensity: 0.5, policePresence: 0.2,
    buildings: 60, poiTypes: ['safe_house', 'shop'],
  },
  [DISTRICT.MILITARY]: {
    name: 'Military Compound',   label: '🔴 RESTRICTED',
    threatLevel: 5, density: 'low', color: '#554444',
    bgColor: '#382a2a', icon: '🎖️',
    description: 'Fortified military base — extreme security',
    events: ['base_infiltration', 'armory_heist', 'general_assassination'],
    npcActivity: 'restricted', trafficDensity: 0.1, policePresence: 1.0,
    buildings: 30, poiTypes: ['mission', 'black_market', 'garage'],
    restricted: true,
  },
  [DISTRICT.FOREST]: {
    name: 'Pine Forest',         label: '🌲 WILDERNESS',
    threatLevel: 2, density: 'sparse', color: '#446644',
    bgColor: '#283828', icon: '🌲',
    description: 'Dense forest, logging roads, hidden cabins',
    events: ['poacher_camp', 'drug_lab', 'survival_crash_site'],
    npcActivity: 'sparse', trafficDensity: 0.05, policePresence: 0.1,
    buildings: 5, poiTypes: ['hidden_cache', 'mission'],
  },
  [DISTRICT.HIGHLANDS]: {
    name: 'Highlands',           label: '⛰️ MOUNTAIN',
    threatLevel: 3, density: 'sparse', color: '#667788',
    bgColor: '#353a40', icon: '⛰️',
    description: 'Mountain terrain, observatory, remote facility',
    events: ['satellite_dish_raid', 'mountain_shootout', 'extraction_point'],
    npcActivity: 'sparse', trafficDensity: 0.02, policePresence: 0.2,
    buildings: 8, poiTypes: ['mission', 'hidden_cache'],
  },
  [DISTRICT.AIRPORT]: {
    name: 'International Airport', label: '✈️ AIRPORT',
    threatLevel: 4, density: 'medium', color: '#556677',
    bgColor: '#303840', icon: '✈️',
    description: 'Airport terminals, runways, cargo hangars',
    events: ['plane_heist', 'runway_chase', 'cargo_raid'],
    npcActivity: 'busy', trafficDensity: 0.6, policePresence: 0.8,
    buildings: 20, poiTypes: ['garage', 'mission', 'black_market'],
    restricted: true,
  },
};

// ─── World Sector ──────────────────────────────────────────────────

export class WorldSector {
  constructor(id, x, y, width, height, districtId, gridX, gridY) {
    this.id = id;
    this.x = x;
    this.y = y;
    this.width = width;
    this.height = height;
    this.districtId = districtId;
    this.gridX = gridX;
    this.gridY = gridY;
    this.loaded = false;
    this.discovered = false;
    this.entities = [];       // NPCs, vehicles, objects in this sector
    this.buildings = [];      // building footprints
    this.roads = [];          // road segments
    this.terrain = null;      // terrain height data
    this.lastActivity = performance.now();
    this.activity = 'idle';   // idle, active, event, restricted
  }
}

// ─── Dynamic Event ─────────────────────────────────────────────────

class DynamicEvent {
  constructor(type, sector, duration = 60000) {
    this.id = `event_${Date.now()}_${Math.random().toString(36).slice(2,6)}`;
    this.type = type;
    this.sector = sector;
    this.startTime = performance.now();
    this.duration = duration;
    this.active = true;
    this.resolved = false;
    this.reward = this._calculateReward(type);

    // Event-specific state
    this.phase = 'intro';
    this.participants = [];
    this.progress = 0;
    this.dialogue = null;
  }

  _calculateReward(type) {
    const rewards = {
      bank_robbery:       { war_cn: 2500, war_$$: 50, xp: 500 },
      gang_shootout:      { war_cn: 800, xp: 200 },
      hostage_situation:  { war_cn: 1200, war_$$: 20, xp: 300 },
      car_chase:          { war_cn: 400, xp: 100 },
      warehouse_raid:     { war_cn: 1500, war_$$: 30, xp: 350 },
      convoy_intercept:   { war_cn: 2000, war_$$: 40, xp: 400 },
      container_raid:     { war_cn: 1000, xp: 250 },
      boat_chase:         { war_cn: 600, xp: 150 },
      house_robbery:      { war_cn: 300, xp: 75 },
      car_theft:          { war_cn: 200, xp: 50 },
      base_infiltration:  { war_cn: 5000, war_$$: 100, xp: 1000 },
      armory_heist:       { war_cn: 4000, war_$$: 80, xp: 800 },
      plane_heist:        { war_cn: 6000, war_$$: 150, xp: 1200 },
      drug_lab:           { war_cn: 1500, war_$$: 50, xp: 400 },
      poacher_camp:       { war_cn: 500, xp: 150 },
      satellite_dish_raid:{ war_cn: 3000, war_$$: 60, xp: 600 },
      extraction_point:   { war_cn: 1000, xp: 300 },
      smuggler_den:       { war_cn: 2000, war_$$: 40, xp: 500 },
    };
    return rewards[type] || { war_cn: 200, xp: 50 };
  }
}

// ─── World Manager ─────────────────────────────────────────────────

export class WorldManager {
  constructor(game) {
    this.game = game;
    this.sectors = new Map();
    this.loadedSectors = new Set();
    this.districts = new Map();
    this.poiList = [];            // Points of Interest
    this.events = [];             // Active dynamic events
    this.npcs = [];               // NPC entities in loaded sectors
    this.vehicles = [];

    // World config
    this.worldWidth = 12000;      // total world dimensions
    this.worldHeight = 12000;
    this.sectorSize = 600;        // each sector is 600x600 units
    this.gridCols = Math.ceil(this.worldWidth / this.sectorSize);
    this.gridRows = Math.ceil(this.worldHeight / this.sectorSize);
    this.loadRadius = 3;          // sectors to load around player

    // Flow state
    this.timeOfDay = 12;          // 0-24 hour cycle
    this.daySpeed = 0.5;          // hours per real second
    this.weather = 'clear';       // clear, cloudy, rain, storm, fog
    this.weatherTimer = 0;

    // Fog of war
    this.discoveredSectors = new Set();

    // Event spawning
    this.eventTimer = 0;
    this.eventInterval = 30000;   // ms between event checks
    this.maxEvents = 5;

    // District map for quick lookup
    this._initDistricts();
    this._initSectors();
    this._initPOIs();
    this._spawnInitialNPCs();
    this._spawnInitialVehicles();
  }

  // ─── Initialize Districts ────────────────────────────────────────

  _initDistricts() {
    // Define district boundaries (x, y, w, h) within 12000x12000 world
    const districtAreas = {
      [DISTRICT.DOWNTOWN]:    { x: 4000, y: 3000, w: 2500, h: 2500 },
      [DISTRICT.INDUSTRIAL]:  { x: 1000, y: 1000, w: 2500, h: 2000 },
      [DISTRICT.DOCKS]:       { x: 8000, y: 7000, w: 2500, h: 2500 },
      [DISTRICT.SUBURBAN]:    { x: 3000, y: 6000, w: 3000, h: 2500 },
      [DISTRICT.MILITARY]:    { x: 6000, y: 1000, w: 2000, h: 2000 },
      [DISTRICT.FOREST]:      { x: 500,  y: 4500, w: 2500, h: 2500 },
      [DISTRICT.HIGHLANDS]:   { x: 7500, y: 3000, w: 2000, h: 2500 },
      [DISTRICT.AIRPORT]:     { x: 8500, y: 500,  w: 2500, h: 2000 },
    };

    for (const [id, area] of Object.entries(districtAreas)) {
      this.districts.set(id, {
        id,
        def: DISTRICT_DEFS[id],
        area,
        buildings: this._generateBuildings(id, area),
        roads: this._generateRoads(area),
      });
    }
  }

  // ─── Initialize Sectors ─────────────────────────────────────────

  _initSectors() {
    for (let gx = 0; gx < this.gridCols; gx++) {
      for (let gy = 0; gy < this.gridRows; gy++) {
        const x = gx * this.sectorSize;
        const y = gy * this.sectorSize;

        // Find which district this sector belongs to
        let districtId = null;
        for (const [did, district] of this.districts) {
          const a = district.area;
          if (x >= a.x && x < a.x + a.w && y >= a.y && y < a.y + a.h) {
            districtId = did;
            break;
          }
        }

        const sector = new WorldSector(
          `sector_${gx}_${gy}`, x, y,
          this.sectorSize, this.sectorSize,
          districtId || 'wilderness', gx, gy
        );

        // Generate sector content
        this._populateSector(sector);

        this.sectors.set(sector.id, sector);
      }
    }
  }

  // ─── Populate Sector ─────────────────────────────────────────────

  _populateSector(sector) {
    const district = this.districts.get(sector.districtId);
    const def = DISTRICT_DEFS[sector.districtId];
    if (!def) return;

    // Terrain type
    sector.terrain = {
      type: district?.id === DISTRICT.FOREST ? 'forest' :
            district?.id === DISTRICT.HIGHLANDS ? 'mountain' :
            district?.id === DISTRICT.DOCKS ? 'waterfront' :
            'urban',
      height: Math.random() * 20,
    };

    // Buildings from district
    if (district) {
      for (const b of district.buildings) {
        if (b.x >= sector.x && b.x < sector.x + sector.width &&
            b.y >= sector.y && b.y < sector.y + sector.height) {
          sector.buildings.push(b);
        }
      }
    }
  }

  // ─── Generate Buildings ─────────────────────────────────────────

  _generateBuildings(districtId, area) {
    const def = DISTRICT_DEFS[districtId];
    if (!def) return [];

    const count = def.buildings || 10;
    const buildings = [];
    for (let i = 0; i < count; i++) {
      const w = 30 + Math.random() * 60;
      const h = 30 + Math.random() * 60;
      buildings.push({
        id: `bldg_${districtId}_${i}`,
        x: area.x + Math.random() * (area.w - w - 20) + 10,
        y: area.y + Math.random() * (area.h - h - 20) + 10,
        w, h,
        height: 1 + Math.floor(Math.random() * 5), // stories
        type: this._randomBuildingType(districtId),
        color: this._randomBuildingColor(districtId),
        enterable: false,
      });
    }
    return buildings;
  }

  _randomBuildingType(districtId) {
    const types = {
      [DISTRICT.DOWNTOWN]: ['office', 'apartment', 'retail', 'hotel', 'bank'],
      [DISTRICT.INDUSTRIAL]: ['warehouse', 'factory', 'garage', 'depot'],
      [DISTRICT.SUBURBAN]: ['house', 'school', 'church', 'store', 'park'],
      [DISTRICT.MILITARY]: ['barracks', 'hangar', 'bunker', 'armory', 'command'],
      [DISTRICT.DOCKS]: ['warehouse', 'terminal', 'office', 'crane'],
      [DISTRICT.FOREST]: ['cabin', 'shed', 'lookout', 'bunker'],
      [DISTRICT.HIGHLANDS]: ['observatory', 'facility', 'cabin', 'antenna'],
      [DISTRICT.AIRPORT]: ['terminal', 'hangar', 'control_tower', 'cargo'],
    };
    const list = types[districtId] || ['building'];
    return list[Math.floor(Math.random() * list.length)];
  }

  _randomBuildingColor(districtId) {
    const palettes = {
      [DISTRICT.DOWNTOWN]: ['#445566', '#556677', '#667788', '#3a4a5a'],
      [DISTRICT.INDUSTRIAL]: ['#665544', '#554433', '#776655', '#887766'],
      [DISTRICT.SUBURBAN]: ['#778866', '#889977', '#667755', '#99aa88'],
      [DISTRICT.MILITARY]: ['#445544', '#556655', '#334433', '#445533'],
      [DISTRICT.DOCKS]: ['#446688', '#557799', '#335577', '#668899'],
      [DISTRICT.FOREST]: ['#446644', '#557755', '#335533', '#668855'],
      [DISTRICT.HIGHLANDS]: ['#667788', '#778899', '#556677', '#8899aa'],
      [DISTRICT.AIRPORT]: ['#556677', '#667788', '#445566', '#778899'],
    };
    const list = palettes[districtId] || ['#667788'];
    return list[Math.floor(Math.random() * list.length)];
  }

  // ─── Generate Roads ──────────────────────────────────────────────

  _generateRoads(area) {
    const roads = [];
    // Grid-based roads
    const spacing = 200;
    for (let x = area.x + spacing; x < area.x + area.w; x += spacing) {
      roads.push({ x1: x, y1: area.y, x2: x, y2: area.y + area.h, width: 16 });
    }
    for (let y = area.y + spacing; y < area.y + area.h; y += spacing) {
      roads.push({ x1: area.x, y1: y, x2: area.x + area.w, y2: y, width: 16 });
    }
    return roads;
  }

  // ─── Initialize POIs ─────────────────────────────────────────────

  _initPOIs() {
    let poiId = 0;
    for (const [districtId, district] of this.districts) {
      const def = DISTRICT_DEFS[districtId];
      const a = district.area;
      const poiTypes = def.poiTypes || ['shop'];

      for (const type of poiTypes) {
        const px = a.x + 50 + Math.random() * (a.w - 100);
        const py = a.y + 50 + Math.random() * (a.h - 100);
        this.poiList.push({
          id: `poi_${poiId++}`,
          type,
          x: px,
          y: py,
          districtId,
          discovered: false,
          label: this._poiLabel(type, districtId),
          icon: this._poiIcon(type),
        });
      }

      // Spawn gas stations — 1-2 per district on roads
      for (let gs = 0; gs < 1 + Math.floor(Math.random() * 2); gs++) {
        const gx = a.x + 100 + Math.random() * (a.w - 200);
        const gy = a.y + 100 + Math.random() * (a.h - 200);
        this.poiList.push({
          id: `poi_gas_${poiId++}`,
          type: 'gas_station',
          x: gx,
          y: gy,
          districtId,
          discovered: true,  // auto-discovered so players can find/refuel
          label: '⛽ Gas Station',
          icon: '⛽',
          refuelRadius: 40,  // proximity radius for auto-refuel
          refuelCost: 20,    // war_cn per refuel
        });
      }
    }
  }

  _poiLabel(type, districtId) {
    const labels = {
      safe_house:    'Safe House',
      shop:          'Supply Store',
      garage:        'Vehicle Garage',
      gas_station:   '⛽ Gas Station',
      black_market:  '⚠️ Black Market',
      mission:       '📍 Mission',
      hidden_cache:  '❓ Hidden Cache',
    };
    return labels[type] || 'Unknown';
  }

  _poiIcon(type) {
    const icons = {
      safe_house:    '🏠',
      shop:          '🛒',
      garage:        '🔧',
      gas_station:   '⛽',
      black_market:  '💀',
      mission:       '🎯',
      hidden_cache:  '🔍',
    };
    return icons[type] || '📍';
  }

  // ─── Spawn Initial Vehicles ─────────────────────────────────────
  // Scatters drivable vehicles across all 8 districts dynamically.
  // Each district gets 2-5 vehicles based on density.

  _spawnInitialVehicles() {
    const vm = this.game?.vehicleManager;
    if (!vm) return;

    for (const [, district] of this.districts) {
      const a = district.area;
      const def = DISTRICT_DEFS[district.id];
      const density = def?.trafficDensity || 0.3;
      const vehicleCount = Math.floor(1 + density * 4); // 1-5 per district

      // District-appropriate vehicle types
      let vehicleTypes = ['sedan_standard'];
      switch (district.id) {
        case DISTRICT.DOWNTOWN:
          vehicleTypes = ['sedan_standard', 'sport_muscle', 'suv_armored', 'motorcycle_sport'];
          break;
        case DISTRICT.INDUSTRIAL:
          vehicleTypes = ['truck_civilian', 'sedan_standard', 'jeep_military'];
          break;
        case DISTRICT.DOCKS:
          vehicleTypes = ['truck_civilian', 'sedan_standard', 'suv_armored'];
          break;
        case DISTRICT.SUBURBAN:
          vehicleTypes = ['sedan_standard', 'suv_armored', 'motorcycle_sport'];
          break;
        case DISTRICT.MILITARY:
          vehicleTypes = ['jeep_military', 'tank_military', 'helicopter_attack', 'truck_civilian'];
          break;
        case DISTRICT.FOREST:
          vehicleTypes = ['jeep_military', 'truck_civilian'];
          break;
        case DISTRICT.HIGHLANDS:
          vehicleTypes = ['jeep_military', 'helicopter_civ'];
          break;
        case DISTRICT.AIRPORT:
          vehicleTypes = ['suv_armored', 'truck_civilian', 'helicopter_civ', 'sedan_standard'];
          break;
      }

      for (let i = 0; i < vehicleCount; i++) {
        const vtype = vehicleTypes[Math.floor(Math.random() * vehicleTypes.length)];
        const vx = a.x + 50 + Math.random() * (a.w - 100);
        const vy = a.y + 50 + Math.random() * (a.h - 100);
        vm.spawn(vtype, vx, vy);
      }
    }
  }    // ─── Spawn Initial NPCs ──────────────────────────────────────────

  _spawnInitialNPCs() {
    for (const [, district] of this.districts) {
      const a = district.area;
      const npcCount = Math.floor(Math.random() * 5) + 3;
      for (let i = 0; i < npcCount; i++) {
        this.npcs.push({
          id: `npc_${Date.now()}_${i}`,
          x: a.x + Math.random() * a.w,
          y: a.y + Math.random() * a.h,
          type: 'civilian',
          state: 'wandering',
          speed: 0.5 + Math.random() * 1.5,
          schedule: 'day',  // day, night, always
          dialogue: ['"Nice weather today."', '"Did you hear those sirens?"', '"Stay safe out there."'],
        });
      }
    }

    // ─── Spawn NPC Traffic ───────────────────────────────────────────
    // Civillian vehicles that drive along district roads with basic AI.

    this._spawnTraffic();
  }

  // ─── NPC Traffic System ───────────────────────────────────────────
  // Spawns civilian vehicles that patrol roads with simple waypoint AI.

  _spawnTraffic() {
    for (const [districtId, district] of this.districts) {
      const def = DISTRICT_DEFS[districtId];
      const density = def?.trafficDensity || 0.3;
      const vehicleCount = Math.floor(density * 3); // 1-3 per district

      for (let i = 0; i < vehicleCount; i++) {
        if (!district.roads || district.roads.length === 0) continue;

        // Pick a random road segment
        const road = district.roads[Math.floor(Math.random() * district.roads.length)];
        if (!road) continue;

        // Place traffic vehicle on the road
        const tx = road.x1 + (road.x2 - road.x1) * Math.random();
        const ty = road.y1 + (road.y2 - road.y1) * Math.random();

        // Compute road direction angle from the road segment
        const dx = road.x2 - road.x1;
        const dy = road.y2 - road.y1;
        const angle = Math.atan2(dx, -dy); // convert to screen angle

        this.vehicles.push({
          id: `traffic_${districtId}_${i}`,
          x: tx, y: ty,
          rotation: angle,
          speed: 1 + Math.random() * 2,     // slow cruising speed
          baseSpeed: 1 + Math.random() * 2,
          maxSpeed: 3 + Math.random() * 4,
          acceleration: 0.05,
          districtId,
          road: road,
          roadT: Math.random(),             // progress along road 0-1
          direction: 1,                     // 1 = forward, -1 = reverse
          stopped: false,
          stopTimer: 0,
          stopDuration: 2000 + Math.random() * 5000,
          color: this._randomTrafficColor(),
          icon: this._randomTrafficIcon(),
          width: 16, height: 10,
          // Fuel system for NPC traffic
          fuel: 50 + Math.random() * 50,     // 50-100 starting fuel
          fuelCapacity: 100,
          fuelConsumption: 0.1 + Math.random() * 0.3,
          _outOfFuel: false,
        });
      }
    }
  }

  _randomTrafficColor() {
    const colors = ['#445566', '#556677', '#667788', '#556644', '#665544', '#774433', '#336677', '#883355'];
    return colors[Math.floor(Math.random() * colors.length)];
  }

  _randomTrafficIcon() {
    const icons = ['🚗', '🚙', '🚛', '🏎️'];
    return icons[Math.floor(Math.random() * icons.length)];
  }

  // ─── Stream Sectors (Load Around Player) ─────────────────────────

  updateStreaming(playerX, playerY) {
    const centerGX = Math.floor(playerX / this.sectorSize);
    const centerGY = Math.floor(playerY / this.sectorSize);

    const needed = new Set();

    for (let dx = -this.loadRadius; dx <= this.loadRadius; dx++) {
      for (let dy = -this.loadRadius; dy <= this.loadRadius; dy++) {
        const gx = centerGX + dx;
        const gy = centerGY + dy;
        if (gx < 0 || gx >= this.gridCols || gy < 0 || gy >= this.gridRows) continue;
        const id = `sector_${gx}_${gy}`;
        const sector = this.sectors.get(id);
        if (sector) {
          needed.add(id);
          sector.loaded = true;
        }
      }
    }

    // Unload far sectors
    for (const id of this.loadedSectors) {
      if (!needed.has(id)) {
        const sector = this.sectors.get(id);
        if (sector) {
          sector.loaded = false;
          sector.entities = [];
        }
      }
    }

    this.loadedSectors = needed;

    // Discover sectors
    for (const id of needed) {
      if (!this.discoveredSectors.has(id)) {
        this.discoveredSectors.add(id);
        const sector = this.sectors.get(id);
        if (sector) sector.discovered = true;
      }
    }
  }

  // ─── Time of Day ─────────────────────────────────────────────────

  updateTime(dt) {
    this.timeOfDay += this.daySpeed * dt * 0.001;
    if (this.timeOfDay >= 24) this.timeOfDay -= 24;

    // Weather transitions
    this.weatherTimer += dt;
    if (this.weatherTimer > 120000) { // change weather every 2 min
      this.weatherTimer = 0;
      const weathers = ['clear', 'cloudy', 'clear', 'clear', 'rain', 'cloudy', 'storm', 'fog'];
      this.weather = weathers[Math.floor(Math.random() * weathers.length)];
    }
  }

  // ─── Dynamic Events ──────────────────────────────────────────────

  spawnDynamicEvent(sector) {
    const district = this.districts.get(sector.districtId);
    const def = DISTRICT_DEFS[sector.districtId];
    if (!district || !def || def.events.length === 0) return null;

    const eventType = def.events[Math.floor(Math.random() * def.events.length)];
    const event = new DynamicEvent(eventType, sector);

    // Position near a building in the sector
    if (sector.buildings.length > 0) {
      const b = sector.buildings[Math.floor(Math.random() * sector.buildings.length)];
      event.x = b.x + b.w / 2;
      event.y = b.y + b.h / 2;
    } else {
      event.x = sector.x + sector.width / 2;
      event.y = sector.y + sector.height / 2;
    }

    this.events.push(event);
    return event;
  }

  checkDynamicEvents(playerX, playerY) {
    // Remove resolved events
    this.events = this.events.filter(e => e.active && !e.resolved);

    const now = performance.now();

    // Check sectors for new events
    for (const id of this.loadedSectors) {
      const sector = this.sectors.get(id);
      if (!sector) continue;

      const def = DISTRICT_DEFS[sector.districtId];
      if (!def || !def.events) continue;

      // Don't spawn if already has event
      const hasEvent = this.events.some(e => e.sector === sector);
      if (hasEvent) continue;

      // Distance check — events near player
      const cx = sector.x + sector.width / 2;
      const cy = sector.y + sector.height / 2;
      const dist = Math.sqrt((cx - playerX) ** 2 + (cy - playerY) ** 2);

      if (dist < 500 && dist > 100 && this.events.length < this.maxEvents) {
        if (now - this.eventTimer > this.eventInterval) {
          const event = this.spawnDynamicEvent(sector);
          if (event) {
            this.eventTimer = now;
            // Notify player
            if (this.game.contextualChat) {
              this.game.contextualChat.addSystemMessage(
                `📡 NEW EVENT: ${event.type.replace(/_/g, ' ').toUpperCase()} in ${def.name}`
              );
            }
          }
        }
      }
    }

    // Clean up old events past duration
    for (const event of this.events) {
      if (now - event.startTime > event.duration) {
        event.active = false;
        event.resolved = true;
      }
    }
  }

  // ─── Update (Main Loop) ─────────────────────────────────────────

  update(dt, playerX, playerY) {
    this.updateTime(dt);
    this.updateStreaming(playerX, playerY);
    this.checkDynamicEvents(playerX, playerY);

    // ── Update NPC traffic vehicles ──
    this._updateTraffic(dt);

    // Update NPCs in loaded sectors
    for (const npc of this.npcs) {
      // Simple wandering
      if (npc.state === 'wandering') {
        npc.x += (Math.random() - 0.5) * npc.speed;
        npc.y += (Math.random() - 0.5) * npc.speed;
      }
    }
  }

  // ─── Traffic Destruction ───────────────────────────────────────────
  // Destroys a traffic vehicle at position if hit. Returns true if hit.

  destroyTrafficAt(x, y, radius = 30) {
    for (let i = this.vehicles.length - 1; i >= 0; i--) {
      const tv = this.vehicles[i];
      const dx = tv.x - x;
      const dy = tv.y - y;
      const dist = Math.sqrt(dx * dx + dy * dy);
      if (dist < radius) {
        // Spawn explosion at traffic vehicle position
        const g = this.game;
        if (g?.renderer?.effects) {
          g.renderer.effects.spawnExplosion(tv.x, tv.y, 40, 50);
          g.renderer.effects.shake(8);
          g.audio?.playWeaponFire('rpg');
        }
        // Remove from world
        this.vehicles.splice(i, 1);
        return true;
      }
    }
    return false;
  }

  // ─── Update Traffic AI ─────────────────────────────────────────────
  // Moves civilian vehicles along their road segments with basic
  // stop-and-go behavior. Vehicles slow down, stop randomly,
  // and continue driving along roads.

  _updateTraffic(dt) {
    const ms = dt * 0.001;

    for (const tv of this.vehicles) {
      // ── Fuel system for NPC traffic ──
      if (tv.fuel !== undefined) {
        // Consume fuel while moving
        if (tv.speed > 0.5 && !tv.stopped) {
          tv.fuel = Math.max(0, tv.fuel - (tv.fuelConsumption || 0.2) * ms);
          if (tv.fuel <= 0 && !tv._outOfFuel) {
            tv._outOfFuel = true;
            tv.speed = 0;
            tv.stopped = true;
            tv.stopTimer = 60000; // stopped for 60s (simulates "waiting for tow")
          }
        }
        // Visual: slow down when fuel is low (under 20%)
        if (tv.fuel > 0 && tv.fuel < tv.fuelCapacity * 0.2 && tv.speed > 1) {
          tv.speed *= 0.98; // gradual slow down
        }
      }

      if (tv.stopped) {
        tv.stopTimer -= dt;
        if (tv.stopTimer <= 0) {
          tv.stopped = false;
          tv._outOfFuel = false;
          tv.fuel = 50 + Math.random() * 50; // "refuel" when starting again
          tv.speed = tv.baseSpeed;
        }
        continue;
      }

      // Random stop chance (reduced for out-of-fuel vehicles)
      if (!tv._outOfFuel && Math.random() < 0.001 * ms * 60) {
        tv.stopped = true;
        tv.stopTimer = tv.stopDuration * (0.5 + Math.random() * 0.5);
        tv.speed = 0;
        continue;
      }

      // Road following: move along road segment
      const road = tv.road;
      if (!road) continue;

      tv.roadT += tv.direction * tv.speed * 0.005 * ms * 60;

      // Reverse direction at road ends
      if (tv.roadT > 1) {
        tv.roadT = 1;
        tv.direction = -1;
      } else if (tv.roadT < 0) {
        tv.roadT = 0;
        tv.direction = 1;
      }

      // Interpolate position along road
      tv.x = road.x1 + (road.x2 - road.x1) * tv.roadT;
      tv.y = road.y1 + (road.y2 - road.y1) * tv.roadT;

      // Update rotation to face direction of travel
      const roadDx = road.x2 - road.x1;
      const roadDy = road.y2 - road.y1;
      tv.rotation = Math.atan2(roadDx * tv.direction, -roadDy * tv.direction);

      // Speed oscillation for natural feel
      tv.speed += (tv.baseSpeed - tv.speed) * 0.02;
    }
  }

  // ─── Render World ────────────────────────────────────────────────

  render(ctx, camera) {
    const { x: camX, y: camY, zoom } = camera;
    const viewW = ctx.canvas.width;
    const viewH = ctx.canvas.height;

    ctx.save();

    // ── Background layers ──
    this._renderTerrain(ctx, camX, camY, viewW, viewH, zoom);
    this._renderDistricts(ctx, camX, camY, viewW, viewH, zoom);
    this._renderBuildings(ctx, camX, camY, viewW, viewH, zoom);
    this._renderRoads(ctx, camX, camY, viewW, viewH, zoom);
    this._renderPOIs(ctx, camX, camY, viewW, viewH, zoom);
    this._renderEvents(ctx, camX, camY, viewW, viewH, zoom);
    this._renderNPCs(ctx, camX, camY, viewW, viewH, zoom);
    this._renderTraffic(ctx, camX, camY, viewW, viewH, zoom);

    ctx.restore();
  }

  // ─── Render Terrain ─────────────────────────────────────────────

  _renderTerrain(ctx, camX, camY, viewW, viewH, zoom) {
    // Base terrain color based on district
    for (const [, district] of this.districts) {
      const a = district.area;
      const def = DISTRICT_DEFS[district.id];
      if (!this._isInView(a.x, a.y, a.w, a.h, camX, camY, viewW, viewH, zoom)) continue;

      ctx.fillStyle = def.bgColor || '#303840';
      ctx.fillRect(a.x, a.y, a.w, a.h);

      // Grid lines
      ctx.strokeStyle = 'rgba(255,255,255,0.03)';
      ctx.lineWidth = 1;
      for (let gx = a.x; gx < a.x + a.w; gx += 100) {
        ctx.beginPath();
        ctx.moveTo(gx, a.y);
        ctx.lineTo(gx, a.y + a.h);
        ctx.stroke();
      }
      for (let gy = a.y; gy < a.y + a.h; gy += 100) {
        ctx.beginPath();
        ctx.moveTo(a.x, gy);
        ctx.lineTo(a.x + a.w, gy);
        ctx.stroke();
      }
    }
  }

  // ─── Render Districts ────────────────────────────────────────────

  _renderDistricts(ctx, camX, camY, viewW, viewH, zoom) {
    for (const [, district] of this.districts) {
      const a = district.area;
      const def = DISTRICT_DEFS[district.id];
      if (!this._isInView(a.x, a.y, a.w, a.h, camX, camY, viewW, viewH, zoom)) continue;

      // District border
      ctx.strokeStyle = def.color + '44';
      ctx.lineWidth = 2;
      ctx.setLineDash([8, 4]);
      ctx.strokeRect(a.x, a.y, a.w, a.h);
      ctx.setLineDash([]);

      // District label
      if (zoom > 0.3) {
        ctx.fillStyle = def.color + '88';
        ctx.font = 'bold 14px "Orbitron", sans-serif';
        ctx.textAlign = 'center';
        ctx.fillText(`${def.icon} ${def.name}`, a.x + a.w / 2, a.y + 30);
        ctx.fillStyle = def.color + '66';
        ctx.font = '10px sans-serif';
        ctx.fillText(def.label, a.x + a.w / 2, a.y + 48);
      }
    }
  }

  // ─── Render Buildings ────────────────────────────────────────────

  _renderBuildings(ctx, camX, camY, viewW, viewH, zoom) {
    for (const [, district] of this.districts) {
      for (const b of district.buildings) {
        if (!this._isInView(b.x, b.y, b.w, b.h, camX, camY, viewW, viewH, zoom)) continue;

        // Building body
        ctx.fillStyle = b.color;
        ctx.fillRect(b.x, b.y, b.w, b.h);

        // Roof line
        ctx.strokeStyle = 'rgba(0,0,0,0.2)';
        ctx.lineWidth = 1;
        ctx.strokeRect(b.x, b.y, b.w, b.h);

        // Windows
        if (zoom > 0.5) {
          ctx.fillStyle = 'rgba(255,255,200,0.15)';
          const winSize = 4;
          for (let wx = b.x + 6; wx < b.x + b.w - 6; wx += 10) {
            for (let wy = b.y + 6; wy < b.y + b.h - 6; wy += 10) {
              if (Math.random() < 0.7) {
                ctx.fillRect(wx, wy, winSize, winSize);
              }
            }
          }
        }
      }
    }
  }

  // ─── Render Roads ────────────────────────────────────────────────

  _renderRoads(ctx, camX, camY, viewW, viewH, zoom) {
    for (const [, district] of this.districts) {
      for (const road of district.roads) {
        if (!this._isInView(
          Math.min(road.x1, road.x2), Math.min(road.y1, road.y2),
          Math.abs(road.x2 - road.x1) + road.width,
          Math.abs(road.y2 - road.y1) + road.width,
          camX, camY, viewW, viewH, zoom
        )) continue;

        ctx.strokeStyle = '#445566';
        ctx.lineWidth = road.width;
        ctx.beginPath();
        ctx.moveTo(road.x1, road.y1);
        ctx.lineTo(road.x2, road.y2);
        ctx.stroke();

        // Center line
        ctx.strokeStyle = '#667788';
        ctx.lineWidth = 1;
        ctx.setLineDash([6, 6]);
        ctx.beginPath();
        ctx.moveTo(road.x1, road.y1);
        ctx.lineTo(road.x2, road.y2);
        ctx.stroke();
        ctx.setLineDash([]);
      }
    }
  }

  // ─── Render POIs ─────────────────────────────────────────────────

  _renderPOIs(ctx, camX, camY, viewW, viewH, zoom) {
    for (const poi of this.poiList) {
      if (!this._isInView(poi.x - 15, poi.y - 15, 30, 30, camX, camY, viewW, viewH, zoom)) continue;

      // POI marker
      ctx.save();
      const pulse = 0.7 + Math.sin(performance.now() * 0.003 + poi.id.length) * 0.3;
      ctx.globalAlpha = pulse;
      ctx.font = '20px serif';
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillText(poi.icon, poi.x, poi.y - 12);
      ctx.globalAlpha = 1;

      // Label
      if (zoom > 0.4) {
        ctx.fillStyle = '#cceeff';
        ctx.font = '10px sans-serif';
        ctx.fillText(poi.label, poi.x, poi.y + 10);
      }
      ctx.restore();
    }
  }

  // ─── Render Events ───────────────────────────────────────────────

  _renderEvents(ctx, camX, camY, viewW, viewH, zoom) {
    for (const event of this.events) {
      if (!event.active || event.resolved) continue;
      if (!event.x || !event.y) continue;
      if (!this._isInView(event.x - 40, event.y - 40, 80, 80, camX, camY, viewW, viewH, zoom)) continue;

      ctx.save();

      // Event marker
      const pulse = 0.6 + Math.sin(performance.now() * 0.004) * 0.4;
      ctx.globalAlpha = pulse;

      // Icon
      ctx.font = '28px serif';
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';

      const eventIcons = {
        bank_robbery: '💰', gang_shootout: '🔫', hostage_situation: '🚨',
        car_chase: '🚗', warehouse_raid: '🏭', convoy_intercept: '🚛',
        container_raid: '📦', boat_chase: '🚤', house_robbery: '🏠',
        car_theft: '🚙', base_infiltration: '🎖️', armory_heist: '🔫',
        plane_heist: '✈️', drug_lab: '🧪', poacher_camp: '🏕️',
        satellite_dish_raid: '📡', extraction_point: '🚁', smuggler_den: '🏚️',
      };
      ctx.fillText(eventIcons[event.type] || '❗', event.x, event.y);

      ctx.globalAlpha = 1;

      // Progress ring
      const progress = (performance.now() - event.startTime) / event.duration;
      ctx.strokeStyle = '#ffaa00';
      ctx.lineWidth = 2;
      ctx.beginPath();
      ctx.arc(event.x, event.y, 28, -Math.PI / 2, -Math.PI / 2 + progress * Math.PI * 2);
      ctx.stroke();

      ctx.restore();
    }
  }

  // ─── Render Traffic (Sprite-based) ─────────────────────────────────
  // Renders NPC traffic vehicles on roads using vehicle sprites.

  _renderTraffic(ctx, camX, camY, viewW, viewH, zoom) {
    for (const tv of this.vehicles) {
      if (!this._isInView(tv.x - tv.width, tv.y - tv.height, tv.width * 2, tv.height * 2, camX, camY, viewW, viewH, zoom)) continue;

      ctx.save();
      ctx.translate(tv.x, tv.y);
      ctx.rotate(tv.rotation);

      // Use vehicle sprite if available
      const vSprite = spriteGen?.getVehicle('car_civilian') || spriteGen?.getVehicle('jeep');
      if (vSprite && spriteGen?.ready) {
        const sw = tv.width * 2.5;
        const sh = tv.height * 2.5;
        ctx.drawImage(vSprite, -sw/2, -sh/2, sw, sh);
        // Color tint overlay
        ctx.fillStyle = tv.color + '55';
        ctx.fillRect(-sw/2, -sh/2, sw, sh);
      } else {
        // Fallback: colored rectangle
        ctx.fillStyle = tv.color;
        ctx.strokeStyle = 'rgba(0,0,0,0.3)';
        ctx.lineWidth = 1;
        ctx.fillRect(-tv.width / 2, -tv.height / 2, tv.width, tv.height);
        ctx.strokeRect(-tv.width / 2, -tv.height / 2, tv.width, tv.height);
        ctx.fillStyle = 'rgba(150,180,200,0.4)';
        ctx.fillRect(-tv.width / 4, -tv.height / 2, tv.width / 2, tv.height / 3);
      }

      ctx.restore();
    }
  }

  // ─── Render NPCs (Sprite-based) ────────────────────────────────────

  _renderNPCs(ctx, camX, camY, viewW, viewH, zoom) {
    for (const npc of this.npcs) {
      if (!this._isInView(npc.x - 8, npc.y - 8, 16, 16, camX, camY, viewW, viewH, zoom)) continue;

      ctx.save();

      // Use civilian soldier sprite (semi-transparent for background life)
      const npcSprite = spriteGen?.getSoldier('spec', 'down');
      if (npcSprite && spriteGen?.ready) {
        ctx.globalAlpha = 0.5;
        const scale = zoom * 2;
        ctx.drawImage(npcSprite, npc.x - 12 * scale, npc.y - 18 * scale, 24 * scale, 36 * scale);
        ctx.globalAlpha = 1;
      } else {
        // Fallback: gray circle
        ctx.fillStyle = '#889999';
        ctx.beginPath();
        ctx.arc(npc.x, npc.y, 4, 0, Math.PI * 2);
        ctx.fill();
        if (zoom > 0.6) {
          ctx.fillText('👤', npc.x, npc.y - 6);
        }
      }

      ctx.restore();
    }
  }

  // ─── Visibility Check ────────────────────────────────────────────

  _isInView(x, y, w, h, camX, camY, viewW, viewH, zoom) {
    const margin = 100;
    const sx = (x - camX) * zoom;
    const sy = (y - camY) * zoom;
    const sw = w * zoom;
    const sh = h * zoom;
    return sx + sw > -margin && sx < viewW + margin &&
           sy + sh > -margin && sy < viewH + margin;
  }

  // ─── Get District at Position ────────────────────────────────────

  getDistrictAt(x, y) {
    for (const [id, district] of this.districts) {
      const a = district.area;
      if (x >= a.x && x < a.x + a.w && y >= a.y && y < a.y + a.h) {
        return id;
      }
    }
    return null;
  }

  getDistrictDef(id) {
    return DISTRICT_DEFS[id];
  }

  // ─── Get Nearest POI ────────────────────────────────────────────

  getNearestPOI(x, y, type = null) {
    let nearest = null, nearestDist = 200;
    for (const poi of this.poiList) {
      if (type && poi.type !== type) continue;
      if (!poi.discovered) continue;
      const d = Math.sqrt((poi.x - x) ** 2 + (poi.y - y) ** 2);
      if (d < nearestDist) {
        nearestDist = d;
        nearest = poi;
      }
    }
    return nearest;
  }

  // ─── Serialize ──────────────────────────────────────────────────

  getState() {
    return {
      timeOfDay: this.timeOfDay,
      weather: this.weather,
      loadedSectors: this.loadedSectors.size,
      discoveredSectors: this.discoveredSectors.size,
      activeEvents: this.events.filter(e => e.active && !e.resolved).length,
    };
  }
}
