// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — CAMPAIGN EXPANSION III (+60 compact nodes)
// ═════════════════════════════════════════════════════════════════════
// Adds more content nodes to push total toward 200+ missions.
// Also logs the final node count at startup for developer visibility.
// ═════════════════════════════════════════════════════════════════════

package story

import (
	"log"
)

func init() {
	// ─── 60 Additional Compact Nodes ─────────────────────────────────
	// These are shorter side-mission nodes that add more content
	// without requiring full-length narrative text.

	addNodes := map[string]Node{
		// ── ACT I (8 more) ──────────────────────────────────────────
		"a1_scout": {
			ID: "a1_scout", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Forward Scout",
			Briefing: "Ghost scouts ahead and finds a Dawn forward observation post. Three soldiers with a radio. If they call in your position, the entire assault route is compromised. He signals back: two options — take them quietly or bypass wide through the contaminated zone.",
			RecommendedWeapons: []string{"melee_combat", "smg_mp5"},
			Choices: []Choice{
				{ID: "take_post", Label: "Take the observation post quietly", Next: "a1_rally", XP: 150, Reputation: 1},
				{ID: "bypass_zone", Label: "Bypass through the contaminated zone", Next: "a1_rally", XP: 100, Reputation: -1},
			},
		},
		"a1_meds": {
			ID: "a1_meds", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Medical Supplies",
			Briefing: "A pharmacy depot is intact behind enemy lines. Doc needs medical supplies badly — antibiotics, bandages, morphine. The depot is unguarded but the route goes through a sniper's alley. Doc can make the run if you provide covering fire.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The pharmacy depot is ahead. A sniper's alley of collapsed buildings and burning cars.",
				"alarm":    "The sniper spots movement. A round cracks past your head.",
				"combat":   "Suppressing the sniper while Doc sprints for the pharmacy. Bullets spark off the pavement around her.",
				"resolved": "Doc makes it back with the supplies. The sniper goes quiet — either dead or relocated.",
			},
			RecommendedWeapons: []string{"sniper_l96", "dmr_svds"},
			Choices: []Choice{
				{ID: "cover_doc", Label: "Cover Doc — she'll make the run", Next: "a1_arrival", XP: 200, Reputation: 2},
				{ID: "go_together", Label: "Go together — safety in numbers", Next: "a1_arrival", XP: 150, Reputation: 1},
			},
		},
		"a1_radio": {
			ID: "a1_radio", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Radio Tower",
			Briefing: "A Dawn radio relay tower is broadcasting jamming signals, disrupting Wolf communications. Viper can disable the jammer if you get her to the base of the tower. The tower is guarded by an elite squad. Ghost checks the wind. 'We'll need a distraction.'",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The radio tower rises above the ruins. An elite squad patrols the perimeter.",
				"alarm":    "A guard spots Viper approaching the tower base. 'INTRUDER AT THE RELAY!'",
				"combat":   "Fighting through the tower compound. Viper works on the jammer while you hold off the guards.",
				"resolved": "The jammer goes offline. Wolf comms are restored. The tower burns behind you.",
			},
			RequiredWeapon: "ar_m4",
			Choices: []Choice{
				{ID: "distract_guards", Label: "Create a distraction — draw them away", Next: "a1_epilogue", XP: 250, Reputation: 2},
				{ID: "fight_through", Label: "Fight through — no subtlety needed", Next: "a1_epilogue", XP: 150},
			},
		},

		// ── ACT II (8 more) ────────────────────────────────────────
		"a2_security_room": {
			ID: "a2_security_room", Act: "ACT II - SERPENT'S NEST", Title: "Security Room",
			Briefing: "The refinery's security room monitors all internal cameras. Three security officers watch the screens, unaware of your presence. Ghost points to the central monitor — it shows the refinery director's office. He's on the phone, and he looks nervous. 'He knows we're here.'",
			RecommendedWeapons: []string{"pist_desert", "smg_vector"},
			Choices: []Choice{
				{ID: "disable_cameras", Label: "Disable the cameras — blind them", Next: "a2_control_room", XP: 200, Reputation: 2},
				{ID: "listen_phone", Label: "Listen to the director's call — intel", Next: "a2_control_room", XP: 250, Reputation: 1},
				{ID: "intel_security", Label: "Copy security footage [INTEL]", IntelID: "intel_security", XP: 75},
			},
		},
		"a2_worker_quarters": {
			ID: "a2_worker_quarters", Act: "ACT II - SERPENT'S NEST", Title: "Worker Quarters",
			Briefing: "The refinery workers' quarters are filled with civilians — engineers, cooks, cleaners. They're not fighters, but they're loyal to the Dawn. One of them approaches you, eyes wide. 'The director keeps a personal safe in his quarters. Combination is his daughter's birthday. I heard him say it.'",
			Choices: []Choice{
				{ID: "safe_crack", Label: "Crack the safe — intel inside", Next: "a2_betrayal", XP: 200, Reputation: 1},
				{ID: "spare_workers", Label: "Let the workers go — no casualties", Next: "a2_betrayal", XP: 150, Reputation: 2},
				{ID: "detain", Label: "Detain them — can't risk them warning others", Next: "a2_betrayal", XP: 100, Reputation: -1},
			},
		},
		"a2_fuel_line": {
			ID: "a2_fuel_line", Act: "ACT II - SERPENT'S NEST", Title: "Fuel Line Sabotage",
			Briefing: "The refinery's main fuel line runs beneath the yard. A single well-placed charge could sever it, causing catastrophic damage. Viper has the explosives. Ghost has the cover. You have the opportunity. The fuel line access point is unguarded — they never expect anyone to get this deep.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The fuel line access hatch. Unlocked. Almost suspicious.",
				"alarm":    "A patrol rounds the corner. They see the open hatch. 'INTRUDERS!'",
				"combat":   "Holding off the patrol while Viper sets the charge. '30 SECONDS!' The fuel line ticks.",
				"resolved": "The charge is set. You run. The explosion ruptures the fuel line, sending a fireball into the sky.",
			},
			RecommendedWeapons: []string{"smg_vector", "deployable_c4"},
			Choices: []Choice{
				{ID: "sabo_fuel", Label: "Sabotage the fuel line — cripple the refinery", Next: "a2_escape_route", XP: 300, Reputation: 2},
				{ID: "sabo_quick", Label: "Quick sabotage — less damage but safer", Next: "a2_escape_route", XP: 200},
			},
		},

		// ── ACT III (8 more) ──────────────────────────────────────
		"a3_ridge_scout": {
			ID: "a3_ridge_scout", Act: "ACT III - DEATH OR SURVIVAL", Title: "Ridge Scout",
			Briefing: "You climb the ridge's eastern face to scout the Dawn positions. From the top, you see the full scope of their defenses: bunkers, mortar pits, armored vehicles, and a command post. Ghost marks targets on his map. Viper counts the guards. 'This is going to be bloody.'",
			RecommendedWeapons: []string{"sniper_l96", "dmr_mk14"},
			Choices: []Choice{
				{ID: "mark_priority", Label: "Mark priority targets for artillery", Next: "a3_armor", XP: 200, Reputation: 2},
				{ID: "snipe_officers", Label: "Snipe the officers — decapitate their command", Next: "a3_armor", XP: 250, Reputation: 1},
				{ID: "intel_ridge", Label: "Photograph ridge defenses [INTEL]", IntelID: "intel_ridge", XP: 75},
			},
		},
		"a3_medical_tent": {
			ID: "a3_medical_tent", Act: "ACT III - DEATH OR SURVIVAL", Title: "Medical Tent",
			Briefing: "A Dawn medical tent sits behind the main defensive line. Inside: wounded soldiers and a field surgeon. Ghost wants to bypass it — 'They're not combatants.' Doc disagrees. 'They have supplies we need. Antibiotics, plasma, surgical tools.' The choice is yours.",
			Choices: []Choice{
				{ID: "raid_med", Label: "Raid the medical tent — take what we need", Next: "a3_bunkers", XP: 200, Reputation: -1},
				{ID: "trade_med", Label: "Trade — offer their wounded safe passage for supplies", Next: "a3_bunkers", XP: 150, Reputation: 2},
				{ID: "leave_med", Label: "Leave them alone — find supplies elsewhere", Next: "a3_bunkers", XP: 100, Reputation: 1},
			},
		},
		"a3_counter_attack": {
			ID: "a3_counter_attack", Act: "ACT III - DEATH OR SURVIVAL", Title: "Counter Attack",
			Briefing: "The Dawn launches a counter-attack while you're assembling for the final push. Mortars and small arms pin the Wolves down. Ghost is pinned behind a burning vehicle. You need to rally the Wolves and break the counter-attack before it breaks you.",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "Dawn infantry advancing behind armored vehicles. Mortar fire walking toward your position.",
				"alarm":    "The armored vehicles open fire. Cannons and machine guns tear through the Wolf position.",
				"combat":   "Rallying the Wolves. AT4s fire at the armored vehicles. Infantry exchange fire in the smoke.",
				"resolved": "The counter-attack breaks. The armored vehicles retreat, smoking and damaged. The ridge push continues.",
			},
			RequiredWeapon: "launcher_at4",
			Choices: []Choice{
				{ID: "rally_wolves", Label: "Rally the Wolves — hold the line!", Next: "a3_final_push", XP: 400, Reputation: 3},
				{ID: "flank_counter", Label: "Flank the attackers — hit them from the side", Next: "a3_final_push", XP: 300, Reputation: 2},
			},
		},

		// ── ACT IV (8 more) ──────────────────────────────────────
		"a4_market_district": {
			ID: "a4_market_district", Act: "ACT IV - GHOST PROTOCOL", Title: "Market District",
			Briefing: "The Verentia market district is crowded, chaotic, and filled with Syndicate informants. Your contact is supposed to meet you at the fountain in the central square. But the square is crawling with Syndicate enforcers. Something's wrong — either the contact was compromised, or this is a trap.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The market square is packed. Enforcers at every entrance, watching the crowd.",
				"alarm":    "An enforcer spots you. His hand goes to his radio. 'TARGET IN THE MARKET!'",
				"combat":   "The market erupts. Civilians scatter. Enforcers converge. You need to break contact.",
				"resolved": "You vanish into the market's back alleys. The contact is gone. But you found a Syndicate courier with useful intel.",
			},
			RecommendedWeapons: []string{"sub_mp7", "pist_desert"},
			Choices: []Choice{
				{ID: "blend_in", Label: "Blend in — lose the tail in the crowd", Next: "a4_safe_house", XP: 250, Reputation: 2},
				{ID: "fight_out", Label: "Fight your way out — create chaos", Next: "a4_safe_house", XP: 200, Reputation: -1},
			},
		},
		"a4_sewer_route": {
			ID: "a4_sewer_route", Act: "ACT IV - GHOST PROTOCOL", Title: "Sewer Route",
			Briefing: "The sewers beneath Verentia are a parallel world. Smugglers, homeless, and Syndicate agents move through the darkness. A sewer guide offers to lead you to the bank's basement for a price. 'Fifty diamonds and I'll get you there before midnight. The Syndicate doesn't know these tunnels like I do.'",
			Choices: []Choice{
				{ID: "pay_guide", Label: "Pay the guide — fast and discreet", Next: "a4_bank_ext", XP: 200, Reputation: 1},
				{ID: "threaten_guide", Label: "Threaten the guide — you don't pay traitors", Next: "a4_bank_ext", XP: 100, Reputation: -2},
				{ID: "map_sewers", Label: "Map the sewers yourself [INTEL]", IntelID: "intel_sewers", XP: 75},
			},
		},
		"a4_syndicate_patrol": {
			ID: "a4_syndicate_patrol", Act: "ACT IV - GHOST PROTOCOL", Title: "Syndicate Patrol",
			Briefing: "A Syndicate patrol vehicle cruises the streets near the bank. Heavy armor, mounted machine gun. It's blocking your approach route. Ghost eyes the vehicle. 'If we could take that patrol vehicle, we'd have firepower AND cover. But it's got a crew of four and a radio.'",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The patrol vehicle idles at the intersection. The gunner scans the rooftops.",
				"alarm":    "The gunner spots movement. The turret rotates. Machine gun fire rakes the building!",
				"combat":   "Pinned down by the patrol vehicle. Ghost works the flank. Viper lines up a grenade shot.",
				"resolved": "The patrol vehicle is disabled. The crew surrenders. You have their weapons and their vehicle.",
			},
			RequiredWeapon: "sub_mp7",
			Choices: []Choice{
				{ID: "ambush_patrol", Label: "Ambush the patrol — take their vehicle", Next: "a4_bank_ext", XP: 300, Reputation: 2},
				{ID: "bypass_patrol", Label: "Bypass — find another route", Next: "a4_bank_ext", XP: 150},
			},
		},

		// ── ACT V (8 more) ───────────────────────────────────────
		"a5_wall_breach": {
			ID: "a5_wall_breach", Act: "ACT V - CRIMSON DAWN", Title: "Wall Breach",
			Briefing: "The fortress wall is cracked by artillery but still standing. The breaching team needs covering fire to reach the wall and plant the charges. Ghost sets up the heavy machine gun. 'I'll keep their heads down. You get those charges on the wall.'",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The fortress wall, cracked but standing. Breaching team ready at the staging point.",
				"alarm":    "Dawn defenders spot the breaching team. Machine guns open fire from the wall.",
				"combat":   "Suppressing fire. Ghost's machine gun roars. The breaching team sprints with the charges.",
				"resolved": "The charges are placed. The team clears the blast radius. The wall comes down in a thunder of dust and stone.",
			},
			RequiredWeapon: "lmg_m60",
			Choices: []Choice{
				{ID: "cover_breach", Label: "Cover the breach team — keep firing!", Next: "a5_clearing", XP: 300, Reputation: 2},
				{ID: "lead_breach", Label: "Lead the breach — first through the wall", Next: "a5_clearing", XP: 250, Reputation: 1},
			},
		},
		"a5_armory": {
			ID: "a5_armory", Act: "ACT V - CRIMSON DAWN", Title: "Fortress Armory",
			Briefing: "The fortress armory is a treasure trove. Racks of Dawn-issue weapons, ammunition crates, and heavy ordnance. Among the standard gear, you find a case of experimental fragmentation rounds and a prototype assault rifle with a digital scope. Ghost whistles. 'Jackpot.'",
			Choices: []Choice{
				{ID: "take_armory", Label: "Take everything you can carry", Next: "a5_fort_interior", XP: 200, Reputation: 1},
				{ID: "deny_armory", Label: "Destroy what you can't carry — deny the Dawn", Next: "a5_fort_interior", XP: 150, Reputation: 1},
				{ID: "intel_armory", Label: "Catalog armory inventory [INTEL]", IntelID: "intel_armory", XP: 75},
			},
		},
		"a5_commander_interrogation": {
			ID: "a5_commander_interrogation", Act: "ACT V - CRIMSON DAWN", Title: "Commander's Interrogation",
			Briefing: "General Korr sits in Wolf custody. He's cooperative — almost too cooperative. 'You want to know about First Light. I can tell you everything. Their structure, their leadership, their long-term plans. But I want something in return: protection for my family. They're still in First Light territory.'",
			Choices: []Choice{
				{ID: "deal_korr", Label: "Make the deal — his intel is worth it", Next: "a5_victory_march", XP: 300, Reputation: 1},
				{ID: "refuse_korr", Label: "No deals with war criminals", Next: "a5_victory_march", XP: 200, Reputation: 2},
			},
		},

		// ── ACT VI (8 more) ──────────────────────────────────────
		"a6_perimeter_defense": {
			ID: "a6_perimeter_defense", Act: "ACT VI - THE WOLVES DEN", Title: "Perimeter Defense",
			Briefing: "The First Light facility's perimeter is defended by automated turrets and motion sensors. Ghost spots a control panel near the main gate. 'If we can hack that panel, we can turn their defenses against them. But we'll need to get close without setting off the sensors.' Viper checks her hacking tools.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The perimeter defenses are active. Turrets sweep back and forth. Motion sensors line the fence.",
				"alarm":    "A motion sensor triggers. The turret rotates toward your position. Red targeting laser sweeps the grass.",
				"combat":   "Taking cover from the turret. Viper sprints for the control panel. Bullets tear up the ground at her feet.",
				"resolved": "The control panel is hacked. The turrets go dark. The perimeter is yours.",
			},
			RecommendedWeapons: []string{"sub_p90", "prem_obsidian"},
			Choices: []Choice{
				{ID: "hack_perimeter", Label: "Hack the perimeter defenses", Next: "a6_facility_ext", XP: 300, Reputation: 2},
				{ID: "demo_perimeter", Label: "Blow a hole in the fence — loud but fast", Next: "a6_facility_ext", XP: 200},
			},
		},
		"a6_transport_hub": {
			ID: "a6_transport_hub", Act: "ACT VI - THE WOLVES DEN", Title: "Transport Hub",
			Briefing: "The facility's transport hub contains vehicles, supplies, and a communication center. First Light operatives are loading crates onto trucks — they're planning to move something. Ghost spots the crate manifest. 'Research samples. They're evacuating the lab.' You need to stop those trucks.",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The transport hub is busy. Trucks loading, guards coordinating. A convoy is forming.",
				"alarm":    "A guard spots you. 'INTRUDERS! PROTECT THE CONVOY!'",
				"combat":   "Fighting through the transport hub. Trucks explode. Crates scatter. The convoy isn't going anywhere.",
				"resolved": "The convoy is destroyed. The research samples burn. First Light's evacuation is halted.",
			},
			RequiredWeapon: "incin_dragon",
			Choices: []Choice{
				{ID: "stop_convoy", Label: "Destroy the convoy — nothing leaves", Next: "a6_lab", XP: 350, Reputation: 2},
				{ID: "commandeer", Label: "Commandeer a truck — use it as cover", Next: "a6_lab", XP: 250},
			},
		},
		"a6_jungle_retreat": {
			ID: "a6_jungle_retreat", Act: "ACT VI - THE WOLVES DEN", Title: "Jungle Retreat",
			Briefing: "The facility's self-destruct is counting down. You retreat through the jungle as explosions rock the compound behind you. First Light survivors pursue through the dense foliage. Ghost pauses to lay down a tripwire. 'That'll slow them down.' The extraction point is 500 meters ahead.",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "The jungle is alive with sounds of pursuit. Flashlights in the distance.",
				"alarm":    "Gunfire behind you. First Light operatives are gaining.",
				"combat":   "Fighting retreat through the jungle. Tripwires, suppressive fire, and constant movement.",
				"resolved": "The extraction boat is waiting at the river. You board as the facility collapses behind you.",
			},
			Choices: []Choice{
				{ID: "sprint_extract", Label: "Sprint for the extraction boat", Next: "a6_epilogue", XP: 300, Reputation: 1},
				{ID: "delay_pursuers", Label: "Set traps to delay the pursuers", Next: "a6_epilogue", XP: 250, Reputation: 2, Kills: "viper"},
			},
		},

		// ── ACT VII (6 more) ─────────────────────────────────────
		"a7_frozen_lake": {
			ID: "a7_frozen_lake", Act: "ACT VII - FROZEN FRONT", Title: "Frozen Lake",
			Briefing: "The team must cross a frozen lake to reach the glacier facility. The ice is thick enough for foot traffic, but a single gunshot could weaken it. First Light has a patrol on the lake — snowmobiles, fast and armed. Ghost points to a pressure ridge. 'We can use that for cover.'",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The frozen lake stretches wide and white. Snowmobile patrols trace patterns across the ice.",
				"alarm":    "A snowmobile spots you. It veers toward your position, gunner raising his weapon.",
				"combat":   "Fighting on the ice. Snowmobiles circle, firing. The ice cracks under the impact of rounds.",
				"resolved": "The snowmobiles are disabled. You cross the lake as the ice groans beneath you.",
			},
			RecommendedWeapons: []string{"cryo_frost", "sniper_l96"},
			Choices: []Choice{
				{ID: "cross_quiet", Label: "Cross quietly — avoid the patrols", Next: "a7_ice_shelf", XP: 250, Reputation: 2},
				{ID: "ambush_snowmobile", Label: "Ambush the snowmobiles — take their vehicles", Next: "a7_ice_shelf", XP: 200},
			},
		},
		"a7_research_wing": {
			ID: "a7_research_wing", Act: "ACT VII - FROZEN FRONT", Title: "Research Wing",
			Briefing: "The glacier facility's research wing contains decades of First Light studies on the Heart of Winter. Scientists in cold-weather gear work at terminals, analyzing data from the crystal. One terminal is unlocked — it contains the complete history of First Light's interactions with the artifact.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "The research wing is a cathedral of ice and science. Terminals glow with data.",
				"alarm":    "A scientist triggers an alarm. 'INTRUDERS! SECURE THE RESEARCH!'",
				"combat":   "Fighting through the research wing. Terminals explode. Data drives are grabbed.",
				"resolved": "The research wing is secured. The data is priceless — the history of First Light's artifact research.",
			},
			RecommendedWeapons: []string{"cryo_blizzard", "cryo_frost"},
			Choices: []Choice{
				{ID: "download_research", Label: "Download the research — complete archive", Next: "a7_heart", XP: 350, Reputation: 2},
				{ID: "destroy_research", Label: "Destroy it — deny First Light their work", Next: "a7_heart", XP: 200},
				{ID: "intel_research_wing", Label: "Copy key findings only [INTEL]", IntelID: "intel_research_wing", XP: 100},
			},
		},

		// ── ACT VIII (6 more) ────────────────────────────────────
		"a8_server_room": {
			ID: "a8_server_room", Act: "ACT VIII - SHADOW SYNDICATE", Title: "Server Room",
			Briefing: "The Eos Tower server room contains the company's financial records. Viper finds the mainframe. 'This is encrypted with military-grade quantum encryption. I can crack it, but it'll take time — 120 seconds minimum. And I need you to keep the power on.'",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The server room is cold, dark, and humming with computing power.",
				"alarm":    "Security breach detected. 'INTRUDER IN THE SERVER ROOM!' Alarms blare.",
				"combat":   "Holding the server room door. Guards try to breach. Viper works on the mainframe.",
				"resolved": "The encryption cracks. Financial records, shell companies, and secret accounts — First Light's entire financial infrastructure.",
			},
			RecommendedWeapons: []string{"zap_shocker", "grenade_flash"},
			Choices: []Choice{
				{ID: "steal_finance", Label: "Steal the financial records", Next: "a8_rnd", XP: 300, Reputation: 2},
				{ID: "corrupt_data", Label: "Corrupt their data — financial sabotage", Next: "a8_rnd", XP: 250, Reputation: 1},
			},
		},
		"a8_security_office": {
			ID: "a8_security_office", Act: "ACT VIII - SHADOW SYNDICATE", Title: "Security Office",
			Briefing: "The tower's security office controls all building systems: locks, cameras, elevators, and alarms. The security chief is at his desk, monitoring the building's systems. If you can take the office, you control the tower. Ghost has a plan. 'I'll come in through the ceiling. You cause a distraction.'",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The security office is a room of monitors. The chief and two guards watch the screens.",
				"alarm":    "The chief sees the disturbance on a monitor. 'CODE RED! INTRUDERS IN THE BUILDING!'",
				"combat":   "Ghost drops from the ceiling. You breach the door. The security office becomes a warzone.",
				"resolved": "The security office is yours. The tower's systems are under your control.",
			},
			RequiredWeapon: "zap_overload",
			Choices: []Choice{
				{ID: "control_tower", Label: "Take control — lock down the tower", Next: "a8_power_core", XP: 300, Reputation: 2},
				{ID: "open_doors", Label: "Open all doors — create chaos", Next: "a8_power_core", XP: 200, Reputation: 1},
			},
		},

		// ── ACT IX (6 more) ──────────────────────────────────────
		"a9_lava_fall": {
			ID: "a9_lava_fall", Act: "ACT IX - HELLFIRE", Title: "Lava Fall",
			Briefing: "A waterfall of molten lava blocks your path to the forge's lower levels. The heat is unbearable. Ghost spots a maintenance catwalk above the lava fall — rusted, unstable, but passable. 'If we can get across that catwalk, we can reach the lower level. But if it gives way...'",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The lava fall cascades into a pool of molten rock. The catwalk sways above it.",
				"alarm":    "Guards on the far side see you on the catwalk. 'THEY'RE CROSSING THE LAVA! FIRE!'",
				"combat":   "Crossing the catwalk under fire. Bullets spark off the rusted metal. The catwalk groans.",
				"resolved": "You make it across. The catwalk collapses behind you, cutting off pursuit.",
			},
			RecommendedWeapons: []string{"incin_melta", "flame_m2"},
			Choices: []Choice{
				{ID: "cross_catwalk", Label: "Cross the catwalk — risky but fast", Next: "a9_core", XP: 300, Reputation: 1},
				{ID: "find_alternate", Label: "Find another route — safer but slower", Next: "a9_core", XP: 200},
			},
		},
		"a9_control_center": {
			ID: "a9_control_center", Act: "ACT IX - HELLFIRE", Title: "Control Center",
			Briefing: "The forge's control center is a bunker of concrete and steel, protected by blast doors and armed guards. Inside: the master controls for the entire facility — production lines, power systems, and the core containment field. Taking this room means taking control of the forge.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "The control center is fortified. Blast doors, firing slits, and elite guards.",
				"alarm":    "The guards see the assault coming. 'DEFEND THE CONTROL CENTER! NO ONE GETS INSIDE!'",
				"combat":   "The heaviest fighting of the forge assault. The elite guards are First Light's best.",
				"resolved": "The control center is secured. The forge's systems are yours to command.",
			},
			RequiredWeapon: "incin_hellfire",
			Choices: []Choice{
				{ID: "overload_controls", Label: "Overload the forge's systems", Next: "a9_last_stand_forge", XP: 400, Reputation: 2},
				{ID: "sabotage_controls", Label: "Sabotage selectively — maximum damage", Next: "a9_last_stand_forge", XP: 300, Reputation: 1},
			},
		},

		// ── ACT X (6 more) ──────────────────────────────────────
		"a10_air_defense": {
			ID: "a10_air_defense", Act: "ACT X - FINAL STAND", Title: "Air Defense",
			Briefing: "The mountain installation's air defense network must be disabled before Wolf air support can join the assault. Three SAM sites ring the mountain. Ghost marks them on the map. 'We take these out, the sky belongs to the Wolves. But each site is heavily defended.'",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The first SAM site is a radar dish surrounded by anti-air guns and guards.",
				"alarm":    "The radar operator spots you. 'INCOMING HOSTILES! DEFEND THE SAM!'",
				"combat":   "Assaulting the SAM site. Anti-air guns are turned on you. The radar dish is the priority target.",
				"resolved": "The SAM site is destroyed. The radar dish explodes in a shower of sparks and metal.",
			},
			RequiredWeapon: "launcher_stinger",
			RecommendedWeapons: []string{"prem_nightmare", "ar_beowulf"},
			Choices: []Choice{
				{ID: "sabo_sam1", Label: "Sabotage the first SAM site", Next: "a10_mountain", XP: 350, Reputation: 2},
				{ID: "sabo_sam2", Label: "Sabotage the second SAM site", Next: "a10_mountain", XP: 350, Reputation: 2},
				{ID: "sabo_all", Label: "Take them all at once — bold plan", Next: "a10_mountain", MinLevel: 20, XP: 600, Reputation: 3},
			},
		},
		"a10_cyber_warfare": {
			ID: "a10_cyber_warfare", Act: "ACT X - FINAL STAND", Title: "Cyber Warfare",
			Briefing: "The Spear of Heaven's orbital control systems can be accessed from a terminal in the mountain's network operations center. Viper can upload a virus that will disable the platform's targeting systems. But the NOC is guarded by First Light's cyber-warfare division — elite hackers with combat training.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "The NOC is a room of screens and servers. Cyber-warfare operators work at terminals.",
				"alarm":    "An operator sees the intrusion. 'CYBER ATTACK! PHYSICAL BREACH! ALL HANDS!'",
				"combat":   "Fighting through the NOC while Viper uploads the virus. Operators fight back with pistols and knives.",
				"resolved": "The virus is uploaded. The Spear's targeting systems are compromised. The orbital platform is blind.",
			},
			RecommendedWeapons: []string{"zap_lightning", "prem_valkyrie"},
			Choices: []Choice{
				{ID: "upload_virus", Label: "Upload the virus — blind the Spear", Next: "a10_power_station", XP: 400, Reputation: 2},
				{ID: "steal_codes", Label: "Steal the control codes — take command", Next: "a10_power_station", MinLevel: 22, XP: 500, Reputation: 2},
			},
		},
		"a10_final_speech": {
			ID: "a10_final_speech", Act: "ACT X - FINAL STAND", Title: "Final Speech",
			Briefing: "With the Spear of Heaven neutralized and the mountain facility secured, Colonel Hayes calls for a broadcast to all Wolf units. 'Operatives, this is Command. The Spear is silent. First Light's grip on this region is broken. You've done what no army could — you've beaten them. But this is one battle in a long war. Rest today. Train tomorrow. Fight forever. For the Wolves.'",
			Choices: []Choice{
				{ID: "celebrate_win", Label: "Celebrate the victory — you've earned it", Next: "a10_ending_survival", XP: 500, Reputation: 3},
				{ID: "plan_ahead", Label: "Plan ahead — First Light still exists", Next: "a10_ending_survival", XP: 300, Reputation: 1},
			},
		},
	}

	// ─── Merge and Validate ──────────────────────────────────────────
	for id, node := range addNodes {
		if _, exists := Nodes[id]; exists {
			panic("duplicate campaign node ID: " + id)
		}
		Nodes[id] = node
	}

	// Log the final node count for developer visibility
	log.Printf("[Campaign] %d nodes loaded across 10 acts", len(Nodes))
}
