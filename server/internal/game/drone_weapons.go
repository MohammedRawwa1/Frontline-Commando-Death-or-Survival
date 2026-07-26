package game

import (
	"math"
	"math/rand/v2"
)

// ═════════════════════════════════════════════════════════════════════
// SMART WEAPONS & AUTONOMOUS DRONE SYSTEMS
// ═════════════════════════════════════════════════════════════════════
//
// Smart Missile Launchers:
//   - Iron Dome (Interceptor) — shoots down incoming projectiles
//   - HIMARS (M142) — precision-guided rocket artillery
//   - Drone Swarm Launcher — deploys autonomous attack drones
//   - Directed Energy (DEW) — laser-based point defense
//
// Drone Types:
//   - EnemyDroneQuad — small recon/attack quadcopter
//   - EnemyDroneFixedWing — long-range loitering munition
//   - EnemyDroneSwarm — small kamikaze-type drones
// ═════════════════════════════════════════════════════════════════════

const (
	WeaponIronDome      WeaponType = "iron_dome"       // Interceptor system
	WeaponHIMARS        WeaponType = "himars"          // Rocket artillery
	WeaponDroneLauncher WeaponType = "drone_launcher"  // Deploy attack drones
	WeaponDEW           WeaponType = "dew"             // Directed energy weapon
	WeaponSWARM         WeaponType = "swarm"           // Micro-drone swarm
)

// SmartWeaponPresets contains premium high-tier weapons.
// These are merged into WeaponPresets at init time for a unified weapon lookup.
var SmartWeaponPresets = map[string]WeaponDef{
	// ── Iron Dome Interceptor ─────────────────────────────────
	"iron_dome_trophy": {
		ID: "iron_dome_trophy", Name: "Trophy APS (Iron Dome)", Type: WeaponIronDome, Rarity: RarityLegendary,
		Damage: 0, FireRate: 60, MagSize: 10, ReloadMS: 12000,
		Range: 100, Accuracy: 0.98, Weight: 25.0, BasePrice: 75000, MinLevel: 60,
		Description: "Active Protection System. Intercepts incoming rockets, grenades, and missiles within 100m. Auto-targeting with 98% interception rate.",
	},
	"iron_dome_static": {
		ID: "iron_dome_static", Name: "Iron Dome Battery", Type: WeaponIronDome, Rarity: RarityLegendary,
		Damage: 0, FireRate: 40, MagSize: 20, ReloadMS: 30000,
		Range: 150, Accuracy: 0.95, Weight: 50.0, BasePrice: 120000, MinLevel: 70,
		Description: "Static Iron Dome battery. Deployable air defense system. Intercepts rockets, mortars, drones within 150m.",
	},
	"iron_dome_personal": {
		ID: "iron_dome_personal", Name: "Iron Shield (Personal APS)", Type: WeaponIronDome, Rarity: RarityEpic,
		Damage: 0, FireRate: 120, MagSize: 3, ReloadMS: 8000,
		Range: 50, Accuracy: 0.90, Weight: 8.0, BasePrice: 45000, MinLevel: 50,
		Description: "Personal active protection system. Backpack-mounted interceptor. 90% interception rate.",
	},

	// ── HIMARS — Precision Rocket Artillery ──────────────────
	"himars_m142": {
		ID: "himars_m142", Name: "M142 HIMARS", Type: WeaponHIMARS, Rarity: RarityLegendary,
		Damage: 800, FireRate: 4, MagSize: 6, ReloadMS: 60000,
		Range: 900, Accuracy: 0.92, Weight: 40.0, BasePrice: 100000, MinLevel: 65,
		Description: "High Mobility Artillery Rocket System. GMLRS rockets with GPS guidance. 6-rocket pod.",
	},
	"himars_atacms": {
		ID: "himars_atacms", Name: "M57 ATACMS (HIMARS)", Type: WeaponHIMARS, Rarity: RarityLegendary,
		Damage: 1500, FireRate: 2, MagSize: 2, ReloadMS: 90000,
		Range: 1000, Accuracy: 0.95, Weight: 50.0, BasePrice: 200000, MinLevel: 80,
		Description: "Army Tactical Missile System. 1500 damage in 30m blast radius. 2 missiles per load.",
	},

	// ── Drone Launcher Systems ───────────────────────────────
	"drone_switchblade": {
		ID: "drone_switchblade", Name: "Switchblade 600 Loitering Munition", Type: WeaponDroneLauncher, Rarity: RarityLegendary,
		Damage: 450, FireRate: 2, MagSize: 1, ReloadMS: 45000,
		Range: 800, Accuracy: 0.88, Weight: 15.0, BasePrice: 55000, MinLevel: 55,
		Description: "Anti-armor loitering munition. 40-minute loiter. 450 damage on impact.",
	},
	"drone_quad_mavic": {
		ID: "drone_quad_mavic", Name: "Mavic-3 Tactical Quadcopter", Type: WeaponDroneLauncher, Rarity: RarityRare,
		Damage: 0, FireRate: 0, MagSize: 1, ReloadMS: 15000,
		Range: 600, Accuracy: 0.90, Weight: 4.0, BasePrice: 15000, MinLevel: 30,
		Description: "Reconnaissance quadcopter. Real-time aerial surveillance. Thermal and night vision.",
	},
	"drone_fpv_kamikaze": {
		ID: "drone_fpv_kamikaze", Name: "FPV Kamikaze Drone", Type: WeaponDroneLauncher, Rarity: RarityEpic,
		Damage: 300, FireRate: 3, MagSize: 3, ReloadMS: 20000,
		Range: 500, Accuracy: 0.85, Weight: 2.0, BasePrice: 25000, MinLevel: 40,
		Description: "FPV kamikaze quadcopter. Shaped charge warhead. 300 damage. 3 per loadout.",
	},

	// ── Directed Energy Weapons ──────────────────────────────
	"dew_laser": {
		ID: "dew_laser", Name: "HEL-MD (High Energy Laser)", Type: WeaponDEW, Rarity: RarityLegendary,
		Damage: 100, FireRate: 600, MagSize: 100, ReloadMS: 30000,
		Range: 600, Accuracy: 0.99, Weight: 30.0, BasePrice: 80000, MinLevel: 60,
		Description: "High Energy Laser. Continuous beam. Ignores armor. 100 DPS.",
	},
	"dew_microwave": {
		ID: "dew_microwave", Name: "EMP Microwave Emitter", Type: WeaponDEW, Rarity: RarityEpic,
		Damage: 50, FireRate: 120, MagSize: 20, ReloadMS: 15000,
		Range: 200, Accuracy: 0.95, Weight: 12.0, BasePrice: 35000, MinLevel: 45,
		Description: "High-power microwave weapon. Disables electronics. Stuns drone systems.",
	},

	// ── Swarm Weapons ────────────────────────────────────────
	"swarm_hornet": {
		ID: "swarm_hornet", Name: "Hornet Drone Swarm", Type: WeaponSWARM, Rarity: RarityLegendary,
		Damage: 40, FireRate: 300, MagSize: 50, ReloadMS: 60000,
		Range: 300, Accuracy: 0.75, Weight: 8.0, BasePrice: 60000, MinLevel: 55,
		Description: "Deploys 50 micro-drones. Each deals 40 kinetic damage. Swarm overwhelms point defense.",
	},
	"swarm_dragonfly": {
		ID: "swarm_dragonfly", Name: "Dragonfly Recon Swarm", Type: WeaponSWARM, Rarity: RarityEpic,
		Damage: 0, FireRate: 0, MagSize: 20, ReloadMS: 30000,
		Range: 500, Accuracy: 1.0, Weight: 3.0, BasePrice: 30000, MinLevel: 40,
		Description: "20 micro-recon drones. 360-degree vision. Reveals enemies on minimap.",
	},
}

// ─── EnemyDroneState — AI-Controlled Autonomous Drone ─────────────────

type DroneBehavior string

const (
	DronePatrol   DroneBehavior = "patrol"
	DroneAttack   DroneBehavior = "attack"
	DroneLoiter   DroneBehavior = "loiter"
	DroneReturn   DroneBehavior = "return"
	DroneKamikaze DroneBehavior = "kamikaze"
	DroneDead     DroneBehavior = "dead"
)

type DroneTargetPriority string

const (
	PriorityClosest   DroneTargetPriority = "closest"
	PriorityHighestHP DroneTargetPriority = "highest_hp"
	PriorityLowestHP  DroneTargetPriority = "lowest_hp"
	PriorityVehicle   DroneTargetPriority = "vehicle"
	PriorityDrone     DroneTargetPriority = "drone"
)

type EnemyDroneState struct {
	ID           int64               `json:"id"`
	Type         EnemyType           `json:"type"`
	Name         string              `json:"name"`
	Health       int                 `json:"health"`
	MaxHealth    int                 `json:"max_health"`
	Position     [2]float64          `json:"position"`
	Velocity     [2]float64          `json:"velocity"`
	TargetPos    [2]float64          `json:"target_pos,omitempty"`
	TargetID     int64               `json:"target_id,omitempty"`
	Behavior     DroneBehavior       `json:"behavior"`
	Alive        bool                `json:"alive"`
	Altitude     float64             `json:"altitude"`
	BatteryLife  int                 `json:"battery_life"`
	Speed        float64             `json:"speed"`
	OwnerID      int64               `json:"owner_id"`
	Priority     DroneTargetPriority `json:"priority"`
	SwarmID      int64               `json:"swarm_id,omitempty"`
	LoiterCenter [2]float64          `json:"loiter_center,omitempty"`
	Waypoints    [][2]float64        `json:"waypoints,omitempty"`
	CurrentWP    int                 `json:"current_wp"`
}

// NewDroneQuad creates a small recon quadcopter
func NewDroneQuad(id, ownerID int64, pos [2]float64, behavior DroneBehavior) *EnemyDroneState {
	return &EnemyDroneState{
		ID: id, Type: EnemyGrunt, Name: "Recon Quad",
		Health: 30, MaxHealth: 30, Position: pos, Behavior: behavior,
		Alive: true, Altitude: 50, BatteryLife: 900, Speed: 40,
		OwnerID: ownerID, Priority: PriorityClosest,
	}
}

// DroneAttackDamage returns weapon damage for a drone type
func DroneAttackDamage(drone *EnemyDroneState) (damage int, weaponID string) {
	switch drone.Type {
	case EnemyGrunt:
		return 0, "drone_quad_mavic"
	case EnemyCommander:
		return 300, "drone_fpv_kamikaze"
	case EnemyEliteGuard:
		return 450, "drone_switchblade"
	default:
		return 20, "ar_m4"
	}
}

// TickDrone moves a drone based on its behavior and AI targeting
func TickDrone(drone *EnemyDroneState, enemies []*EnemyDroneState, playerPositions map[int64][2]float64) {
	if !drone.Alive || drone.Behavior == DroneDead {
		return
	}

	drone.BatteryLife--
	if drone.BatteryLife <= 0 {
		drone.Alive = false
		drone.Behavior = DroneDead
		return
	}

	attackRange := 150.0

	switch drone.Behavior {
	case DronePatrol:
		if len(drone.Waypoints) > 0 && drone.CurrentWP < len(drone.Waypoints) {
			target := drone.Waypoints[drone.CurrentWP]
			dx := target[0] - drone.Position[0]
			dy := target[1] - drone.Position[1]
			dist := dx*dx + dy*dy
			if dist < 100 {
				drone.CurrentWP++
			} else {
				mag := math.Sqrt(dist)
				drone.Velocity = [2]float64{
					(dx / mag) * drone.Speed * 0.02,
					(dy / mag) * drone.Speed * 0.02,
				}
			}
		}

	case DroneAttack:
		var nearest [2]float64
		var nearestSq float64 = 999999
		for _, pos := range playerPositions {
			dx := pos[0] - drone.Position[0]
			dy := pos[1] - drone.Position[1]
			sq := dx*dx + dy*dy
			if sq < nearestSq {
				nearestSq = sq
				nearest = pos
			}
		}
		if nearestSq < 999999 {
			dist := math.Sqrt(nearestSq)
			if dist > attackRange {
				dx := nearest[0] - drone.Position[0]
				dy := nearest[1] - drone.Position[1]
				mag := dist
				drone.Velocity = [2]float64{
					(dx / mag) * drone.Speed * 0.03,
					(dy / mag) * drone.Speed * 0.03,
				}
			} else {
				drone.Velocity = [2]float64{
					drone.Velocity[1] * 0.9,
					-drone.Velocity[0] * 0.9,
				}
				drone.Altitude = 30 + (drone.Altitude-30)*0.95
			}
			drone.TargetPos = nearest
		}

	case DroneLoiter:
		lc := drone.LoiterCenter
		dx := drone.Position[0] - lc[0]
		dy := drone.Position[1] - lc[1]
		radius := 80.0
		currentRadius := math.Sqrt(dx*dx + dy*dy)
		if currentRadius < radius*0.9 || currentRadius > radius*1.1 {
			if currentRadius > 0.1 {
				targetX := lc[0] + (dx/currentRadius)*radius
				targetY := lc[1] + (dy/currentRadius)*radius
				tdx := targetX - drone.Position[0]
				tdy := targetY - drone.Position[1]
				tmag := math.Sqrt(tdx*tdx + tdy*tdy)
				if tmag > 0.1 {
					drone.Velocity = [2]float64{
						(tdx / tmag) * drone.Speed * 0.02,
						(tdy / tmag) * drone.Speed * 0.02,
					}
				}
			}
		} else {
			tangentX := -dy / currentRadius * drone.Speed * 0.02
			tangentY := dx / currentRadius * drone.Speed * 0.02
			drone.Velocity = [2]float64{tangentX, tangentY}
		}

	case DroneKamikaze:
		if drone.TargetID > 0 {
			if pos, ok := playerPositions[drone.TargetID]; ok {
				dx := pos[0] - drone.Position[0]
				dy := pos[1] - drone.Position[1]
				dist := math.Sqrt(dx*dx + dy*dy)
				if dist > 5 {
					drone.Velocity = [2]float64{
						(dx / dist) * drone.Speed * 0.1,
						(dy / dist) * drone.Speed * 0.1,
					}
				}
				drone.Altitude *= 0.9
				if dist < 10 || drone.Altitude < 5 {
					drone.Alive = false
					drone.Behavior = DroneDead
				}
			}
		}

	case DroneReturn:
		dx := -drone.Position[0]
		dy := -drone.Position[1]
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist > 50 {
			drone.Velocity = [2]float64{
				(dx / dist) * drone.Speed * 0.03,
				(dy / dist) * drone.Speed * 0.03,
			}
		} else {
			drone.Alive = false
			drone.Behavior = DroneDead
		}
	}

	drone.Position[0] = clamp(drone.Position[0]+drone.Velocity[0], 0, 1000)
	drone.Position[1] = clamp(drone.Position[1]+drone.Velocity[1], 0, 1000)

	drone.Altitude += (rand.Float64() - 0.5) * 2
	if drone.Altitude < 10 {
		drone.Altitude = 10
	}
	if drone.Altitude > 100 {
		drone.Altitude = 100
	}
}

// ─── Swarm Intelligence ────────────────────────────────────────────

// TickSwarm coordinates multiple drones in a swarm
func TickSwarm(drones []*EnemyDroneState, playerPositions map[int64][2]float64) {
	var cx, cy float64
	alive := 0
	for _, d := range drones {
		if d.Alive && d.Behavior != DroneDead {
			cx += d.Position[0]
			cy += d.Position[1]
			alive++
		}
	}
	if alive == 0 {
		return
	}
	cx /= float64(alive)
	cy /= float64(alive)

	for _, d := range drones {
		if !d.Alive || d.Behavior == DroneDead {
			continue
		}

		cdx := cx - d.Position[0]
		cdy := cy - d.Position[1]
		cDist := math.Sqrt(cdx*cdx + cdy*cdy)
		if cDist > 50 {
			d.Velocity[0] += (cdx / cDist) * 0.5
			d.Velocity[1] += (cdy / cDist) * 0.5
		}

		for _, other := range drones {
			if other == d || !other.Alive {
				continue
			}
			sdx := d.Position[0] - other.Position[0]
			sdy := d.Position[1] - other.Position[1]
			sDist := math.Sqrt(sdx*sdx + sdy*sdy)
			if sDist < 20 && sDist > 0.1 {
				d.Velocity[0] += (sdx / sDist) * 2.0
				d.Velocity[1] += (sdy / sDist) * 2.0
			}
		}

		speed := math.Sqrt(d.Velocity[0]*d.Velocity[0] + d.Velocity[1]*d.Velocity[1])
		maxSpeed := d.Speed * 0.05
		if speed > maxSpeed {
			d.Velocity[0] = (d.Velocity[0] / speed) * maxSpeed
			d.Velocity[1] = (d.Velocity[1] / speed) * maxSpeed
		}
	}
}

// NewDroneSwarm initializes a swarm of attack drones
func NewDroneSwarm(swarmID int64, ownerID int64, center [2]float64, count int, priority DroneTargetPriority) []*EnemyDroneState {
	drones := make([]*EnemyDroneState, count)
	for i := 0; i < count; i++ {
		offsetX := float64(i%5-2) * 15.0
		offsetY := float64(i/5-2) * 15.0
		drones[i] = &EnemyDroneState{
			ID: swarmID*100 + int64(i) + 1, Type: EnemyGrunt, Name: "Swarm Drone",
			Health: 15, MaxHealth: 15,
			Position: [2]float64{center[0] + offsetX, center[1] + offsetY},
			Behavior: DroneAttack, Alive: true, Altitude: 40,
			BatteryLife: 120, Speed: 35, OwnerID: ownerID,
			Priority: priority, SwarmID: swarmID,
		}
	}
	return drones
}

// MergeSmartWeaponsIntoPresets merges SmartWeaponPresets into WeaponPresets.
// Call this at server startup (from main.go or an init()) so GetWeaponDef() works.
func MergeSmartWeaponsIntoPresets() {
	for id, def := range SmartWeaponPresets {
		WeaponPresets[id] = def
	}
}

func init() {
	MergeSmartWeaponsIntoPresets()
}
