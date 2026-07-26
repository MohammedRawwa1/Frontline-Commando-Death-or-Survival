// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — GENERATIONAL LEGACY SYSTEM
// ═════════════════════════════════════════════════════════════════════
// Core philosophy: "A soldier's death is a game over. A soldier's winning
// a war means another soldier's war."
//
// Each act you play as a different soldier from a different era.
// Death = permadeath for that soldier. But their LEGACY carries forward.
// The lineage: your ancestors' deeds echo through history as stat bonuses,
// unlocked paths, and narrative callbacks.
//
// Mechanic: When you die (death ending), your current generation ends.
// The next generation inherits:
//   - Ancestral reputation (partial carryover)
//   - Intel discoveries (shared across lineage)
//   - Weapon unlock legacy (ancestors' preferred weapons available sooner)
//   - Narrative echoes (past choices unlock special dialogue options)
// ═════════════════════════════════════════════════════════════════════

package game

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Constants ───────────────────────────────────────────────────────

const (
	// MaxGenerations is the maximum number of soldier generations tracked.
	MaxGenerations = 100

	// LegacyCarryoverPercent is how much reputation carries between generations.
	LegacyCarryoverPercent = 0.3 // 30% of ancestor's rep carries forward

	// IntelSharedPercent is how much intel carries between generations.
	IntelSharedPercent = 0.5 // 50% of intel discoveries carry forward

	// WeaponUnlockBonus is the level reduction per ancestor who mastered a weapon.
	WeaponUnlockBonus = 3 // -3 level requirement per ancestor generation

	// MaxLegacyBonus is the maximum cumulative bonus from ancestor deeds.
	MaxLegacyBonus = 50 // +50% max bonus

	// GenerationalXPMult scales XP gain based on lineage (ancestors guide you).
	GenerationalXPMult = 0.1 // +10% XP per generation (compounding)
)

// ─── Era Definitions ─────────────────────────────────────────────────
// Each act maps to an era with period-authentic context.

type Era string

const (
	EraNapoleonic   Era = "napoleonic"    // 1800-1815
	EraCivilWar     Era = "civil_war"     // 1861-1865
	EraWWI          Era = "wwi"           // 1914-1918
	EraWWII         Era = "wwii"          // 1939-1945
	EraColdWar      Era = "cold_war"      // 1947-1991
	EraVietnam      Era = "vietnam"       // 1955-1975
	EraModern       Era = "modern"        // 1990-2000
	EraWarOnTerror  Era = "war_on_terror" // 2001-2015
	EraIsrael       Era = "israel"        // 1948-2026
	EraDrone        Era = "drone"         // 2022-2026
	EraFuture       Era = "future"        // 2026+
)

// EraWeaponTiers defines the weapon technology per era.
type EraWeaponTier struct {
	Era         Era
	Name        string
	Years       string
	WeaponTypes []string // period-appropriate weapon types
	Description string
}

// EraWeaponTiers maps each era to its authentic weapon technology.
var EraWeaponTiers = map[Era]EraWeaponTier{
	EraNapoleonic: {
		Era: EraNapoleonic, Name: "Napoleonic Wars", Years: "1800-1815",
		WeaponTypes: []string{"musket", "cannon", "saber", "bayonet"},
		Description: "Smoothbore muskets, cannon batteries, cavalry sabers. Line infantry tactics. Rate of fire: 3-4 rounds per minute. Effective range: 50-100 yards.",
	},
	EraCivilWar: {
		Era: EraCivilWar, Name: "American Civil War", Years: "1861-1865",
		WeaponTypes: []string{"rifled_musket", "revolver", "gatling_gun", "saber"},
		Description: "Rifled muskets with Minié balls. First repeating rifles. Ironclad warships. Effective range: 200-400 yards. The Gatling gun — first machine gun.",
	},
	EraWWI: {
		Era: EraWWI, Name: "World War I", Years: "1914-1918",
		WeaponTypes: []string{"bolt_action_rifle", "machine_gun", "poison_gas", "flamethrower", "tank_mk1"},
		Description: "Bolt-action rifles, Maxim machine guns, poison gas, flamethrowers, and the first tanks. Trench warfare. 15 aimed rounds per minute (British rapid fire).",
	},
	EraWWII: {
		Era: EraWWII, Name: "World War II", Years: "1939-1945",
		WeaponTypes: []string{"semi_auto_rifle", "smg", "assault_rifle_stg44", "panzerfaust", "bazooka"},
		Description: "M1 Garand semi-auto rifle. MP40/Thompson SMGs. STG-44 — first assault rifle. Panzerfaust anti-tank. Sherman and Tiger tanks.",
	},
	EraColdWar: {
		Era: EraColdWar, Name: "Cold War", Years: "1947-1991",
		WeaponTypes: []string{"assault_rifle_ak47", "assault_rifle_m16", "rpg", "recoilless_rifle"},
		Description: "AK-47 and M16 assault rifles dominate. RPG-7 anti-tank. Nuclear standoff. Proxy wars across Korea, Vietnam, and Afghanistan.",
	},
	EraVietnam: {
		Era: EraVietnam, Name: "Vietnam War", Years: "1955-1975",
		WeaponTypes: []string{"m16", "ak47", "m60_mg", "m79_grenade", "flamethrower_m2"},
		Description: "Jungle warfare. M16 vs AK-47. M60 machine gun. M79 grenade launcher. Napalm and Agent Orange. Helicopter warfare transforms tactics.",
	},
	EraModern: {
		Era: EraModern, Name: "Modern Warfare", Years: "1990-2000",
		WeaponTypes: []string{"m4_carbine", "m249_saw", "at4", "javelin", "grenade_m67"},
		Description: "M4 Carbine standard. M249 SAW. Javelin anti-tank. GPS-guided munitions. Night vision and thermal optics. Urban warfare doctrine.",
	},
	EraWarOnTerror: {
		Era: EraWarOnTerror, Name: "War on Terror", Years: "2001-2015",
		WeaponTypes: []string{"hk416", "m110_sass", "m240_lmg", "stinger", "drone_predator"},
		Description: "HK416 and M110 SASS. Predator drones revolutionize warfare. IED warfare. Urban counter-insurgency. NVG and thermal standard-issue.",
	},
	EraIsrael: {
		Era: EraIsrael, Name: "Israel Conflicts", Years: "1948-2026",
		WeaponTypes: []string{"tavor_x95", "negev_mg", "iron_dome", "trophy_aps", "spike_missile"},
		Description: "Tavor X95 bullpup rifle. Negev machine gun. Iron Dome interceptor. Trophy APS. Spike anti-tank guided missile. Tunnel warfare and urban combat.",
	},
	EraDrone: {
		Era: EraDrone, Name: "Drone Age", Years: "2022-2026",
		WeaponTypes: []string{"fpv_drone", "switchblade", "himars", "laser_dew", "ai_targeting"},
		Description: "FPV kamikaze drones. Switchblade loitering munition. HIMARS precision artillery. Directed energy weapons. AI-assisted targeting. Synthetic warfare.",
	},
	EraFuture: {
		Era: EraFuture, Name: "Autonomous Future", Years: "2026+",
		WeaponTypes: []string{"railgun", "drone_swarm", "orbital_strike", "emp_cannon", "nanite_swarm"},
		Description: "Electromagnetic railguns. Autonomous drone swarms. Orbital kinetic strikes. EMP cannons. Nanite swarms. Post-human warfare.",
	},
}

// ─── Lineage Entry ───────────────────────────────────────────────────

// LineageEntry represents a single soldier's life and legacy.
// When a soldier dies, this is recorded for future generations.
type LineageEntry struct {
	Generation   int       `json:"generation"`    // Which generation (1 = first soldier)
	Era          Era       `json:"era"`           // Which era they fought in
	SoldierName  string    `json:"soldier_name"`  // Generated name for this soldier
	Rank         string    `json:"rank"`          // Rank achieved (Private → General)
	FinalRep     int       `json:"final_rep"`     // Final reputation at time of death
	IntelFound   int       `json:"intel_found"`   // How many intel items discovered
	BattlesFought int     `json:"battles_fought"` // How many encounters survived
	EnemiesKilled int     `json:"enemies_killed"` // K/D ratio contributor
	Ending         string  `json:"ending"`       // "survival", "pyrrhic", "death"
	PreferredWeapon string `json:"preferred_weapon"` // Most-used weapon
	DiedAtNode     string  `json:"died_at_node"`  // Where they fell (if death ending)
	DiedAtTime     time.Time `json:"died_at"`     // When they fell
	EchoMessage    string  `json:"echo_message"`  // Narrative echo for future generations
}

// ─── Lineage ─────────────────────────────────────────────────────────

// Lineage tracks a player's generational legacy across all acts.
type Lineage struct {
	PlayerID   int64           `json:"player_id"`
	Username   string          `json:"username"`
	Generations []LineageEntry `json:"generations"`
	CurrentGen  int            `json:"current_gen"` // 0 = no active soldier
	XPDueToLegacy int          // Extra XP from ancestral guidance

	// Cumulative legacy bonuses (computed from ancestors)
	LegacyRepBonus    int     // Extra starting reputation
	LegacyIntelBonus  int     // Intel items inherited
	LegacyXPBoost     float64 // XP multiplier from ancestors
	WeaponUnlockBonus int     // Reduced level requirements from ancestors
}

// ─── Lineage Manager ─────────────────────────────────────────────────

type LineageManager struct {
	lineages map[int64]*Lineage
	pool     *pgxpool.Pool
	mu       sync.RWMutex
	log      *slog.Logger
	nextGenID int
}

// NewLineageManager creates the lineage tracking system.
func NewLineageManager(pool *pgxpool.Pool, log *slog.Logger) *LineageManager {
	return &LineageManager{
		lineages: make(map[int64]*Lineage),
		pool:     pool,
		log:      log,
	}
}

// LoadOrCreateLineage loads an existing lineage or creates a new one.
func (lm *LineageManager) LoadOrCreateLineage(ctx context.Context, playerID int64, username string) (*Lineage, error) {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	if lineage, exists := lm.lineages[playerID]; exists {
		return lineage, nil
	}

	// Try to load from database
	lineage := &Lineage{
		PlayerID:  playerID,
		Username:  username,
		Generations: make([]LineageEntry, 0),
		CurrentGen: 0,
	}

	if lm.pool != nil {
		rows, err := lm.pool.Query(ctx,
			`SELECT generation, era, soldier_name, rank, final_rep, intel_found,
			        battles_fought, enemies_killed, ending, preferred_weapon,
			        died_at_node, died_at, echo_message
			 FROM player_lineage WHERE player_id = $1
			 ORDER BY generation ASC`, playerID)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var entry LineageEntry
				var eraStr string
				if err := rows.Scan(
					&entry.Generation, &eraStr, &entry.SoldierName, &entry.Rank,
					&entry.FinalRep, &entry.IntelFound, &entry.BattlesFought,
					&entry.EnemiesKilled, &entry.Ending, &entry.PreferredWeapon,
					&entry.DiedAtNode, &entry.DiedAtTime, &entry.EchoMessage,
				); err == nil {
					entry.Era = Era(eraStr)
					lineage.Generations = append(lineage.Generations, entry)
				}
			}
		}

		// Compute cumulative legacy bonuses
		lm.computeLegacyBonuses(lineage)
	}

	lm.lineages[playerID] = lineage
	return lineage, nil
}

// computeLegacyBonuses calculates all cumulative bonuses from ancestor deeds.
func (lm *LineageManager) computeLegacyBonuses(lineage *Lineage) {
	if len(lineage.Generations) == 0 {
		lineage.LegacyRepBonus = 0
		lineage.LegacyIntelBonus = 0
		lineage.LegacyXPBoost = 1.0
		lineage.WeaponUnlockBonus = 0
		return
	}

	totalRep := 0
	totalIntel := 0
	genCount := len(lineage.Generations)
	weaponCounts := make(map[string]int)

	for _, entry := range lineage.Generations {
		if entry.Ending == "death" {
			// Death ending: 30% reputation carries forward
			totalRep += int(float64(entry.FinalRep) * LegacyCarryoverPercent)
		} else {
			// Survival/pyrrhic: 50% reputation carries forward
			totalRep += int(float64(entry.FinalRep) * 0.5)
		}
		totalIntel += entry.IntelFound
		if entry.PreferredWeapon != "" {
			weaponCounts[entry.PreferredWeapon]++
		}
	}

	// Clamp bonuses
	lineage.LegacyRepBonus = int(math.Min(float64(totalRep), float64(MaxLegacyBonus)))
	lineage.LegacyIntelBonus = int(math.Min(float64(totalIntel)*IntelSharedPercent, 20))
	lineage.LegacyXPBoost = 1.0 + float64(genCount)*GenerationalXPMult
	if lineage.LegacyXPBoost > 2.0 {
		lineage.LegacyXPBoost = 2.0 // Max 2x XP
	}

	// Weapon unlock bonus: each ancestor who mastered a weapon reduces its level req
	maxBonus := 0
	for _, count := range weaponCounts {
		b := count * WeaponUnlockBonus
		if b > maxBonus {
			maxBonus = b
		}
	}
	lineage.WeaponUnlockBonus = int(math.Min(float64(maxBonus), 30))
	lineage.XPDueToLegacy = 0
}

// RecordDeath records a soldier's death and legacy for future generations.
func (lm *LineageManager) RecordDeath(ctx context.Context, playerID int64, entry LineageEntry) (*Lineage, error) {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	lineage, exists := lm.lineages[playerID]
	if !exists {
		lineage = &Lineage{
			PlayerID:   playerID,
			Generations: make([]LineageEntry, 0),
		}
		lm.lineages[playerID] = lineage
	}

	entry.Generation = len(lineage.Generations) + 1
	lineage.Generations = append(lineage.Generations, entry)
	lineage.CurrentGen = entry.Generation

	// Generate echo message based on ending
	entry.EchoMessage = generateEchoMessage(entry)
	lineage.Generations[len(lineage.Generations)-1].EchoMessage = entry.EchoMessage

	// Recompute legacy bonuses
	lm.computeLegacyBonuses(lineage)

	// Persist to database
	if lm.pool != nil {
		_, err := lm.pool.Exec(ctx,
			`INSERT INTO player_lineage
			 (player_id, generation, era, soldier_name, rank, final_rep, intel_found,
			  battles_fought, enemies_killed, ending, preferred_weapon,
			  died_at_node, died_at, echo_message)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
			 ON CONFLICT (player_id, generation) DO UPDATE SET
			   echo_message = EXCLUDED.echo_message`,
			playerID, entry.Generation, string(entry.Era), entry.SoldierName,
			entry.Rank, entry.FinalRep, entry.IntelFound, entry.BattlesFought,
			entry.EnemiesKilled, entry.Ending, entry.PreferredWeapon,
			entry.DiedAtNode, entry.DiedAtTime, entry.EchoMessage)
		if err != nil {
			lm.log.Warn("failed to persist lineage entry", "error", err)
		}
	}

	lm.log.Info("lineage recorded",
		"player_id", playerID,
		"generation", entry.Generation,
		"era", entry.Era,
		"ending", entry.Ending,
		"rep", entry.FinalRep)
	return lineage, nil
}

// generateEchoMessage creates a narrative echo for future generations.
func generateEchoMessage(entry LineageEntry) string {
	switch entry.Ending {
	case "survival":
		return fmt.Sprintf("Generation %d survived the %s. They died old, at peace, telling stories of the war. Their medals hang in the hall of heroes. 'I did my duty,' they said. 'Now it's your turn.'",
			entry.Generation, EraWeaponTiers[entry.Era].Name)
	case "pyrrhic":
		return fmt.Sprintf("Generation %d won the battle but lost themselves in the %s. They never spoke of what happened. But sometimes, late at night, they would touch the scars and whisper: 'Was it worth it?' The answer never came.",
			entry.Generation, EraWeaponTiers[entry.Era].Name)
	case "death":
		return fmt.Sprintf("Generation %d fell on the battlefield of the %s. Their body was never recovered. But their name is carved into the memorial wall. 'They gave everything so that others might live.' The weapon they carried is now in your hands.",
			entry.Generation, EraWeaponTiers[entry.Era].Name)
	default:
		return fmt.Sprintf("Generation %d fought in the %s. Their story is written in blood. Their legacy is yours.",
			entry.Generation, EraWeaponTiers[entry.Era].Name)
	}
}

// GetGenerationalEcho returns the narrative echo for the most recent ancestor.
func (lm *LineageManager) GetGenerationalEcho(playerID int64) string {
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	lineage, exists := lm.lineages[playerID]
	if !exists || len(lineage.Generations) == 0 {
		return ""
	}

	last := lineage.Generations[len(lineage.Generations)-1]
	return last.EchoMessage
}

// GetLineageStats returns an overview of the player's lineage.
func (lm *LineageManager) GetLineageStats(playerID int64) map[string]interface{} {
	lm.mu.RLock()
	defer lm.mu.RUnlock()

	lineage, exists := lm.lineages[playerID]
	if !exists {
		return map[string]interface{}{
			"generations":    0,
			"current_gen":    0,
			"legacy_rep":     0,
			"legacy_intel":   0,
			"xp_boost":       1.0,
			"weapon_unlock":  0,
		}
	}

	return map[string]interface{}{
		"generations":    len(lineage.Generations),
		"current_gen":    lineage.CurrentGen,
		"legacy_rep":     lineage.LegacyRepBonus,
		"legacy_intel":   lineage.LegacyIntelBonus,
		"xp_boost":       lineage.LegacyXPBoost,
		"weapon_unlock":  lineage.WeaponUnlockBonus,
		"ancestors":      lineage.Generations,
	}
}

// ─── Soldier Name Generation ─────────────────────────────────────────

// Soldier names per era for authentic character generation.
var eraSoldierNames = map[Era][]string{
	EraNapoleonic:  {"Jean-Luc Marchand", "Alexei Petrov", "Heinrich von Mann", "Arthur Wellesley", "Mikhail Kutuzov Jr."},
	EraCivilWar:    {"Thomas Grant", "Robert E. Lee III", "Ulysses Sherman", "Stonewall Jackson Jr.", "John Buford"},
	EraWWI:         {"John Pershing", "Ernst Jünger", "Georges Clemenceau Jr.", "Wilhelm von Hindenburg", "Harold Macmillan"},
	EraWWII:        {"John Miller", "George Patton Jr.", "Omar Bradley", "Erwin Rommel III", "Vasily Chuikov"},
	EraColdWar:     {"James Stockdale", "Ivan Kozhedub", "Friedrich von Clausewitz", "Park Chung-hee", "Vo Nguyen Van"},
	EraModern:      {"Norman Schwarzkopf", "Colin Powell II", "Peter Arnett", "Muhammad al-Qassim", "David Petraeus"},
	EraWarOnTerror: {"Mike Murphy", "Chris Kyle", "Robert Rogers", "Tommy Rieman", "Leigh Ann Hester"},
	EraIsrael:      {"Moshe Dayan Jr.", "Yoni Netanyahu", "Ariel Sharon III", "Rafael Eitan", "Yehuda Dekel"},
	EraDrone:       {"Marcus Reed", "Valeriy Zaluzhnyi", "Oleksandr Syrskyi", "Nikolai Petrov", "Sarah Connor"},
	EraFuture:      {"Kai Nakamura", "Elena Volkov", "Marcus Andromeda", "Sofia Patel", "James Tiberius"},
}

// GenerateSoldierName creates an era-appropriate soldier name.
// generation parameter determines which name to use from the era's pool.
func GenerateSoldierName(era Era, generation int) (name string, rank string) {
	names, ok := eraSoldierNames[era]
	if !ok {
		names = eraSoldierNames[EraNapoleonic]
	}

	// Use generation to deterministically select a name (avoids always picking the first)
	if len(names) > 0 {
		idx := (generation - 1) % len(names)
		if idx < 0 {
			idx = 0
		}
		name = names[idx]
	} else {
		name = "Unknown Soldier"
	}

	// Assign rank based on survival (more generations = higher rank)
	ranks := []string{"Private", "Corporal", "Sergeant", "Lieutenant", "Captain", "Major", "Colonel", "General"}
	rankIdx := generation - 1
	if rankIdx >= len(ranks) {
		rankIdx = len(ranks) - 1
	}
	if rankIdx < 0 {
		rankIdx = 0
	}
	return name, ranks[rankIdx]
}

// ─── Legacy XP Calculation ───────────────────────────────────────────

// CalculateLegacyXP adds generational XP bonus to awarded XP.
func CalculateLegacyXP(baseXP int, lineage *Lineage) int {
	if lineage == nil {
		return baseXP
	}
	return int(float64(baseXP) * lineage.LegacyXPBoost)
}

// GetWeaponLevelRequirement returns the effective level requirement
// for a weapon, reduced by ancestral mastery.
func GetWeaponLevelRequirement(baseLevel int, lineage *Lineage) int {
	if lineage == nil {
		return baseLevel
	}
	reduced := baseLevel - lineage.WeaponUnlockBonus
	if reduced < 1 {
		reduced = 1
	}
	return reduced
}
