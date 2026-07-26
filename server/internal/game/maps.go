// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — MULTIPLAYER MAP DEFINITIONS
// ═════════════════════════════════════════════════════════════════════
// 8 maps inspired by Call of Duty: Modern Warfare 3.
//
// Maps:
//   bootleg   — Tight urban alleys (close quarters, 1000x1000)
//   dome       — Small circular arena (chaotic, high action, 600x600)
//   outpost    — Snowy base with long sightlines (1200x800)
//   underground — Subway tunnels (medium range, 800x1000)
//   village    — Rural compound (mixed ranges, 1000x1000)
//   seatown    — Coastal town (verticality, 1000x800)
//   hardhat    — Construction site (vertical + close, 800x800)
//   fallen     — Forest + crashed plane (long range, 1200x1000)
// ═════════════════════════════════════════════════════════════════════

package game

import "math/rand/v2"

// ─── Map Definition ───────────────────────────────────────────────────

type MapDef struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Width       float64      `json:"width"`
	Height      float64      `json:"height"`
	MaxPlayers  int          `json:"max_players"`
	TeamCount   int          `json:"team_count"`
	Spawns      [][2]float64 `json:"-"` // [team0_spawn, team1_spawn, ...]
	Obstacles   []MapObstacle `json:"obstacles,omitempty"`
	Pickups     []MapPickup  `json:"pickup_spots,omitempty"`
	Zones       []MapZone    `json:"zones,omitempty"`
	Theme       string       `json:"theme"` // urban, snow, forest, desert, industrial
	Ambience    string       `json:"ambience,omitempty"`
}

type MapObstacle struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	W      float64 `json:"width"`
	H      float64 `json:"height"`
	Type   string  `json:"type"`   // wall, crate, barrel, cover, vehicle
	Health int     `json:"health"` // destructible obstacles have health
}

type MapPickup struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Type  string  `json:"type"`  // health, ammo, armor, weapon
	RespawnSec int `json:"respawn_sec"`
}

type MapZone struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	R     float64 `json:"radius"`
	Label string  `json:"label"` // "capture_a", "capture_b", "capture_c", "bomb_a", "bomb_b"
}

// MapPresets is the master map registry.
var MapPresets = map[string]MapDef{
	"bootleg": {
		ID: "bootleg", Name: "Bootleg Alley", Description: "Tight urban alleys. Close-quarters combat with multiple flanking routes.",
		Width: 1000, Height: 1000, MaxPlayers: 8, TeamCount: 2,
		Spawns: [][2]float64{{50, 50}, {950, 950}},
		Theme: "urban", Ambience: "distant sirens, city hum",
		Obstacles: []MapObstacle{
			{X: 200, Y: 100, W: 20, H: 120, Type: "wall"},
			{X: 400, Y: 300, W: 100, H: 20, Type: "cover"},
			{X: 600, Y: 500, W: 20, H: 80, Type: "wall"},
			{X: 300, Y: 700, W: 80, H: 20, Type: "crate", Health: 50},
			{X: 500, Y: 200, W: 30, H: 30, Type: "barrel", Health: 20},
			{X: 700, Y: 400, W: 40, H: 40, Type: "vehicle", Health: 200},
			{X: 150, Y: 500, W: 60, H: 20, Type: "cover"},
			{X: 800, Y: 600, W: 20, H: 100, Type: "wall"},
		},
		Pickups: []MapPickup{
			{X: 200, Y: 300, Type: "health", RespawnSec: 30},
			{X: 700, Y: 200, Type: "ammo", RespawnSec: 20},
			{X: 500, Y: 600, Type: "armor", RespawnSec: 45},
		},
	},
	"dome": {
		ID: "dome", Name: "Dome", Description: "Small circular arena. Chaotic, high-action, constant combat.",
		Width: 600, Height: 600, MaxPlayers: 6, TeamCount: 2,
		Spawns: [][2]float64{{50, 300}, {550, 300}},
		Theme: "industrial", Ambience: "metal echoes, wind",
		Obstacles: []MapObstacle{
			{X: 300, Y: 300, W: 40, H: 40, Type: "crate", Health: 100},
			{X: 200, Y: 150, W: 20, H: 60, Type: "cover"},
			{X: 400, Y: 450, W: 60, H: 20, Type: "cover"},
			{X: 150, Y: 400, W: 30, H: 30, Type: "barrel"},
			{X: 450, Y: 200, W: 30, H: 30, Type: "barrel"},
		},
		Pickups: []MapPickup{
			{X: 300, Y: 200, Type: "health", RespawnSec: 15},
			{X: 300, Y: 400, Type: "ammo", RespawnSec: 15},
		},
	},
	"outpost": {
		ID: "outpost", Name: "Arctic Outpost", Description: "Snowy research base. Long sightlines with indoor close-quarters.",
		Width: 1200, Height: 800, MaxPlayers: 8, TeamCount: 2,
		Spawns: [][2]float64{{60, 60}, {1140, 740}},
		Theme: "snow", Ambience: "blizzard wind, distant howls",
		Obstacles: []MapObstacle{
			{X: 400, Y: 200, W: 100, H: 20, Type: "wall"},
			{X: 600, Y: 400, W: 60, H: 60, Type: "crate", Health: 150},
			{X: 800, Y: 300, W: 20, H: 80, Type: "wall"},
			{X: 300, Y: 600, W: 80, H: 20, Type: "cover"},
			{X: 900, Y: 500, W: 40, H: 40, Type: "vehicle"},
			{X: 200, Y: 400, W: 30, H: 30, Type: "barrel"},
			{X: 700, Y: 200, W: 20, H: 60, Type: "cover"},
			{X: 1000, Y: 400, W: 60, H: 20, Type: "wall"},
		},
		Pickups: []MapPickup{
			{X: 400, Y: 400, Type: "health", RespawnSec: 30},
			{X: 800, Y: 600, Type: "ammo", RespawnSec: 25},
			{X: 600, Y: 200, Type: "armor", RespawnSec: 40},
		},
	},
	"underground": {
		ID: "underground", Name: "Subway", Description: "Abandoned subway tunnels. Medium-range engagements in tight corridors.",
		Width: 800, Height: 1000, MaxPlayers: 8, TeamCount: 2,
		Spawns: [][2]float64{{50, 50}, {750, 950}},
		Theme: "urban", Ambience: "dripping water, distant trains",
		Obstacles: []MapObstacle{
			{X: 200, Y: 100, W: 20, H: 200, Type: "wall"},
			{X: 300, Y: 400, W: 100, H: 20, Type: "cover"},
			{X: 500, Y: 300, W: 20, H: 100, Type: "wall"},
			{X: 400, Y: 600, W: 80, H: 20, Type: "crate", Health: 80},
			{X: 600, Y: 500, W: 30, H: 30, Type: "barrel"},
			{X: 200, Y: 700, W: 60, H: 20, Type: "cover"},
			{X: 700, Y: 300, W: 20, H: 80, Type: "wall"},
		},
		Pickups: []MapPickup{
			{X: 400, Y: 300, Type: "health", RespawnSec: 25},
			{X: 500, Y: 700, Type: "ammo", RespawnSec: 20},
		},
		Zones: []MapZone{
			{X: 400, Y: 500, R: 60, Label: "capture_b"},
		},
	},
	"village": {
		ID: "village", Name: "Village", Description: "Rural compound with mixed ranges. Long sightlines across the square, tight inside buildings.",
		Width: 1000, Height: 1000, MaxPlayers: 8, TeamCount: 2,
		Spawns: [][2]float64{{50, 500}, {950, 500}},
		Theme: "forest", Ambience: "birds, wind through trees, distant fire",
		Obstacles: []MapObstacle{
			{X: 300, Y: 200, W: 80, H: 20, Type: "wall"},
			{X: 500, Y: 400, W: 20, H: 80, Type: "wall"},
			{X: 700, Y: 300, W: 60, H: 20, Type: "cover"},
			{X: 200, Y: 600, W: 40, H: 40, Type: "crate"},
			{X: 600, Y: 700, W: 80, H: 20, Type: "wall"},
			{X: 400, Y: 800, W: 30, H: 30, Type: "barrel"},
			{X: 800, Y: 600, W: 20, H: 60, Type: "cover"},
		},
		Pickups: []MapPickup{
			{X: 500, Y: 200, Type: "health", RespawnSec: 30},
			{X: 300, Y: 500, Type: "ammo", RespawnSec: 20},
			{X: 700, Y: 500, Type: "armor", RespawnSec: 45},
		},
	},
	"seatown": {
		ID: "seatown", Name: "Seatown", Description: "Coastal town with vertical gameplay. Rooftops and alleyways.",
		Width: 1000, Height: 800, MaxPlayers: 8, TeamCount: 2,
		Spawns: [][2]float64{{50, 50}, {950, 750}},
		Theme: "urban", Ambience: "seagulls, ocean waves, distant radio",
		Obstacles: []MapObstacle{
			{X: 200, Y: 200, W: 20, H: 120, Type: "wall"},
			{X: 400, Y: 400, W: 100, H: 20, Type: "cover"},
			{X: 600, Y: 200, W: 20, H: 80, Type: "wall"},
			{X: 800, Y: 500, W: 60, H: 20, Type: "crate"},
			{X: 300, Y: 600, W: 40, H: 40, Type: "vehicle"},
			{X: 700, Y: 400, W: 30, H: 30, Type: "barrel"},
		},
		Pickups: []MapPickup{
			{X: 500, Y: 300, Type: "health", RespawnSec: 30},
			{X: 400, Y: 600, Type: "ammo", RespawnSec: 20},
		},
	},
	"hardhat": {
		ID: "hardhat", Name: "Hardhat", Description: "Construction site. Vertical combat with multiple levels and tight corridors.",
		Width: 800, Height: 800, MaxPlayers: 6, TeamCount: 2,
		Spawns: [][2]float64{{50, 50}, {750, 750}},
		Theme: "industrial", Ambience: "construction noise, metal clanging",
		Obstacles: []MapObstacle{
			{X: 200, Y: 100, W: 80, H: 20, Type: "wall"},
			{X: 400, Y: 300, W: 20, H: 100, Type: "wall"},
			{X: 600, Y: 400, W: 60, H: 20, Type: "crate", Health: 100},
			{X: 300, Y: 500, W: 30, H: 30, Type: "barrel"},
			{X: 500, Y: 600, W: 80, H: 20, Type: "cover"},
			{X: 200, Y: 700, W: 20, H: 60, Type: "wall"},
		},
		Pickups: []MapPickup{
			{X: 400, Y: 200, Type: "health", RespawnSec: 20},
			{X: 500, Y: 400, Type: "ammo", RespawnSec: 15},
			{X: 200, Y: 400, Type: "armor", RespawnSec: 35},
		},
	},
	"fallen": {
		ID: "fallen", Name: "Fallen Forest", Description: "Forest with a crashed plane. Long-range engagements through the trees.",
		Width: 1200, Height: 1000, MaxPlayers: 10, TeamCount: 2,
		Spawns: [][2]float64{{60, 500}, {1140, 500}},
		Theme: "forest", Ambience: "wind through trees, fire crackling",
		Obstacles: []MapObstacle{
			{X: 300, Y: 200, W: 40, H: 40, Type: "crate"},
			{X: 500, Y: 400, W: 120, H: 40, Type: "vehicle", Health: 300}, // crashed plane
			{X: 700, Y: 300, W: 20, H: 80, Type: "wall"},
			{X: 400, Y: 600, W: 60, H: 20, Type: "cover"},
			{X: 800, Y: 700, W: 40, H: 40, Type: "crate"},
			{X: 200, Y: 400, W: 30, H: 30, Type: "barrel"},
			{X: 900, Y: 500, W: 20, H: 100, Type: "wall"},
			{X: 600, Y: 800, W: 80, H: 20, Type: "cover"},
		},
		Pickups: []MapPickup{
			{X: 500, Y: 500, Type: "health", RespawnSec: 30},
			{X: 700, Y: 200, Type: "ammo", RespawnSec: 25},
			{X: 300, Y: 700, Type: "armor", RespawnSec: 40},
			{X: 900, Y: 400, Type: "ammo", RespawnSec: 20},
		},
		Zones: []MapZone{
			{X: 500, Y: 500, R: 80, Label: "capture_c"},
		},
	},
}

// GetSpawnPosition returns spawn coordinates for a given map and team.
func GetSpawnPosition(mapID string, team int) (x, y float64) {
	def, ok := MapPresets[mapID]
	if !ok {
		// Fallback: use default spawn from old system
		if team == 0 {
			return 50 + rand.Float64()*50, 50 + rand.Float64()*50
		}
		return 900 + rand.Float64()*50, 900 + rand.Float64()*50
	}
	if team < len(def.Spawns) {
		sp := def.Spawns[team]
		return sp[0] + rand.Float64()*30, sp[1] + rand.Float64()*30
	}
	return def.Spawns[0][0] + rand.Float64()*30, def.Spawns[0][1] + rand.Float64()*30
}

// GetMapNames returns a list of all map IDs.
func GetMapNames() []string {
	names := make([]string, 0, len(MapPresets))
	for id := range MapPresets {
		names = append(names, id)
	}
	return names
}

// GetMapPresets returns all map definitions for client-side rendering.
func GetMapPresets() map[string]MapDef {
	return MapPresets
}
