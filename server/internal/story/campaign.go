// Package story implements the "Death or Survival" interactive campaign.
//
// Design distilled from Modern Warfare campaign analysis: act structure
// with named missions, breach-and-clear timed decisions, optional intel
// collectibles, a mid-campaign betrayal, difficulty tiers from Recruit to
// Veteran, and endings the player earns rather than selects.
package story

const StartNodeID = "a1_wake"

// TotalIntel across the entire campaign (all acts).
const TotalIntel = 42

var DefaultSquad = []string{"ghost", "viper", "doc"}

// Difficulties scale decision timers and XP rewards.
// Veteran: half the time, 1.5x the reward - the MW tradition.
var Difficulties = map[string]struct {
	TimerPct int
	XPPct    int
}{
	"recruit":  {TimerPct: 150, XPPct: 75},
	"regular":  {TimerPct: 100, XPPct: 100},
	"hardened": {TimerPct: 75, XPPct: 125},
	"veteran":  {TimerPct: 50, XPPct: 150},
}

type Choice struct {
	ID                 string
	Label              string
	Next               string // ignored for intel pickups (player stays on the node)
	MinLevel           int
	RequiresAliveCount int
	XP                 int
	Reputation         int
	Kills              string // comma-separated squadmates lost by this choice
	IntelID            string // optional collectible
}

type Node struct {
	ID           string
	Act          string
	Title        string
	Briefing     string
	TimedMS      int // base decision timer; scaled by difficulty; 0 = untimed
	TimeoutNext  string
	TimeoutKills string
	Ending       string // "", "survival", "pyrrhic", "death"
	Choices      []Choice

	// Encounter fields: when set, this node triggers a combat encounter.
	EncounterPreset string // game encounter preset name (e.g., "heavily_guarded")
	// PhaseDialogue returns narrative text snippets based on encounter phase.
	PhaseDialogue map[string]string // key: "sighting","alarm","combat","resolved"

	// Weapon requirements — which weapons are required/recommended for this node.
	RequiredWeapon     string   // weapon ID that's required (empty = any weapon)
	RecommendedWeapons []string // weapon IDs that are recommended
	// MinLevelOverride — overrides the base MinLevel on all choices for this node.
	MinLevelOverride int
}

// Nodes is the master campaign node map. The base ~15 nodes are defined here.
// The massive expansion (250+ nodes across 10 acts) is in campaign_acts.go
// via an init() function.
var Nodes = map[string]Node{
	"a1_wake": {
		ID: "a1_wake", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Cold Open",
		Briefing: "0400. The capital burns orange against a black sky. Crimson Dawn hit the arsenal with something experimental - the shockwave rolled through the bunker like a heartbeat. Ghost checks his rifle. Viper watches the door. Doc watches you. Command is silent. The war for what's left starts now.",
		Choices: []Choice{
			{ID: "rally", Label: "Rally the squad - fast and loud through the main gate", Next: "a1_breach", XP: 100, Reputation: 1},
			{ID: "radio", Label: "Raise command on the encrypted net first", Next: "a1_breach", XP: 50, Reputation: 2},
			{ID: "lone", Label: "Slip out alone through the smoke line", Next: "a1_intel", MinLevel: 2, XP: 150, Reputation: -1},
		},
		RecommendedWeapons: []string{"pist_glock", "melee_combat"},
	},
	"a1_breach": {
		ID: "a1_breach", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Breach and Clear",
		Briefing: "Metro station door. Heat signatures on the other side - too many. Ghost stacks left, Viper right. Doc's hand lands on your shoulder. Three fingers. Two. One -",
		TimedMS: 5000, TimeoutNext: "a1_dust", TimeoutKills: "doc",
		EncounterPreset: "heavily_guarded",
		PhaseDialogue: map[string]string{
			"sighting": "Ghost freezes mid-step. Three fingers become a fist - hold. He's seen something in the dark between the pillars. The only sound is your heartbeat.",
			"alarm":    "A sentry's radio crackles. 'CONTACT! CONTACT AT THE MAIN ENTRANCE!' The station lights up. They know we're here. MOVE!",
			"combat":   "The metro station becomes a killbox. Muzzle flashes strobe through the smoke. Doc's calling out targets while Ghost pushes the left flank. Trust your training.",
			"resolved": "The last body hits the floor. The only sound now is the drip of a broken pipe and Viper's quiet footsteps as she checks the corners. The way forward is clear.",
		},
		RequiredWeapon: "ar_m4",
		Choices: []Choice{
			{ID: "flash", Label: "FLASH AND CLEAR", Next: "a1_intel", XP: 150, Reputation: 1},
			{ID: "sweep", Label: "Slow sweep - mirrors first, no noise", Next: "a1_intel", XP: 100, Reputation: 1},
		},
	},
	"a1_dust": {
		ID: "a1_dust", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Dust and Blood",
		Briefing: "You hesitated. The door blew inward and the world went white. When your ears stop screaming, Ghost is dragging you clear - and Doc isn't getting up. Some doors only open once.",
		Choices: []Choice{
			{ID: "press", Label: "Press on. Mourn later.", Next: "a1_intel", XP: 25},
		},
	},
	"a1_intel": {
		ID: "a1_intel", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "The Whisper",
		Briefing: "In the station master's office: a Shadow Syndicate drive, still warm. Someone left in a hurry. The header is military encryption - your military. Ghost says one word: 'Mole.'",
		RecommendedWeapons: []string{"smg_mp5", "shot_mossberg"},
		Choices: []Choice{
			{ID: "decrypt", Label: "Crack it here - you need to know now", Next: "a1_extract", MinLevel: 2, XP: 200, Reputation: 1},
			{ID: "pocket", Label: "Pocket it and move - this place is hot", Next: "a1_extract", XP: 75},
			{ID: "intel1", Label: "Photograph the dead-drop ledger [INTEL]", IntelID: "intel_metro", XP: 50},
		},
	},
	"a1_extract": {
		ID: "a1_extract", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Escape the Metro",
		Briefing: "The extraction point is four blocks north, but the Dawn is locking down the district. Every intersection is another firefight. Ghost takes point, moving from cover to cover. The drive burns in your pocket.",
		TimedMS: 8000, TimeoutNext: "a1_cornered", TimeoutKills: "ghost",
		EncounterPreset: "patrol_ambush",
		PhaseDialogue: map[string]string{
			"sighting": "A Dawn patrol blocks the intersection ahead. They're setting up a roadblock. If they finish, the extraction route is cut off.",
			"alarm":    "A shout in the dark. 'CONTACT! CONTACT!' The patrol scatters to cover. Their radio operator is already calling for backup.",
			"combat":   "Running gun battle through the streets. Ghost is laying down covering fire while you sprint between doorways. The extraction point is close.",
			"resolved": "You burst through the safe house door. The courier is waiting, engine running. You made it - but the Dawn knows you're coming now.",
		},
		RecommendedWeapons: []string{"smg_mp5", "pist_glock"},
		Choices: []Choice{
			{ID: "gunrun", Label: "Shoot your way through - no time for subtlety", Next: "a1_safehouse", XP: 200, Reputation: 1},
			{ID: "stealth", Label: "Go rooftop - avoid contact entirely", Next: "a1_safehouse", RequiresAliveCount: 3, XP: 300, Reputation: 2},
		},
	},
	"a1_cornered": {
		ID: "a1_cornered", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Cornered",
		Briefing: "They've got you pinned in a burned-out cafe. Ghost is hit, bleeding out. Viper's covering the back exit. The drive is all that matters now. You make a choice - one that'll haunt you.",
		EncounterPreset: "elite_stronghold",
		PhaseDialogue: map[string]string{
			"sighting": "Through the shattered window: Elite Dawn troopers advancing in formation. They're here for the drive.",
			"alarm":    "'WE HAVE THEM CORNERED! MOVE IN!' The walls shake as they breach the buildings around you.",
			"combat":   "Fighting through tears and smoke. Ghost can't lift his rifle anymore but he's still covering your six. Don't let his sacrifice be for nothing.",
			"resolved": "You drag Ghost through the back alley. The safe house door slams shut behind you. You're alive, barely. The drive is safe. But at what cost?",
		},
		RequiredWeapon: "smg_mp5",
		Choices: []Choice{
			{ID: "drag", Label: "Drag Ghost out - no one gets left behind", Next: "a1_safehouse", XP: 150, Reputation: 2},
			{ID: "leave", Label: "Leave him and run - the drive is everything", Next: "a1_safehouse", XP: 50, Reputation: -3, Kills: "ghost"},
		},
	},
	"a1_safehouse": {
		ID: "a1_safehouse", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "The Safe House",
		Briefing: "The courier's safe house is a half-collapsed brownstone. You patch wounds, check the drive, and catch your breath. Ghost says your name - not your callsign - and you know the conversation is about to get heavy. What happened at the arsenal... it wasn't just an attack. It was a message. And the mole isn't done.",
		RecommendedWeapons: []string{"ar_m4", "pist_glock", "grenade_frag"},
		Choices: []Choice{
			{ID: "pursue", Label: "Pursue the mole - the trail is still warm", Next: "a1_pursuit", XP: 150, Reputation: 1},
			{ID: "fortify", Label: "Fortify positions and call in the Wolves", Next: "a2_fork", XP: 100, Reputation: 1},
			{ID: "intel_archive", Label: "Search the safe house archives [INTEL]", IntelID: "intel_safehouse", XP: 50},
		},
	},
	"a1_pursuit": {
		ID: "a1_pursuit", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Night Chase",
		Briefing: "The mole's signal is moving south toward the industrial district. You give chase through rain-slicked streets. Viper spots a tail - someone else is following the same signal. The Syndicate has its own hunters on the trail.",
		TimedMS: 7000, TimeoutNext: "a1_lost_trail", TimeoutKills: "viper",
		EncounterPreset: "patrol_ambush",
		PhaseDialogue: map[string]string{
			"sighting": "Shadows moving between the factory silos. Syndicate operatives, three of them, tracking the same target.",
			"alarm":    "A gunshot cracks the night. The Syndicate operatives know they're not alone. The hunt becomes a three-way firefight.",
			"combat":   "Muzzle flashes in the industrial dark. You can't tell friend from foe - everyone's shooting at movement.",
			"resolved": "The Syndicate operatives are down, but so is the trail. The mole slipped away in the chaos. But you found something - a dropped comm unit.",
		},
		RecommendedWeapons: []string{"smg_mp5", "pist_desert"},
		Choices: []Choice{
			{ID: "hack", Label: "Hack the comm unit - trace the mole", Next: "a2_fork", MinLevel: 3, XP: 250, Reputation: 2},
			{ID: "report", Label: "Report to command - let them trace it", Next: "a2_fork", XP: 100},
		},
	},
	"a1_lost_trail": {
		ID: "a1_lost_trail", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Lost in the Dark",
		Briefing: "You lost them. The trail goes cold in the industrial maze. Viper is shaken - she never loses a mark. Someone very good is playing this game. You regroup at the refinery approach, licking wounds and rethinking everything.",
		Choices: []Choice{
			{ID: "regroup", Label: "Regroup and hit the refinery", Next: "a2_fork", XP: 50, Reputation: -1},
		},
	},
	"a2_fork": {
		ID: "a2_fork", Act: "ACT II - SERPENT'S NEST", Title: "Crossroads",
		Briefing: "Two roads diverge in the refinery's shadow. The direct route through the main yard is faster but heavily guarded. The maintenance tunnels are safer but take time. Viper studies both paths. 'Time is against us. Every minute we spend here is a minute they prepare.'",
		RecommendedWeapons: []string{"ar_hk416", "smg_vector"},
		Choices: []Choice{
			{ID: "yard", Label: "Through the main yard — fast and loud", Next: "a2_yard", XP: 150, Reputation: 1},
			{ID: "tunnels", Label: "Maintenance tunnels — slow but safe", Next: "a2_yard", XP: 100},
			{ID: "intel_fork", Label: "Scout both paths before deciding [INTEL]", IntelID: "intel_fork", XP: 50},
		},
	},
	"a2_betrayal": {
		ID: "a2_betrayal", Act: "ACT II - SERPENT'S NEST", Title: "The Betrayal",
		Briefing: "The data from the refinery paints a devastating picture. Viper is the mole. The operator who's been at your side since the capital - she's been feeding the Dawn every move you've made. Ghost finds the final piece of evidence: a dead-drop message with Viper's biometrics. When you confront her, she doesn't deny it. 'You don't understand what you're fighting. The Dawn is nothing. First Light is everything. I did what I had to do to survive.' Her hand moves toward her weapon.",
		TimedMS: 8000, TimeoutNext: "a3_aftermath", TimeoutKills: "viper",
		RecommendedWeapons: []string{"ar_hk416", "pist_desert"},
		Choices: []Choice{
			{ID: "spare_viper", Label: "Spare her - she knows too much to kill", Next: "a3_aftermath", XP: 300, Reputation: 1},
			{ID: "arrest_viper", Label: "Arrest her - let Wolf command decide her fate", Next: "a3_aftermath", XP: 200, Reputation: 2},
			{ID: "execute", Label: "Execute her - justice for the fallen", Next: "a3_aftermath", XP: 150, Reputation: -2, Kills: "viper"},
			{ID: "intel_viper", Label: "Download Viper's comm logs [INTEL]", IntelID: "intel_viper", XP: 100},
		},
	},
	"a3_survival": {
		ID: "a3_survival", Act: "ACT III - DEATH OR SURVIVAL", Title: "SURVIVAL — Act III End",
		Briefing: "The uplink dish crackles to life as Wolf engineers restore the connection. Colonel Hayes' voice comes through, clear as a bell: 'You did it. The Dawn is broken. The ridge is ours.' Ghost leans against the dish support, chest heaving. Doc works on the wounded, her hands steady. Viper stands apart, watching the horizon, her expression unreadable. You've survived. But the war is far from over.",
		Ending: "survival",
		Choices: []Choice{
			{ID: "continue_act4", Label: "CONTINUE TO ACT IV", Next: "a4_debrief", XP: 500, Reputation: 3},
		},
	},
	"a3_pyrrhic": {
		ID: "a3_pyrrhic", Act: "ACT III - DEATH OR SURVIVAL", Title: "PYRRHIC — Act III End",
		Briefing: "The uplink is secured. The cost is counted. Ghost is gone. Viper is gone. Doc works alone, her hands shaking as she tries to save the last of the wounded. The victory tastes like ash. Colonel Hayes' voice is hollow: 'We did what we had to do.' The squad roster has more crosses than names. But the ridge is ours.",
		Ending: "pyrrhic",
		Choices: []Choice{
			{ID: "continue_act4_pyrrhic", Label: "CONTINUE TO ACT IV — battered but alive", Next: "a4_debrief", XP: 300, Reputation: 1},
		},
	},
	"a3_siege": {
		ID: "a3_siege", Act: "ACT III - DEATH OR SURVIVAL", Title: "The Siege",
		Briefing: "The command bunker is a fortress within a fortress. Multiple rooms, reinforced doors, and a desperate crew who know they have nowhere to run. Ghost breaches the first door with a shotgun. 'CLEAR!' The second room has a machine gun nest. Viper takes them out with a grenade. Room by room, you push deeper into the bunker. The uplink codes are in the inner sanctum. The Dawn's last stand is here, and they will not go quietly.",
		TimedMS: 9000, TimeoutNext: "a3_pyrrhic", TimeoutKills: "ghost,doc",
		EncounterPreset: "boss_arena",
		PhaseDialogue: map[string]string{
			"sighting": "The bunker's blast doors are sealed. Emergency lights cast long shadows. Somewhere inside, the Dawn commander is burning the codes.",
			"alarm":    "'THEY'RE IN THE BUNKER! DEFENSE PROTOCOL! NO ONE GETS PAST THIS DOOR!'",
			"combat":   "Room to room, door by door. The Dawn fights with the desperation of the damned. Every corner is a killbox.",
			"resolved": "The inner sanctum door buckles and falls. The commander stands at the console, the last of the Dawn's ridge defense. The uplink codes glow on the screen.",
		},
		RequiredWeapon: "ar_beowulf",
		RecommendedWeapons: []string{"lmg_m249", "shotgun_auto_origin", "grenade_frag"},
		Choices: []Choice{
			{ID: "siege_victory", Label: "Secure the uplink — the ridge is ours", Next: "a3_survival", MinLevel: 6, XP: 600, Reputation: 3},
			{ID: "siege_bloody", Label: "Overwhelm them — at any cost", Next: "a3_pyrrhic", XP: 400, Reputation: 1, Kills: "ghost"},
			{ID: "siege_fail", Label: "The bunker is lost — fall back", Next: "a3_death", XP: 100, Reputation: -3, Kills: "ghost,doc,viper"},
		},
	},
	"a3_death": {
		ID: "a3_death", Act: "ACT III - DEATH OR SURVIVAL", Title: "DEATH — Act III End",
		Briefing: "The uplink dish is silent. The Wolves' assault has failed. Around you, the ridge burns. Ghost lies motionless at the base of the dish. Doc is slumped against a console. Viper stands alone at the edge of the summit, looking out at the Dawn reinforcements streaming across the valley. 'We gave them everything,' she says. 'It wasn't enough.' The transmission cuts out. The war is over for you.",
		Ending: "death",
		Choices: []Choice{
			{ID: "restart_campaign", Label: "RESTART CAMPAIGN — learn from failure", Next: StartNodeID, XP: 0},
		},
	},
}

// GetNodeWeaponRequirements returns the required and recommended weapons for a node.
func GetNodeWeaponRequirements(nodeID string) (required string, recommended []string) {
	node, ok := Nodes[nodeID]
	if !ok {
		return "", nil
	}
	return node.RequiredWeapon, node.RecommendedWeapons
}
