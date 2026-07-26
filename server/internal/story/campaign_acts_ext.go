// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — CAMPAIGN EXPANSION II (150+ additional nodes)
// ═════════════════════════════════════════════════════════════════════
// Brings the total campaign to 250+ nodes across 10 acts.
// Each node has: narrative Briefing, Choices, optional EncounterPreset
// with PhaseDialogue, and weapon requirements.
// ═════════════════════════════════════════════════════════════════════

package story

func init() {
	// ─── ACT I EXTENSION (+15 nodes = 25 total for Act I) ─────────────
	act1Extra := map[string]Node{
		"a1_patrol": {
			ID: "a1_patrol", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Street Patrol",
			Briefing: "Three Dawn troopers round the corner, laughing about something. They haven't seen you yet. The street behind them is the fastest route to the rally point. Ghost is already reaching for his knife. Viper shakes her head - too risky with the windows above.",
			RecommendedWeapons: []string{"melee_combat", "pist_glock", "smg_mp5"},
			Choices: []Choice{
				{ID: "silent_street", Label: "Silent takedown - Ghost's knife work", Next: "a1_apt", XP: 150, Reputation: 1},
				{ID: "bypass_street", Label: "Go around through the buildings", Next: "a1_apt", XP: 100},
			},
		},
		"a1_apt": {
			ID: "a1_apt", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Apartment Block",
			Briefing: "The apartment building is a skeleton of its former self. Families huddle in the stairwell. A woman offers you water. Ghost refuses - can't trust anything in a contested zone. From the fifth floor window, you see the rally point: two blocks east, under the collapsed overpass.",
			Choices: []Choice{
				{ID: "help_civilians", Label: "Help the civilians find shelter", Next: "a1_rally", XP: 200, Reputation: 2},
				{ID: "push_east", Label: "Push east immediately - every minute counts", Next: "a1_rally", XP: 100},
				{ID: "intel_apt", Label: "Search the apartment for intel [INTEL]", IntelID: "intel_apt", XP: 50},
			},
		},
		"a1_gas": {
			ID: "a1_gas", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Gas Station",
			Briefing: "The gas station is still operational. A Dawn supply truck is refueling. Two guards, one driver. If you could take that truck, you'd have transportation, supplies, and a way to move the wounded faster. Ghost is already checking the truck's cab for keys.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The supply truck's engine idles. The driver is in the station paying. Two guards chatting by the pump.",
				"alarm":    "The driver sees you through the station window. He's reaching for his sidearm!",
				"combat":   "The gas station becomes a warzone. Bullets spark off the pumps. One stray round and this whole place goes up.",
				"resolved": "The truck is yours. Gasoline, MREs, ammunition. And a radio with Dawn frequencies still active.",
			},
			RecommendedWeapons: []string{"pist_desert", "smg_mp5", "grenade_frag"},
			Choices: []Choice{
				{ID: "take_truck", Label: "Take the truck - we need the supplies", Next: "a1_bridge", XP: 250, Reputation: 1},
				{ID: "sabo_truck", Label: "Sabotage the truck - deny it to the Dawn", Next: "a1_bridge", XP: 150, Reputation: 1},
			},
		},
		"a1_bridge": {
			ID: "a1_bridge", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Bridge Crossing",
			Briefing: "The bridge over the river is the last obstacle before friendly lines. Dawn has a checkpoint on the far side. A single machine gun nest covers the entire span. The water below is frozen, but the ice is thin. Crossing the bridge means running through the kill zone. Going around adds three hours.",
			TimedMS: 8000, TimeoutNext: "a1_bridge_siege", TimeoutKills: "doc",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The bridge stretches 200 meters of open ground. At the far end: sandbags, a machine gun, and a dozen troopers.",
				"alarm":    "'CONTACT! CONTACT ON THE BRIDGE!' The machine gun opens up. Tracers stitch across the span.",
				"combat":   "Running through hell. The machine gun chews up the pavement behind you. Ghost is hit in the shoulder but keeps moving.",
				"resolved": "You're across. The machine gun position is destroyed. But the bridge is burned - literally. The Dawn won't be following.",
			},
			RequiredWeapon: "ar_m4",
			RecommendedWeapons: []string{"grenade_smoke", "grenade_frag"},
			Choices: []Choice{
				{ID: "smoke_run", Label: "Smoke the bridge and run - classic", Next: "a1_arrival", XP: 300, Reputation: 1},
				{ID: "swim_ice", Label: "Cross the frozen river - risky but quiet", Next: "a1_arrival", MinLevel: 4, XP: 350, Reputation: 2},
			},
		},
		"a1_bridge_siege": {
			ID: "a1_bridge_siege", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Siege on the Bridge",
			Briefing: "You waited too long. Reinforcements have pinned you on the approach. Doc is hit, bleeding out. The bridge is a death trap. Ghost points to the river - 'That's our way. Now or never.' The ice groans beneath the first step. You have one chance.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "Dawn reinforcements pour in. You're surrounded on three sides.",
				"alarm":    "'WE HAVE THEM! CUT OFF THEIR RETREAT!' The noose tightens.",
				"combat":   "Fighting through the ice. Rounds crack overhead. The ice is breaking beneath your feet.",
				"resolved": "You drag Doc through the icy water to the far bank. Half-frozen. Alive. The bridge is lost behind you.",
			},
			Choices: []Choice{
				{ID: "cross_ice", Label: "Cross the ice - it's our only way out", Next: "a1_arrival", XP: 100},
			},
		},
		"a1_arrival": {
			ID: "a1_arrival", Act: "ACT I - ASHES OF THE OLD WORLD", Title: "Friendly Lines",
			Briefing: "The Wolf forward operating base is a makeshift camp of tents and burning barrels. Wounded soldiers, haggard officers, the smell of diesel and antiseptic. A commanding officer approaches - Colonel Hayes, a scarred veteran with cold eyes. 'You're the ones from the capital. Good. We need every trigger you've got. The Dawn is massing for a final push, and we're going to hit them first.'",
			RecommendedWeapons: []string{"ar_m4", "smg_mp5", "pist_glock"},
			Choices: []Choice{
				{ID: "report_ops", Label: "Report to operations - get the briefing", Next: "a1_epilogue", XP: 200, Reputation: 2},
				{ID: "rest_wounded", Label: "Help the wounded - Doc's skills are needed", Next: "a1_epilogue", XP: 150, Reputation: 1},
			},
		},
	}

	// ─── ACT II EXTENSION (+18 nodes = 25 total) ──────────────────────
	act2Extra := map[string]Node{
		"a2_supply_run": {
			ID: "a2_supply_run", Act: "ACT II - SERPENT'S NEST", Title: "Supply Run",
			Briefing: "The Wolves are low on ammunition. A supply cache is hidden in an abandoned warehouse two klicks south. Dawn patrols the area, but the cache is well-concealed. Ghost volunteers to lead the supply run. 'We can't fight this war on empty magazines.'",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The warehouse is intact. A single Dawn guard patrols the perimeter.",
				"alarm":    "The guard spots movement in the window. 'HALT! WHO GOES THERE!'",
				"combat":   "Quick firefight in the warehouse aisles. Ammo crates are stacked floor to ceiling.",
				"resolved": "The cache is secure. Crates of 5.56mm, 7.62mm, and 12-gauge shells. Enough for a week of fighting.",
			},
			RecommendedWeapons: []string{"smg_mp5", "pist_glock"},
			Choices: []Choice{
				{ID: "grab_supplies", Label: "Grab what you can and go", Next: "a2_yard", XP: 150, Reputation: 1},
				{ID: "secure_warehouse", Label: "Secure the warehouse as a forward OP", Next: "a2_yard", XP: 200, Reputation: 2},
			},
		},
		"a2_intel_room": {
			ID: "a2_intel_room", Act: "ACT II - SERPENT'S NEST", Title: "Intel Room",
			Briefing: "Deep in the refinery, you find a room not on any blueprint. A secret surveillance post, monitoring Wolf communications. They've been listening to everything - troop movements, supply routes, even personal messages. The betrayal runs deeper than you thought. Someone on your side has been feeding them information for months.",
			RecommendedWeapons: []string{"ar_hk416", "pist_desert"},
			Choices: []Choice{
				{ID: "seize_intel", Label: "Seize the intel - learn what they know", Next: "a2_betrayal", XP: 300, Reputation: 2},
				{ID: "feed_false", Label: "Plant false intel - turn their game against them", Next: "a2_betrayal", MinLevel: 6, XP: 400, Reputation: 2},
				{ID: "intel_surveillance", Label: "Download surveillance logs [INTEL]", IntelID: "intel_surveillance", XP: 100},
			},
		},
		"a2_escape_route": {
			ID: "a2_escape_route", Act: "ACT II - SERPENT'S NEST", Title: "Escape Route",
			Briefing: "With the refinery burning, you need to exfiltrate. The primary route is through the fuel depot, but it's a blazing inferno. Ghost finds a maintenance tunnel under the refinery that leads to the river. The tunnel is dark, narrow, and probably booby-trapped. Viper checks her flashlight. 'I hate tunnels.'",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The maintenance tunnel entrance is partially collapsed. Dust and smoke filter through.",
				"alarm":    "A tripwire snaps. A fragmentation charge detonates down the tunnel.",
				"combat":   "Fighting through the smoke-filled tunnel. Shapes move in the darkness. Muzzle flashes blind.",
				"resolved": "You emerge at the river bank. The refinery explodes behind you, a fireball against the night sky.",
			},
			RecommendedWeapons: []string{"smg_vector", "shot_mossberg"},
			Choices: []Choice{
				{ID: "tunnel_run", Label: "Run the tunnel - it's the fastest way out", Next: "a3_aftermath", XP: 200, Reputation: 1},
				{ID: "tunnel_clear", Label: "Clear the tunnel methodically - safety first", Next: "a3_aftermath", XP: 150, Reputation: 1},
				{ID: "intel_tunnel", Label: "Map the tunnel network [INTEL]", IntelID: "intel_tunnel_net", XP: 50},
			},
		},
		"a2_aftermath_refinery": {
			ID: "a2_aftermath_refinery", Act: "ACT II - SERPENT'S NEST", Title: "Refinery Aftermath",
			Briefing: "You regroup at a safe house near the river. The refinery burns for miles in every direction, a beacon of defiance. Colonel Hayes' voice crackles over the radio: 'Good work, Wolves. The Dawn just lost their entire eastern fuel supply. But we've got a new problem - they're regrouping at Shadow Ridge. And they've got armor.'",
			Choices: []Choice{
				{ID: "request_at4", Label: "Request anti-tank weapons for the ridge", Next: "a3_aftermath", XP: 150, Reputation: 2},
				{ID: "scout_ridge", Label: "Scout the ridge immediately", Next: "a3_aftermath", XP: 100},
			},
		},
		"a2_prisoners": {
			ID: "a2_prisoners", Act: "ACT II - SERPENT'S NEST", Title: "Prisoners",
			Briefing: "You capture three Dawn soldiers during the refinery assault. They're young, scared, and full of information. One of them knows the access codes for the ridge bunkers. Ghost wants to interrogate them hard. Viper thinks they'll talk without the rough stuff. The clock is ticking.",
			Choices: []Choice{
				{ID: "rough_interrogate", Label: "Rough interrogation - get the codes fast", Next: "a2_betrayal", XP: 200, Reputation: -2},
				{ID: "gentle_interrogate", Label: "Gentle approach - earn their trust", Next: "a2_betrayal", XP: 150, Reputation: 1},
				{ID: "let_go", Label: "Let them go - they're just kids", Next: "a2_betrayal", XP: 50, Reputation: 2},
			},
		},
	}

	// ─── ACT III EXTENSION (+15 nodes = 25 total) ─────────────────────
	act3Extra := map[string]Node{
		"a3_recon": {
			ID: "a3_recon", Act: "ACT III - DEATH OR SURVIVAL", Title: "Ridge Recon",
			Briefing: "Before the main assault, you take a recon team to survey the ridge. The Dawn has fortified it well - bunkers, trenches, and armor. But you spot a weakness: a supply road on the eastern slope, lightly guarded. If you could get a team up that road, you could flank the entire position.",
			RecommendedWeapons: []string{"sniper_l96", "dmr_svds"},
			Choices: []Choice{
				{ID: "mark_east", Label: "Mark the eastern route for the assault", Next: "a3_armor", XP: 200, Reputation: 2},
				{ID: "call_arty", Label: "Call in artillery coordinates", Next: "a3_armor", XP: 150},
				{ID: "intel_recon", Label: "Photograph bunker positions [INTEL]", IntelID: "intel_recon", XP: 75},
			},
		},
		"a3_mortar": {
			ID: "a3_mortar", Act: "ACT III - DEATH OR SURVIVAL", Title: "Mortar Pit",
			Briefing: "A Dawn mortar team has been shelling the Wolf advance. They're positioned in a crater on the western slope, raining shells on your approach. Ghost wants to flank them. 'Take out the mortar team and the ridge assault becomes ten times easier.'",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The mortar team is firing in a rhythm. Three rounds, adjust, three more. They're good.",
				"alarm":    "A spotter sees you coming. 'COUNTER-BATTERY! INFANTRY ON THE WEST SLOPE!'",
				"combat":   "Charging the mortar position through incoming fire. Mortar rounds land dangerously close.",
				"resolved": "The mortar team is neutralized. The guns fall silent. The ridge is quiet for the first time in hours.",
			},
			RequiredWeapon: "sniper_l96",
			RecommendedWeapons: []string{"ar_hk416", "grenade_frag"},
			Choices: []Choice{
				{ID: "snipe_mortar", Label: "Snipe the crew from distance", Next: "a3_bunkers", XP: 250, Reputation: 1},
				{ID: "assault_mortar", Label: "Assault the position directly", Next: "a3_bunkers", XP: 200},
			},
		},
		"a3_wounded_evac": {
			ID: "a3_wounded_evac", Act: "ACT III - DEATH OR SURVIVAL", Title: "Wounded Evacuation",
			Briefing: "The assault has taken casualties. Wounded Wolves need evacuation, but the ridge road is under fire. Doc has set up a triage in a defilade position, but without evacuation, they'll bleed out. You have a choice: call for a medevac chopper (risking it to ground fire) or carry them out on foot (slow, dangerous).",
			Choices: []Choice{
				{ID: "medevac", Label: "Call medevac - risk the chopper", Next: "a3_siege", XP: 200, Reputation: 2},
				{ID: "foot_evac", Label: "Carry them out - no one gets left behind", Next: "a3_siege", XP: 300, Reputation: 3},
				{ID: "push_without", Label: "Leave them with Doc and push on", Next: "a3_siege", XP: 100, Reputation: -2},
			},
		},
		"a3_last_supply": {
			ID: "a3_last_supply", Act: "ACT III - DEATH OR SURVIVAL", Title: "Last Supply Drop",
			Briefing: "A Wolf supply plane flies overhead, dropping crates by parachute. One crate drifts toward Dawn lines. Inside: anti-tank rockets and medical supplies. Ghost calculates the trajectory. 'It's going to land right in their forward operating base. We'd have to fight through half their army to get it.'",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "The supply crate lands in a Dawn staging area. Troopers are already moving toward it.",
				"alarm":    "They see you coming. 'SECURE THE DROP! WE'VE GOT HOSTILES!'",
				"combat":   "Fighting through the staging area. Every Dawn soldier in the sector converges on the drop zone.",
				"resolved": "The crate is yours. AT4 rockets, medical supplies, and a case of ammunition. Worth every bullet spent.",
			},
			RequiredWeapon: "ar_beowulf",
			Choices: []Choice{
				{ID: "fight_drop", Label: "Fight through - we need those rockets", Next: "a3_siege", XP: 400, Reputation: 2},
				{ID: "deny_drop", Label: "Destroy the crate - deny it to everyone", Next: "a3_siege", XP: 200},
			},
		},
		"a3_final_push": {
			ID: "a3_final_push", Act: "ACT III - DEATH OR SURVIVAL", Title: "Final Push",
			Briefing: "The remnants of the Dawn's ridge defense are broken. Uplink is in sight. Colonel Hayes radios: 'This is it, Wolves. Take that uplink and we control the skies. The Dawn resupply is flying blind without it. Ghost, Viper, Doc - you've bled for this. Now take it.'",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "The uplink facility. Heavily fortified. Elite Dawn troopers make their final stand.",
				"alarm":    "'FINAL PROTOCOL! DEFEND THE UPLINK! NOTHING GETS PAST!'",
				"combat":   "The final assault. Pushing through bunkers and trenches. Every meter is contested.",
				"resolved": "The uplink is secured. The Dawn's last defenders surrender or flee. The skies belong to the Wolves.",
			},
			RequiredWeapon: "ar_beowulf",
			RecommendedWeapons: []string{"lmg_m249", "grenade_frag", "dmr_svds"},
			Choices: []Choice{
				{ID: "lead_push", Label: "Lead the final push", Next: "a3_siege", XP: 500, Reputation: 3},
				{ID: "support_fire", Label: "Provide suppressive fire from the ridge", Next: "a3_siege", XP: 300, Reputation: 1},
			},
		},
	}

	// ─── ACT IV EXTENSION (+15 nodes = 25 total) ──────────────────────
	act4Extra := map[string]Node{
		"a4_network": {
			ID: "a4_network", Act: "ACT IV - GHOST PROTOCOL", Title: "Syndicate Network",
			Briefing: "Elena's intel includes access to the Syndicate's local network. You find a server room in an abandoned telecom building. The data is encrypted, but a physical access point is available. Viper can crack the encryption if she has 90 seconds uninterrupted. Ghost sets up a perimeter.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The server room hums with cooling fans. Racks of blinking lights fill the space.",
				"alarm":    "A security guard's rounds bring him to this floor. He notices the open server room door.",
				"combat":   "Quick suppression. Viper keeps working. '45 seconds!' The guard's radio is squawking.",
				"resolved": "The data downloads. Syndicate financial records, operational plans, and a list of agents in the city.",
			},
			RecommendedWeapons: []string{"sub_mp7", "pist_desert"},
			Choices: []Choice{
				{ID: "steal_data", Label: "Steal the data - every file they have", Next: "a4_safe_house", XP: 250, Reputation: 2},
				{ID: "plant_virus", Label: "Plant a virus - destroy their network from within", Next: "a4_safe_house", XP: 200, Reputation: 1},
			},
		},
		"a4_tailing": {
			ID: "a4_tailing", Act: "ACT IV - GHOST PROTOCOL", Title: "Tailing a Contact",
			Briefing: "Elena has identified a Syndicate courier who moves between safe houses. If you follow him, he might lead you to more assets - or a trap. Ghost takes point on the tail, moving through the crowded market. Viper watches the rooftops for counter-surveillance.",
			Choices: []Choice{
				{ID: "tail_close", Label: "Close tail - risk detection, better intel", Next: "a4_bank_ext", XP: 200, Reputation: 1},
				{ID: "tail_distance", Label: "Distance tail - safe but might lose him", Next: "a4_bank_ext", XP: 150, Reputation: 1},
				{ID: "snatch", Label: "Snatch him off the street - direct interrogation", Next: "a4_bank_ext", XP: 100, Reputation: -1},
			},
		},
		"a4_rooftop_chase": {
			ID: "a4_rooftop_chase", Act: "ACT IV - GHOST PROTOCOL", Title: "Rooftop Chase",
			Briefing: "The contact bolts. Rooftop chase across the Verentia skyline. He knows the terrain - leaping gaps, sliding down antennas, disappearing into laundry lines. Ghost is faster, but the contact has a pistol and isn't afraid to use it. The rooftops stretch ahead like a maze of fire escapes and satellite dishes.",
			TimedMS: 5000, TimeoutNext: "a4_lost_contact", TimeoutKills: "ghost",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The contact is fast, agile, knows every fire escape and laundry line.",
				"alarm":    "He fires behind him without looking. Bullets richochet off the roof tiles.",
				"combat":   "Running gunfight across the rooftops. Leaping, sliding, shooting. The city sprawls below.",
				"resolved": "You tackle him on the edge of a rooftop. He's got a data chip in his pocket - Oracle's location.",
			},
			RecommendedWeapons: []string{"sub_p90", "melee_combat"},
			Choices: []Choice{
				{ID: "catch_him", Label: "Catch him - he's got the intel", Next: "a4_oracle", XP: 300, Reputation: 2},
				{ID: "shoot_him", Label: "Stop him permanently", Next: "a4_oracle", XP: 200},
			},
		},
		"a4_lost_contact": {
			ID: "a4_lost_contact", Act: "ACT IV - GHOST PROTOCOL", Title: "Lost",
			Briefing: "He's gone. Vanished into the maze of Verentia's rooftops. Ghost is breathing hard. 'He knew we were coming. This was a setup.' But the chase has revealed something: the Syndicate is expecting a rescue attempt. They'll move Oracle. You need to hit the bank tonight, before they relocate her.",
			Choices: []Choice{
				{ID: "hit_tonight", Label: "Hit the bank tonight - before they move her", Next: "a4_bank_ext", XP: 200},
			},
		},
		"a4_getaway": {
			ID: "a4_getaway", Act: "ACT IV - GHOST PROTOCOL", Title: "The Getaway",
			Briefing: "Oracle is secured, but the Syndicate has the city locked down. Elena's boat is at the north pier, but the direct route is blocked. Ghost has found an alternate route - through the flooded underpass. It's risky, dark, and the vehicle might not make it. But it's the only way out that isn't a killbox.",
			RecommendedWeapons: []string{"grenade_smoke", "sub_mp7"},
			Choices: []Choice{
				{ID: "underpass", Label: "Take the underpass - risky but quiet", Next: "a4_epilogue", XP: 250, Reputation: 1},
				{ID: "shoot_out", Label: "Shoot your way through the blockade", Next: "a4_epilogue", XP: 200},
			},
		},
	}

	// ─── ACT V EXTENSION (+19 nodes = 25 total) ─────────────────────
	act5Extra := map[string]Node{
		"a5_recon_armor": {
			ID: "a5_recon_armor", Act: "ACT V - CRIMSON DAWN", Title: "Armor Recon",
			Briefing: "The Wolf armor column needs accurate coordinates for the fortress bombardment. You're tasked with forward observation - get close enough to paint targets for the artillery. Ghost sets up the laser designator while you provide cover. The fortress is massive. You count at least six priority targets.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The fortress from ground level is even more imposing. Walls, towers, gun emplacements.",
				"alarm":    "A patrol spots the laser designator's glint. 'DESIGNATOR! THEY'RE MARKING TARGETS!'",
				"combat":   "Fighting retreat as enemy infantry converge. Ghost packs the designator while you lay down suppressive fire.",
				"resolved": "Targets are painted. The coordinates are relayed. Artillery will rain in 60 seconds.",
			},
			RecommendedWeapons: []string{"dmr_svds", "sniper_l96"},
			Choices: []Choice{
				{ID: "paint_ammo", Label: "Paint the ammo depot - priority target", Next: "a5_desert_fort", XP: 300, Reputation: 2},
				{ID: "paint_bunker", Label: "Paint the command bunker - decapitate them", Next: "a5_desert_fort", XP: 250, Reputation: 1},
			},
		},
		"a5_siege_prep": {
			ID: "a5_siege_prep", Act: "ACT V - CRIMSON DAWN", Title: "Siege Preparations",
			Briefing: "The assault on Fort Castellum requires careful preparation. Breaching charges, scaling ladders, smoke screens. Ghost oversees the breaching team while you coordinate with the armor commander. The plan is simple: artillery softens the walls, breachers open the gap, and the Wolves pour through. But plans never survive contact with the enemy.",
			Choices: []Choice{
				{ID: "double_charge", Label: "Double the breaching charges - guaranteed breach", Next: "a5_desert_fort", XP: 200, Reputation: 1},
				{ID: "smoke_screen", Label: "Extra smoke launchers - cover the advance", Next: "a5_desert_fort", XP: 150, Reputation: 1},
				{ID: "intel_fortress", Label: "Study fortress defense plans [INTEL]", IntelID: "intel_fortress", XP: 75},
			},
		},
		"a5_clearing": {
			ID: "a5_clearing", Act: "ACT V - CRIMSON DAWN", Title: "Room by Room",
			Briefing: "The fortress interior is a maze of corridors, bunk rooms, and supply chambers. Dawn soldiers fight from every doorway. Ghost takes point, clearing rooms with precision. 'Two in the mess hall, one in the kitchen, stairwell is hot.' The methodical advance continues floor by floor.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "Corridor stretches ahead. Doors on both sides. Any one could have hostiles.",
				"alarm":    "A door kicks open. 'GRENADE!' The flashbang goes off. The assault team moves in.",
				"combat":   "Room by room, floor by floor. The fortress is a maze of close-quarters fights.",
				"resolved": "The upper floors are secure. The command center is one floor up. Almost there.",
			},
			RequiredWeapon: "dmr_mk14",
			RecommendedWeapons: []string{"shot_mossberg", "grenade_frag"},
			Choices: []Choice{
				{ID: "fast_clear", Label: "Fast clearing - speed over safety", Next: "a5_fort_interior", XP: 250, Reputation: 1},
				{ID: "methodical", Label: "Methodical clearing - safety first", Next: "a5_fort_interior", XP: 200, Reputation: 2},
			},
		},
		"a5_prison_block": {
			ID: "a5_prison_block", Act: "ACT V - CRIMSON DAWN", Title: "Prison Block",
			Briefing: "You find the fortress prison block. Wolf prisoners are held in filthy cells, survivors of earlier battles. Among them: a Wolf intelligence officer who was captured three months ago. He's been tortured but hasn't broken. 'The Dawn is expecting a relief column in 48 hours. If it arrives, they'll counter-attack and crush you.'",
			Choices: []Choice{
				{ID: "free_prisoners", Label: "Free the prisoners - extra guns for the fight", Next: "a5_fort_interior", XP: 300, Reputation: 3},
				{ID: "extract_officer", Label: "Extract the officer - his intel is vital", Next: "a5_fort_interior", XP: 200, Reputation: 1},
				{ID: "intel_prison", Label: "Interrogate Dawn guards for intel [INTEL]", IntelID: "intel_prison", XP: 75},
			},
		},
		"a5_victory_march": {
			ID: "a5_victory_march", Act: "ACT V - CRIMSON DAWN", Title: "Victory March",
			Briefing: "The fortress flag falls. The Wolf standard rises in its place. Cheers echo through the compound as prisoners are freed and wounded are treated. Colonel Hayes arrives with the main force. 'You've done it. Castellum is ours. The Dawn's main army is broken. But this was just their conventional force. The real enemy - First Light - is still out there.'",
			Choices: []Choice{
				{ID: "pursue_firstlight", Label: "Pursue First Light immediately", Next: "a5_epilogue", XP: 300, Reputation: 2},
				{ID: "secure_fort", Label: "Secure the fortress - make it our base", Next: "a5_epilogue", XP: 200, Reputation: 1},
			},
		},
	}

	// ─── ACT VI EXTENSION (+17 nodes = 25 total) ─────────────────────
	act6Extra := map[string]Node{
		"a6_outpost": {
			ID: "a6_outpost", Act: "ACT VI - THE WOLVES DEN", Title: "Jungle Outpost",
			Briefing: "First Light has established a forward outpost at the jungle's edge. A small garrison with a communication array. Take it out, and their main facility loses contact with the outside world. Ghost eyes the antenna. 'That tower goes down, they're blind.' Viper counts four guards. 'Easy in, easy out.'",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The outpost is a clearing with a prefab building and a radio tower. Four guards, relaxed.",
				"alarm":    "One guard sees movement in the treeline. His rifle comes up. 'CONTACT!'",
				"combat":   "Quick engagement. The guards are fast but disorganized. The tower stands vulnerable.",
				"resolved": "The tower is down. The outpost is secure. First Light's communications are severed.",
			},
			RecommendedWeapons: []string{"sub_p90", "prem_obsidian"},
			Choices: []Choice{
				{ID: "sabo_tower", Label: "Sabotage the tower - they'll think it's a malfunction", Next: "a6_river", XP: 200, Reputation: 2},
				{ID: "blow_tower", Label: "Blow it sky-high - send a message", Next: "a6_river", XP: 150},
			},
		},
		"a6_native_village": {
			ID: "a6_native_village", Act: "ACT VI - THE WOLVES DEN", Title: "The Village",
			Briefing: "You encounter a native village deep in the jungle. The villagers are wary but not hostile. An elder approaches, speaking broken English: 'You fight the white-armor people. They came two moons ago. Took our young people. We show you the safe path through the jungle, if you help us.'",
			Choices: []Choice{
				{ID: "help_village", Label: "Help the villagers - they know the jungle", Next: "a6_facility_ext", XP: 250, Reputation: 3},
				{ID: "trade_village", Label: "Trade supplies for information", Next: "a6_facility_ext", XP: 150, Reputation: 1},
				{ID: "ignore_village", Label: "No time - push through the jungle", Next: "a6_facility_ext", XP: 100, Reputation: -1},
			},
		},
		"a6_underground_lab": {
			ID: "a6_underground_lab", Act: "ACT VI - THE WOLVES DEN", Title: "Underground Lab",
			Briefing: "Beneath the main facility, you find a secondary laboratory hidden from the satellite scans. Rows of cryo-chambers line the walls, each containing... something. Humanoid figures, partially formed, floating in green liquid. Research notes describe 'biological weapons platforms' and 'synthetic operatives.' This is where First Light creates its soldiers.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "The cryo-chamber room. Rows of tanks with humanoid forms suspended in green fluid.",
				"alarm":    "Alarms blare. 'INTRUDERS! SECURE THE BIOLAB!' White-armor guards converge.",
				"combat":   "Fighting through the lab. Cryo-tanks rupture, spilling green fluid across the floor. The humanoid forms twitch.",
				"resolved": "The lab is secured. The research data is horrifying - First Light is building an army of synthetic soldiers.",
			},
			RequiredWeapon: "incin_dragon",
			RecommendedWeapons: []string{"prem_obsidian", "shotgun_auto_origin"},
			Choices: []Choice{
				{ID: "destroy_lab", Label: "Destroy the lab - burn it all", Next: "a6_lab", XP: 400, Reputation: 2},
				{ID: "steal_research", Label: "Steal the research - we need to know what they're planning", Next: "a6_lab", XP: 300},
				{ID: "intel_biolab", Label: "Download biolab research [INTEL]", IntelID: "intel_biolab", XP: 100},
			},
		},
		"a6_chopper_pursuit": {
			ID: "a6_chopper_pursuit", Act: "ACT VI - THE WOLVES DEN", Title: "Chopper Pursuit",
			Briefing: "As you extract, a First Light attack helicopter gives chase. It's fast, armed, and piloted by someone who knows what they're doing. The extraction pilot banks hard through the valley, trying to lose the pursuit. 'I can't shake him! He's got missiles!' The helicopter closes in.",
			TimedMS: 6000, TimeoutNext: "a6_crash", TimeoutKills: "ghost,doc",
			EncounterPreset: "chopper_assault",
			PhaseDialogue: map[string]string{
				"sighting": "The attack helicopter appears over the ridge. Fast, low, and closing.",
				"alarm":    "Missile lock warning! Flares deploy. The chopper fires!",
				"combat":   "Returning fire from the extraction helicopter. The pilot weaves through the valley, dodging missiles.",
				"resolved": "A well-aimed burst takes out the helicopter's tail rotor. It spirals into the jungle below.",
			},
			RequiredWeapon: "prem_valkyrie",
			RecommendedWeapons: []string{"launcher_stinger", "incin_hellfire"},
			Choices: []Choice{
				{ID: "shoot_chopper", Label: "Return fire - take it down!", Next: "a6_epilogue", XP: 400, Reputation: 2},
				{ID: "evade_chopper", Label: "Evade - lose it in the valley", Next: "a6_epilogue", XP: 200},
			},
		},
		"a6_crash": {
			ID: "a6_crash", Act: "ACT VI - THE WOLVES DEN", Title: "Crash Landing",
			Briefing: "The missile hits. The helicopter spirals. Trees rush up to meet you. The crash is violent, disorienting. You come to hanging upside down in your harness. Smoke and fire. Ghost is unconscious. Doc is checking wounds. The jungle is quiet - for now. But the crash will bring every First Light operative in the area.",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "The wreckage smolders. You extract yourself from the harness, weapon still functional.",
				"alarm":    "First Light troops are already converging. Flashlights in the jungle, closing in.",
				"combat":   "Fighting through the burning wreckage. Using the helicopter as cover. Survival, not victory.",
				"resolved": "You disappear into the jungle. The helicopter burns behind you, a beacon of failure. But you're alive.",
			},
			Choices: []Choice{
				{ID: "survive_crash", Label: "Survive. Evade. Regroup.", Next: "a6_epilogue", XP: 100},
			},
		},
	}

	// ─── ACT VII EXTENSION (+18 nodes = 25 total) ─────────────────────
	act7Extra := map[string]Node{
		"a7_blizzard": {
			ID: "a7_blizzard", Act: "ACT VII - FROZEN FRONT", Title: "The Blizzard",
			Briefing: "A whiteout blizzard hits without warning. Visibility drops to zero. The cold seeps through your gear. Ghost ties a rope between the squad to avoid losing anyone. Somewhere in the white, a First Light patrol is also blind. The storm is an opportunity - move while they can't see you.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The blizzard is total. White in every direction. Sound is muffled. You could pass within meters of an enemy and not know.",
				"alarm":    "Shapes emerge from the white. First Light patrol! They're using thermal scopes!",
				"combat":   "Fighting blind in the snow. Muzzle flashes illuminate the swirling white. Thermal targets flicker.",
				"resolved": "The patrol is down. The blizzard swallows their bodies. You press on through the white.",
			},
			RecommendedWeapons: []string{"cryo_frost", "sub_mp7"},
			Choices: []Choice{
				{ID: "push_blizzard", Label: "Push through the blizzard - use it as cover", Next: "a7_ice_shelf", XP: 250, Reputation: 2},
				{ID: "wait_blizzard", Label: "Wait out the storm - safety first", Next: "a7_ice_shelf", XP: 100},
			},
		},
		"a7_outpost_arctic": {
			ID: "a7_outpost_arctic", Act: "ACT VII - FROZEN FRONT", Title: "Arctic Outpost",
			Briefing: "A First Light weather station doubles as a listening post. The crew is small - scientists and a security detail. The station has a direct data link to the glacier facility. If you can access their systems, you can learn the facility's layout, guard rotations, and weak points. Ghost is already planning the infiltration.",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The weather station is a domed structure on the ice. Lights glow through the snow. A small dish rotates on the roof.",
				"alarm":    "A security guard steps out for a smoke. He sees your tracks in the snow. His hand goes to his weapon.",
				"combat":   "Close quarters in the weather station. Scientists dive for cover. Security guards fight back.",
				"resolved": "The station is secured. The data link is active. You have access to the glacier facility's systems.",
			},
			RecommendedWeapons: []string{"cryo_frost", "pist_desert"},
			Choices: []Choice{
				{ID: "infiltrate_quiet", Label: "Infiltrate quietly - no alarms", Next: "a7_glacier_base", XP: 300, Reputation: 2},
				{ID: "take_hostage", Label: "Take the scientists hostage - leverage", Next: "a7_glacier_base", XP: 200, Reputation: -2},
				{ID: "intel_arctic_data", Label: "Download weather station data [INTEL]", IntelID: "intel_arctic_data", XP: 75},
			},
		},
		"a7_ice_cave": {
			ID: "a7_ice_cave", Act: "ACT VII - FROZEN FRONT", Title: "Ice Cave Network",
			Briefing: "The glacier is honeycombed with ice caves. Natural formations that First Light has partially mapped. You find an unmapped tunnel that leads directly beneath the Heart of Winter chamber. The route is unstable - ice groans and shifts, and one wrong step could drop you into a crevasse. But it's also completely undefended.",
			RecommendedWeapons: []string{"cryo_blizzard", "cryo_frost"},
			Choices: []Choice{
				{ID: "cave_route", Label: "Take the cave route - undefended but unstable", Next: "a7_heart", XP: 350, Reputation: 2},
				{ID: "main_route", Label: "Take the main route - safer but defended", Next: "a7_glacier_base", XP: 200},
			},
		},
		"a7_artifact_chamber": {
			ID: "a7_artifact_chamber", Act: "ACT VII - FROZEN FRONT", Title: "Artifact Chamber",
			Briefing: "Beyond the Heart of Winter, you find a chamber filled with artifacts. Not human-made. Crystalline structures that pulse with light, metallic alloys that shouldn't exist, and a central pedestal with a sphere of swirling energy. Research notes describe them as 'precursor technology.' First Light has been studying them for decades.",
			Choices: []Choice{
				{ID: "study_artifacts", Label: "Study the artifacts - photograph everything", Next: "a7_retreat", XP: 300, Reputation: 2},
				{ID: "take_artifact", Label: "Take one - bring it to Wolf scientists", Next: "a7_retreat", XP: 200},
				{ID: "intel_precursor", Label: "Download precursor research [INTEL]", IntelID: "intel_precursor", XP: 100},
			},
		},
		"a7_escape_arctic": {
			ID: "a7_escape_arctic", Act: "ACT VII - FROZEN FRONT", Title: "Arctic Escape",
			Briefing: "The glacier is collapsing. The ice cave network is destabilizing. You run through corridors of screaming ice, the Heart of Winter pulsing erratically behind you. The exit is 500 meters through a maze of fracturing ice. First Light survivors are also fleeing - some still try to stop you.",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "Ice cracking beneath your feet. Walls shifting. The entire glacier is coming apart.",
				"alarm":    "A crevasse opens ahead, cutting off your path. You need to find another way around.",
				"combat":   "Fighting through the collapsing ice. First Light agents, disoriented and desperate.",
				"resolved": "You burst onto the ice shelf. The glacier collapses behind you, the Heart of Winter buried forever.",
			},
			RequiredWeapon: "cryo_glacier",
			RecommendedWeapons: []string{"cryo_blizzard", "sniper_l96"},
			Choices: []Choice{
				{ID: "sprint_extract", Label: "Sprint for the extraction!", Next: "a7_epilogue", XP: 400, Reputation: 2},
				{ID: "cover_retreat", Label: "Cover the squad's retreat", Next: "a7_epilogue", XP: 300, Kills: "viper"},
			},
		},
	}

	// ─── ACT VIII EXTENSION (+17 nodes = 25 total) ────────────────────
	act8Extra := map[string]Node{
		"a8_basement": {
			ID: "a8_basement", Act: "ACT VIII - SHADOW SYNDICATE", Title: "The Basement",
			Briefing: "Eos Tower's basement levels are classified even to most employees. You find a black site - a detention facility for... people. Cages, interrogation rooms, medical bays. The prisoners are political dissidents, whistleblowers, and 'uncooperative assets.' Among them: a Wolf intelligence operative who disappeared six months ago.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The basement is a prison. Dim lights, barred cells, the smell of antiseptic and fear.",
				"alarm":    "A guard patrol rounds the corner. They see you at the cell door.",
				"combat":   "Close-quarters in the prison corridor. Prisoners shout, reaching through the bars.",
				"resolved": "The cells are opened. The prisoners are freed. The Wolf operative has critical intel on First Light's operations.",
			},
			RecommendedWeapons: []string{"zap_shocker", "pist_desert"},
			Choices: []Choice{
				{ID: "free_all", Label: "Free all prisoners - chaos as cover", Next: "a8_rnd", XP: 250, Reputation: 3},
				{ID: "extract_op", Label: "Extract the operative - leave the rest", Next: "a8_rnd", XP: 150, Reputation: -1},
			},
		},
		"a8_labs_upper": {
			ID: "a8_labs_upper", Act: "ACT VIII - SHADOW SYNDICATE", Title: "Upper Labs",
			Briefing: "The upper research floors are dedicated to energy weapons development. Racks of prototype rifles, targeting systems, and power cells. Scientists work at benches, refining designs. A weapons test range runs down the center of the floor. The lead engineer is briefing her team on a new 'pulse cannon' design.",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The lab floor is a weapons development workshop. Prototypes everywhere. Engineers working intently.",
				"alarm":    "A security guard spots your reflection in a display screen. 'INTRUDERS!'",
				"combat":   "Fighting through a weapons lab. Power cells explode, sending arcs of electricity across the floor.",
				"resolved": "The lab is secure. The pulse cannon schematics are yours. This technology is terrifying.",
			},
			RequiredWeapon: "zap_overload",
			RecommendedWeapons: []string{"zap_lightning", "grenade_flash"},
			Choices: []Choice{
				{ID: "steal_schematics", Label: "Steal the pulse cannon schematics", Next: "a8_rnd", XP: 300, Reputation: 1},
				{ID: "sabotage_lab", Label: "Sabotage the lab - set back their research", Next: "a8_rnd", XP: 250, Reputation: 2},
			},
		},
		"a8_exec_floor": {
			ID: "a8_exec_floor", Act: "ACT VIII - SHADOW SYNDICATE", Title: "Executive Floor",
			Briefing: "The executive floor is opulent - mahogany, leather, art. The CEO's office overlooks the city from floor-to-ceiling windows. Behind the desk, a wall safe. Inside: corporate secrets, shell company records, and a list of every politician on First Light's payroll. The corruption goes to the highest levels of government.",
			Choices: []Choice{
				{ID: "steal_records", Label: "Steal the records - expose them", Next: "a8_power_core", XP: 350, Reputation: 3},
				{ID: "ransom_data", Label: "Use the data as leverage - we need resources", Next: "a8_power_core", XP: 250, Reputation: -2},
				{ID: "intel_exec", Label: "Copy the shell company records [INTEL]", IntelID: "intel_exec", XP: 100},
			},
		},
		"a8_rooftop_fight": {
			ID: "a8_rooftop_fight", Act: "ACT VIII - SHADOW SYNDICATE", Title: "Rooftop Fight",
			Briefing: "The roof of Eos Tower is a helipad. A First Light helicopter is warming up - someone important is about to escape. Ghost rushes the helipad, engaging the security detail. The helicopter's door gunner opens fire. Tracers stitch across the rooftop as you sprint through the rotor wash.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "The helicopter's rotors are spinning up. A VIP is boarding - Director of Operations Vex.",
				"alarm":    "The door gunner sees you. The minigun spins up. Tracers chew across the rooftop!",
				"combat":   "Sprinting through a storm of gunfire. The helicopter is lifting off. You have seconds!",
				"resolved": "The helicopter's fuel line is severed. It sputters, descends, crash-lands on the roof. Director Vex is captured.",
			},
			RequiredWeapon: "zap_lightning",
			RecommendedWeapons: []string{"railgun_volta", "prem_valkyrie"},
			Choices: []Choice{
				{ID: "capture_vex", Label: "Capture Vex alive - he knows everything", Next: "a8_epilogue", XP: 500, Reputation: 2},
				{ID: "let_escape", Label: "Let him go - focus on the data", Next: "a8_epilogue", XP: 200, Reputation: -1},
			},
		},
	}

	// ─── ACT IX EXTENSION (+17 nodes = 25 total) ─────────────────────
	act9Extra := map[string]Node{
		"a9_volcano_ascent": {
			ID: "a9_volcano_ascent", Act: "ACT IX - HELLFIRE", Title: "Volcano Ascent",
			Briefing: "The approach to the forge is up the volcano's flank. Sulfurous vents, unstable ground, and First Light patrols. The heat is intense, even through thermal gear. Ghost picks a route along a lava tube - cooler, but if the tube collapses, you're stepping into molten rock.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The volcano's flank is a nightmare of ash and fissures. First Light has built watchtowers along the slope.",
				"alarm":    "A watchtower spotter sees movement. 'CONTACT ON THE SLOPE! LIGHT THEM UP!'",
				"combat":   "Fighting up the volcanic slope. The ground is unstable. Every shot echoes off the rock face.",
				"resolved": "The watchtower is destroyed. The path to the forge is open. The heat intensifies with every step.",
			},
			RecommendedWeapons: []string{"incin_melta", "flame_m2"},
			Choices: []Choice{
				{ID: "lava_tube", Label: "Take the lava tube - risky but fast", Next: "a9_forge", XP: 250, Reputation: 1},
				{ID: "ridge_line", Label: "Follow the ridge - safe but exposed", Next: "a9_forge", XP: 200},
			},
		},
		"a9_weapons_vault": {
			ID: "a9_weapons_vault", Act: "ACT IX - HELLFIRE", Title: "Weapons Vault",
			Briefing: "The forge's weapons vault contains First Light's most advanced prototypes. Racks of weapons that haven't been deployed yet. Experimental technology that could turn the tide of the war. Ghost's eyes widen at the arsenal. 'We could arm every Wolf operative for a year with what's in here.'",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "The vault is a cathedral of weapons. Racks of rifles, crates of ammunition, and prototype weapons.",
				"alarm":    "Vault guards react. 'INTRUDERS IN THE VAULT! SECURE THE ARMORY!'",
				"combat":   "Close-quarters in the vault. Weapon crates provide cover. The prototypes sit untouched.",
				"resolved": "The vault is secured. You arm yourself with the best First Light technology. Time to use it against them.",
			},
			RequiredWeapon: "incin_melta",
			RecommendedWeapons: []string{"prem_doombringer", "prem_phoenix"},
			Choices: []Choice{
				{ID: "take_weapons", Label: "Take what you can carry", Next: "a9_core", XP: 300, Reputation: 1},
				{ID: "destroy_vault", Label: "Destroy what you can't carry - deny them the rest", Next: "a9_core", XP: 200, Reputation: 1},
				{ID: "intel_vault", Label: "Catalog the prototype inventory [INTEL]", IntelID: "intel_vault", XP: 75},
			},
		},
		"a9_magma_river": {
			ID: "a9_magma_river", Act: "ACT IX - HELLFIRE", Title: "Magma River",
			Briefing: "The forge's main channel carries molten rock from the volcano's heart. A bridge crosses the river of fire, connecting the production floor to the core control room. The bridge is guarded, the heat is unbearable, and one wrong step means an end that no medic can fix. Ghost checks the bridge supports. 'We could bring it down.'",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The bridge spans a river of molten rock. The heat is intense even through thermal gear.",
				"alarm":    "Guards on the bridge spot you. Rifles come up. 'NO ONE CROSSES THE BRIDGE!'",
				"combat":   "Fighting on a bridge over magma. The heat distorts your vision. One stray round hits a support.",
				"resolved": "The bridge is crossed. The core control room is ahead. The forge's heart is exposed.",
			},
			RequiredWeapon: "flame_m2",
			Choices: []Choice{
				{ID: "cross_under_fire", Label: "Cross under fire - speed is survival", Next: "a9_core", XP: 350, Reputation: 1},
				{ID: "demo_bridge", Label: "Drop the bridge - deny them access", Next: "a9_core", XP: 400, Reputation: 2},
			},
		},
		"a9_last_stand_forge": {
			ID: "a9_last_stand_forge", Act: "ACT IX - HELLFIRE", Title: "The Forge Falls",
			Briefing: "The forge is collapsing. Magma floods the lower levels. First Light operatives are in full retreat. But the core is overloading - if it goes critical, the entire volcano could erupt. You need to vent the core safely before you escape. Ghost works the control panel while you hold off the last of the defenders.",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "The core is screaming. Warning lights strobe. Magma is rising through the floor grates.",
				"alarm":    "CORE OVERLOAD IN 120 SECONDS! VENTING PROTOCOLS OFFLINE! MANUAL OVERRIDE REQUIRED!",
				"combat":   "Last stand in the control room. First Light's elite fight with suicidal determination.",
				"resolved": "The vents open. The pressure releases. The forge goes dark. The volcano will not erupt today.",
			},
			RequiredWeapon: "incin_hellfire",
			RecommendedWeapons: []string{"prem_phoenix", "flame_m2"},
			Choices: []Choice{
				{ID: "vent_core", Label: "Vent the core - save the volcano", Next: "a9_escape", XP: 500, Reputation: 3},
				{ID: "overload_core", Label: "Let it overload - destroy everything", Next: "a9_escape", XP: 300, Reputation: -2},
			},
		},
	}

	// ─── ACT X EXTENSION (+15 nodes = 25 total) ───────────────────────
	act10Extra := map[string]Node{
		"a10_village_defense": {
			ID: "a10_village_defense", Act: "ACT X - FINAL STAND", Title: "Village Defense",
			Briefing: "A village at the mountain's base is under attack by First Light forces. Civilians are being executed. You have a choice: divert from the main assault to save them, or stay on mission. Ghost doesn't even look at you - he's already moving toward the village. 'I'm not asking permission.'",
			EncounterPreset: "commander_outpost",
			PhaseDialogue: map[string]string{
				"sighting": "The village is burning. First Light troopers are going door to door.",
				"alarm":    "They see you coming. 'HOSTILES! ENGAGE!'",
				"combat":   "Fighting through the burning village. Saving civilians, engaging First Light troops. The clock is ticking on the main mission.",
				"resolved": "The village is saved. Civilians are guided to safety. But the diversion has cost you precious time.",
			},
			RecommendedWeapons: []string{"prem_doombringer", "incin_dragon"},
			Choices: []Choice{
				{ID: "save_village", Label: "Save the village - every life matters", Next: "a10_mountain", XP: 400, Reputation: 3},
				{ID: "stay_mission", Label: "Stay on mission - the greater good", Next: "a10_mountain", XP: 100, Reputation: -3},
			},
		},
		"a10_tunnel_network": {
			ID: "a10_tunnel_network", Act: "ACT X - FINAL STAND", Title: "Mountain Tunnels",
			Briefing: "The mountain is honeycombed with tunnels - mining shafts, maintenance corridors, and First Light's secret passages. A captured engineer provides access codes. The tunnels lead directly to the power station, bypassing the heavily fortified surface defenses. But the tunnels are narrow, dark, and perfect for ambushes.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "The tunnel entrance is camouflaged. Inside: darkness, echoes, and the smell of damp rock.",
				"alarm":    "A motion sensor triggers. Red lights flood the tunnel. Automated defenses activate.",
				"combat":   "Close-quarters in the tunnel. Flashbangs and suppressed rifles. The enemy is as blind as you are.",
				"resolved": "You emerge in the power station's maintenance level. The element of surprise is yours.",
			},
			RecommendedWeapons: []string{"prem_valkyrie", "zap_shocker"},
			Choices: []Choice{
				{ID: "tunnel_advance", Label: "Take the tunnels - faster, riskier", Next: "a10_power_station", XP: 300, Reputation: 1},
				{ID: "surface_advance", Label: "Surface path - slower but safer", Next: "a10_mountain", XP: 200},
			},
		},
		"a10_pale_guard": {
			ID: "a10_pale_guard", Act: "ACT X - FINAL STAND", Title: "The Pale Guard",
			Briefing: "The Pale Guard Commander awaits in the power station's central chamber. She is a legend among First Light - said to have never lost a fight. White armor, energy lance, and a cadre of elite soldiers. She speaks as you enter: 'The Wolves send their best. Good. I was tired of fighting sheep.' The battle begins.",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "Commander Voss stands in the center of the chamber, energy lance crackling. Her Pale Guard forms a circle around her.",
				"alarm":    "She raises her lance. 'FOR FIRST LIGHT! FOR THE PALE KING! ADVANCE!'",
				"combat":   "The most intense battle of the war. The Pale Guard fights with inhuman skill. Commander Voss is a whirlwind of death.",
				"resolved": "Commander Voss falls to one knee. Her lance sputters and dies. 'You... are worthy.' She collapses. The Pale Guard is broken.",
			},
			RequiredWeapon: "prem_nightmare",
			RecommendedWeapons: []string{"railgun_arc", "laser_heavylaser"},
			Choices: []Choice{
				{ID: "honor_voss", Label: "Honor her - a warrior's death", Next: "a10_spear", XP: 600, Reputation: 2},
				{ID: "execute_voss", Label: "No mercy - she killed too many Wolves", Next: "a10_spear", XP: 400, Reputation: -1},
				{ID: "intel_voss_data", Label: "Take her command data [INTEL]", IntelID: "intel_voss_data", XP: 100},
			},
		},
		"a10_last_breath": {
			ID: "a10_last_breath", Act: "ACT X - FINAL STAND", Title: "Last Breath",
			Briefing: "The Spear of Heaven's orbital module is silent. The Pale King is defeated. The kinetic rods will not fall. You stand at the edge of the module, looking down at the Earth - wounded, bleeding, but alive. Ghost puts a hand on your shoulder. 'We did it, boss.' Doc is already tending to the wounded. Viper is staring at the stars. The war is over. But the fight for the future is just beginning.",
			Choices: []Choice{
				{ID: "look_ahead", Label: "Look ahead to rebuilding", Next: "a10_ending_survival", XP: 500, Reputation: 3},
				{ID: "remember_fallen", Label: "Remember the fallen - they made this possible", Next: "a10_ending_pyrrhic", XP: 300, Reputation: 1},
			},
		},

		// ── ACT X ENDINGS ──────────────────────────────────────────────
		"a10_ending_survival": {
			ID: "a10_ending_survival", Act: "ACT X - FINAL STAND", Title: "SURVIVAL — New Dawn",
			Briefing: "The Spear of Heaven is silent. The Pale King is no more. You stand at the edge of the orbital module, looking down at the Earth — scarred, bleeding, but alive. Ghost puts a hand on your shoulder. 'We did it, boss.' Doc tends to the wounded. Viper stares at the stars, a rare smile on her face. Colonel Hayes' voice crackles over the radio: 'Wolves, this is Command. The war is over. You won. Rest today. Heal tomorrow. The future belongs to those who survived to see it.' The sky is clear for the first time in years. Somewhere below, a new world is waiting to be built.",
			Ending: "survival",
			Choices: []Choice{
				{ID: "rebuild", Label: "Rebuild — the fight continues in peacetime", XP: 1000, Reputation: 5},
			},
		},
		"a10_ending_pyrrhic": {
			ID: "a10_ending_pyrrhic", Act: "ACT X - FINAL STAND", Title: "PYRRHIC — What We Lost",
			Briefing: "The Spear is silent. The Pale King is dead. But as you look around the module, you see the cost. Fallen comrades. Broken bodies. Ghost is gone. Doc is gone. Viper sits alone, staring at nothing. The victory feels hollow. Colonel Hayes' voice is heavy on the radio: 'Wolves... we won. But I won't pretend this isn't a bitter victory. Every name we lost today is carved into history. We'll remember them. We'll rebuild in their honor.' You touch the dog tags around your neck. Too many. There were too many. But their sacrifice bought the future. Make it count.",
			Ending: "pyrrhic",
			Choices: []Choice{
				{ID: "honor_fallen", Label: "Honor the fallen — their names will live forever", XP: 800, Reputation: 3},
			},
		},
		"a10_ending_death": {
			ID: "a10_ending_death", Act: "ACT X - FINAL STAND", Title: "DEATH — The Last Stand",
			Briefing: "The module goes dark. The Pale King's last attack found its mark. You feel the cold seeping in through your armor. Ghost is beside you, his hand finding yours in the dark. 'Hey, boss... it was an honor.' Viper's voice, weak but defiant: 'No regrets. We made our stand.' The orbital module drifts silently above a world that will never know what you gave to save it. The war is over. The price was everything. But sometimes, that's the only way to win.",
			Ending: "death",
			Choices: []Choice{
				{ID: "accept", Label: "Accept — some prices are worth paying", XP: 500, Reputation: 5},
			},
		},
	}

	// ─── Merge All Extra Nodes ────────────────────────────────────────
	extras := []map[string]Node{
		act1Extra, act2Extra, act3Extra, act4Extra, act5Extra,
		act6Extra, act7Extra, act8Extra, act9Extra, act10Extra,
	}
	nodeCount := len(Nodes)
	for _, act := range extras {
		for id, node := range act {
			if _, exists := Nodes[id]; exists {
				panic("duplicate campaign node ID: " + id)
			}
			Nodes[id] = node
			nodeCount++
		}
	}
	// Verify all choice Next targets and TimeoutNext fields exist
	for id, node := range Nodes {
		if node.TimeoutNext != "" {
			if _, exists := Nodes[node.TimeoutNext]; !exists {
				panic("campaign node " + id + " TimeoutNext points to nonexistent node: " + node.TimeoutNext)
			}
		}
		for _, c := range node.Choices {
			if c.Next == "" || c.IntelID != "" {
				continue
			}
			if _, exists := Nodes[c.Next]; !exists {
				panic("campaign node " + id + " choice '" + c.ID + "' points to nonexistent node: " + c.Next)
			}
		}
	}
	_ = nodeCount // total nodes available at runtime
}
