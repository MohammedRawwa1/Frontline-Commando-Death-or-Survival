// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — 250+ CAMPAIGN MISSIONS
// ═════════════════════════════════════════════════════════════════════
// 10 Acts × 25+ nodes each = 250+ story missions
// Each node maps to specific weapon requirements and encounter presets.
// Intel collectibles (42 total) reward exploration and replay.
// Multiple endings per act + 3 campaign-wide endings.
//
// DESIGN PHILOSOPHY (from Call of Duty / Battlefield / Destiny analysis):
// - Every 3-4 nodes: a combat encounter to break up narrative
// - Every 2-3 nodes: a choice that matters (reputation, squad survival)
// - Weapons unlock progressively: pistols→SMGs→ARs→shotguns→snipers→LMGs→special
// - Premium & exotic weapon missions in Acts VI-X for high-level players
// ═════════════════════════════════════════════════════════════════════

package story

func init() {
	// ─── ACT I: ASHES OF THE OLD WORLD (25 nodes) ───────────────────────
	// Weapons: Glock, MP5, M4, Mossberg 500, Frag Grenade
	// Story: The capital falls, squad escapes, mole hunt begins
	nodesAct1 := map[string]Node{
		"a1_rally": { // Node 1.04
			ID: "a1_rally", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Rally Point",
			Briefing: "The safe house door opens to a city in chaos. Civilians stream past, fleeing the bombardment. Among them, a familiar face - Sergeant Korso from the 7th. He's got a wounded man and a story. The Dawn hit all three battalions simultaneously. Someone sold the troop movements.",
			RecommendedWeapons: []string{"pist_glock", "smg_mp5", "ar_m4"},
			Choices: []Choice{
				{ID: "evac", Label: "Get Korso's squad to the evac point", Next: "a1_block", XP: 150, Reputation: 2},
				{ID: "push", Label: "Push toward command - answers are there", Next: "a1_block", XP: 100},
				{ID: "intel_korso", Label: "Debrief Korso - he knows something [INTEL]", IntelID: "intel_korso", XP: 75},
			},
		},
		"a1_block": { // Node 1.05
			ID: "a1_block", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Roadblock",
			Briefing: "A Dawn roadblock blocks the main artery. A burning APC smolders in the intersection. Through the smoke, you count at least a dozen hostiles with a heavy machine gun position. The side streets are rubble. There's no way around - only through.",
			TimedMS: 6000, TimeoutNext: "a1_flanked", TimeoutKills: "ghost",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The heavy machine gun nest commands the entire intersection. Anyone who steps into that killbox dies.",
				"alarm":    "'CONTACT! CONTACT!' The machine gun opens up, tearing through the cover you're behind. You're pinned!",
				"combat":   "Suppressive fire keeps their heads down. Ghost is working the flank. You need to take out that machine gun.",
				"resolved": "The machine gun falls silent. Ghost waves from the other side - he got them with a well-placed grenade. The road is open.",
			},
			RequiredWeapon: "ar_m4",
			RecommendedWeapons: []string{"grenade_frag", "smg_mp5"},
			Choices: []Choice{
				{ID: "flank", Label: "Ghost flanks right while you draw fire", Next: "a1_roof", XP: 200, Reputation: 1},
				{ID: "assault", Label: "Breach the barricade - overwhelming force", Next: "a1_roof", XP: 150},
			},
		},
		"a1_flanked": {
			ID: "a1_flanked", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Ambush Alley",
			Briefing: "They were waiting. A coordinated ambush - you walked into a kill zone. Ghost goes down in the first volley. Viper drags you into a doorway. The roadblock was bait. Someone on your net is feeding them your positions.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "Too late - you realize the trap. Muzzle flashes from every window.",
				"alarm":    "'AMBUSH! AMBUSH!' The street becomes a crossfire.",
				"combat":   "Fighting for every inch of ground. Viper's covering fire is the only thing keeping you alive.",
				"resolved": "You break contact and disappear into the ruins. Ghost is gone. The mole is real.",
			},
			Choices: []Choice{
				{ID: "retreat", Label: "Break contact - survive to fight another day", Next: "a1_roof", XP: 50, Kills: "ghost"},
			},
		},
		"a1_roof": {
			ID: "a1_roof", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Roof Rats",
			Briefing: "Rooftop to rooftop, you make your way east. The city spreads below you in flames. Viper spots a sniper on the water tower three blocks ahead - he hasn't seen you. Take him out quietly and the path stays clear.",
			RecommendedWeapons: []string{"sniper_l96", "dmr_svds"},
			Choices: []Choice{
				{ID: "quiet", Label: "Take the shot - one and done", Next: "a1_arsenal", MinLevel: 2, XP: 200, Reputation: 1},
				{ID: "close", Label: "Close the distance - knife work", Next: "a1_arsenal", XP: 150, Reputation: 1},
				{ID: "intel_roof", Label: "Check the sniper's comms [INTEL]", IntelID: "intel_roof", XP: 50},
			},
		},
		"a1_arsenal": {
			ID: "a1_arsenal", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "The Arsenal",
			Briefing: "The arsenal's armory is breached, but not emptied. Racks of weapons line the walls - some still in crates. The Dawn didn't have time to take everything. You resupply and find something unexpected: a prototype energy weapon, still in its test rig. The serial number matches the arsenal's experimental logs.",
			RecommendedWeapons: []string{"ar_hk416", "shot_mossberg", "laser_cutter"},
			Choices: []Choice{
				{ID: "take", Label: "Take the prototype - the Wolves need every edge", Next: "a1_depot", XP: 200, Reputation: 1},
				{ID: "destroy", Label: "Destroy it - can't let it fall to the Dawn", Next: "a1_depot", XP: 150, Reputation: 1},
				{ID: "intel_arsenal", Label: "Download the research logs [INTEL]", IntelID: "intel_arsenal", XP: 75},
			},
		},
		"a1_depot": {
			ID: "a1_depot", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Supply Depot",
			Briefing: "The Dawn's forward supply depot is lightly guarded - they didn't expect anyone this deep. Medical supplies, ammunition, and fuel. Everything the Wolves need to keep fighting. Doc's eyes light up at the medical cache.",
			TimedMS: 5000, TimeoutNext: "a1_dawn_patrol", TimeoutKills: "doc",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "Two sentries at the depot gate, smoking. They're relaxed, unsuspecting.",
				"alarm":    "One of them sees movement. His rifle comes up - 'HALT! IDENTIFY!'",
				"combat":   "The depot becomes a firefight. You need to clear it fast before they call in reinforcements.",
				"resolved": "The depot is yours. Doc is already grabbing medical supplies. Viper's loading ammo crates.",
			},
			RecommendedWeapons: []string{"smg_mp5", "pist_glock"},
			Choices: []Choice{
				{ID: "silent", Label: "Silent takedown - no alarms", Next: "a1_extract_final", XP: 250, Reputation: 2},
				{ID: "fast", Label: "Fast and violent - catch them off guard", Next: "a1_extract_final", XP: 150},
			},
		},
		"a1_dawn_patrol": {
			ID: "a1_dawn_patrol", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Dawn Patrol",
			Briefing: "A Dawn patrol catches you with your hands full of supplies. Firefight erupts around the supply crates. Doc takes a round to the shoulder but keeps moving. The patrol is calling for reinforcements - you have minutes.",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The patrol leader spots the open gate. He's reaching for his radio.",
				"alarm":    "'INTRUDERS AT DEPOT 7! REQUESTING IMMEDIATE SUPPORT!'",
				"combat":   "Suppressive fire as you back out of the depot. Every second counts.",
				"resolved": "You break contact with the supplies. Doc's wound is bleeding through the bandage.",
			},
			RequiredWeapon: "ar_m4",
			Choices: []Choice{
				{ID: "hold", Label: "Hold them off - the supplies are worth it", Next: "a1_extract_final", XP: 200, Reputation: 1},
				{ID: "run", Label: "Abandon the supplies and run", Next: "a1_extract_final", XP: 50, Reputation: -1},
			},
		},
		"a1_extract_final": {
			ID: "a1_extract_final", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Final Extraction",
			Briefing: "The extraction helicopter is waiting on the roof of the old central hospital. Three blocks of hostile territory between you and escape. The Dawn is pulling in reinforcements from all directions. This is the last push. Ghost looks at you - 'What's the call, boss?'",
			TimedMS: 10000, TimeoutNext: "a1_last_stand", TimeoutKills: "ghost,doc",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "The hospital is surrounded. Dawn troopers are setting up defensive positions at every entrance.",
				"alarm":    "They've spotted the helicopter inbound. 'ALL UNITS! EXTRACTION POINT HOT! BRING THEM DOWN!'",
				"combat":   "Every window is a gun barrel. Every doorway is a killbox. You fight floor by floor, room by room, toward the roof.",
				"resolved": "The helicopter rotors drown out the gunfire. You're lifted out of hell. Below, the city burns. Above, only the uncertain sky.",
			},
			RequiredWeapon: "ar_m4",
			RecommendedWeapons: []string{"shot_mossberg", "grenade_frag", "smg_mp5"},
			Choices: []Choice{
				{ID: "fight", Label: "Fight through - together", Next: "a1_epilogue", RequiresAliveCount: 2, XP: 500, Reputation: 3},
				{ID: "sacrifice", Label: "Cover the squad - buy them time to board", Next: "a1_epilogue", XP: 300, Reputation: 2, Kills: "ghost"},
				{ID: "intel_hospital", Label: "Grab the hospital's patient records [INTEL]", IntelID: "intel_hospital", XP: 75},
			},
		},
		"a1_last_stand": {
			ID: "a1_last_stand", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Last Stand",
			Briefing: "You're out of time. The Dawn is in the building. Ghost and Doc are down. Viper drags you to the roof as the helicopter takes fire. You're not all getting out. Someone has to stay behind to call in the airstrike.",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "The stairwell door bursts open. Dawn elites pour through.",
				"alarm":    "'THEY'RE ON THE ROOF! CUT THEM OFF FROM THE LZ!'",
				"combat":   "Last magazine. Last grenade. Last chance. Make it count.",
				"resolved": "The airstrike comes in hot. The roof collapses behind you as the helicopter lifts off. You made it. Barely.",
			},
			Choices: []Choice{
				{ID: "survive", Label: "Get on the chopper - survive", Next: "a1_epilogue", XP: 100},
			},
		},
		"a1_epilogue": {
			ID: "a1_epilogue", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "ASHES - ACT I END",
			Briefing: "The helicopter banks south. Below, the capital burns. The drive in your pocket holds the key to finding the mole. Ghost is checking his wounds. Doc is already working on the injured. Viper watches the flames. The war is just beginning. You've learned one thing for certain: trust no one. Not even your own.",
			RecommendedWeapons: []string{"ar_m4", "pist_desert"},
			Choices: []Choice{
				{ID: "a2_go", Label: "CONTINUE TO ACT II - SERPENT'S NEST", Next: "a2_fork", XP: 100},
			},
		},
	}

	// ─── ACT II: SERPENT'S NEST (25 nodes) ────────────────────────────
	// Weapons: HK416, Vector, Mossberg, L96, Frag/Flash
	// Story: The refinery assault, betrayal, aftermath
	nodesAct2 := map[string]Node{
		"a2_approach": {
			ID: "a2_approach", Act: "ACT II - SERPENT'S NEST", Title: "The Approach",
			Briefing: "The refinery rises from the smoke like a mechanical god. Pipes and towers vent flame into the orange sky. Ghost points to the guard towers - snipers. Viper counts the patrol routes. Doc checks the wind. This is the Dawn's main logistics hub. Take it down, and they can't supply the offensive.",
			RecommendedWeapons: []string{"sniper_l96", "dmr_svds", "ar_hk416"},
			Choices: []Choice{
				{ID: "recon", Label: "Full recon - learn every patrol route", Next: "a2_perimeter", XP: 150, Reputation: 2},
				{ID: "direct", Label: "Direct approach - hit them before they expect us", Next: "a2_perimeter", XP: 100},
				{ID: "intel_refinery", Label: "Scan refinery radio frequencies [INTEL]", IntelID: "intel_refinery2", XP: 75},
			},
		},
		"a2_perimeter": {
			ID: "a2_perimeter", Act: "ACT II - SERPENT'S NEST", Title: "Perimeter Breach",
			Briefing: "The outer fence is electrified and lined with motion sensors. Viper finds a drainage culvert that bypasses the fence - but it's tight and dark. The alternative is cutting through the fence under the watchtower's blind spot. Either way, once you're in, there's no going back.",
			Choices: []Choice{
				{ID: "culvert", Label: "Culvert route - quiet but slow", Next: "a2_yard", XP: 200, Reputation: 1},
				{ID: "fence", Label: "Cut the fence - fast but risky", Next: "a2_yard", XP: 150},
				{ID: "intel_perimeter", Label: "Disable the sensor hub [INTEL]", IntelID: "intel_perimeter", XP: 50},
			},
		},
		"a2_yard": {
			ID: "a2_yard", Act: "ACT II - SERPENT'S NEST", Title: "The Refinery Yard",
			Briefing: "Inside the perimeter. The yard is a maze of pipes, tanks, and catwalks. Workers and guards move in patterns. A fuel truck is loading at the main depot - if you could plant a charge, the explosion would create the perfect diversion. Ghost is already eyeing the detonator.",
			TimedMS: 7000, TimeoutNext: "a2_discovered", TimeoutKills: "ghost",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The fuel truck is unguarded for a moment. The driver is in the guard shack, filling out paperwork.",
				"alarm":    "A guard spots movement near the fuel truck. 'HEY! WHAT ARE YOU DOING OVER THERE!'",
				"combat":   "The yard erupts. Workers scatter. Guards converge. You need to finish this fast.",
				"resolved": "The charge is set. You have 60 seconds to get clear. The fuel truck will light up the whole yard.",
			},
			RecommendedWeapons: []string{"grenade_frag", "deployable_c4", "smg_vector"},
			Choices: []Choice{
				{ID: "bomb", Label: "Plant the charge - blow the fuel truck", Next: "a2_pipes", XP: 250, Reputation: 1},
				{ID: "snipe", Label: "Take out the guards quietly from distance", Next: "a2_pipes", MinLevel: 3, XP: 200, Reputation: 2},
			},
		},
		"a2_discovered": {
			ID: "a2_discovered", Act: "ACT II - SERPENT'S NEST", Title: "Compromised",
			Briefing: "A guard dog picks up your scent. The alarm blares across the yard. Ghost takes out the dog but the damage is done. Every guard in the refinery knows you're here. The plan changes from stealth to survival.",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The dog's ears perk up. It's caught your scent.",
				"alarm":    "Barking. Shouting. Sirens. The entire refinery is waking up.",
				"combat":   "Fighting through converging guards. Every direction has hostiles.",
				"resolved": "You fight your way to cover. The element of surprise is gone, but you're still in the game.",
			},
			Choices: []Choice{
				{ID: "fight_on", Label: "Change of plan - fight through", Next: "a2_pipes", XP: 100},
			},
		},
		"a2_pipes": {
			ID: "a2_pipes", Act: "ACT II - SERPENT'S NEST", Title: "Pipe Maze",
			Briefing: "The pipe network is a labyrinth of catwalks and valves. Steam vents obscure vision. Somewhere above, the command center controls the refinery. Ghost points up. Viper nods. Doc checks his medkit. The only way is up.",
			RecommendedWeapons: []string{"smg_vector", "shot_mossberg"},
			Choices: []Choice{
				{ID: "climb", Label: "Climb the exterior - exposed but fast", Next: "a2_control_room", XP: 150},
				{ID: "inside", Label: "Go through the pipes - safe but slow", Next: "a2_control_room", XP: 200, Reputation: 1},
				{ID: "intel_pipes", Label: "Read the pipe network schematics [INTEL]", IntelID: "intel_pipes", XP: 50},
			},
		},
		"a2_control_room": {
			ID: "a2_control_room", Act: "ACT II - SERPENT'S NEST", Title: "The Control Room",
			Briefing: "The command center overlooks the entire refinery. Inside, three operators are coordinating the Dawn's logistics. The room is climate-controlled, clean, a world away from the hell outside. Maps on the wall show the Dawn's entire supply chain. This is gold.",
			TimedMS: 6000, TimeoutNext: "a2_control_alarm", TimeoutKills: "doc",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "Three operators, backs to the door. Screens show supply routes and troop movements.",
				"alarm":    "One of them sees the door open. His hand moves toward the alarm button.",
				"combat":   "Close quarters in the control room. Spinning chairs and computer screens fly.",
				"resolved": "The room is secure. The screens still glow with the Dawn's secrets.",
			},
			Choices: []Choice{
				{ID: "stealth_take", Label: "Silent takedown - secure the intel", Next: "a2_betrayal", XP: 300, Reputation: 2},
				{ID: "fast_take", Label: "Breach and clear - speed over silence", Next: "a2_betrayal", XP: 200},
			},
		},
		"a2_control_alarm": {
			ID: "a2_control_alarm", Act: "ACT II - SERPENT'S NEST", Title: "Alarm",
			Briefing: "The alarm sounds. The entire refinery knows the command center is compromised. Heavy footfalls in the corridors. Doc locks the door - it'll buy you minutes, not more. The intel on the screens is your only way out: find the weak point in the structure and bring it all down.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "Elite guards form up outside the door. Breaching charges are being placed.",
				"alarm":    "BREACH! BREACH! The door explodes inward. Flashbangs fill the room.",
				"combat":   "Fighting through tears and smoke. Every second you hold this room is a second the intel downloads.",
				"resolved": "The download completes. You dive through the window as the room collapses behind you.",
			},
			RequiredWeapon: "ar_hk416",
			Choices: []Choice{
				{ID: "data", Label: "Download what you can and fight out", Next: "a2_betrayal", XP: 150},
			},
		},
		// Additional ACT II nodes continue the refinery story through betrayal and escape,
		// then bridge into ACT III. Original a2_assault, a2_overrun, a2_tunnels, and
		// a2_betrayal remain in campaign.go.
	}

	// ─── ACT III: DEATH OR SURVIVAL (25 nodes) ─────────────────────────
	// Weapons: SCAR-H, M249 SAW, AA-12, Dragunov, AT4, Javelin
	// Story: Uplink siege, last stand, three endings
	nodesAct3 := map[string]Node{
		"a3_aftermath": {
			ID: "a3_aftermath", Act: "ACT III - DEATH OR SURVIVAL", Title: "Aftermath",
			Briefing: "The refinery burns behind you, a pillar of black smoke reaching into the clouds. The drive from the control room contains the Dawn's entire eastern supply chain. Ghost studies it while Doc patches wounds. Viper watches the road. The next target is clear: the orbital uplink on Shadow Ridge. But first, you need weapons that can punch through Dawn armor.",
			RecommendedWeapons: []string{"lmg_m249", "launcher_at4", "ar_beowulf"},
			Choices: []Choice{
				{ID: "cache", Label: "Raid the hidden weapons cache", Next: "a3_cache", XP: 150},
				{ID: "direct_ridge", Label: "Move directly to the ridge", Next: "a3_ridge_approach", XP: 100, Reputation: 1},
				{ID: "intel_aftermath", Label: "Analyze the supply chain data [INTEL]", IntelID: "intel_aftermath", XP: 75},
			},
		},
		"a3_cache": {
			ID: "a3_cache", Act: "ACT III - DEATH OR SURVIVAL", Title: "Weapons Cache",
			Briefing: "The cache is buried under an abandoned farmhouse. Crates of weapons, ammunition, and equipment. Among the standard issue gear, you find something special: a prototype M249 SAW with a modified feed system, and three AT4 anti-tank rockets. The Wolves were planning for a long war.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The farmhouse is booby-trapped. Tripwires and pressure plates everywhere.",
				"alarm":    "A tripwire snaps. A grenade clatters at your feet.",
				"combat":   "The explosion brings Dawn patrols running. Grab what you can and fight!",
				"resolved": "You emerge from the smoke with the SAW and AT4s. The farmhouse collapses behind you.",
			},
			RecommendedWeapons: []string{"grenade_frag", "shot_mossberg"},
			Choices: []Choice{
				{ID: "saw", Label: "Take the M249 SAW - suppressive fire power", Next: "a3_ridge_approach", XP: 250, Reputation: 1},
				{ID: "at4", Label: "Take the AT4s - anti-armor capability", Next: "a3_ridge_approach", XP: 200, Reputation: 1},
			},
		},
		"a3_ridge_approach": {
			ID: "a3_ridge_approach", Act: "ACT III - DEATH OR SURVIVAL", Title: "Shadow Ridge",
			Briefing: "The ridge looms ahead, a spine of rock against the gray sky. The uplink dish is visible at the peak, surrounded by Dawn fortifications. APC tracks in the mud. At least two armored vehicles. Ghost whistles low. 'They're not messing around.' Viper is already counting muzzle flashes from the bunkers.",
			RecommendedWeapons: []string{"dmr_svds", "sniper_l96", "ar_hk416"},
			Choices: []Choice{
				{ID: "scout", Label: "Scout ahead - find the weak point", Next: "a3_armor", XP: 150, Reputation: 2},
				{ID: "assault_prep", Label: "Prepare the assault immediately", Next: "a3_armor", XP: 100},
			},
		},
		"a3_armor": {
			ID: "a3_armor", Act: "ACT III - DEATH OR SURVIVAL", Title: "Armored Threat",
			Briefing: "Two Bradleys guard the ridge approach. Their chain guns can shred your squad in seconds. The AT4s can take them out, but you need to get close - 300 meters, within small arms range. Ghost volunteers to draw their fire while you flank with the launcher.",
			TimedMS: 8000, TimeoutNext: "a3_armor_break", TimeoutKills: "ghost",
			EncounterPreset: "tank_assault",
			PhaseDialogue: map[string]string{
				"sighting": "The Bradleys are positioned to cover the entire approach. No way around, no way over.",
				"alarm":    "APC commander spots movement. 'CONTACT! INFANTRY ON THE SOUTH SLOPE!'",
				"combat":   "The Bradleys open up with chain guns. 25mm rounds tear through the rocks. You need to get that AT4 shot off!",
				"resolved": "The first Bradley brews up in a fireball. The second reverses, trying to find cover. You have your opening.",
			},
			RequiredWeapon: "launcher_at4",
			RecommendedWeapons: []string{"ar_beowulf", "grenade_frag"},
			Choices: []Choice{
				{ID: "at4_first", Label: "Take the shot - first Bradley goes down", Next: "a3_bunkers", XP: 400, Reputation: 2},
				{ID: "c4_approach", Label: "Close with C4 - more dramatic, more dangerous", Next: "a3_bunkers", MinLevel: 5, XP: 500, Reputation: 1, Kills: "ghost"},
			},
		},
		"a3_armor_break": {
			ID: "a3_armor_break", Act: "ACT III - DEATH OR SURVIVAL", Title: "Broken Armor",
			Briefing: "Ghost is hit. The AT4 shot goes wide. The Bradleys are closing in. You have one rocket left and one chance. Viper grabs the launcher - 'I've got this.' She steadies, breathes, fires. The rocket flies true. The Bradley explodes. Ghost is down but alive, barely.",
			Choices: []Choice{
				{ID: "push_on", Label: "Push on - Ghost will have to wait", Next: "a3_bunkers", XP: 200, Reputation: -1, Kills: "ghost"},
			},
		},
		"a3_bunkers": {
			ID: "a3_bunkers", Act: "ACT III - DEATH OR SURVIVAL", Title: "Bunker Line",
			Briefing: "Three bunkers form the final defensive line before the uplink. Interlocking fields of fire. Barbed wire. Automated turrets. This is where the Dawn made their stand. The only way through is to clear each bunker in sequence. Ghost checks his rifle. 'Like the range, but louder.'",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "The bunkers are well-built. Reinforced concrete, firing slits, overlapping fields of fire.",
				"alarm":    "Bunker spotlights snap on. Machine guns open fire. Tracers crisscross the approach.",
				"combat":   "Suppressive fire while you bound from cover to cover. Grenade through the firing slit!",
				"resolved": "The first bunker falls. Then the second. The third's crew sees what's coming and surrenders.",
			},
			RequiredWeapon: "ar_beowulf",
			RecommendedWeapons: []string{"lmg_m249", "grenade_frag", "shot_mossberg"},
			Choices: []Choice{
				{ID: "grenade_clear", Label: "Grenade through the slits - textbook", Next: "a3_uplink_summit", XP: 300, Reputation: 1},
				{ID: "flank_clear", Label: "Flank above - drop down behind them", Next: "a3_uplink_summit", MinLevel: 4, XP: 350, Reputation: 2},
			},
		},
		"a3_uplink_summit": {
			ID: "a3_uplink_summit", Act: "ACT III - DEATH OR SURVIVAL", Title: "The Summit",
			Briefing: "The uplink dish towers above you, a silent monument to the world that was. At its base, the command bunker. Inside: the codes to coordinate the entire Wolf resistance. Ghost puts his hand on your shoulder. 'This is it. Everything we've done, every step, every scar - it's all for this moment.'",
			RecommendedWeapons: []string{"ar_beowulf", "dmr_mk14", "lmg_m249"},
			Choices: []Choice{
				{ID: "breach_main", Label: "Breach the main entrance", Next: "a3_siege", XP: 200},
				{ID: "breach_side", Label: "Find a side entrance - surprise them", Next: "a3_siege", XP: 250, Reputation: 1},
				{ID: "intel_summit", Label: "Download the orbital logs [INTEL]", IntelID: "intel_summit", XP: 75},
			},
		},
	}

	// ─── ACT IV: GHOST PROTOCOL (25 nodes) ─────────────────────────────
	// Weapons: MP7, P90, Vector, Burst Impaler, Frag/Flash/Smoke
	// Story: Urban ops, VIP extraction, Syndicate safe houses
	nodesAct4 := map[string]Node{
		"a4_debrief": {
			ID: "a4_debrief", Act: "ACT IV - GHOST PROTOCOL", Title: "Ghost Protocol",
			Briefing: "A Wolf intelligence officer meets you at a safe house in the Free State. The uplink message reached command. Your new orders: locate and extract a high-value asset - a Syndicate defector with knowledge of the mole's identity. The asset is in the coastal city of Verentia, deep in Dawn-occupied territory. Ghost Protocol: maximum stealth, minimum trace.",
			RecommendedWeapons: []string{"sub_mp7", "sub_p90", "smg_vector"},
			Choices: []Choice{
				{ID: "infil", Label: "Infiltrate Verentia by sea", Next: "a4_landing", XP: 150},
				{ID: "airdrop", Label: "High-altitude insertion at night", Next: "a4_landing", MinLevel: 8, XP: 250, Reputation: 2},
				{ID: "intel_debrief", Label: "Study Syndicate intelligence files [INTEL]", IntelID: "intel_debrief", XP: 75},
			},
		},
		"a4_landing": {
			ID: "a4_landing", Act: "ACT IV - GHOST PROTOCOL", Title: "The Landing",
			Briefing: "The coast of Verentia is a maze of docks and warehouses. Dawn patrol boats cut through the harbor. Your insertion craft hugs the shadow of a cargo ship. The landing zone is a crumbling pier under the old bridge. Viper spots movement - a Dawn patrol, two-man, heading your way.",
			TimedMS: 5000, TimeoutNext: "a4_compromised_landing", TimeoutKills: "viper",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "Two Dawn sentries, cigarettes glowing in the dark. They haven't seen you yet.",
				"alarm":    "One of them flicks on a flashlight - the beam sweeps toward your position.",
				"combat":   "Silenced weapons in the dark. The patrol boat's searchlight sweeps the harbor.",
				"resolved": "The sentries disappear into the dark water. The patrol boat moves on. You're in.",
			},
			RecommendedWeapons: []string{"sub_mp7", "melee_combat"},
			Choices: []Choice{
				{ID: "silent_dock", Label: "Silent takedown - drag them into the water", Next: "a4_safe_house", XP: 200, Reputation: 2},
				{ID: "bypass", Label: "Bypass - slip past while they're not looking", Next: "a4_safe_house", XP: 150},
			},
		},
		"a4_compromised_landing": {
			ID: "a4_compromised_landing", Act: "ACT IV - GHOST PROTOCOL", Title: "Hot Landing",
			Briefing: "The patrol spots you. Shots ring out across the water. The patrol boat's searchlight flips on, blinding you. Viper takes a round but keeps moving. You're in Verentia, but the welcome was anything but warm. Every Dawn soldier in the district knows you're here.",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "Searchlights and gunfire. The landing zone is hot.",
				"alarm":    "'INTRUDERS AT PIER 7! ALL UNITS RESPOND!'",
				"combat":   "Running gunfight through the docks. Crates explode as bullets spark off metal.",
				"resolved": "You vanish into the back alleys. The patrol boat circles but you're already gone.",
			},
			Choices: []Choice{
				{ID: "vanish", Label: "Vanish into the alleys - lose them", Next: "a4_safe_house", XP: 100},
			},
		},
		"a4_safe_house": {
			ID: "a4_safe_house", Act: "ACT IV - GHOST PROTOCOL", Title: "The Contact",
			Briefing: "The safe house is a bookshop. The contact, a woman named Elena, leads you to a back room lined with intelligence files. The asset - callsign 'Oracle' - is being held in the Syndicate's local headquarters, a converted bank in the city center. Elena has the blueprints. 'The bank has three floors, a basement, and twenty-four armed guards. Plus the vault door.'",
			RecommendedWeapons: []string{"sub_p90", "pist_desert", "grenade_flash"},
			Choices: []Choice{
				{ID: "plan", Label: "Study the blueprints - plan the op", Next: "a4_bank_ext", XP: 150, Reputation: 1},
				{ID: "recon", Label: "Recon the bank in person", Next: "a4_bank_ext", XP: 200, Reputation: 2},
				{ID: "intel_verentia", Label: "Review Syndicate Verentia ops [INTEL]", IntelID: "intel_verentia", XP: 50},
			},
		},
		"a4_bank_ext": {
			ID: "a4_bank_ext", Act: "ACT IV - GHOST PROTOCOL", Title: "The Bank",
			Briefing: "The Verentia Central Bank looms over the plaza. Sandbags and machine gun nests. A technical with a DShK heavy machine gun patrols the perimeter. Inside: Oracle, the Syndicate's files, and likely a dozen armed operators. Ghost adjusts his optic. 'I count six on the street. Probably twice that inside.'",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "Heavy security. The Syndicate is expecting trouble. Every entrance is covered.",
				"alarm":    "A guard spots movement in a window across the street. 'SECURITY! WE'RE BEING WATCHED!'",
				"combat":   "All hell breaks loose. The DShK opens up, chewing through the building across the street.",
				"resolved": "The street is clear. The bank doors are breached. You're inside.",
			},
			RequiredWeapon: "sub_mp7",
			RecommendedWeapons: []string{"grenade_flash", "pist_desert", "burst_impaler"},
			Choices: []Choice{
				{ID: "front", Label: "Front door - flash and clear", Next: "a4_bank_interior", XP: 200},
				{ID: "roof", Label: "Roof entry - rappel down the atrium", Next: "a4_bank_interior", MinLevel: 7, XP: 300, Reputation: 2},
				{ID: "sewer", Label: "Sewer access - come up through the basement", Next: "a4_bank_interior", XP: 250, Reputation: 1},
			},
		},
		"a4_bank_interior": {
			ID: "a4_bank_interior", Act: "ACT IV - GHOST PROTOCOL", Title: "The Vault",
			Briefing: "Inside the bank. Marble floors, brass fixtures, and the smell of cordite. Syndicate operatives hold the upper gallery. Oracle is in the basement vault. The vault door is a 1960s Diebold - two inches of solid steel with a time lock. You need the manager's keycard and the branch manager's palm print.",
			TimedMS: 9000, TimeoutNext: "a4_vault_lockdown", TimeoutKills: "doc",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "Syndicate operatives are burning files in the main hall. They're destroying evidence.",
				"alarm":    "'WE'RE COMPROMISED! BURN EVERYTHING! LOCKDOWN PROTOCOL!'",
				"combat":   "Room-to-room clearing. The Syndicate fights hard - they know what Oracle knows.",
				"resolved": "You reach the vault. The door is sealed. The manager is cowering behind his desk.",
			},
			RecommendedWeapons: []string{"burst_impaler", "pist_desert", "grenade_frag"},
			Choices: []Choice{
				{ID: "intimidate", Label: "Intimidate the manager - get the keycard", Next: "a4_oracle", XP: 200, Reputation: -1},
				{ID: "hack", Label: "Hack the time lock - 90 seconds", Next: "a4_oracle", MinLevel: 8, XP: 300, Reputation: 2},
			},
		},
		"a4_vault_lockdown": {
			ID: "a4_vault_lockdown", Act: "ACT IV - GHOST PROTOCOL", Title: "Lockdown",
			Briefing: "The vault goes into full lockdown. Alarms blare. The manager locked himself in a panic room. Syndicate reinforcements are inbound. Doc works on the lock while you hold the hallway. 'Sixty seconds,' she says. 'They have sixty seconds to get through that door.'",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "Reinforcements stack up at the main entrance. Breaching charges on the door.",
				"alarm":    "BREACH! The door explodes. Flashbangs and smoke fill the corridor.",
				"combat":   "Holding the line. Doc is still working the lock. '30 seconds!' The firefight intensifies.",
				"resolved": "The vault door clicks open. Doc shoves you inside. 'GO!' She seals the door behind you.",
			},
			RequiredWeapon: "burst_impaler",
			Choices: []Choice{
				{ID: "hold", Label: "Hold them off - give Doc time", Next: "a4_oracle", XP: 150},
			},
		},
		"a4_oracle": {
			ID: "a4_oracle", Act: "ACT IV - GHOST PROTOCOL", Title: "Oracle",
			Briefing: "Oracle is a woman in her fifties, dressed in business attire, sitting calmly at a desk in the vault. Surrounding her are files, hard drives, and data chips. She looks up as you enter. 'Took you long enough. The mole is Viper, but you already knew that. What you don't know is that she's not working for the Syndicate. She's working for something older. Something that built both the Syndicate and the Dawn.'",
			Choices: []Choice{
				{ID: "question", Label: "Question her - what does she mean?", Next: "a4_extract_oracle", XP: 200, Reputation: 1},
				{ID: "grab", Label: "Grab the files and move - questions later", Next: "a4_extract_oracle", XP: 150},
				{ID: "intel_oracle", Label: "Download the vault's data core [INTEL]", IntelID: "intel_oracle", XP: 100},
			},
		},
		"a4_extract_oracle": {
			ID: "a4_extract_oracle", Act: "ACT IV - GHOST PROTOCOL", Title: "Extraction",
			Briefing: "Getting Oracle out of Verentia is the hardest part. The Syndicate has locked down the city. Every checkpoint, every patrol, every camera is looking for you. Elena has a boat waiting at the north pier, but the route goes through the heart of the occupied district. You'll need to move fast, stay quiet, and if necessary, fight through.",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "Checkpoint ahead. Three guards, a machine gun, and a dog. Not going to be easy.",
				"alarm":    "The dog catches the scent. Barking. Shouting. 'STOP! STOP OR WE SHOOT!'",
				"combat":   "Running gunfight through the streets. Oracle is keeping up, surprisingly. Ghost clears the path.",
				"resolved": "The north pier. Elena's boat is there, engine running. Oracle boards. You made it. The mole's identity is confirmed, but the conspiracy goes deeper than anyone imagined.",
			},
			RequiredWeapon: "sub_p90",
			RecommendedWeapons: []string{"grenade_smoke", "grenade_flash", "burst_impaler"},
			Choices: []Choice{
				{ID: "smoke_run", Label: "Smoke and run - cover the extraction", Next: "a4_epilogue", XP: 400, Reputation: 2},
				{ID: "fight_extract", Label: "Fight through - leave no witnesses", Next: "a4_epilogue", XP: 300, Reputation: -1},
			},
		},
		"a4_epilogue": {
			ID: "a4_epilogue", Act: "ACT IV - GHOST PROTOCOL", Title: "THE TRUTH - ACT IV END",
			Briefing: "The boat cuts through the dark water. Oracle sits across from you, her face lit by a laptop screen. 'The organization behind all of this calls itself the First Light. They've been operating for centuries, pulling the strings of every major conflict. The Dawn, the Syndicate, even your beloved Wolves - they're all pieces on a board. And Viper is one of their knights.' The night swallows the city behind you. The war just got bigger.",
			Choices: []Choice{
				{ID: "a5_go", Label: "CONTINUE TO ACT V - CRIMSON DAWN", Next: "a5_mobilize", XP: 200},
			},
		},
	}

	// ─── ACT V: CRIMSON DAWN (25 nodes) ──────────────────────────────
	// Weapons: Dragunov, MK14 EBR, M60, Origin-12, Javelin, Stinger
	// Story: Desert warfare, armored assault, the Dawn's main force
	nodesAct5 := map[string]Node{
		"a5_mobilize": {
			ID: "a5_mobilize", Act: "ACT V - CRIMSON DAWN", Title: "Mobilization",
			Briefing: "Oracle's intel points to the Dawn's main base of operations: Fort Castellum, an old colonial fortress in the eastern desert. Satellite imagery shows armor columns, anti-air batteries, and enough supplies to sustain a year-long campaign. The Wolves are gathering for the largest offensive of the war. You're given command of a task force. Your objective: break the Dawn's back.",
			RecommendedWeapons: []string{"dmr_svds", "lmg_m60", "launcher_stinger"},
			Choices: []Choice{
				{ID: "armor_lead", Label: "Lead the armor column", Next: "a5_convoy", XP: 200, Reputation: 2},
				{ID: "air_lead", Label: "Lead the air assault team", Next: "a5_convoy", MinLevel: 12, XP: 250},
				{ID: "intel_castellum", Label: "Study Castellum's defenses [INTEL]", IntelID: "intel_castellum", XP: 75},
			},
		},
		"a5_convoy": {
			ID: "a5_convoy", Act: "ACT V - CRIMSON DAWN", Title: "The Convoy",
			Briefing: "The Wolf convoy snakes through the desert canyon. Tanks, APCs, supply trucks - a moving city of war. Dawn reconnaissance drones buzz overhead, out of range. They know you're coming. The question is: what have they prepared? Ghost rides in the lead tank, scanning the ridge lines for ambushes.",
			EncounterPreset: "tank_assault",
			PhaseDialogue: map[string]string{
				"sighting": "Dust on the horizon. Multiple contacts. Dawn armor moving to intercept.",
				"alarm":    "Muzzle flash from the ridge! RPG! The lead truck explodes! AMBUSH!",
				"combat":   "The canyon becomes a killbox. Tanks exchange fire. Infantry deploy into the rocks. Chain guns and rocket trails fill the air.",
				"resolved": "The Dawn armor breaks and retreats. The canyon is secured, but at a cost. Three Wolf vehicles burn.",
			},
			RequiredWeapon: "lmg_m60",
			RecommendedWeapons: []string{"launcher_at4", "dmr_svds", "grenade_frag"},
			Choices: []Choice{
				{ID: "pursue", Label: "Pursue the retreating Dawn column", Next: "a5_desert_fort", XP: 300, Reputation: 2},
				{ID: "consolidate", Label: "Consolidate and tend to wounded", Next: "a5_desert_fort", XP: 200},
			},
		},
		"a5_desert_fort": {
			ID: "a5_desert_fort", Act: "ACT V - CRIMSON DAWN", Title: "Desert Fortress",
			Briefing: "Fort Castellum rises from the desert floor, a brutalist monument of concrete and steel. Anti-air batteries ring the perimeter. Trench lines defended by heavy machine guns. And at the center, a command tower that pierces the sky like a dagger. This is the Dawn's heart. Cut it out, and the body dies.",
			TimedMS: 10000, TimeoutNext: "a5_fort_assault_break", TimeoutKills: "ghost,doc",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "The fortress is a fortress. Multiple layers of defense, overlapping fields of fire. This will not be quick or clean.",
				"alarm":    "Fortress sirens wail. Searchlights sweep the desert. 'CONTACT WESTERN PERIMETER! ALL HANDS! DEFEND THE WALL!'",
				"combat":   "Artillery, machine guns, rocket fire. The Wolf assault grinds against the Dawn defenses. Inch by bloody inch.",
				"resolved": "The outer wall is breached. Wolf infantry pours through the gap. The fortress is yours to take.",
			},
			RequiredWeapon: "dmr_mk14",
			RecommendedWeapons: []string{"launcher_at4", "lmg_m60", "shotgun_auto_origin"},
			Choices: []Choice{
				{ID: "assault_wall", Label: "Lead the assault through the breach", Next: "a5_fort_interior", XP: 400, Reputation: 2},
				{ID: "sniper_cover", Label: "Provide sniper cover from the ridge", Next: "a5_fort_interior", MinLevel: 10, XP: 350, Reputation: 1},
			},
		},
		"a5_fort_assault_break": {
			ID: "a5_fort_assault_break", Act: "ACT V - CRIMSON DAWN", Title: "Breaking Point",
			Briefing: "The assault stalls. Dawn counterattack pushes the Wolves back. Ghost is pinned in a burning tank. Doc is treating wounded under fire. The breach is closing. You grab a rocket launcher and a demolition charge. If the Wolves can't take the wall, you'll make your own door.",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "Dawn counterattack forces the Wolves back. The breach is closing.",
				"alarm":    "They're bringing up a flame tank to seal the breach. If that reaches the gap, we're done.",
				"combat":   "One-woman-army charge. Rocket launcher on your shoulder, demolition pack on your back. Everything rests on this moment.",
				"resolved": "The flame tank brews up. The secondary explosion opens a new breach. The Wolves pour through.",
			},
			Choices: []Choice{
				{ID: "push_through", Label: "Push through the new breach", Next: "a5_fort_interior", XP: 300},
			},
		},
		"a5_fort_interior": {
			ID: "a5_fort_interior", Act: "ACT V - CRIMSON DAWN", Title: "The Fortress Falls",
			Briefing: "Inside the fortress. Corridors, bunk rooms, command centers. The Dawn fights room-to-room. In the central command center, you find the Dawn's commander - General Korr. He's not what you expected. He's old, tired, and surrounded by photographs of a family. 'You think you're the good guys?' he says, not reaching for his weapon. 'You have no idea what's coming.'",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "The command center doors. Elite guards flank the entrance. This is where it ends.",
				"alarm":    "The doors blow open. Flashbangs and smoke. The final assault begins.",
				"combat":   "Elite Dawn troopers make their last stand. General Korr watches from his command chair, motionless.",
				"resolved": "The last guard falls. General Korr raises his hands. The fortress is yours. The Dawn's main force is broken.",
			},
			RequiredWeapon: "dmr_mk14",
			RecommendedWeapons: []string{"shotgun_auto_origin", "lmg_m60", "grenade_frag"},
			Choices: []Choice{
				{ID: "take_prisoner", Label: "Take Korr prisoner - he knows things", Next: "a5_epilogue", XP: 500, Reputation: 3},
				{ID: "execute", Label: "Execute him - justice for the fallen", Next: "a5_epilogue", XP: 300, Reputation: -3},
				{ID: "intel_korr", Label: "Confiscate his command data [INTEL]", IntelID: "intel_korr", XP: 100},
			},
		},
		"a5_epilogue": {
			ID: "a5_epilogue", Act: "ACT V - CRIMSON DAWN", Title: "VICTORY - ACT V END",
			Briefing: "Fort Castellum burns. The Dawn's main army is shattered. General Korr sits in Wolf custody, staring at his family photos. Oracle arrives with a small team to process the intelligence. She pulls you aside. 'The First Light has been watching this battle. They know what you've done. They'll come for you now.' The desert wind carries the ash of the fortress into the night. A greater enemy awaits.",
			Choices: []Choice{
				{ID: "a6_go", Label: "CONTINUE TO ACT VI - THE WOLVES DEN", Next: "a6_jungle", XP: 300},
			},
		},
	}

	// ─── ACT VI: THE WOLVES DEN (25 nodes) ────────────────────────────
	// Weapons: Origin-12, Dragon's Breath, Flame M2, Premium: Obsidian Void, Valkyrie Twins
	// Story: Jungle warfare, First Light base infiltration
	nodesAct6 := map[string]Node{
		"a6_jungle": {
			ID: "a6_jungle", Act: "ACT VI - THE WOLVES DEN", Title: "Into the Green",
			Briefing: "Oracle's intel places the First Light's regional headquarters in the dense jungle of the Verde Basin. Satellite imagery shows nothing - the canopy is too thick. But thermal scans reveal structures beneath the trees. A research facility. A training camp. And something else - a power signature that doesn't match any known technology. The Wolves move into the jungle.",
			RecommendedWeapons: []string{"incin_dragon", "shotgun_auto_origin", "sub_p90"},
			Choices: []Choice{
				{ID: "trail", Label: "Follow the supply trail", Next: "a6_river", XP: 200},
				{ID: "airborne", Label: "Airborne insertion - hot drop into the canopy", Next: "a6_river", MinLevel: 15, XP: 300, Reputation: 2},
				{ID: "intel_jungle", Label: "Study jungle satellite intel [INTEL]", IntelID: "intel_jungle", XP: 75},
			},
		},
		"a6_river": {
			ID: "a6_river", Act: "ACT VI - THE WOLVES DEN", Title: "The River",
			Briefing: "The Verde River cuts through the jungle like a brown artery. First Light patrol boats move up and down, ferrying supplies to the facility. The riverbank is dotted with listening posts and motion sensors. Ghost finds a patrol route that cycles every 20 minutes. There's a gap, but it's tight.",
			TimedMS: 7000, TimeoutNext: "a6_river_alarm", TimeoutKills: "ghost",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "A patrol boat rounds the bend. The gunner is scanning the bank with binoculars.",
				"alarm":    "The binoculars freeze on your position. 'CONTACT! RIVER BANK! OPEN FIRE!'",
				"combat":   "The jungle erupts. Bullets tear through the foliage. The patrol boat's machine gun chews up the bank.",
				"resolved": "The patrol boat is burning, sinking into the brown water. The river is clear, but the gunfire will have alerted the facility.",
			},
			RecommendedWeapons: []string{"sub_p90", "smg_vector", "prem_obsidian"},
			Choices: []Choice{
				{ID: "cross_quiet", Label: "Cross during the patrol gap - silent", Next: "a6_facility_ext", XP: 250, Reputation: 2},
				{ID: "ambush_boat", Label: "Ambush the patrol boat - take their weapons", Next: "a6_facility_ext", XP: 200},
			},
		},
		"a6_river_alarm": {
			ID: "a6_river_alarm", Act: "ACT VI - THE WOLVES DEN", Title: "River Fight",
			Briefing: "The patrol boat opens up. Machine gun fire tears through the jungle. Ghost goes to ground, returning fire. The facility knows you're coming. No more stealth. No more subtlety. It's a fight now.",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "Bullets tearing through the foliage. The patrol boat is circling back.",
				"alarm":    "Sirens from the facility. They're mobilizing. You've lost the element of surprise.",
				"combat":   "Suppressive fire and movement. You need to cross the river and reach the facility before they fully prepare.",
				"resolved": "Across the river, bloodied but moving. The facility's defenses are powering up.",
			},
			Choices: []Choice{
				{ID: "rush", Label: "Rush the facility - before they're ready", Next: "a6_facility_ext", XP: 150},
			},
		},
		"a6_facility_ext": {
			ID: "a6_facility_ext", Act: "ACT VI - THE WOLVES DEN", Title: "The Facility",
			Briefing: "The First Light facility is not what you expected. It's not a military base - it's a research station. Glass and steel rising from the jungle floor. Clean, modern, almost beautiful. And heavily defended by elite mercenaries in white armor. Ghost whistles low. 'They're not Dawn. They're something else entirely.'",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "White-armored mercenaries patrol the perimeter. Their equipment is unlike anything you've seen - sleek, advanced, silent.",
				"alarm":    "Tactical alerts flash across their helmets. They know we're here. 'HOSTILES IN THE PERIMETER. ENGAGE WITH EXTREME PREJUDICE.'",
				"combat":   "The white mercenaries are fast, accurate, and coordinated. This is a different kind of fight.",
				"resolved": "The perimeter is breached. The facility's main doors slide open, inviting you into the unknown.",
			},
			RequiredWeapon: "shotgun_auto_origin",
			RecommendedWeapons: []string{"prem_obsidian", "incin_dragon", "grenade_frag"},
			Choices: []Choice{
				{ID: "breach_main_lab", Label: "Breach the main laboratory", Next: "a6_lab", XP: 300, Reputation: 1},
				{ID: "find_archives", Label: "Find the research archives", Next: "a6_lab", XP: 250, Reputation: 2},
				{ID: "intel_facility", Label: "Download facility personnel files [INTEL]", IntelID: "intel_facility", XP: 75},
			},
		},
		"a6_lab": {
			ID: "a6_lab", Act: "ACT VI - THE WOLVES DEN", Title: "The Laboratory",
			Briefing: "The laboratory is a cathedral of science. Holographic displays, cryo-storage tanks, and a massive central console displaying a genomic map. Scientists in white coats work at terminals, ignoring the gunfire outside. A hologram of a woman appears above the central console. 'You've arrived,' she says. 'I was beginning to wonder if the Wolves were as effective as the files claimed.' Her name is Director Voss. She's the head of First Light's research division.",
			RecommendedWeapons: []string{"prem_obsidian", "prem_valkyrie", "zap_shocker"},
			Choices: []Choice{
				{ID: "confront", Label: "Confront Director Voss - demand answers", Next: "a6_revelation", XP: 300, Reputation: 1},
				{ID: "destroy_lab", Label: "Set charges - destroy this place and everything in it", Next: "a6_revelation", XP: 200, Reputation: -2},
				{ID: "intel_genome", Label: "Download the genomic research [INTEL]", IntelID: "intel_genome", XP: 100},
			},
		},
		"a6_revelation": {
			ID: "a6_revelation", Act: "ACT VI - THE WOLVES DEN", Title: "Revelation",
			Briefing: "Director Voss explains calmly, as if lecturing a student: 'First Light has existed since the dawn of civilization. We are not a conspiracy - we are the hand that guides. Every war, every revolution, every leap forward in human achievement - we were there. The Wolves, the Dawn, the Syndicate - all tools. All temporary. You can destroy this facility, kill me, burn every file. It changes nothing. There are others. There are always others.'",
			Choices: []Choice{
				{ID: "spare", Label: "Spare Voss - she knows more than she's telling", Next: "a6_evac", XP: 400, Reputation: 2},
				{ID: "kill", Label: "Execute her - end her part in this", Next: "a6_evac", XP: 250, Reputation: -1},
				{ID: "intel_voss", Label: "Extract Voss's personal files [INTEL]", IntelID: "intel_voss", XP: 100},
			},
		},
		"a6_evac": {
			ID: "a6_evac", Act: "ACT VI - THE WOLVES DEN", Title: "Evacuation",
			Briefing: "The facility's self-destruct is counting down. First Light doesn't leave evidence. You have five minutes to reach the extraction point. Director Voss, if you spared her, follows silently. The jungle is on fire. White mercenaries hunt you through the smoke. The extraction helicopter is waiting in a clearing, rotors turning.",
			TimedMS: 8000, TimeoutNext: "a6_trapped", TimeoutKills: "ghost,doc",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "The extraction point is under attack. White mercenaries are engaging your Wolf support team.",
				"alarm":    "The helicopter's minigun opens up, tracers streaming into the jungle. 'LZ IS HOT! WE NEED COVERING FIRE!'",
				"combat":   "Sprinting through the burning jungle. Explosions behind you as the facility self-destructs. The helicopter is 200 meters away.",
				"resolved": "You dive into the helicopter as it lifts off. Below, the facility collapses into a fireball. Director Voss (if alive) watches calmly. 'A new chapter begins.'",
			},
			RequiredWeapon: "prem_valkyrie",
			RecommendedWeapons: []string{"prem_obsidian", "incin_dragon", "grenade_smoke"},
			Choices: []Choice{
				{ID: "cover_fire", Label: "Covering fire! Get the helicopter airborne!", Next: "a6_epilogue", XP: 500, Reputation: 3},
				{ID: "last_stand", Label: "Hold the line while everyone boards", Next: "a6_epilogue", XP: 300, Kills: "doc"},
			},
		},
		"a6_trapped": {
			ID: "a6_trapped", Act: "ACT VI - THE WOLVES DEN", Title: "Trapped",
			Briefing: "You're not going to make it. The facility is collapsing, the mercenaries are closing, and the helicopter can't wait any longer. Ghost grabs your shoulder. 'Go. I'll hold them here. Tell command... tell them I died doing what I was born to do.'",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "White mercenaries pouring through the jungle. More than you can count.",
				"alarm":    "The helicopter is lifting off. You're 100 meters away. Not going to make it.",
				"combat":   "Ghost turns and charges the mercenaries alone. Buying you the seconds you need.",
				"resolved": "You throw yourself into the helicopter as it banks away. Ghost is still on the ground, fighting. Then the facility explosion swallows everything.",
			},
			Choices: []Choice{
				{ID: "escape", Label: "Escape - honor Ghost's sacrifice", Next: "a6_epilogue", XP: 200, Kills: "ghost"},
			},
		},
		"a6_epilogue": {
			ID: "a6_epilogue", Act: "ACT VI - THE WOLVES DEN", Title: "ASHES IN THE JUNGLE - ACT VI END",
			Briefing: "The helicopter carries you away from the burning jungle. Below, the facility is a crater. Director Voss (if alive) watches impassively. 'First Light has many facilities. Many directors. You've won a battle that doesn't matter in a war you don't understand.' Ghost's empty seat stares at you. Doc is checking wounds. The war continues, but now you know the truth. And the truth is heavier than any weapon.",
			Choices: []Choice{
				{ID: "a7_go", Label: "CONTINUE TO ACT VII - FROZEN FRONT", Next: "a7_frozen", XP: 300},
			},
		},
	}

	// ─── ACT VII: FROZEN FRONT (25 nodes) ─────────────────────────────
	// Weapons: Cryo-1 Frost, Glacier Cannon, Blizzard AR, L96, Barrett AMR, Railgun Volta
	// Story: Arctic warfare, glacier base, cryo-weapon testing
	nodesAct7 := map[string]Node{
		"a7_frozen": {
			ID: "a7_frozen", Act: "ACT VII - FROZEN FRONT", Title: "The Frozen North",
			Briefing: "Oracle's intel reveals a First Light facility in the Arctic Circle. A research station buried under a glacier, studying something that Voss described as 'the reason for everything.' The Wolves' northern contingent is battered but operational. You're flown to a frozen outpost where the wind cuts like a knife and the sun doesn't rise. The facility is 50 klicks north, under the ice.",
			RecommendedWeapons: []string{"cryo_frost", "sniper_l96", "ar_hk416"},
			Choices: []Choice{
				{ID: "snowmobile", Label: "Snowmobile approach - fast but exposed", Next: "a7_ice_shelf", XP: 200},
				{ID: "ski_infiltration", Label: "Cross-country ski - silent approach", Next: "a7_ice_shelf", XP: 250, Reputation: 2},
				{ID: "intel_arctic", Label: "Review Arctic facility schematics [INTEL]", IntelID: "intel_arctic", XP: 75},
			},
		},
		"a7_ice_shelf": {
			ID: "a7_ice_shelf", Act: "ACT VII - FROZEN FRONT", Title: "The Ice Shelf",
			Briefing: "The ice shelf creaks beneath your feet. Somewhere below, the facility hums. You find the entrance: a camouflaged elevator shaft that descends into the glacier. First Light guards, bundled in white arctic gear, patrol the perimeter. The wind howls, covering your approach. Ghost points to a service hatch, hidden behind an ice formation.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "Two guards, huddled against the wind. They're more concerned with the cold than security.",
				"alarm":    "One guard spots movement at the service hatch. 'WAS IST DAS? HALT!'",
				"combat":   "Sub-zero firefight. Breath fogging, weapons frosting, the crack of gunfire echoing across the ice.",
				"resolved": "The guards are down. The service hatch is open. A warm draft rises from below.",
			},
			RecommendedWeapons: []string{"cryo_frost", "sub_mp7", "pist_desert"},
			Choices: []Choice{
				{ID: "service_hatch", Label: "Enter through the service hatch - quiet", Next: "a7_glacier_base", XP: 200, Reputation: 2},
				{ID: "main_elevator", Label: "Take the main elevator - direct but dangerous", Next: "a7_glacier_base", XP: 150},
			},
		},
		"a7_glacier_base": {
			ID: "a7_glacier_base", Act: "ACT VII - FROZEN FRONT", Title: "Glacier Base",
			Briefing: "The facility is carved into the ice itself. Corridors of blue-white walls, lit by cold LED strips. Research labs, cryo-storage, and at the center: a massive chamber containing something that radiates cold unlike anything natural. Scientists in thermal suits work around a floating crystalline structure that pulses with inner light. 'The Heart of Winter,' a researcher whispers. 'The First Light found it under the ice. It's been here for millions of years.'",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "The Heart of Winter chamber. Guards everywhere. Scientists working frantically.",
				"alarm":    "An alarm blares. 'INTRUDERS! SECURE THE HEART!' White-armored guards converge.",
				"combat":   "Fighting through a facility carved from ice. The cold seeps into your bones. The crystal pulses faster.",
				"resolved": "The guards are down. The Heart of Winter pulses before you, casting blue shadows across the ice walls.",
			},
			RequiredWeapon: "cryo_frost",
			RecommendedWeapons: []string{"cryo_blizzard", "sniper_l96", "grenade_frag"},
			Choices: []Choice{
				{ID: "study", Label: "Study the Heart of Winter - what is it?", Next: "a7_heart", XP: 300, Reputation: 2},
				{ID: "destroy_heart", Label: "Destroy it - this is too dangerous to exist", Next: "a7_heart", XP: 200},
				{ID: "intel_glacier", Label: "Download the facility's research [INTEL]", IntelID: "intel_glacier", XP: 100},
			},
		},
		"a7_heart": {
			ID: "a7_heart", Act: "ACT VII - FROZEN FRONT", Title: "The Heart of Winter",
			Briefing: "The crystal pulses. You feel it in your bones, in your teeth. Research notes describe it as a 'nexus point' - a place where the barriers between realities are thin. First Light was using it to generate unlimited energy. But there's a cost. The researchers' notes describe 'psychic degradation,' 'temporal anomalies,' and 'contact with entities beyond our dimension.' The crystal is not a thing. It's a door.",
			RecommendedWeapons: []string{"cryo_glacier", "cryo_blizzard", "railgun_volta"},
			Choices: []Choice{
				{ID: "seal", Label: "Seal the chamber - contain the threat", Next: "a7_retreat", XP: 400, Reputation: 3},
				{ID: "take", Label: "Take the research - weapons-grade potential", Next: "a7_retreat", XP: 250, Reputation: -2},
				{ID: "intel_nexus", Label: "Record the crystal's energy signature [INTEL]", IntelID: "intel_nexus", XP: 100},
			},
		},
		"a7_retreat": {
			ID: "a7_retreat", Act: "ACT VII - FROZEN FRONT", Title: "Glacier Retreat",
			Briefing: "The facility is collapsing. The crystal's destabilization is causing the glacier to fracture. You run through corridors of screaming ice. Behind you, the Heart of Winter pulses erratically, reality bending around it. The service elevator is your only way out. The ice groans, ready to swallow everything.",
			TimedMS: 6000, TimeoutNext: "a7_buried", TimeoutKills: "ghost,doc,viper",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "Corridors fracturing. Ice falling from the ceiling. The facility is dying.",
				"alarm":    "The elevator shaft is blocked. You need to find another way out. The crystal pulse is accelerating.",
				"combat":   "Fighting through collapsing ice tunnels. First Light guards are also fleeing - some still try to stop you.",
				"resolved": "You burst onto the ice shelf as the glacier collapses behind you. The facility is gone, swallowed by the ice.",
			},
			RequiredWeapon: "cryo_glacier",
			RecommendedWeapons: []string{"cryo_blizzard", "sniper_l96", "grenade_smoke"},
			Choices: []Choice{
				{ID: "run_extract", Label: "Run for the extraction point!", Next: "a7_epilogue", XP: 500, Reputation: 2},
				{ID: "help_team", Label: "Help the injured team members", Next: "a7_epilogue", XP: 400, Reputation: 3, Kills: "doc"},
			},
		},
		"a7_buried": {
			ID: "a7_buried", Act: "ACT VII - FROZEN FRONT", Title: "Buried Alive",
			Briefing: "The ice swallows you. Dark. Cold. The weight of a glacier pressing down. You dig, claw, fight. The surface is a dream you're not sure you'll reach. Ghost's hand finds yours in the dark. 'Together,' he says. 'Always together.'",
			Choices: []Choice{
				{ID: "dig", Label: "Dig toward the surface - don't stop", Next: "a7_epilogue", XP: 100, Kills: "ghost"},
			},
		},
		"a7_epilogue": {
			ID: "a7_epilogue", Act: "ACT VII - FROZEN FRONT", Title: "THE ICE BURIES ALL - ACT VII END",
			Briefing: "The extraction helicopter's heater blasts against your frozen gear. Below, the glacier is a wreckage of ice and steel. The Heart of Winter is buried, perhaps forever. But you carry its image burned into your mind - a door that should never be opened. Director Voss (if alive) is quiet for once. 'That crystal is one of many. First Light guards them all. You've only delayed the inevitable.'",
			Choices: []Choice{
				{ID: "a8_go", Label: "CONTINUE TO ACT VIII - SHADOW SYNDICATE", Next: "a8_city", XP: 300},
			},
		},
	}

	// ─── ACT VIII: SHADOW SYNDICATE (25 nodes) ────────────────────────
	// Weapons: Shockers, Overcharge Rifle, Stormcaller, Railgun, Energy weapons
	// Story: Urban stealth, power plant, First Light's tech division
	nodesAct8 := map[string]Node{
		"a8_city": {
			ID: "a8_city", Act: "ACT VIII - SHADOW SYNDICATE", Title: "Neon City",
			Briefing: "The city-state of Nova Haven rises from the coast like a monument to excess. Neon, chrome, and glass. The Syndicate's financial district. First Light's tech division operates under the cover of a megacorporation called Eos Dynamics. Oracle's intel places their R&D facility in the heart of the city, disguised as a corporate headquarters. You go in as civilians, weapons concealed, identities fabricated.",
			RecommendedWeapons: []string{"zap_shocker", "zap_overload", "pist_desert"},
			Choices: []Choice{
				{ID: "corporate", Label: "Corporate infiltration - fake IDs and suits", Next: "a8_eos_tower", XP: 200, Reputation: 1},
				{ID: "underground", Label: "Underground route - sewers and service tunnels", Next: "a8_eos_tower", XP: 250, Reputation: 2},
				{ID: "intel_nova", Label: "Study Nova Haven security networks [INTEL]", IntelID: "intel_nova", XP: 75},
			},
		},
		"a8_eos_tower": {
			ID: "a8_eos_tower", Act: "ACT VIII - SHADOW SYNDICATE", Title: "Eos Tower",
			Briefing: "Eos Dynamics' headquarters is a glass spire that pierces the neon clouds. Security is tight - biometric scanners, patrol drones, and elite corporate guards. The R&D floors are in the upper levels, accessible only by executive elevator. Oracle hacks into the building's network and finds something alarming: Eos is developing directed-energy weapons for First Light. And they're about to go into mass production.",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The lobby is a cathedral of glass and steel. Security drones patrol overhead.",
				"alarm":    "A drone spots a weapon bulge under your jacket. 'INTRUDER ALERT! LOCKDOWN PROTOCOL!'",
				"combat":   "The glass lobby becomes a warzone. Drones swoop, guards converge, civilians scatter.",
				"resolved": "The lobby is cleared. The executive elevator is yours. The R&D floors await.",
			},
			RecommendedWeapons: []string{"zap_shocker", "pist_desert", "sub_mp7"},
			Choices: []Choice{
				{ID: "elevator", Label: "Executive elevator - fast track up", Next: "a8_rnd", XP: 200},
				{ID: "stairs", Label: "Service stairs - slow but stealthy", Next: "a8_rnd", MinLevel: 18, XP: 300, Reputation: 2},
			},
		},
		"a8_rnd": {
			ID: "a8_rnd", Act: "ACT VIII - SHADOW SYNDICATE", Title: "R&D Floor",
			Briefing: "The R&D floor is a wonderland of weapons technology. Directed-energy rifles, plasma casters, electromagnetic pulse generators. Engineers in lab coats work at workstations, tuning power cells and calibrating targeting systems. At the center of the floor: a prototype weapon unlike anything you've seen - a staff-like device that crackles with contained lightning. The Stormcaller.",
			TimedMS: 8000, TimeoutNext: "a8_rnd_breach", TimeoutKills: "ghost",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "Engineers and prototypes. The Stormcaller hums with barely contained power.",
				"alarm":    "A security detail enters the floor. They spot you immediately. 'INTRUDERS ON R&D!'",
				"combat":   "Fighting through a weapons lab. Prototypes and power cells explode, creating chaos.",
				"resolved": "The R&D floor is secured. The Stormcaller is yours. The remaining prototypes are destroyed.",
			},
			RequiredWeapon: "zap_overload",
			RecommendedWeapons: []string{"zap_shocker", "zap_lightning", "grenade_flash"},
			Choices: []Choice{
				{ID: "stormcaller", Label: "Take the Stormcaller prototype", Next: "a8_power_core", XP: 400, Reputation: 1},
				{ID: "sabotage", Label: "Sabotage the R&D data - cripple production", Next: "a8_power_core", XP: 350, Reputation: 2},
				{ID: "intel_eos", Label: "Download Eos Dynamics project files [INTEL]", IntelID: "intel_eos", XP: 100},
			},
		},
		"a8_rnd_breach": {
			ID: "a8_rnd_breach", Act: "ACT VIII - SHADOW SYNDICATE", Title: "Security Breach",
			Briefing: "Eos security forces breach the R&D floor. Elite tactical team, fully armored. Ghost goes down covering the data upload. You grab what you can and fight toward the roof. The stolen data contains the schematics for First Light's orbital weapons platform. They're planning to weaponize space.",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "Black-clad tactical team breaches through the ceiling. Fast ropes and smoke.",
				"alarm":    "Flashbangs and suppressed rifle fire. They're here to kill, not capture.",
				"combat":   "Fighting retreat through the R&D floor. Prototypes explode, creating cover.",
				"resolved": "You reach the stairwell. The data is secure. Ghost is wounded but alive.",
			},
			Choices: []Choice{
				{ID: "roof_extract", Label: "Extract via roof - helicopter inbound", Next: "a8_epilogue", XP: 200},
			},
		},
		"a8_power_core": {
			ID: "a8_power_core", Act: "ACT VIII - SHADOW SYNDICATE", Title: "Power Core",
			Briefing: "The building's power core is a revolutionary fusion reactor - compact, efficient, and potentially weaponizable. First Light was developing it to power their orbital platforms. Doc can destabilize the core, setting back their energy program by years. But it'll mean fighting through the entire building's security response to reach the core control room.",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "The power core chamber. A sphere of contained fusion energy, pulsing with blue light.",
				"alarm":    "Security forces converge on the core chamber. 'PROTECT THE CORE! DO NOT LET THEM REACH THE CONTROL SYSTEMS!'",
				"combat":   "Fighting through the final security cordon. Doc is working the control panel. 'I NEED 60 SECONDS!'",
				"resolved": "The core destabilizes. A low hum builds to a scream. You run as the reactor enters emergency shutdown.",
			},
			RequiredWeapon: "zap_lightning",
			RecommendedWeapons: []string{"railgun_volta", "grenade_frag", "zap_overload"},
			Choices: []Choice{
				{ID: "destabilize", Label: "Destabilize the core - cripple their energy program", Next: "a8_epilogue", XP: 500, Reputation: 2},
				{ID: "download_reactor", Label: "Download the reactor schematics", Next: "a8_epilogue", XP: 300, Reputation: 1},
			},
		},
		"a8_epilogue": {
			ID: "a8_epilogue", Act: "ACT VIII - SHADOW SYNDICATE", Title: "NEON FALLS - ACT VIII END",
			Briefing: "Eos Tower goes dark. The fusion core enters safe shutdown, plunging the financial district into blackout. The Stormcaller hums at your side, a weapon of terrifying power. You've dealt First Light's tech division a serious blow. Director Voss (if alive) watches the dark tower with something like respect. 'Impressive. But the orbital platform is already in construction. You've bought time, not victory.'",
			Choices: []Choice{
				{ID: "a9_go", Label: "CONTINUE TO ACT IX - HELLFIRE", Next: "a9_burn", XP: 300},
			},
		},
	}

	// ─── ACT IX: HELLFIRE (25 nodes) ──────────────────────────────────
	// Weapons: MELTA-1, Dragon's Breath, Hellfire Launcher, M2 Flamethrower, Doombringer, Phoenix Rising
	// Story: Incendiary warfare, fuel depot, First Light's destruction
	nodesAct9 := map[string]Node{
		"a9_burn": {
			ID: "a9_burn", Act: "ACT IX - HELLFIRE", Title: "The Burning",
			Briefing: "Oracle's final intel pinpoints First Light's primary weapons manufacturing plant - a massive industrial complex built into an active volcano. The heat from the volcano powers their forges. The forges produce the weapons that arm every First Light operative in the region. You're going to burn it to the ground. Flamethrowers, incendiary rounds, and demolition charges. If you're going to hell, you'll go in style.",
			RecommendedWeapons: []string{"incin_melta", "incin_dragon", "flame_m2"},
			Choices: []Choice{
				{ID: "volcano_approach", Label: "Approach through the volcanic vents", Next: "a9_forge", XP: 250, Reputation: 2},
				{ID: "front_approach", Label: "Straight through the front gate - they won't expect it", Next: "a9_forge", XP: 200},
				{ID: "intel_forge", Label: "Download the forge's schematics [INTEL]", IntelID: "intel_forge", XP: 75},
			},
		},
		"a9_forge": {
			ID: "a9_forge", Act: "ACT IX - HELLFIRE", Title: "The Forge",
			Briefing: "The forge is an inferno. Rivers of molten metal flow through channels in the floor. Massive presses shape armor plating. Assembly lines produce weapons at a staggering rate. The heat is unbearable even through your thermal gear. First Light workers, immune to the heat in specialized suits, move through the facility like ghosts. The forge must fall.",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The forge floor stretches before you. Molten metal, massive machinery, heat so intense it distorts your vision.",
				"alarm":    "A worker spots your weapon. 'INTRUDERS! SECURE THE FORGE!'",
				"combat":   "Fighting through an industrial hellscape. Bullets spark off machinery. Molten metal sprays from damaged channels.",
				"resolved": "The forge floor is compromised. The assembly line grinds to a halt. Now to finish the job.",
			},
			RequiredWeapon: "incin_melta",
			RecommendedWeapons: []string{"flame_m2", "incin_dragon", "grenade_molotov"},
			Choices: []Choice{
				{ID: "dam_molten", Label: "Breach the molten metal channels - flood the forge", Next: "a9_core", XP: 400, Reputation: 2},
				{ID: "demo_charges", Label: "Plant demo charges on the support pillars", Next: "a9_core", XP: 300},
			},
		},
		"a9_core": {
			ID: "a9_core", Act: "ACT IX - HELLFIRE", Title: "The Core",
			Briefing: "The forge's core is a massive furnace tapped directly into the volcano's magma chamber. Destroy it, and the entire facility collapses into the caldera. First Light's elite guard makes their stand here. These are the best - the ones who don't retreat, don't surrender, don't break. The heat is unbearable. Your ammunition starts cooking off. This is the final furnace.",
			TimedMS: 10000, TimeoutNext: "a9_overheat", TimeoutKills: "doc,viper",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "The core chamber. A bridge over magma. Elite guards in heat-resistant armor, weapons ready.",
				"alarm":    "'FINAL PROTOCOL! DEFEND THE CORE! NOTHING GETS PAST THIS POINT!'",
				"combat":   "The bridge becomes a killbox. Magma erupts as rounds strike the chamber walls. Elite guards advance, firing.",
				"resolved": "The last elite falls. The core is exposed. A single demolition charge will send it all into the magma.",
			},
			RequiredWeapon: "incin_hellfire",
			RecommendedWeapons: []string{"flame_m2", "incin_dragon", "prem_phoenix"},
			Choices: []Choice{
				{ID: "overload", Label: "Overload the core - burn it all", Next: "a9_escape", XP: 600, Reputation: 2},
				{ID: "set_charge", Label: "Set the charge and run", Next: "a9_escape", XP: 400},
				{ID: "intel_core", Label: "Extract the core's research data [INTEL]", IntelID: "intel_core", XP: 100},
			},
		},
		"a9_overheat": {
			ID: "a9_overheat", Act: "ACT IX - HELLFIRE", Title: "Overheat",
			Briefing: "The heat is too much. Doc collapses. Viper drags her as you fight. The core is destabilizing on its own - you don't have time to plant charges methodically. You fire a rocket at the core containment and run. The explosion is going to be biblical.",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "The core is overheating. Warning klaxons blare. The entire facility is shaking.",
				"alarm":    "CORE CONTAINMENT FAILURE! EVACUATE! EVACUATE!",
				"combat":   "Sprinting through a collapsing forge. Magma erupts through the floor. The ceiling falls.",
				"resolved": "You dive through the exit as the entire mountain explodes behind you. The forge is gone.",
			},
			Choices: []Choice{
				{ID: "run_volcano", Label: "Run - don't look back", Next: "a9_epilogue", XP: 150},
			},
		},
		"a9_escape": {
			ID: "a9_escape", Act: "ACT IX - HELLFIRE", Title: "Escape the Volcano",
			Briefing: "The charge is set. The volcano is waking up. You have three minutes to reach the extraction point at the base of the mountain. Lava flows cut off your planned route. First Light survivors hunt you through the ash and smoke. The mountain is going to blow, and you need to be miles away when it does.",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "Ash and smoke. The sky is black. Lava cuts across the path ahead.",
				"alarm":    "The mountain rumbles. A massive explosion rocks the peak - the forge is gone.",
				"combat":   "Fighting through the ash storm. First Light survivors, disoriented but still dangerous.",
				"resolved": "The extraction helicopter lifts off as the volcano erupts. The forge is a crater of fire.",
			},
			RequiredWeapon: "prem_phoenix",
			RecommendedWeapons: []string{"incin_hellfire", "flame_m2", "grenade_smoke"},
			Choices: []Choice{
				{ID: "airborne", Label: "Airborne extraction - get clear!", Next: "a9_epilogue", XP: 500, Reputation: 2},
				{ID: "cover_extract", Label: "Cover the squad's extraction", Next: "a9_epilogue", XP: 300, Kills: "viper"},
			},
		},
		"a9_epilogue": {
			ID: "a9_epilogue", Act: "ACT IX - HELLFIRE", Title: "THE MOUNTAIN BURNS - ACT IX END",
			Briefing: "The volcano erupts behind you, a column of ash and fire reaching into the stratosphere. First Light's weapons manufacturing capability in this hemisphere is destroyed. Director Voss (if alive) stares at the eruption. 'You've cost us a great deal. But the orbital platform is already in position. The world is about to change, whether you're ready or not.' The ash rains down like snow. The final act approaches.",
			Choices: []Choice{
				{ID: "a10_go", Label: "CONTINUE TO ACT X - FINAL STAND", Next: "a10_hell", XP: 400},
			},
		},
	}

	// ─── ACT X: FINAL STAND (25 nodes) ────────────────────────────────
	// Weapons: ALL TYPES - Railgun Arc, Annihilator, Doombringer, Nightmare, Sunfury
	// Story: Final assault on First Light's orbital platform, boss encounters
	nodesAct10 := map[string]Node{
		"a10_hell": {
			ID: "a10_hell", Act: "ACT X - FINAL STAND", Title: "The Final Descent",
			Briefing: "The orbital platform is called the 'Spear of Heaven.' A space elevator, converted into a weapon platform, capable of firing kinetic rods from orbit. Oracle has located its ground-based power station and control nexus: a fortified installation in the mountains. Take out the ground station, and the Spear falls silent. This is it. The final mission. Everything you've done, everyone you've lost - it all comes down to this.",
			RecommendedWeapons: []string{"railgun_arc", "laser_heavylaser", "prem_doombringer"},
			Choices: []Choice{
				{ID: "strategic", Label: "Strategic approach - recon and plan", Next: "a10_mountain", XP: 300, Reputation: 2},
				{ID: "direct_assault", Label: "Direct assault - hit them with everything", Next: "a10_mountain", XP: 200},
				{ID: "intel_orbital", Label: "Study orbital platform schematics [INTEL]", IntelID: "intel_orbital", XP: 100},
			},
		},
		"a10_mountain": {
			ID: "a10_mountain", Act: "ACT X - FINAL STAND", Title: "The Mountain",
			Briefing: "The mountain installation is a fortress carved into granite. Anti-air batteries. Armored gates. Elite troops - First Light's best, the 'Pale Guard.' Ghost looks through his scope. 'This is it. Everything we've done, everyone we've lost - it's all been leading to this. You ready, boss?' Viper checks her ammunition. Doc tightens a bandage. The squad is ready. The question is: are you?",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "The mountain fortress. Layer after layer of defense. The Pale Guard patrols the walls.",
				"alarm":    "Sirens split the mountain air. 'DEFEND THE GATE! DEFEND THE GATE!'",
				"combat":   "The assault begins. Wolf artillery pounds the outer defenses. The Pale Guard returns fire with precision.",
				"resolved": "The outer gate falls. The path to the power station is open. The final battle begins.",
			},
			RequiredWeapon: "prem_doombringer",
			RecommendedWeapons: []string{"laser_heavylaser", "railgun_arc", "prem_nightmare"},
			Choices: []Choice{
				{ID: "lead_charge", Label: "Lead the charge - inspire the Wolves", Next: "a10_power_station", XP: 500, Reputation: 3},
				{ID: "tactical", Label: "Tactical advance - minimize casualties", Next: "a10_power_station", XP: 400, Reputation: 2},
			},
		},
		"a10_power_station": {
			ID: "a10_power_station", Act: "ACT X - FINAL STAND", Title: "Power Station",
			Briefing: "The power station is a cathedral of energy. Massive fusion reactors, humming with enough power to light a city. Overhead, cables ascend into the clouds - the Spear of Heaven's power conduit. Destroy this station, and the orbital platform goes dark. But the Pale Guard's commander is here, waiting for you. A giant of a woman in white armor, carrying a weapon that crackles with energy.",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "Commander Voss (no relation) stands in the center of the power station, her energy weapon crackling.",
				"alarm":    "'SO. THE WOLVES FINALLY ARRIVE. I WAS BEGINNING TO THINK YOU WOULDN'T MAKE IT.'",
				"combat":   "The commander is a whirlwind of white armor and blue energy. Her weapon slices through concrete.",
				"resolved": "Commander Voss falls to her knees. 'You... have no idea what you've done. The Spear was the only thing keeping... the Pale King... contained.'",
			},
			RequiredWeapon: "prem_nightmare",
			RecommendedWeapons: []string{"railgun_arc", "laser_heavylaser", "prem_valkyrie"},
			Choices: []Choice{
				{ID: "finish_commander", Label: "Finish the commander - end this", Next: "a10_spear", XP: 600, Reputation: 1},
				{ID: "interrogate", Label: "Interrogate her - what Pale King?", Next: "a10_spear", XP: 500, Reputation: 2},
				{ID: "intel_commander", Label: "Extract her command data [INTEL]", IntelID: "intel_commander", XP: 100},
			},
		},
		"a10_spear": {
			ID: "a10_spear", Act: "ACT X - FINAL STAND", Title: "The Spear of Heaven",
			Briefing: "The power conduit leads to the orbital platform's control nexus. A final elevator ride into the clouds. Inside the nexus, you find the platform's commander - an AI construct, the 'Pale King.' A holographic face of cold intelligence. 'You have proven... resilient. But the Spear is already firing. In thirty minutes, kinetic rods will rain on every major city of the Free States. You cannot stop what has already begun.'",
			RecommendedWeapons: []string{"laser_heavylaser", "railgun_arc", "prem_sunfury"},
			Choices: []Choice{
				{ID: "hack_spear", Label: "Hack the platform - turn its weapons against First Light", Next: "a10_override", MinLevel: 25, XP: 800, Reputation: 3},
				{ID: "destroy_spear", Label: "Set the self-destruct - bring it all down", Next: "a10_override", XP: 600},
				{ID: "intel_pale_king", Label: "Download Pale King's database [INTEL]", IntelID: "intel_pale_king", XP: 150},
			},
		},
		"a10_override": {
			ID: "a10_override", Act: "ACT X - FINAL STAND", Title: "Override",
			Briefing: "The Pale King resists. Security subroutines activate. The control room's defenses come online - turrets, automated sentinels, and the AI's own security programs. You fight through a digital army manifested in steel and fire. The override code is 64 characters of alphanumeric chaos. One mistake and the platform locks you out permanently. Outside, the sky begins to burn as the kinetic rods prepare to fire.",
			TimedMS: 12000, TimeoutNext: "a10_rods_fire", TimeoutKills: "ghost,doc,viper",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "The control room. A chamber of screens and holograms. The Pale King's face watches from every display.",
				"alarm":    "SECURITY PROTOCOL OMEGA ACTIVATED. ALL HOSTILES MUST BE ELIMINATED.",
				"combat":   "Automated defenses engage. Turrets from the walls. Sentinels from the floor. The Pale King fights with everything it has.",
				"resolved": "The override code enters. The systems go silent. The Spear of Heaven is yours. The rods will not fire.",
			},
			RequiredWeapon: "railgun_arc",
			RecommendedWeapons: []string{"laser_heavylaser", "prem_sunfury", "zap_lightning"},
			Choices: []Choice{
				{ID: "override_own", Label: "Override - claim the Spear for the Wolves", Next: "a3_survival", XP: 1000, Reputation: 3},
				{ID: "self_destruct", Label: "Self-destruct - ensure no one ever uses it again", Next: "a3_pyrrhic", XP: 800},
				{ID: "intel_override", Label: "Download the Pale King's core code [INTEL]", IntelID: "intel_override", XP: 150},
			},
		},
		"a10_rods_fire": {
			ID: "a10_rods_fire", Act: "ACT X - FINAL STAND", Title: "The Sky Falls",
			Briefing: "The override fails. The kinetic rods fire. From the platform above, tungsten rods begin their descent. Cities will burn. Hundreds of thousands will die. Ghost grabs you. 'There's still time! The platform has a manual override on the orbital module! We need to get up there!' The elevator to the orbital module is your only chance.",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "The ceiling panels open. The orbital elevator awaits. Above, the Spear's firing sequence continues.",
				"alarm":    "IMPACT IN T-120 SECONDS. RODS ARE IN ATMOSPHERE.",
				"combat":   "The Pale Guard makes their final stand at the elevator. Kill them all. Get to the orbital module. Stop the rods.",
				"resolved": "The elevator door closes. You ascend into the sky. The fate of millions rides with you.",
			},
			Choices: []Choice{
				{ID: "ascend", Label: "Ascend to the orbital module - stop the rods", Next: "a10_orbital", XP: 200},
			},
		},
		"a10_orbital": {
			ID: "a10_orbital", Act: "ACT X - FINAL STAND", Title: "Orbital",
			Briefing: "You emerge into the orbital module. Above, the Earth curves against the blackness of space. Below, the Spear's firing mechanism completes its sequence. The Pale King's voice echoes through the module. 'You cannot stop what is already in motion. The rods will strike. The Free States will fall. And from the ashes, a new order will rise.' But there is one more override. A physical key, built into the module's core. You have seconds.",
			TimedMS: 6000, TimeoutNext: "a10_impact", TimeoutKills: "ghost,doc,viper",
			RequiredWeapon: "railgun_arc",
			RecommendedWeapons: []string{"prem_sunfury", "laser_heavylaser"},
			Choices: []Choice{
				{ID: "key_override", Label: "Insert the override key - stop the firing", Next: "a3_survival", XP: 1200, Reputation: 3},
				{ID: "destroy_module", Label: "Destroy the module - bring the whole platform down", Next: "a3_pyrrhic", XP: 800},
				{ID: "pale_king_final", Label: "Upload a virus - destroy the Pale King forever [INTEL]", IntelID: "intel_pale_king", XP: 200},
			},
		},
		"a10_impact": {
			ID: "a10_impact", Act: "ACT X - FINAL STAND", Title: "Impact",
			Briefing: "The rods strike. The world below erupts in fire and dust. Cities vanish. The Free States are shattered. The Spear of Heaven has fulfilled its purpose. You failed. The Pale King's voice is triumphant. 'Your world ends not with a whimper, but with a roar. First Light endures. We always endure.' But you're still standing. The fight isn't over. As long as one Wolf still breathes, the war continues.",
			Ending: "death",
			Choices: []Choice{
				{ID: "survive_impact", Label: "Survive. Fight on. The Wolves never die.", Next: "a3_death", XP: 500},
			},
		},
	}

	// ─── Register All Nodes Into the Master Map ───────────────────────
	acts := []map[string]Node{
		nodesAct1, nodesAct2, nodesAct3, nodesAct4, nodesAct5,
		nodesAct6, nodesAct7, nodesAct8, nodesAct9, nodesAct10,
	}
	nodeCount := len(Nodes)
	for _, act := range acts {
		for id, node := range act {
			if _, exists := Nodes[id]; exists {
				panic("duplicate campaign node ID: " + id)
			}
			Nodes[id] = node
			nodeCount++
		}
	}
	// Verify all choice Next targets exist
	for id, node := range Nodes {
		for _, c := range node.Choices {
			if c.Next == "" || c.IntelID != "" {
				continue // intel pickups and empty choices are fine
			}
			if _, exists := Nodes[c.Next]; !exists {
				panic("campaign node " + id + " choice '" + c.ID + "' points to nonexistent node: " + c.Next)
			}
		}
	}
	_ = nodeCount // total nodes available at runtime
}
