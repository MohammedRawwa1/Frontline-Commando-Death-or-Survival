// ═════════════════════════════════════════════════════════════════════
// FRONTLINE COMMANDO — HISTORICAL CAMPAIGN 1800-2026
// ═════════════════════════════════════════════════════════════════════
// 10 Acts spanning real world military history:
// Act I:   Napoleonic Wars (1800-1815)
// Act II:  American Civil War (1861-1865)
// Act III: World War I (1914-1918)
// Act IV:  World War II — Nazi Regime (1939-1945)
// Act V:   Cold War (1947-1991)
// Act VI:  Vietnam War (1955-1975)
// Act VII: Gulf War / Modern Warfare (1990-2000)
// Act VIII: War on Terror (2001-2015)
// Act IX:  Israel / Middle East Conflicts (1948-2026)
// Act X:   Drone Warfare / Autonomous Future (2026+)
//
// Each act features real historical figures, battles, and weapons
// from the era. Boss fights include Napoleon, Hitler, Charles, etc.
// ═════════════════════════════════════════════════════════════════════

package story

func init() {
	// ═════════════════════════════════════════════════════════════════════
	// ACT I: NAPOLEONIC WARS (1800-1815)
	// Boss: Napoleon Bonaparte — Austerlitz, Jena, Waterloo
	// Weapons: Muskets, cannons, cavalry sabers
	// ═════════════════════════════════════════════════════════════════════

	act1History := map[string]Node{
		"a1_napoleon_rise": {
			ID: "a1_napoleon_rise", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "The Corsican",
			Briefing: "1805. Europe trembles under the boot of a single man. Napoleon Bonaparte, the Corsican corporal who crowned himself Emperor, has reshaped the continent through relentless campaigns. From the ashes of the French Revolution, he forged the Grande Armée — the most formidable fighting force the world has ever seen. You are a young officer in the Russian Imperial Army, and you've been tasked with something impossible: slow the French advance long enough for the combined Russo-Austrian forces to assemble at Austerlitz. The fate of Europe rests on your shoulders.",
			Choices: []Choice{
				{ID: "march", Label: "March to Austerlitz — meet Napoleon's army head-on", Next: "a1_austerlitz", XP: 200, Reputation: 2},
				{ID: "scout", Label: "Scout French positions — knowledge is power", Next: "a1_austerlitz", XP: 150, Reputation: 1},
			},
		},
		"a1_austerlitz": {
			ID: "a1_austerlitz", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "Battle of Austerlitz",
			Briefing: "December 2, 1805. The sun rises over the Pratzen Heights. Below, 73,000 French soldiers face 85,000 Russians and Austrians. Napoleon has deliberately weakened his right flank, baiting the Allies into attacking. You see the trap — but your generals are already committing. The Battle of the Three Emperors begins. Napoleon himself commands from the center, his Grande Armée moving like clockwork. Cannon fire thunders across the frozen fields as columns of infantry advance through the morning mist.",
			TimedMS: 8000, TimeoutNext: "a1_austerlitz_break", TimeoutKills: "officer",
			EncounterPreset: "napoleonic_line",
			PhaseDialogue: map[string]string{
				"sighting": "French columns emerge from the mist, bayonets gleaming. Drums beat the rhythm of advance.",
				"alarm":    "The French right flank crumbles — as planned. Allied forces pour into the gap. 'IT'S A TRAP!'",
				"combat":   "Napoleon's hidden corps smash into the Allied flank. The Pratzen Heights are lost. Musket fire and cannonade create a hell of smoke and steel.",
				"resolved": "The Allied army shatters. Thousands flee across the frozen lakes as French artillery breaks the ice. Napoleon has won his greatest victory.",
			},
			Choices: []Choice{
				{ID: "hold_pratzen", Label: "Hold the Heights — buy time for retreat", Next: "a1_retreat_1805", MinLevel: 2, XP: 400, Reputation: 2},
				{ID: "rally", Label: "Rally the broken units — save what you can", Next: "a1_retreat_1805", XP: 200, Reputation: 1},
			},
		},
		"a1_austerlitz_break": {
			ID: "a1_austerlitz_break", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "The Frozen Lake",
			Briefing: "The battle is lost. Through smoke and chaos, you lead survivors across the frozen Satschan Lake. French artillery shells crash through the ice. Men disappear into the freezing water. Napoleon watches from the heights, his silhouette stark against the setting sun. The coalition is shattered. Europe belongs to France.",
			Choices: []Choice{
				{ID: "survive_austerlitz", Label: "Survive — fight another day", Next: "a1_1806_prussia", XP: 100},
			},
		},
		"a1_1806_prussia": {
			ID: "a1_1806_prussia", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "Jena-Auerstedt",
			Briefing: "1806. Prussia challenges Napoleon's dominance. The Prussian army, still fighting with Frederick the Great's tactics, is no match for the Grande Armée. At Jena and Auerstedt, Napoleon smashes the Prussian military machine in a single day. You're attached to the Prussian staff, watching in horror as your army's rigid linear formations are destroyed by Napoleon's flexible corps system. The Duke of Brunswick is mortally wounded. Prussian resistance crumbles.",
			EncounterPreset: "napoleonic_cavalry",
			PhaseDialogue: map[string]string{
				"sighting": "Prussian lines march in perfect formation. Beautiful. Inflexible. Doomed.",
				"alarm":    "French skirmishers shred the Prussian lines with aimed fire. The columns advance.",
				"combat":   "The Prussian line shatters. Cavalry charges into the chaos. It's a massacre, not a battle.",
				"resolved": "Prussia surrenders within weeks. Napoleon enters Berlin in triumph.",
			},
			Choices: []Choice{
				{ID: "flee_prussia", Label: "Flee to Russia — warn the Tsar", Next: "a1_wagram", XP: 300, Reputation: 2},
				{ID: "surrender", Label: "Surrender and await liberation", Next: "a1_wagram", XP: 100, Reputation: -1},
			},
		},
		"a1_wagram": {
			ID: "a1_wagram", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "Wagram",
			Briefing: "1809. Austria dares to defy Napoleon once more. At Wagram, the largest battle in European history to that point unfolds. 300,000 men clash across a sprawling plain. Napoleon's use of massed artillery — the Grand Battery — revolutionizes warfare. You witness Marshal MacDonald's infantry column, 8,000 men in a single formation, punch through the Austrian center. The age of Napoleonic warfare reaches its bloody zenith.",
			TimedMS: 7000, TimeoutNext: "a1_wagram_break", TimeoutKills: "aide",
			EncounterPreset: "napoleonic_cavalry",
			PhaseDialogue: map[string]string{
				"sighting": "MacDonald's column forms up. Eight thousand men in a single attack column.",
				"alarm":    "The Grand Battery opens fire. 112 guns unleash hell on the Austrian line.",
				"combat":   "The column advances through murderous fire. Men fall in ranks, but the formation holds.",
				"resolved": "The Austrian line breaks. Napoleon has won again. But the cost is staggering.",
			},
			Choices: []Choice{
				{ID: "witness", Label: "Witness history — learn from Napoleon's tactics", Next: "a1_russia", XP: 250, Reputation: 1},
				{ID: "resistance", Label: "Join the Austrian resistance", Next: "a1_russia", XP: 150, Reputation: 2},
			},
		},
		"a1_wagram_break": {
			ID: "a1_wagram_break", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "The Cost of Victory",
			Briefing: "Your commander falls. The column advances without you. Austria surrenders, but the seeds of Napoleon's doom are planted. The Spanish Ulcer drains French resources. The Continental System fails. Napoleon's hubris grows. And in the east, Russia waits.",
			Choices: []Choice{
				{ID: "continue_russia", Label: "The war continues — Russia is next", Next: "a1_russia", XP: 100},
			},
		},
		"a1_russia": {
			ID: "a1_russia", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "The Great Patriotic War — 1812",
			Briefing: "1812. Napoleon assembles the largest army in European history — the Grande Armée of 600,000 men — and invades Russia. The Russians refuse to give battle, retreating deeper into the vast interior. You're assigned to the Russian rearguard, burning villages and crops as you go. The French advance deeper and deeper, their supply lines stretching to the breaking point. Tsar Alexander gives the order: 'No peace. No surrender. Let the Russian winter do what our armies cannot.'",
			EncounterPreset: "russian_winter",
			PhaseDialogue: map[string]string{
				"sighting": "The Grande Armée stretches across the horizon. Six hundred thousand men. Endless columns.",
				"alarm":    "Cossacks! They strike the French supply lines and vanish into the forests.",
				"combat":   "Scorched earth. Every village we abandon, we burn. The French will find nothing but ash.",
				"resolved": "Snow begins to fall. The Russian winter, our greatest ally, arrives.",
			},
			Choices: []Choice{
				{ID: "scorched_earth", Label: "Burn everything — deny them supplies", Next: "a1_borodino", XP: 200, Reputation: 2},
				{ID: "stand", Label: "Stand and fight — slow their advance", Next: "a1_borodino", XP: 150},
			},
		},
		"a1_borodino": {
			ID: "a1_borodino", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "Borodino",
			Briefing: "September 7, 1812. The Russians finally stand at Borodino, 70 miles from Moscow. 250,000 men face each other in the bloodiest single day of the Napoleonic Wars. The Great Redoubt, a massive earthwork fortress, anchors the Russian line. French assaults hammer it repeatedly. General Bagration falls. Prince Kutuzov commands from a hilltop, watching his army bleed to buy time. At dusk, 70,000 men lie dead or wounded.",
			TimedMS: 10000, TimeoutNext: "a1_borodino_break", TimeoutKills: "general",
			EncounterPreset: "napoleonic_line",
			PhaseDialogue: map[string]string{
				"sighting": "Dawn breaks over Borodino. 800 French guns open fire. The earth shakes.",
				"alarm":    "Marshal Ney leads the assault on the fleches. 'VIVE L'EMPEREUR!' The cry echoes across the field.",
				"combat":   "The Great Redoubt changes hands three times. Each assault wave crashes against the Russian guns.",
				"resolved": "By nightfall, the Russians withdraw. The road to Moscow is open. But the army survives.",
			},
			Choices: []Choice{
				{ID: "hold_redoubt", Label: "Hold the Redoubt — every hour counts", Next: "a1_moscow", MinLevel: 3, XP: 500, Reputation: 3},
				{ID: "withdraw", Label: "Orderly withdrawal — save the army", Next: "a1_moscow", XP: 300, Reputation: 1},
			},
		},
		"a1_borodino_break": {
			ID: "a1_borodino_break", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "The Bloodiest Day",
			Briefing: "You fall wounded. When you wake, the battle is over. The field is a nightmare of dead and dying. Your general is dead. The army withdraws in good order, but the cost is incalculable. Moscow lies ahead, undefended. Napoleon will take the city — and find it burning.",
			Choices: []Choice{
				{ID: "moscow_bound", Label: "Retreat to Moscow with the army", Next: "a1_moscow", XP: 100},
			},
		},
		"a1_moscow": {
			ID: "a1_moscow", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "The Burning City",
			Briefing: "Napoleon enters Moscow expecting surrender. Instead, he finds a ghost town. Governor Rostopchin has burned the city to the ground. The French occupy the ashes for five weeks, waiting for Tsar Alexander's surrender that never comes. Finally, Napoleon orders the retreat. The Grande Armée marches out of Moscow on October 19 — and into the Russian winter. You're assigned to Marshal Ney's rearguard. The worst is yet to come.",
			EncounterPreset: "russian_winter",
			PhaseDialogue: map[string]string{
				"sighting": "The Grande Armée leaves Moscow. They look nothing like the force that arrived.",
				"alarm":    "First snow. The temperature plummets. Men begin to freeze to death on the march.",
				"combat":   "Cossack attacks every night. Food runs out. The army cannibalizes itself.",
				"resolved": "Of 600,000 men, fewer than 40,000 stagger back across the Niemen. Napoleon's empire begins to crumble.",
			},
			Choices: []Choice{
				{ID: "rear_guard", Label: "Fight with Ney's rearguard — protect the survivors", Next: "a1_leipzig", XP: 400, Reputation: 3},
				{ID: "survive", Label: "Survive — live to fight another war", Next: "a1_leipzig", XP: 200},
			},
		},
		"a1_leipzig": {
			ID: "a1_leipzig", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "Battle of Nations — Leipzig",
			Briefing: "1813. The Sixth Coalition forms against a weakened Napoleon. At Leipzig, the largest battle of the Napoleonic Wars unfolds over three days. 500,000 men from six nations converge on the Saxon city. Napoleon fights brilliantly despite being outnumbered two-to-one. But his allies fall away — Saxony defects mid-battle. The French are overwhelmed. The Battle of the Nations shatters Napoleon's grip on Germany.",
			TimedMS: 9000, TimeoutNext: "a1_leipzig_break", TimeoutKills: "grenadier",
			EncounterPreset: "napoleonic_line",
			PhaseDialogue: map[string]string{
				"sighting": "Austrian, Russian, Prussian, and Swedish armies converge from all directions.",
				"alarm":    "The Saxon corps switches sides. Their guns turn on the French line.",
				"combat":   "Napoleon fights like a cornered lion. Every counterattack shatters a coalition unit.",
				"resolved": "The French retreat. The only bridge over the Elster is blown too early, leaving thousands to drown or surrender.",
			},
			Choices: []Choice{
				{ID: "pursue", Label: "Pursue the broken French army", Next: "a1_waterloo", XP: 300, Reputation: 2},
				{ID: "consolidate", Label: "Consolidate — finish Napoleon together", Next: "a1_waterloo", XP: 200},
			},
		},
		"a1_leipzig_break": {
			ID: "a1_leipzig_break", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "The Empire Crumbles",
			Briefing: "You're wounded in the pursuit. Napoleon escapes to France, but his empire is shattered. The Coalition invades France. Paris falls. Napoleon abdicates in April 1814 and is exiled to Elba. The wars that have consumed Europe for a generation... finally end.",
			Choices: []Choice{
				{ID: "elba", Label: "Peace at last — Napoleon's reign ends", Next: "a1_waterloo", XP: 100},
			},
		},
		"a1_waterloo": {
			ID: "a1_waterloo", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "Waterloo — The Final Battle",
			Briefing: "June 18, 1815. Napoleon has escaped Elba. The Hundred Days begin. The Seventh Coalition assembles — Wellington's Anglo-Allied army and Blücher's Prussians converge on Belgium. At Waterloo, 200,000 men face each other across three miles of rolling farmland. Napoleon must destroy Wellington before Blücher arrives. The Duke of Wellington anchors his line behind the reverse slope of Mont-Saint-Jean ridge. The farmhouses of Hougoumont, La Haye Sainte, and Papelotte become fortresses. You're with the British 95th Rifles. Napoleon unleashes everything he has.",
			TimedMS: 12000, TimeoutNext: "a1_waterloo_fall", TimeoutKills: "rifleman",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "The Grande Armée deploys in perfect order. Eagles gleam in the morning sun. Napoleon watches from Rossomme farm.",
				"alarm":    "French guns open fire. The bombardment begins. 'STAND STEADY, LADS!' Wellington rides the line.",
				"combat":   "D'Erlon's corps attacks. 20,000 men advance through the mud. The British line holds. French cavalry charges the squares. Hougoumont burns.",
				"resolved": "Napoleon commits the Imperial Guard. They march up the slope in perfect formation. The British Guards rise from the wheat. 'NOW'S YOUR CHANCE, LADS!' The Old Guard retreats. It is the first time in history.",
			},
			Choices: []Choice{
				{ID: "hold_ridge", Label: "Hold the ridge — with Wellington", Next: "a1_end_napoleon", MinLevel: 4, XP: 800, Reputation: 3},
				{ID: "flank", Label: "Flank the Imperial Guard", Next: "a1_end_napoleon", MinLevel: 5, XP: 700, Reputation: 2},
			},
		},
		"a1_waterloo_fall": {
			ID: "a1_waterloo_fall", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "The Guard Dies... Does Not Surrender",
			Briefing: "You fall in the final assault. The Imperial Guard marches over your position. Through blurred vision, you see General Cambronne respond to the British demand for surrender: 'Merde!' (Shit). La Garde meurt mais ne se rend pas. The Guard dies but does not surrender. Napoleon's legend ends in defeat and exile to Saint Helena.",
			Choices: []Choice{
				{ID: "witness_history", Label: "Witness the end of an era", Next: "a1_end_napoleon", XP: 50},
			},
		},
		"a1_end_napoleon": {
			ID: "a1_end_napoleon", Act: "ACT I: NAPOLEONIC WARS — THE EAGLE RISES", Title: "THE EXILE — ACT I END",
			Briefing: "Waterloo falls silent. 50,000 men lie dead across the field. Napoleon flees to Paris, abdicates again, and surrenders to the British. His final exile to Saint Helena begins — a lonely rock in the South Atlantic where the master of Europe will die in 1821. The Congress of Vienna redraws Europe's borders. A century of relative peace descends on the continent. But the forces of nationalism, industrialization, and militarism are already gathering. The world pauses... before the next storm.",
			Ending: "survival",
			Choices: []Choice{
				{ID: "next_century", Label: "The 19th Century unfolds — America, Industry, War", Next: "a2_fort_sumter", XP: 500},
			},
		},
	}

	// ═════════════════════════════════════════════════════════════════════
	// ACT II: AMERICAN CIVIL WAR (1861-1865)
	// Boss: General Robert E. Lee — Gettysburg, the high tide of the Confederacy
	// ═════════════════════════════════════════════════════════════════════

	act2History := map[string]Node{
		"a2_fort_sumter": {
			ID: "a2_fort_sumter", Act: "ACT II: AMERICAN CIVIL WAR — THE BROTHER'S WAR", Title: "Fort Sumter",
			Briefing: "April 12, 1861. Charleston Harbor. The first shots of the American Civil War echo across the water. Confederate batteries ring the harbor, opening fire on Fort Sumter. You're a Union lieutenant inside the fort, watching 34 hours of bombardment turn the walls to rubble. Major Anderson surrenders. The war that will claim 750,000 American lives has begun. President Lincoln calls for 75,000 volunteers. Both sides believe the war will be over by Christmas. They are tragically wrong.",
			Choices: []Choice{
				{ID: "union", Label: "Fight for the Union — preserve the nation", Next: "a2_bull_run", XP: 200, Reputation: 2},
				{ID: "confederacy", Label: "Fight for the Confederacy — for the South", Next: "a2_bull_run", XP: 200, Reputation: -2},
			},
		},
		"a2_bull_run": {
			ID: "a2_bull_run", Act: "ACT II: AMERICAN CIVIL WAR — THE BROTHER'S WAR", Title: "First Bull Run",
			Briefing: "July 21, 1861. The first major battle near Manassas, Virginia. Picnicking civilians watch the battle from nearby hills. Both armies are inexperienced, ill-trained, and eager. Union General McDowell's plan is sound but poorly executed. Confederate General Thomas Jackson earns his nickname 'Stonewall' by holding the line against overwhelming odds. The Union army routs. The Confederacy believes it can win. The war will grind on for four more years.",
			EncounterPreset: "civil_war_line",
			PhaseDialogue: map[string]string{
				"sighting": "Union and Confederate lines face each other across open fields. Drums beat the advance.",
				"alarm":    "The first volleys tear through the ranks. Men fall before they've fired a shot.",
				"combat":   "Stonewall Jackson's brigade holds like a stone wall. Confederate reinforcements arrive by rail — the first time railroads decide a battle.",
				"resolved": "The Union army flees back to Washington. Civilians are caught in the rout. The war will not be short.",
			},
			Choices: []Choice{
				{ID: "reorganize", Label: "Reorganize — the Union must learn from defeat", Next: "a2_antietam", XP: 300, Reputation: 2},
				{ID: "pursue", Label: "Pursue the routed Federals", Next: "a2_antietam", XP: 200},
			},
		},
		"a2_antietam": {
			ID: "a2_antietam", Act: "ACT II: AMERICAN CIVIL WAR — THE BROTHER'S WAR", Title: "Antietam — The Bloodiest Day",
			Briefing: "September 17, 1862. The single bloodiest day in American history. 23,000 casualties in 12 hours. McClellan's Army of the Potomac corners Lee's Army of Northern Virginia at Sharpsburg, Maryland. The battle flows through cornfields, sunken roads, and a stone bridge. You're in the Cornfield — it changes hands six times. Bodies lie in rows where they fell. The Sunken Road becomes 'Bloody Lane.' Burnside's Bridge is taken at terrible cost. Lee withdraws. Lincoln issues the Emancipation Proclamation. The war gains a moral purpose.",
			TimedMS: 10000, TimeoutNext: "a2_antietam_break", TimeoutKills: "sergeant",
			EncounterPreset: "civil_war_line",
			PhaseDialogue: map[string]string{
				"sighting": "Dawn breaks over the Antietam Creek. Lee's army is spread thin — a copy of his orders wrapped around three cigars falls into Union hands.",
				"alarm":    "The Cornfield erupts. Minie balls tear through the stalks like a scythe.",
				"combat":   "Bloody Lane — Confederates fire from behind a sunken road. Wave after wave of Union attacks break against their position. Irish Brigade leads the charge.",
				"resolved": "Burnside finally takes the bridge but A.P. Hill's division arrives from Harpers Ferry. The Union victory is incomplete. But Lee's invasion of the North is stopped.",
			},
			Choices: []Choice{
				{ID: "pursue_lee", Label: "Pursue Lee — destroy the Army of Northern Virginia", Next: "a2_fredericksburg", MinLevel: 3, XP: 500, Reputation: 2},
				{ID: "rest", Label: "Rest and reorganize — McClellan hesitates", Next: "a2_fredericksburg", XP: 200, Reputation: -1},
			},
		},
		"a2_antietam_break": {
			ID: "a2_antietam_break", Act: "ACT II: AMERICAN CIVIL WAR — THE BROTHER'S WAR", Title: "The Cornfield",
			Briefing: "You fall in the Cornfield. When consciousness returns, the battle is over. The dead are stacked like cordwood. A young lieutenant lies beside you, his eyes open to the sky. He can't be more than nineteen. The cost of this war becomes real in a way that maps and orders can never convey.",
			Choices: []Choice{
				{ID: "carry_on", Label: "Carry on — the Union must prevail", Next: "a2_fredericksburg", XP: 100},
			},
		},
		"a2_fredericksburg": {
			ID: "a2_fredericksburg", Act: "ACT II: AMERICAN CIVIL WAR — THE BROTHER'S WAR", Title: "Fredericksburg",
			Briefing: "December 13, 1862. Burnside replaces McClellan and immediately marches on Fredericksburg. Lee occupies Marye's Heights, a sunken road behind a stone wall — the perfect defensive position. Union assaults are suicidal. Wave after wave of bluecoats advance across open ground into murderous fire. The stone wall becomes an abattoir. General Lee watches from the heights and utters: 'It is well that war is so terrible, else we should grow too fond of it.' 13,000 Union casualties. 5,000 Confederate.",
			EncounterPreset: "civil_war_line",
			PhaseDialogue: map[string]string{
				"sighting": "The stone wall at the base of Marye's Heights. Confederate infantry wait behind it, muskets loaded.",
				"alarm":    "Union bugles sound the advance. Six divisions march forward in perfect formation.",
				"combat":   "The first wave is cut down at 150 yards. The second wave at 100. The third wave staggers through the bodies of their comrades. No one reaches the wall.",
				"resolved": "Darkness falls on a field of blue. Burnside offers to lead the next assault personally. His generals talk him out of it.",
			},
			Choices: []Choice{
				{ID: "withdraw_union", Label: "Withdraw across the Rappahannock — live to fight", Next: "a2_chancellorsville", XP: 200},
				{ID: "assault_wall", Label: "Lead the assault — break the wall or die trying", Next: "a2_chancellorsville", MinLevel: 4, XP: 400, Reputation: 3, Kills: "sergeant"},
			},
		},
		"a2_chancellorsville": {
			ID: "a2_chancellorsville", Act: "ACT II: AMERICAN CIVIL WAR — THE BROTHER'S WAR", Title: "Chancellorsville",
			Briefing: "May 1863. Lee's masterpiece. Outnumbered 2:1 by Hooker's Army of the Potomac, Lee divides his army in the face of the enemy — the most audacious gamble of the war. Jackson's 28,000 men march 12 miles through the Wilderness to smash the Union right flank. The surprise is complete. But in the twilight, Jackson is shot by his own men. He dies eight days later. Lee says, 'He has lost his left arm.' The Confederacy's greatest victory costs them their greatest general.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "The Union flank is 'in the air' — completely exposed. Jackson sees the opportunity.",
				"alarm":    "Deer and rabbits burst from the woods. The Union soldiers cheer — then realize the animals are fleeing the Confederate advance.",
				"combat":   "Jackson's attack rolls up the entire Union flank. The XI Corps disintegrates. Hooker is stunned into inaction.",
				"resolved": "Lee has won his greatest victory. But Jackson is carried from the field, his arm amputated. The Confederacy's left arm is gone.",
			},
			Choices: []Choice{
				{ID: "reel", Label: "Reel from Jackson's blow — rally the Union", Next: "a2_gettysburg", XP: 300},
				{ID: "exploit", Label: "Exploit the victory — invade the North", Next: "a2_gettysburg", XP: 200, Reputation: 1},
			},
		},
		"a2_gettysburg": {
			ID: "a2_gettysburg", Act: "ACT II: AMERICAN CIVIL WAR — THE BROTHER'S WAR", Title: "Gettysburg — The High Tide",
			Briefing: "July 1-3, 1863. Lee invades Pennsylvania. The Army of Northern Virginia and the Army of the Potomac collide at a small town called Gettysburg. Three days of combat that will decide the fate of the nation. You're on Cemetery Ridge on July 3. Lee orders Pickett's Charge — 12,500 men across a mile of open ground against the Union center. The artillery preparation falls short. The Union guns switch to canister. The Confederate battle flags advance through a storm of steel. They reach the Angle — the stone wall — and for a moment, the high tide of the Confederacy. Then they break. The war turns.",
			TimedMS: 12000, TimeoutNext: "a2_gettysburg_break", TimeoutKills: "color_bearer",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "A mile of open ground. Confederate artillery opens the bombardment. Union guns answer. The largest artillery duel in North America.",
				"alarm":    "The cannonade falls silent. 12,500 Confederates emerge from the treeline. Ranks dressing as they march. 'FORWARD, MEN! FOR THE SOUTH!'",
				"combat":   "Union artillery switches to canister. Double-shotted. The front rank falls. The second steps over them. They march through a hailstorm. Armistead reaches the wall. 'GIVE THEM THE COLD STEEL!' He places his hand on a Union cannon. The high water mark.",
				"resolved": "The charge fails. Half the attackers are casualties. Lee rides out to meet his men: 'ALL THIS HAS BEEN MY FAULT.' He weeps. The Army of Northern Virginia will never recover.",
			},
			Choices: []Choice{
				{ID: "defend_cemetery", Label: "Defend Cemetery Ridge — hold the Union line", Next: "a2_end_civil_war", MinLevel: 5, XP: 800, Reputation: 3},
				{ID: "charge", Label: "Lead Pickett's Charge — for the South", Next: "a2_end_civil_war", MinLevel: 5, XP: 600, Reputation: 2},
			},
		},
		"a2_gettysburg_break": {
			ID: "a2_gettysburg_break", Act: "ACT II: AMERICAN CIVIL WAR — THE BROTHER'S WAR", Title: "The Angle",
			Briefing: "You fall at the Angle. The stone wall is slick with blood. General Armistead lies mortally wounded, his hand still resting on the Union cannon he touched at the high tide. The Confederate attack breaks around you. Lee retreats to Virginia. Lincoln travels to Gettysburg and delivers 272 words that redefine what America is fighting for: 'government of the people, by the people, for the people, shall not perish from the earth.'",
			Choices: []Choice{
				{ID: "lincoln_speech", Label: "Hear Lincoln's address — a new birth of freedom", Next: "a2_end_civil_war", XP: 100},
			},
		},
		"a2_end_civil_war": {
			ID: "a2_end_civil_war", Act: "ACT II: AMERICAN CIVIL WAR — THE BROTHER'S WAR", Title: "APPOMATTOX — ACT II END",
			Briefing: "April 9, 1865. Lee surrenders to Grant at Appomattox Court House. The Union is preserved. Slavery is ended. The cost: 750,000 American lives. Lincoln is assassinated days later. The nation enters Reconstruction — a troubled peace that will shape America for generations. The Civil War introduces the weapons of the industrial age: rifled muskets, ironclad ships, repeating rifles, Gatling guns, trenches, and total war. These innovations will define the conflicts of the next century. The world learned to kill at industrial scale.",
			Ending: "survival",
			Choices: []Choice{
				{ID: "next_century_2", Label: "The 20th Century dawns — the Great War approaches", Next: "a3_sarajevo", XP: 500},
			},
		},
	}

	// ═════════════════════════════════════════════════════════════════════
	// ACT III: WORLD WAR I (1914-1918)
	// Boss: Marshal Foch — The Hundred Days Offensive
	// Weapons: Bolt-action rifles, machine guns, artillery, poison gas, tanks
	// ═════════════════════════════════════════════════════════════════════

	act3History := map[string]Node{
		"a3_sarajevo": {
			ID: "a3_sarajevo", Act: "ACT III: THE GREAT WAR — MACHINE GUNS AND MUD", Title: "The Shot Heard Round the World",
			Briefing: "June 28, 1914. Sarajevo. Archduke Franz Ferdinand, heir to the Austro-Hungarian throne, visits the Bosnian capital. A young Serbian nationalist named Gavrilo Princip steps from a café and fires two shots. The Archduke and his wife Sophie are dead. The shots trigger a chain reaction of alliances, ultimatums, and mobilizations. By August, Europe is at war. The German Schlieffen Plan swings through Belgium. The British Expeditionary Force deploys to France. The 'war to end all wars' begins. No one imagines it will last four years and claim 40 million casualties.",
			Choices: []Choice{
				{ID: "allied", Label: "Fight for the Allies — France, Britain, Russia", Next: "a3_mons", XP: 200, Reputation: 2},
				{ID: "central", Label: "Fight for the Central Powers — Germany, Austria-Hungary", Next: "a3_mons", XP: 200, Reputation: -2},
			},
		},
		"a3_mons": {
			ID: "a3_mons", Act: "ACT III: THE GREAT WAR — MACHINE GUNS AND MUD", Title: "Mons — The Old Contemptibles",
			Briefing: "August 23, 1914. The British Expeditionary Force meets the German First Army at Mons, Belgium. 70,000 British 'Old Contemptibles' face 160,000 Germans. The British professional soldiers fire with such rapid and accurate rifle fire — 15 aimed rounds per minute — that the Germans believe they face machine guns. But numbers tell. The British must retreat. The Great Retreat begins — a 200-mile fighting withdrawal to the Marne. The BEF is destroyed as a professional army, but they buy time for France to mobilize.",
			EncounterPreset: "trench_assault",
			PhaseDialogue: map[string]string{
				"sighting": "German columns advance through the Belgian countryside. The British take positions along the Mons-Condé Canal.",
				"alarm":    "The Germans march into the British killing ground. Rapid fire tears through their ranks. They think we have machine guns at every position!",
				"combat":   "Hour after hour, the Germans attack. The British fire until their rifles are too hot to hold. But the German numbers are endless.",
				"resolved": "The order comes: 'RETIRE.' The British fall back in good order, but many will not survive the retreat.",
			},
			Choices: []Choice{
				{ID: "retreat", Label: "Fight the rearguard — cover the retreat", Next: "a3_marne", XP: 300, Reputation: 2},
				{ID: "break", Label: "Break contact — the army must survive", Next: "a3_marne", XP: 150},
			},
		},
		"a3_marne": {
			ID: "a3_marne", Act: "ACT III: THE GREAT WAR — MACHINE GUNS AND MUD", Title: "The Miracle on the Marne",
			Briefing: "September 6-10, 1914. Paris is days from falling. The French government has fled to Bordeaux. German armies are forty miles from the city. But the gap between the German First and Second Armies has opened. General Joffre turns to face the enemy. The French army is rushed to the front in Parisian taxis — 600 Renault taxis carry soldiers to the battle. You fight at the Ourcq River. The German advance is halted. The Schlieffen Plan has failed. Both sides dig in. The war of movement ends. The war of the trenches begins.",
			EncounterPreset: "trench_assault",
			PhaseDialogue: map[string]string{
				"sighting": "The German right flank is exposed. Joffre orders a general offensive.",
				"alarm":    "French reserves rush forward. The taxis of Paris pour soldiers onto the battlefield.",
				"combat":   "The battle rages across the Marne. French and British attacks hammer the German flank. The Germans are exhausted — their supply lines stretched beyond breaking.",
				"resolved": "The German order: RETREAT. They fall back to the Aisne River and dig in. The race to the sea begins.",
			},
			Choices: []Choice{
				{ID: "pursue_marne", Label: "Pursue the retreating Germans", Next: "a3_ypres", XP: 300, Reputation: 1},
				{ID: "dig_in", Label: "Dig in — the trench war is coming", Next: "a3_ypres", XP: 200},
			},
		},
		"a3_ypres": {
			ID: "a3_ypres", Act: "ACT III: THE GREAT WAR — MACHINE GUNS AND MUD", Title: "Second Ypres — The Gas",
			Briefing: "April 22, 1915. Ypres, Belgium. The Germans release 168 tons of chlorine gas along a four-mile front. A green-yellow cloud rolls toward the French lines. The French and Algerian troops break — they can't breathe. Chlorine burns the lungs. Men drown in their own fluids. A four-mile gap opens in the Allied line. The Canadians hold. They urinate on cloths and press them to their faces — the ammonia neutralizes the chlorine. The line holds. But the face of warfare has changed forever.",
			EncounterPreset: "trench_assault",
			PhaseDialogue: map[string]string{
				"sighting": "The wind shifts. Chlorine cylinders open along the German line. Strange green clouds roll toward the French trenches.",
				"alarm":    "Men collapse, clawing at their throats. The French line disintegrates. The Germans advance behind the gas.",
				"combat":   "Canadian soldiers hold the flank with improvised gas masks. Firing through tears and burning lungs. The gap must be closed.",
				"resolved": "The line holds. But 6,000 men have died from gas. Chemical warfare has arrived.",
			},
			Choices: []Choice{
				{ID: "hold_gas", Label: "Hold the line — improvise, survive", Next: "a3_verdun", XP: 400, Reputation: 2},
				{ID: "counter_gas", Label: "Counterattack — push the gas users back", Next: "a3_verdun", MinLevel: 3, XP: 350, Reputation: 1},
			},
		},
		"a3_verdun": {
			ID: "a3_verdun", Act: "ACT III: THE GREAT WAR — MACHINE GUNS AND MUD", Title: "Verdun — The Meat Grinder",
			Briefing: "February 21, 1916. Verdun. The longest battle in history. 10 months. 700,000 casualties. The German plan is not to capture Verdun but to 'bleed France white' — force the French army into a battle of attrition they cannot win. Fort Douaumont falls. Fort Vaux falls. But France holds. 'ILS NE PASSERONT PAS' — They shall not pass. Every French division fights at Verdun. The Sacred Way keeps the fortress supplied. You fight in the Bois des Caures, where Colonel Driant makes his last stand. Mud. Blood. Rain. Hell.",
			TimedMS: 11000, TimeoutNext: "a3_verdun_break", TimeoutKills: "poilu",
			EncounterPreset: "trench_assault",
			PhaseDialogue: map[string]string{
				"sighting": "The German bombardment begins. 1,200 guns open fire on a front of eight miles. The earth turns to liquid.",
				"alarm":    "Stormtroopers advance behind a creeping barrage. Fort Douaumont falls without a shot — the French garrison didn't think anyone could reach it.",
				"combat":   "Fighting in the fort's dark corridors. Underground. Hand-to-hand. The French retake Douaumont. Lose it again. Take it back. The pendulum swings.",
				"resolved": "October. The French counterattack. New tactics: rolling barrage, infantry squads, light machine guns. The forts are retaken. Verdun is saved. The German plan has failed.",
			},
			Choices: []Choice{
				{ID: "defend_verdun", Label: "Defend Verdun — the Sacred Way", Next: "a3_somme", MinLevel: 4, XP: 600, Reputation: 3},
				{ID: "assault_fort", Label: "Assault Fort Douaumont — take it back", Next: "a3_somme", MinLevel: 5, XP: 500, Reputation: 2},
			},
		},
		"a3_verdun_break": {
			ID: "a3_verdun_break", Act: "ACT III: THE GREAT WAR — MACHINE GUNS AND MUD", Title: "The Bois des Caures",
			Briefing: "You fall in the frozen mud of Bois des Caures. Colonel Driant, the 56-year-old commander who vowed to hold to the last, lies dead beside you. His sacrifice buys precious hours. The French hold. But the image of Verdun — the 'Mère de la Bataille,' the mother of battles — becomes the symbol of French resistance. The bloodiest battle in history grinds on without decision.",
			Choices: []Choice{
				{ID: "continue_somme", Label: "The battle continues — the Somme awaits", Next: "a3_somme", XP: 100},
			},
		},
		"a3_somme": {
			ID: "a3_somme", Act: "ACT III: THE GREAT WAR — MACHINE GUNS AND MUD", Title: "The Somme — The First Day",
			Briefing: "July 1, 1916. The first day of the Battle of the Somme. 100,000 British soldiers go over the top. 60,000 become casualties — 20,000 dead — by nightfall. The worst day in British military history. The week-long artillery barrage failed to destroy German barbed wire or machine gun nests. The Germans emerge from their deep dugouts and man the parapets. The British infantry walk into converging machine gun fire. You're with the 1st Newfoundland Regiment at Beaumont-Hamel. 801 men go forward. 68 answer the roll call next morning.",
			TimedMS: 8000, TimeoutNext: "a3_somme_break", TimeoutKills: "newfoundlander",
			EncounterPreset: "trench_assault",
			PhaseDialogue: map[string]string{
				"sighting": "The barrage lifts. Whistles blow across the front. The first wave climbs the ladders. Sunlight glints off bayonets.",
				"alarm":    "German machine guns open fire. The first wave is cut down in seconds. The second wave goes over anyway.",
				"combat":   "The Newfoundlanders advance in broad daylight. The Germans wait until they reach the Danger Tree — then open fire from three sides. Survivors crawl into shell holes.",
				"resolved": "Night falls on a field of dead. The British have advanced nowhere. But Haig orders the offensive to continue. It will grind on until November for six miles of mud.",
			},
			Choices: []Choice{
				{ID: "over_top", Label: "Go over the top — do your duty", Next: "a3_tank", MinLevel: 3, XP: 500, Reputation: 3},
				{ID: "survive_somme", Label: "Survive — the attack is madness", Next: "a3_tank", XP: 200},
			},
		},
		"a3_somme_break": {
			ID: "a3_somme_break", Act: "ACT III: THE GREAT WAR — MACHINE GUNS AND MUD", Title: "The Danger Tree",
			Briefing: "You fall at the Danger Tree — a lone, shattered oak that marks the limit of the Newfoundland advance. The ground is carpeted with blue and khaki. A German machine gunner, seeing the slaughter, stops firing and weeps. The war is beyond any meaning now. It is simply consumption.",
			Choices: []Choice{
				{ID: "survive_somme2", Label: "Survive — the war grinds on", Next: "a3_tank", XP: 100},
			},
		},
		"a3_tank": {
			ID: "a3_tank", Act: "ACT III: THE GREAT WAR — MACHINE GUNS AND MUD", Title: "The Tanks — Flers-Courcelette",
			Briefing: "September 15, 1916. The British debut a terrible new weapon at Flers-Courcelette. The tank — codenamed 'Little Willie' — is a rhomboid-shaped metal monster that crawls across trenches at four miles per hour. They break down. They get stuck. But when they work, they terrify the Germans. You support a tank attack. The Mark I tanks grind forward, flattening barbed wire and crossing trenches. The infantry follows. For the first time in three years, there is a possibility of breaking the trench deadlock. The age of armored warfare begins.",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "The tanks trundle forward. German soldiers are terrified — the machines shrug off bullets.",
				"alarm":    "German artillery finds the range. A tank brews up. The crew bails out, burning.",
				"combat":   "The tanks crush the German wire. Infantry swarm through the gaps. For once, the attack is working.",
				"resolved": "Flers is taken. The 'tank' has proven itself. The war will never be the same.",
			},
			Choices: []Choice{
				{ID: "support_tank", Label: "Support the tanks — combined arms", Next: "a3_spring_offensive", XP: 300, Reputation: 1},
				{ID: "lead_attack", Label: "Lead the infantry assault", Next: "a3_spring_offensive", XP: 400, Reputation: 2},
			},
		},
		"a3_spring_offensive": {
			ID: "a3_spring_offensive", Act: "ACT III: THE GREAT WAR — MACHINE GUNS AND MUD", Title: "Kaiserschlacht — The Spring Offensive",
			Briefing: "March 21, 1918. Germany's last gamble. Ludendorff's Spring Offensive — Operation Michael. 3.5 million German soldiers transferred from the Eastern Front after Russia's surrender. New tactics: stormtroopers infiltrate, bypass strongpoints, attack command and supply. You face the Kaiserschlacht (Emperor's Battle). The British Fifth Army disintegrates. The Germans advance 40 miles in days — ground that took years to gain in 1916 is lost in hours. Paris is within artillery range. The war that seemed won is suddenly in the balance.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "Fog. The Germans attack under cover of a heavy mist. Stormtroopers emerge from the fog with flamethrowers and grenades.",
				"alarm":    "The Fifth Army breaks. Communications are severed. No one knows where the front is anymore.",
				"combat":   "Fighting rearguard actions. Holding bridges, blocking roads, buying time. The BEF falls back, fighting every step.",
				"resolved": "The German offensive slows. Supply lines stretch. The stormtroopers are exhausted. The Allies hold.",
			},
			Choices: []Choice{
				{ID: "hold_back", Label: "Hold the line — stop the German tide", Next: "a3_meuse_argonne", MinLevel: 4, XP: 400, Reputation: 2},
				{ID: "counter", Label: "Counterattack — bloody their noses", Next: "a3_meuse_argonne", XP: 300},
			},
		},
		"a3_meuse_argonne": {
			ID: "a3_meuse_argonne", Act: "ACT III: THE GREAT WAR — MACHINE GUNS AND MUD", Title: "Meuse-Argonne — The Hundred Days",
			Briefing: "September 26, 1918. The final Allied offensive. One million American soldiers — the 'Doughboys' — join the French and British for the Meuse-Argonne Offensive. American General Pershing commands the largest battle in American history to that point. The Argonne Forest is a nightmare of ravines, barbed wire, and German machine gun nests. The 'Lost Battalion' is surrounded for five days. Sergeant Alvin York single-handedly captures 132 Germans. The offensive grinds through the German defenses. Ludendorff has a nervous breakdown. The German army begins to collapse. The war is ending.",
			TimedMS: 9000, TimeoutNext: "a3_meuse_break", TimeoutKills: "doughboy",
			EncounterPreset: "trench_assault",
			PhaseDialogue: map[string]string{
				"sighting": "The Argonne Forest. Ravines, barbed wire, and hidden machine gun nests. Every step could be your last.",
				"alarm":    "Machine gun fire from the heights. The Lost Battalion is cut off. 'We are not giving ground — we are dying here.'",
				"combat":   "Sergeant York picks off German machine gunners one by one. The Germans charge him with bayonets. He shoots them with his pistol. 132 prisoners.",
				"resolved": "The German line cracks. Bulgaria surrenders. Austria-Hungary collapses. The Kaiser abdicates. November 11, 1918 — the Armistice.",
			},
			Choices: []Choice{
				{ID: "final_push", Label: "The final push — end the war", Next: "a3_end_ww1", MinLevel: 5, XP: 700, Reputation: 3},
				{ID: "survive_ww1", Label: "Survive — the war ends", Next: "a3_end_ww1", XP: 300},
			},
		},
		"a3_meuse_break": {
			ID: "a3_meuse_break", Act: "ACT III: THE GREAT WAR — MACHINE GUNS AND MUD", Title: "Lost Battalion",
			Briefing: "You're with Whittlesey's battalion, surrounded in a ravine. German attacks from all sides. No food. No water. Carrier pigeons are shot down one by one. The last pigeon, Cher Ami, flies despite being shot through the breast. She delivers the message: 'Our artillery is dropping a barrage directly on us. For heaven's sake, stop it.' The barrage lifts. The 194 survivors of the 554 men are relieved.",
			Choices: []Choice{
				{ID: "hold_on", Label: "Hold on — relief is coming", Next: "a3_end_ww1", XP: 150},
			},
		},
		"a3_end_ww1": {
			ID: "a3_end_ww1", Act: "ACT III: THE GREAT WAR — MACHINE GUNS AND MUD", Title: "THE ARMISTICE — ACT III END",
			Briefing: "November 11, 1918. 11:00 AM. The guns fall silent across the Western Front. After four years, the war to end all wars is over. 40 million casualties. Four empires — German, Austro-Hungarian, Ottoman, Russian — lie in ruins. The map of the world is redrawn. Germany is humiliated, burdened with war guilt and crushing reparations. From the ashes of the old world, new ideologies rise: communism in Russia, fascism in Italy, and in a Munich beer hall, an Austrian corporal named Adolf Hitler plots his revenge. The Treaty of Versailles does not bring peace. It sows the seeds of the next war. The Great War is over. The next one is already being planned.",
			Ending: "survival",
			Choices: []Choice{
				{ID: "interwar", Label: "The interwar years — the calm before the storm", Next: "a4_reichstag", XP: 500},
			},
		},
	}

	// ═════════════════════════════════════════════════════════════════════
	// ACT IV: WORLD WAR II — NAZI REGIME (1939-1945)
	// Boss: Adolf Hitler — The Führer
	// Boss: Erwin Rommel — The Desert Fox
	// Boss: Heinrich Himmler — The SS Leader
	// Weapons: M1 Garand, MP40, Thompson, Panzerfaust, Sherman, Tiger tanks
	// ═════════════════════════════════════════════════════════════════════

	act4History := map[string]Node{
		"a4_reichstag": {
			ID: "a4_reichstag", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "The Führer",
			Briefing: "1933-1939. The Nazis rise. Hitler becomes Chancellor. The Reichstag burns. The Enabling Act gives Hitler dictatorial powers. The Gestapo is formed. Dachau opens — the first concentration camp. The Nuremberg Laws strip Jews of citizenship. Austria is annexed. Czechoslovakia is carved up. On September 1, 1939, the Wehrmacht crosses the Polish border. Blitzkrieg — lightning war — shatters the Polish army in weeks. Britain and France declare war. World War II begins. You are a German officer in the Abwehr (military intelligence), and you've begun to understand the true nature of the regime you serve. The question: what will you do about it?",
			Choices: []Choice{
				{ID: "resistance_german", Label: "Join the German resistance — stop Hitler from within", Next: "a4_france_1940", XP: 300, Reputation: 3},
				{ID: "allied_ww2", Label: "Fight for the Allies — defeat the Nazis", Next: "a4_france_1940", XP: 200, Reputation: -2},
			},
		},
		"a4_france_1940": {
			ID: "a4_france_1940", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "Fall of France",
			Briefing: "May 1940. The Wehrmacht launches Fall Gelb — Case Yellow. While the Allied armies march into Belgium to meet the expected German thrust, seven Panzer divisions under Heinz Guderian slice through the Ardennes Forest — considered impassable by French generals. The Germans cross the Meuse at Sedan. The Panzers race for the English Channel. The BEF is cut off. 338,000 British and French soldiers are evacuated from Dunkirk in a 'miracle of deliverance.' France surrenders on June 22. Hitler dances a jig at Compiègne. The swastika flies over Paris.",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "Panzers surge through the Ardennes. The French are stunned — their fortifications face the wrong way.",
				"alarm":    "Guderian's tanks reach the Meuse. Pontoon bridges go up under fire. The Panzers cross.",
				"combat":   "The French counterattack at Sedan is broken. Stukas dive from the sky. The roads are jammed with refugees and retreating soldiers.",
				"resolved": "Dunkirk. The Luftwaffe attacks the beaches. The Royal Navy evacuates, but the army's equipment lies wrecked on the sand.",
			},
			Choices: []Choice{
				{ID: "dunkirk", Label: "Cover the evacuation at Dunkirk", Next: "a4_britain", MinLevel: 3, XP: 500, Reputation: 2},
				{ID: "breakout", Label: "Breakout from the pocket", Next: "a4_britain", XP: 300},
			},
		},
		"a4_britain": {
			ID: "a4_britain", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "Battle of Britain",
			Briefing: "August 1940. The Luftwaffe attacks the Royal Air Force. Goering promises Hitler he can destroy British air power in days. The Spitfires and Hurricanes of Fighter Command meet the Messerschmitts and Stukas over the English Channel. The first phase targets shipping and radar stations. The second phase is 'Eagle Day' — mass attacks on RAF airfields. The RAF is pushed to breaking point. Then on September 7, a German bomber accidentally bombs London. Churchill orders a retaliatory raid on Berlin. Hitler, enraged, shifts the attack to London. The Blitz begins. The RAF gets the breathing room it needs. The Luftwaffe loses the Battle of Britain. Hitler postpones Operation Sealion indefinitely.",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "The Luftwaffe forms up over the Pas-de-Calais. Hundreds of bombers and fighters. The biggest aerial armada the world has ever seen.",
				"alarm":    "Radar picks them up. 'TALLY HO!' The RAF scrambles. Spitfires climb to intercept.",
				"combat":   "Dogfights over the green fields of England. The Stukas are helpless against the Hurricanes. The 109s are match for the Spitfires.",
				"resolved": "The Luftwaffe fails. The Blitz continues — London burns — but Britain is unconquered. Hitler's first defeat. Churchill: 'Never in the field of human conflict was so much owed by so many to so few.'",
			},
			Choices: []Choice{
				{ID: "fly_battle", Label: "Fly with the RAF — The Few", Next: "a4_barbarossa", MinLevel: 4, XP: 600, Reputation: 3},
				{ID: "ground_crew", Label: "Support from the ground — radar and logistics", Next: "a4_barbarossa", XP: 300},
			},
		},
		"a4_barbarossa": {
			ID: "a4_barbarossa", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "Operation Barbarossa",
			Briefing: "June 22, 1941. The largest invasion in history. 4.5 million Axis soldiers, 3,600 tanks, 4,400 aircraft crash into the Soviet Union. Three army groups: North toward Leningrad, Center toward Moscow, South toward Kiev and the Caucasus oil fields. The Germans advance 200 miles in the first week. Stalin is paralyzed. Soviet armies are encircled and destroyed at Minsk, Smolensk, Kiev. The Red Army loses 2.5 million men in three months. But the Germans have not prepared for a winter campaign. The rasputitsa — the autumn mud — bogs down the advance. Then the snow falls. Moscow is in sight. The temperature drops to minus 40.",
			TimedMS: 10000, TimeoutNext: "a4_barbarossa_break", TimeoutKills: "panzergrenadier",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "The Ostfront. An endless green ocean stretching to the horizon. Panzers roll east. Russian prisoners are counted in hundreds of thousands.",
				"alarm":    "The Russians fight with desperate courage. A lone T-34 charges a Panzer division. It's destroyed, but it bought time.",
				"combat":   "Kiev pocket. 600,000 Soviet prisoners. The greatest encirclement in history. But every day lost is a day closer to winter.",
				"resolved": "The first snow. The temperature drops. German soldiers freeze in their summer uniforms. Moscow is visible through binoculars. And then the Siberian divisions counterattack.",
			},
			Choices: []Choice{
				{ID: "moscow_drive", Label: "Drive for Moscow — the final push", Next: "a4_stalingrad", MinLevel: 5, XP: 700, Reputation: 2},
				{ID: "dig_winter", Label: "Dig in for winter — survive the Russian cold", Next: "a4_stalingrad", XP: 400},
			},
		},
		"a4_barbarossa_break": {
			ID: "a4_barbarossa_break", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "The Russian Winter",
			Briefing: "You fall in the snow. When you wake, your unit is frozen in place. The temperature is minus 40. Tanks won't start. Machine guns freeze. Soldiers die standing sentry, found frozen solid in their foxholes. The German army, master of Europe, is broken by the Russian winter. The Red Army counterattacks. Hitler orders 'stand fast' — no retreat. His generals ignore him. The Wehrmacht staggers back. The Blitzkrieg is over. The war of attrition begins.",
			Choices: []Choice{
				{ID: "survive_winter", Label: "Survive the winter — the war continues", Next: "a4_stalingrad", XP: 100},
			},
		},
		"a4_stalingrad": {
			ID: "a4_stalingrad", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "Stalingrad — The City of Death",
			Briefing: "August 1942. Stalingrad. A city on the Volga that bears the dictator's name. Hitler is obsessed with its conquest. The battle becomes a house-to-house, room-to-room, hand-to-hand nightmare. The German Sixth Army grinds through the city. Soviet snipers hunt German officers. 'Not a step back' — Order No. 227. The Germans capture 90% of the city. But they can't take the last 10%. November 19, 1942. Operation Uranus. Soviet armies smash through the Romanian flanks. The Sixth Army is surrounded. 300,000 Germans are trapped. Goering promises the Luftwaffe can supply them by air. It cannot. Starvation. Ammunition running out. Men freeze to death. Hitler promotes Paulus to Field Marshal — no German Field Marshal has ever surrendered. Paulus surrenders anyway. The German Sixth Army is destroyed.",
			TimedMS: 12000, TimeoutNext: "a4_stalingrad_break", TimeoutKills: "stalingrader",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "The Volga. Across the river, the Mamayev Kurgan — the height that dominates the city. The Germans control it. The Russians retake it. Twenty times.",
				"alarm":    "The Germans reach the Volga. The city is cut off. The only supply is by boat across the river under constant fire.",
				"combat":   "Pavlov's House. A single apartment building held by a platoon of Soviet soldiers for 58 days. The Germans attack it every day. They never take it.",
				"resolved": "January 31, 1943. Paulus surrenders. 91,000 German prisoners march into captivity. Only 5,000 will ever return to Germany.",
			},
			Choices: []Choice{
				{ID: "defend_volga", Label: "Defend the Volga crossing — for Russia", Next: "a4_kursk", MinLevel: 6, XP: 800, Reputation: 3},
				{ID: "survive_stalingrad", Label: "Survive Stalingrad — escape the pocket", Next: "a4_kursk", XP: 400},
			},
		},
		"a4_stalingrad_break": {
			ID: "a4_stalingrad_break", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "The Kessel",
			Briefing: "The Kessel — the cauldron. You're trapped with the Sixth Army. Your last rations are a slice of bread and horsemeat soup. The wounded lie in frozen basements, amputations without anesthetic. Russian loudspeakers broadcast the ticking of a metronome — every tick is a German soldier who will die. The pocket shrinks. The airfield is lost. The end is near. You have a choice: die in Stalingrad or surrender.",
			Choices: []Choice{
				{ID: "surrender_stalingrad", Label: "Surrender — survive captivity", Next: "a4_kursk", XP: 100},
			},
		},
		"a4_kursk": {
			ID: "a4_kursk", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "Kursk — The Greatest Tank Battle",
			Briefing: "July 1943. The largest tank battle in history. 6,000 tanks clash at Kursk. The Germans bet everything on Operation Citadel — a pincer movement to cut off the Kursk salient. The Soviets know the plan. They've built defenses in depth: minefields, anti-tank ditches,多层次防御. The German advance halts at Prokhorovka. 850 tanks fight in a wheat field. The Tigers and Panthers are powerful, but the T-34s are everywhere. The Germans lose their strategic reserve. From Kursk onward, the Wehrmacht fights a defensive war. The Soviet steamroller begins its advance to Berlin.",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "The steppe. Thousands of vehicles waiting for the order. The largest concentration of armor in history.",
				"alarm":    "The German attack begins. 900,000 men, 2,700 tanks. The Russians are ready.",
				"combat":   "Prokhorovka. T-34s charge at full speed, closing the range to negate the Tiger's advantage. Tanks fight at pistol range. Tank commanders duel with pistols through open hatches.",
				"resolved": "The battlefield is a graveyard of burnt-out tanks. The German offensive is shattered. The Soviets advance. The war has turned.",
			},
			Choices: []Choice{
				{ID: "fight_kursk", Label: "Fight at Kursk — turn the tide", Next: "a4_d_day", MinLevel: 6, XP: 700, Reputation: 2},
				{ID: "survive_kursk", Label: "Survive the meat grinder", Next: "a4_d_day", XP: 300},
			},
		},
		"a4_d_day": {
			ID: "a4_d_day", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "D-Day — The Longest Day",
			Briefing: "June 6, 1944. Operation Overlord. The largest amphibious invasion in history. 156,000 Allied soldiers storm five beaches in Normandy: Utah, Omaha, Gold, Juno, Sword. Omaha Beach is a slaughter. German machine guns and artillery from the heights tear into the first waves. General Bradley nearly abandons the beach. But the Rangers scale the cliffs at Pointe du Hoc. The paratroopers of the 82nd and 101st Airborne secure the flanks. By nightfall, 156,000 men are ashore. The liberation of Europe begins.",
			TimedMS: 10000, TimeoutNext: "a4_d_day_break", TimeoutKills: "ranger",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "The English Channel. Thousands of ships stretch to the horizon. The greatest armada ever assembled.",
				"alarm":    "The ramps drop. Men wade through waist-deep water into a hurricane of fire. 'GET OFF THE BEACH! GO! GO! GO!'",
				"combat":   "The 2nd Ranger Battalion scales Pointe du Hoc. German grenades drop on them. They climb with bayonets and sheer will.",
				"resolved": "The beaches are taken. 4,414 Allied dead. But the Atlantic Wall is breached. The Allies are in France to stay.",
			},
			Choices: []Choice{
				{ID: "storm_omaha", Label: "Storm Omaha Beach — the longest day", Next: "a4_bulge", MinLevel: 6, XP: 900, Reputation: 3},
				{ID: "airborne_drop", Label: "Parachute in with the 101st Airborne", Next: "a4_bulge", MinLevel: 7, XP: 800, Reputation: 2},
			},
		},
		"a4_d_day_break": {
			ID: "a4_d_day_break", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "Omaha Beach",
			Briefing: "You fall in the surf at Omaha Beach. The water turns red. A medic drags you behind a German obstacle. 'Stay with me!' The tide is coming in. The bodies of the first wave float in the shallows. But you see tanks on the beach — Shermans, firing at the German positions. The tide is turning. The beach is being taken. At a cost that cannot be counted.",
			Choices: []Choice{
				{ID: "push_inland", Label: "Push inland — the breakout begins", Next: "a4_bulge", XP: 200},
			},
		},
		"a4_bulge": {
			ID: "a4_bulge", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "The Battle of the Bulge",
			Briefing: "December 16, 1944. Hitler's last gamble. Three German armies crash into the Ardennes — the same forest they used to destroy France in 1940. The Americans are caught off guard. The German spearheads advance under cover of fog and snow. SS Colonel Jochen Peiper's battle group massacres prisoners at Malmedy. Bastogne is surrounded. The 101st Airborne holds the crossroads. When the German commander demands surrender, General McAuliffe responds: 'NUTS!' The fog lifts. Allied air power devastates the German columns. Patton's Third Army turns on a dime and drives north to relieve Bastogne. The Bulge is the last German offensive. It fails. The way into Germany is open.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "Snow. Silence. Then the roar of German armor. King Tigers emerge from the forest. The Americans fall back.",
				"alarm":    "Peiper's column rolls through the rear areas. Fuel dumps burn. Americans surrender by the hundred.",
				"combat":   "Bastogne. The 101st holds a perimeter while German artillery pounds them. 'NUTS!' The defenders fight through cold, hunger, and ammunition shortages.",
				"resolved": "Patton's Third Army arrives. The German spearheads are cut off. Hitler's last army is destroyed in the Ardennes.",
			},
			Choices: []Choice{
				{ID: "hold_bastogne", Label: "Hold Bastogne — with the 101st", Next: "a4_berlin", MinLevel: 7, XP: 800, Reputation: 3},
				{ID: "relieve", Label: "Relieve Bastogne — with Patton", Next: "a4_berlin", MinLevel: 7, XP: 700, Reputation: 2},
			},
		},
		"a4_berlin": {
			ID: "a4_berlin", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "The Fall of Berlin",
			Briefing: "April 1945. The Red Army reaches Berlin. 2.5 million Soviet soldiers, 6,250 tanks, 7,500 aircraft assault the German capital. Hitler directs the defense from the Führerbunker, 55 feet below the Reich Chancellery. The city is a maze of rubble and traps. The Wehrmacht fights with desperation — old men and boys of the Volkssturm face Soviet T-34s. The Reichstag is the final objective. Soviet soldiers carve their names into its walls. April 30. Hitler marries Eva Braun, then they commit suicide. May 7. Germany surrenders unconditionally. Hitler's 'Thousand-Year Reich' lasts twelve years and leaves 50 million dead.",
			TimedMS: 11000, TimeoutNext: "a4_berlin_break", TimeoutKills: "soviet_soldier",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "Berlin. A city of ruins. The Red Army masses for the final assault. Stalin has ordered: 'Raise the Red Banner over the Reichstag.'",
				"alarm":    "Katusha rockets scream into the city. The bombardment is the heaviest in history. The ground shakes like an earthquake.",
				"combat":   "Room to room fighting in the Reichstag. Soviet soldiers climb the stairs under machine gun fire. The banner is raised. But the fighting continues for hours.",
				"resolved": "The Reichstag falls. Hitler is dead. Germany surrenders. The war in Europe is over. The Holocaust is revealed in all its horror. The world will never be the same.",
			},
			Choices: []Choice{
				{ID: "storm_reichstag", Label: "Storm the Reichstag — end it", Next: "a4_end_ww2", MinLevel: 8, XP: 1000, Reputation: 3},
				{ID: "liberate", Label: "Liberate the camps — witness the horror", Next: "a4_end_ww2", MinLevel: 7, XP: 800, Reputation: 3},
			},
		},
		"a4_berlin_break": {
			ID: "a4_berlin_break", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "The Führerbunker",
			Briefing: "You fall in the rubble of Berlin. Soviet soldiers carry you to a field hospital. The news comes: Hitler is dead. The war is over. The camps are opened. Belsen. Auschwitz. Dachau. The true scope of the Nazi evil is revealed. The world vows: 'Never again.' And yet, the Cold War is already beginning. The guns of Europe fall silent, but the world divides into two armed camps, each with enough nuclear weapons to destroy civilization.",
			Choices: []Choice{
				{ID: "witness_ww2_end", Label: "Witness the end of the Third Reich", Next: "a4_end_ww2", XP: 200},
			},
		},
		"a4_end_ww2": {
			ID: "a4_end_ww2", Act: "ACT IV: WORLD WAR II — THE NAZI REGIME", Title: "VICTORY — ACT IV END",
			Briefing: "May 8, 1945. V-E Day. The war in Europe is over. 60 million dead worldwide. The Holocaust — 6 million Jews murdered in the Nazi death machine. Hiroshima and Nagasaki — the atomic age begins. The United Nations is founded. The Cold War begins. Germany is divided. Europe is split by the Iron Curtain. The United States and the Soviet Union emerge as superpowers. The next 45 years will be defined by the nuclear standoff, proxy wars, and the constant threat of annihilation. The war to end all wars... did not. But the Nazi regime, the most evil empire in human history, is destroyed. The world forces breathe. And prepare for the next conflict.",
			Ending: "survival",
			Choices: []Choice{
				{ID: "cold_war", Label: "The Cold War begins — 1945-1991", Next: "a5_berlin_airlift", XP: 500},
			},
		},
	}

	// ═════════════════════════════════════════════════════════════════════
	// ACT V: COLD WAR (1947-1991)
	// Boss: Nikita Khrushchev — Cuba Missile Crisis
	// Boss: Soviet Spetsnaz commanders
	// Weapons: AK-47, M16, nuclear weapons, spy planes
	// ═════════════════════════════════════════════════════════════════════

	act5History := map[string]Node{
		"a5_berlin_airlift": {
			ID: "a5_berlin_airlift", Act: "ACT V: THE COLD WAR — NUCLEAR STANDOFF", Title: "The Berlin Airlift",
			Briefing: "June 1948. Stalin blocks all land routes to West Berlin, deep inside Soviet-occupied East Germany. 2.5 million Berliners are cut off from food and fuel. The Western allies face a choice: abandon Berlin or start a war. Instead, they fly. Operation Vittles. The Berlin Airlift. C-47s and C-54s land at Tempelhof Airport every three minutes, around the clock. Candy is dropped to children. The Soviets can't stop them without shooting — and that means war. After 323 days, Stalin blinks. The blockade lifts. The airlift delivered 2.3 million tons of supplies. West Berlin survives. The Cold War's first battle is won without a shot.",
			Choices: []Choice{
				{ID: "fly_airlift", Label: "Fly the airlift — keep Berlin alive", Next: "a5_korea", XP: 400, Reputation: 2},
				{ID: "organize", Label: "Organize the logistics — every ton counts", Next: "a5_korea", XP: 200},
			},
		},
		"a5_korea": {
			ID: "a5_korea", Act: "ACT V: THE COLD WAR — NUCLEAR STANDOFF", Title: "The Forgotten War — Korea",
			Briefing: "June 25, 1950. North Korea invades South Korea. The UN Security Council authorizes a multinational force led by the United States. General MacArthur lands at Inchon — a brilliant amphibious envelopment that crushes the North Korean army. The UN forces push north toward the Yalu River. China intervenes. 300,000 Chinese soldiers cross into Korea. The UN forces are driven back in the longest retreat in American history. MacArthur wants to bomb China. Truman fires him. The war settles into a bloody stalemate along the 38th parallel. Pork Chop Hill. Heartbreak Ridge. The trenches of Korea echo the trenches of WWI. 2.5 million dead. No victory. An armistice in 1953. The border remains exactly where it started.",
			EncounterPreset: "trench_assault",
			PhaseDialogue: map[string]string{
				"sighting": "Inchon harbor. The tides are the highest in the world. MacArthur gambles — and wins. The Marines hit the seawall.",
				"alarm":    "Chinese bugles sound in the night. Waves of infantry pour across the frozen fields. Massive attack.",
				"combat":   "The Chosin Reservoir. 15,000 Marines surrounded by 100,000 Chinese. Temperatures of minus 35. They fight their way out. 'Retreat hell! We're just advancing in a different direction.'",
				"resolved": "The armistice. The 38th parallel. Two Koreas. A frozen war that continues to this day.",
			},
			Choices: []Choice{
				{ID: "inchon", Label: "Fight at Inchon — MacArthur's gamble", Next: "a5_cuba", MinLevel: 4, XP: 600, Reputation: 2},
				{ID: "frozen_chosin", Label: "Fight at Chosin — the frozen chosen", Next: "a5_cuba", MinLevel: 5, XP: 700, Reputation: 3},
			},
		},
		"a5_cuba": {
			ID: "a5_cuba", Act: "ACT V: THE COLD WAR — NUCLEAR STANDOFF", Title: "Cuba — 13 Days",
			Briefing: "October 16, 1962. The Cuban Missile Crisis. U-2 spy plane photographs reveal Soviet nuclear missile sites under construction in Cuba, 90 miles from Florida. President Kennedy assembles EXCOMM. The options: invade Cuba, bomb the sites, blockade, or negotiate. The world holds its breath. Soviet submarines patrol the Atlantic. A CIA U-2 is shot down over Cuba. The pilot dies. The military demands invasion. Khrushchev and Kennedy trade letters. At sea, a Soviet submarine is depth-charged. The captain, unable to contact Moscow, prepares to launch a nuclear torpedo. Vasili Arkhipov, the flotilla's second-in-command, refuses to authorize. He stops nuclear war. The crisis ends. Kennedy and Khrushchev step back from the abyss. The hotline is established. The world learns: nuclear war cannot be won.",
			TimedMS: 8000, TimeoutNext: "a5_cuba_break", TimeoutKills: "pilot",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "U-2 photographs. MRBMs in Cuba. The President is informed. The world's fate rests on a few men's decisions.",
				"alarm":    "The quarantine line. Soviet ships approach. If they refuse to stop, the Navy will open fire. And if the Navy fires... ",
				"combat":   "The Soviet submarine B-59 is depth-charged, unaware the charges are practice. The captain, convinced war has started, orders the nuclear torpedo readied.",
				"resolved": "Arkhipov says no. The ships stop short of the quarantine line. Khrushchev blinks. The missiles are withdrawn. Humanity survives.",
			},
			Choices: []Choice{
				{ID: "navy_blockade", Label: "Serve on the blockade — the quarantine line", Next: "a5_vietnam", MinLevel: 5, XP: 700, Reputation: 3},
				{ID: "intel_crisis", Label: "Intelligence — read the U-2 photos", Next: "a5_vietnam", XP: 400},
			},
		},
		"a5_cuba_break": {
			ID: "a5_cuba_break", Act: "ACT V: THE COLD WAR — NUCLEAR STANDOFF", Title: "The Abyss",
			Briefing: "You're on a destroyer in the quarantine line. The Soviet ships are 30 miles away. Every man on the bridge knows: if those ships don't stop, we fire. And if we fire, the world ends. The radio crackles: 'The Soviet ships are stopping.' The crew exhales. The world exhales. The crisis is over. But for three days, we were closer to nuclear war than anyone has ever been. One man's refusal to authorize a nuclear torpedo saved humanity.",
			Choices: []Choice{
				{ID: "continue_cold_war", Label: "The Cold War continues — proxy wars await", Next: "a5_vietnam", XP: 200},
			},
		},
		"a5_vietnam": {
			ID: "a5_vietnam", Act: "ACT V: THE COLD WAR — NUCLEAR STANDOFF", Title: "Quagmire — Vietnam",
			Briefing: "1965-1973. The Vietnam War. The deepest wound of the Cold War. What began as advisor support for South Vietnam becomes America's longest war. The Viet Cong and North Vietnamese use guerrilla tactics, tunnels, and the jungle. The US uses B-52s, napalm, and search-and-destroy. Neither works. The Tet Offensive, 1968, is a military defeat for the Viet Cong but a psychological victory that turns American opinion against the war. You serve with the 1st Cavalry in the Ia Drang Valley — the first major battle between US and North Vietnamese regulars. The helicopter transforms warfare. But technology cannot conquer will. The US withdraws in 1973. Saigon falls in 1975. The helicopters evacuate the embassy roof. 58,000 Americans dead. 2 million Vietnamese. The war is not won. It is simply stopped.",
			EncounterPreset: "jungle_patrol",
			PhaseDialogue: map[string]string{
				"sighting": "Ia Drang. The Vietnamese surround the American landing zone. The first helicopter assault in history becomes a desperate defense.",
				"alarm":    "The NVA attacks. Mortars, machine guns, human waves. The LZ is hot. Helicopters can't land.",
				"combat":   "Fighting in the tall elephant grass. You can't see ten feet. The enemy is everywhere. Air strikes are called in at danger-close range.",
				"resolved": "The siege lifts. The Vietnamese withdraw. But they have proven they can stand against American firepower.",
			},
			Choices: []Choice{
				{ID: "ia_drang", Label: "Fight in the Ia Drang — first blood", Next: "a5_afghanistan", MinLevel: 5, XP: 600, Reputation: 2},
				{ID: "tet_offensive", Label: "Tet Offensive — the turning point", Next: "a5_afghanistan", MinLevel: 6, XP: 700, Reputation: 2},
			},
		},
		"a5_afghanistan": {
			ID: "a5_afghanistan", Act: "ACT V: THE COLD WAR — NUCLEAR STANDOFF", Title: "Afghanistan — The Soviet Vietnam",
			Briefing: "1979. The Soviet Union invades Afghanistan. The USSR's Vietnam. The Mujahideen — Islamic guerrilla fighters — resist the Soviet occupation with Stinger missiles supplied by the CIA. The Hind helicopter gunship, the 'flying tank,' dominates the battlefield. The Mujahideen live in caves, strike from the mountains, and disappear. The Soviet army, designed for conventional war in Europe, cannot defeat a guerrilla enemy in the Hindu Kush. Ten years. 15,000 Soviet dead. 2 million Afghans. The Red Army withdraws in 1989. The war that bled the USSR contributes to the Soviet collapse. Among the Mujahideen commanders is a wealthy Saudi named Osama bin Laden. The world will hear from him again.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "The Salang Pass. Soviet convoys snake through the mountains. Mujahideen watch from caves above.",
				"alarm":    "Stinger missile streaks into a Hind. The helicopter explodes. The Mujahideen chant: 'Allahu Akbar!'",
				"combat":   "Fighting in the Panjshir Valley. Massoud's fighters ambush the Soviet column. RPGs and machine guns from the ridgeline.",
				"resolved": "The Soviet withdrawal. A long line of tanks and trucks crosses the Friendship Bridge back into Uzbekistan. They lost. The USSR has lost its final war.",
			},
			Choices: []Choice{
				{ID: "soviet_afghan", Label: "Serve with the Soviet 40th Army", Next: "a5_end_cold_war", MinLevel: 5, XP: 500, Reputation: -2},
				{ID: "mujahideen", Label: "Fight with the Mujahideen — defend Afghanistan", Next: "a5_end_cold_war", MinLevel: 4, XP: 600, Reputation: 3},
			},
		},
		"a5_end_cold_war": {
			ID: "a5_end_cold_war", Act: "ACT V: THE COLD WAR — NUCLEAR STANDOFF", Title: "THE FALL OF THE WALL — ACT V END",
			Briefing: "November 9, 1989. The Berlin Wall falls. East Germans flood through the checkpoints. Berliners dance on the wall that divided their city for 28 years. The Soviet empire collapses with breathtaking speed. Country after country declares independence. April 1991. The USSR dissolves. The Cold War is over. Not with a bang, but with a whimper. The United States stands alone as the world's only superpower. The 'end of history' is declared. But new conflicts are already brewing in the Middle East, the Balkans, and Africa. The world is about to enter a new era — American primacy, globalization, and the rise of asymmetric warfare.",
			Ending: "survival",
			Choices: []Choice{
				{ID: "gulf_war", Label: "The Gulf War — a new kind of war", Next: "a6_kuwait", XP: 500},
			},
		},
	}

	// ═════════════════════════════════════════════════════════════════════
	// ACT VI: GULF WAR / MODERN WARFARE (1990-2000)
	// Boss: Saddam Hussein — Republican Guard
	// Weapons: M1A1 Abrams, F-117 Nighthawk, GPS-guided bombs
	// ═════════════════════════════════════════════════════════════════════

	act6History := map[string]Node{
		"a6_kuwait": {
			ID: "a6_kuwait", Act: "ACT VI: DESERT STORM — THE GENERALS' WAR", Title: "Highway of Death",
			Briefing: "August 2, 1990. Saddam Hussein invades Kuwait. The world condemns the invasion. President George H.W. Bush assembles a coalition of 35 nations. Operation Desert Shield becomes Operation Desert Storm. January 17, 1991. The air war begins. F-117 stealth fighters strike Baghdad. Tomahawk missiles fly through the streets. The Iraqi air force is destroyed on the ground. The Republican Guard takes cover in bunkers. For 38 days, the coalition pounds Iraqi positions. Then the ground war begins. 100 hours. Saddam's army collapses. The Highway of Death — fleeing Iraqis bombed on the road to Basra. Kuwait is liberated. But Saddam remains in power. Bush decides not to take Baghdad. A decision that will shape the next two decades.",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "The desert. 600,000 coalition troops mass on the Saudi border. The largest armor concentration since WWII.",
				"alarm":    "Stealth fighters strike Baghdad. The city lights go dark. Air defense tracers fill the sky.",
				"combat":   "The M1A1 Abrams crushes the T-72. The coalition loses 148 soldiers. Iraq loses 25,000. The 'left hook' destroys the Republican Guard.",
				"resolved": "Kuwait City is liberated. The Iraqis flee up the Highway of Death. The coalition allows them to escape. The war ends. A new era of American power begins.",
			},
			Choices: []Choice{
				{ID: "tank_desert", Label: "Tank commander — Abrams vs T-72", Next: "a6_somalia", MinLevel: 5, XP: 700, Reputation: 2},
				{ID: "special_forces", Label: "Special Forces — SCUD hunting in the desert", Next: "a6_somalia", MinLevel: 6, XP: 800, Reputation: 3},
			},
		},
		"a6_somalia": {
			ID: "a6_somalia", Act: "ACT VI: DESERT STORM — THE GENERALS' WAR", Title: "Black Hawk Down",
			Briefing: "October 3, 1993. Mogadishu, Somalia. Task Force Ranger — Delta Force, Rangers, and 160th SOAR — launches a daylight raid to capture two of Mohamed Farrah Aidid's lieutenants. The operation takes 30 minutes. But then a Black Hawk is shot down by an RPG. The rescue mission turns into the longest sustained firefight for US forces since Vietnam. 18 Americans dead. More than 500 Somalis. The bodies of US soldiers are dragged through the streets. The world watches on CNN. America withdraws from Somalia. Osama bin Laden watches and draws a conclusion: America can be beaten. The lesson of Mogadishu echoes into 9/11.",
			TimedMS: 8000, TimeoutNext: "a6_somalia_break", TimeoutKills: "ranger",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "Mogadishu. The target building is in the heart of the Bakara Market. Somalis watch from rooftops. They know we're coming.",
				"alarm":    "The Black Hawk goes down. 'WE GOT A BLACK HAWK DOWN! WE GOT A BLACK HAWK DOWN!' Every Somali in the city takes up arms.",
				"combat":   "Convoy around the crash site. RPGs from every intersection. The Rangers fight through the streets. Ammunition running low. Night falls.",
				"resolved": "The rescue force reaches the crash site. The dead are recovered. They fight their way out on foot. Dawn breaks over a shattered city.",
			},
			Choices: []Choice{
				{ID: "rescue_black_hawk", Label: "Go to the crash site — leave no one behind", Next: "a6_balkans", MinLevel: 6, XP: 800, Reputation: 3},
				{ID: "convoy_fight", Label: "Fight the convoy out — survive", Next: "a6_balkans", XP: 500},
			},
		},
		"a6_somalia_break": {
			ID: "a6_somalia_break", Act: "ACT VI: DESERT STORM — THE GENERALS' WAR", Title: "Mogadishu Mile",
			Briefing: "You fall in the streets of Mogadishu. Fellow soldiers drag you through the dust and gunfire. The 'Mogadishu Mile' — the desperate run to the Pakistani Stadium rally point. You make it. But the cost is counted in body bags. The world saw the images. America's appetite for intervention fades. Al-Qaeda draws its lesson: America cannot take casualties. The stage is set for September 11.",
			Choices: []Choice{
				{ID: "balkans_next", Label: "The Balkans — ethnic cleansing in Europe", Next: "a6_balkans", XP: 200},
			},
		},
		"a6_balkans": {
			ID: "a6_balkans", Act: "ACT VI: DESERT STORM — THE GENERALS' WAR", Title: "The Balkans — Srebrenica",
			Briefing: "1995. The Bosnian War. The breakup of Yugoslavia unleashes the worst atrocities in Europe since WWII. Ethnic cleansing. Mass graves. The siege of Sarajevo — the longest siege in modern history. Srebrenica — 8,000 Muslim men and boys executed in a UN safe area. NATO finally acts. Operation Deliberate Force. Air strikes on Bosnian Serb positions. The Dayton Accords end the war. But the wounds remain. In Kosovo, 1999, NATO fights its first war — air power alone — to stop another ethnic cleansing. The era of humanitarian intervention has begun.",
			EncounterPreset: "trench_assault",
			PhaseDialogue: map[string]string{
				"sighting": "Sarajevo. Sniper alleys. The city under siege. Civilians run across intersections while Serb snipers fire.",
				"alarm":    "NATO jets streak over the Balkans. Tomahawks fly toward Belgrade. The first shots of NATO's first war.",
				"combat":   "Close air support. You call in A-10 Warthogs on Serb armor. The BRRRT of the GAU-8 Avenger cannon is the sound of justice.",
				"resolved": "The war ends. Milosevic falls. But the Balkans remain a patchwork of suspicion and memory.",
			},
			Choices: []Choice{
				{ID: "peacekeeping", Label: "Serve as a peacekeeper — protect the innocent", Next: "a6_end_gulf_era", XP: 500, Reputation: 3},
				{ID: "air_war", Label: "Fight the air war — NATO strikes", Next: "a6_end_gulf_era", MinLevel: 5, XP: 600, Reputation: 2},
			},
		},
		"a6_end_gulf_era": {
			ID: "a6_end_gulf_era", Act: "ACT VI: DESERT STORM — THE GENERALS' WAR", Title: "THE SUPERPOWER — ACT VI END",
			Briefing: "The 1990s end with America as the world's sole superpower. The economy booms. The internet connects the world. The 'peace dividend' from the end of the Cold War seems real. But in the shadows, Al-Qaeda is planning. The 1998 embassy bombings in Kenya and Tanzania. The USS Cole attack in 2000. Osama bin Laden declares war on America. The CIA warns: 'Something spectacular is coming.' The world stands on the edge of a new century. And a new kind of war.",
			Ending: "survival",
			Choices: []Choice{
				{ID: "nine_eleven", Label: "September 11, 2001 — the world changes", Next: "a7_ground_zero", XP: 500},
			},
		},
	}

	// ═════════════════════════════════════════════════════════════════════
	// ACT VII: WAR ON TERROR (2001-2015)
	// Boss: Osama bin Laden — Abbottabad Raid
	// Weapons: M4 Carbine, M249 SAW, JDAM bombs, drones
	// ═════════════════════════════════════════════════════════════════════

	act7History := map[string]Node{
		"a7_ground_zero": {
			ID: "a7_ground_zero", Act: "ACT VII: WAR ON TERROR — FOREVER WAR", Title: "Ground Zero",
			Briefing: "September 11, 2001. 19 Al-Qaeda hijackers seize four airliners. Two planes hit the World Trade Center. One hits the Pentagon. One crashes in Pennsylvania after passengers fight back. 2,977 dead. The towers fall. The NYPD and FDNY rush in. You're a first responder at Ground Zero. The smoke. The ash. The paper raining from the sky. The search for survivors. The world changes in 102 minutes. President Bush stands on the rubble: 'I can hear you. The rest of the world hears you. And the people who knocked these buildings down will hear all of us soon.'",
			Choices: []Choice{
				{ID: "rescue_gz", Label: "Search for survivors — Ground Zero", Next: "a7_tora_bora", XP: 500, Reputation: 3},
				{ID: "enlist", Label: "Enlist — the war has begun", Next: "a7_tora_bora", XP: 300},
			},
		},
		"a7_tora_bora": {
			ID: "a7_tora_bora", Act: "ACT VII: WAR ON TERROR — FOREVER WAR", Title: "Tora Bora",
			Briefing: "December 2001. Afghanistan. Operation Enduring Freedom. The US invades with CIA paramilitary, Special Forces, and the Northern Alliance. The Taliban regime collapses in weeks. Al-Qaeda retreats to the Tora Bora cave complex in the White Mountains. 500 CIA and Special Forces, with Northern Alliance allies, attack the caves. Bin Laden is cornered. But the US relies on Pakistani forces to block the escape route into Pakistan. They don't. Bin Laden walks out. The biggest missed opportunity of the war. The Battle of Tora Bora becomes a symbol: we could have ended it in 2001. Instead, the war continues for 20 years.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "The White Mountains. Tora Bora. A fortress of caves, tunnels, and bunkers carved into the mountain.",
				"alarm":    "The bombing begins. GPS-guided bombs, B-52s, and a 15,000-pound Daisy Cutter. The mountain shakes.",
				"combat":   "The caves. Darkness and close quarters. The enemy fights hard — they know this is their last stand.",
				"resolved": "The caves are cleared. But bin Laden is gone. He walked through the unguarded pass into Pakistan. The war will continue.",
			},
			Choices: []Choice{
				{ID: "storm_caves", Label: "Storm the caves — hunt bin Laden", Next: "a7_fallujah", MinLevel: 6, XP: 700, Reputation: 2},
				{ID: "block_escape", Label: "Block the escape routes", Next: "a7_fallujah", XP: 400},
			},
		},
		"a7_fallujah": {
			ID: "a7_fallujah", Act: "ACT VII: WAR ON TERROR — FOREVER WAR", Title: "Fallujah — The Devil's City",
			Briefing: "2004. Iraq. The initial invasion of Iraq in 2003 toppled Saddam in three weeks. But the occupation went wrong. Abu Ghraib. De-Baathification. The disbanding of the Iraqi army. An insurgency explodes. In Fallujah, four American contractors are killed, their bodies dragged through the streets. The US Marines surround the city. November 2004. Operation Phantom Fury. The Marines clear the city house by house. The insurgents fight from mosques and bunkers. The most intense urban combat since Hue in 1968. 151 US dead. Thousands of insurgents. Fallujah is taken. But the insurgency shifts tactics to IEDs and suicide bombs. The war in Iraq becomes a grinding counterinsurgency.",
			TimedMS: 9000, TimeoutNext: "a7_fallujah_break", TimeoutKills: "marine",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "Fallujah. A city of mosques and bunkers. The Marines give the order: 'Clear the city, one block at a time.'",
				"alarm":    "The first house. The insurgents are ready. Every window is a firing position. Every door is a booby trap.",
				"combat":   "Fighting through the Jolan district. The Army hit the city from the north. The Marines from the south. They meet in the middle.",
				"resolved": "Fallujah falls. The insurgent flag comes down. But the city is destroyed. And the insurgency is not defeated — it moves to other cities.",
			},
			Choices: []Choice{
				{ID: "marine_assault", Label: "Marine — clear Fallujah house by house", Next: "a7_surge", MinLevel: 7, XP: 800, Reputation: 2},
				{ID: "medic_fallujah", Label: "Medic — save lives in the city of death", Next: "a7_surge", XP: 600, Reputation: 3},
			},
		},
		"a7_fallujah_break": {
			ID: "a7_fallujah_break", Act: "ACT VII: WAR ON TERROR — FOREVER WAR", Title: "The Hospital",
			Briefing: "You fall clearing a hospital. When you come to, the fighting has moved on. A Marine lies beside you, his hand reaching for the fallen corpsman he tried to save. The city is quiet. The insurgents are gone. But the images from Abu Ghraib haunt every interaction. The Iraqis don't trust us. And after Fallujah, many never will.",
			Choices: []Choice{
				{ID: "surge_next", Label: "The Surge — Petraeus changes the strategy", Next: "a7_surge", XP: 200},
			},
		},
		"a7_surge": {
			ID: "a7_surge", Act: "ACT VII: WAR ON TERROR — FOREVER WAR", Title: "The Surge — Anbar Awakening",
			Briefing: "2007. The Iraq War is being lost. Sectarian violence is at its peak. Baghdad is a city of checkpoints, bombs, and death squads. General Petraeus takes command with a new strategy: 'Clear, Hold, Build.' Troop levels increase by 30,000. But the real innovation is the Anbar Awakening — Sunni tribes turn against Al-Qaeda in Iraq. The Sons of Iraq. You live on a Joint Security Station in a Baghdad neighborhood. You patrol on foot. You drink tea with sheikhs. You learn the names of the people you're protecting. The Surge works. Violence drops 90%. The war isn't won, but it's no longer being lost.",
			EncounterPreset: "patrol_ambush",
			PhaseDialogue: map[string]string{
				"sighting": "Baghdad. A joint security station in Adhamiya. The market opens. People are shopping. A semblance of normal life.",
				"alarm":    "An IED detonates down the street. Then small arms fire. The patrol is engaged.",
				"combat":   "Fighting from rooftop to rooftop. Air support arrives. The enemy melts into the civilian population.",
				"resolved": "The sheikh agrees to cooperate. The tribe turns against Al-Qaeda. The neighborhood becomes safe. One by one, the pieces fall into place.",
			},
			Choices: []Choice{
				{ID: "foot_patrol", Label: "Foot patrol — win hearts and minds", Next: "a7_abbottabad", MinLevel: 6, XP: 700, Reputation: 3},
				{ID: "ops_plan", Label: "Plan operations — kill or capture", Next: "a7_abbottabad", XP: 500},
			},
		},
		"a7_abbottabad": {
			ID: "a7_abbottabad", Act: "ACT VII: WAR ON TERROR — FOREVER WAR", Title: "Operation Neptune Spear",
			Briefing: "May 1, 2011. Abbottabad, Pakistan. A CIA safe house has been watching a courier. The trail leads to a compound with three-foot walls, no internet, and a man who never goes outside. Intelligence analysts give it a 60-80% probability: Osama bin Laden. President Obama gives the order. 24 Navy SEALs from SEAL Team Six fly two Black Hawks across the Pakistani border. The first helicopter crash-lands in the compound. The assault team fights through the building. On the third floor: Osama bin Laden. The operation takes 38 minutes. Bin Laden is dead. 'Geronimo-EKIA.' The body is buried at sea. The mission that took 10 years is over. The crowd cheers at Ground Zero. Justice has been delivered.",
			TimedMS: 7000, TimeoutNext: "a7_abbottabad_break", TimeoutKills: "seal",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "Abbottabad. Two Black Hawks fly low through the Khyber Pass. The 79 compound. Lights on the second floor.",
				"alarm":    "The tail rotor stalls. The helo lands hard. The SEALs pour out. Breaching charges on the doors.",
				"combat":   "Through the compound. Room by room. The courier's brother is killed. The courier is killed. Third floor. Bin Laden.",
				"resolved": "Bin Laden is dead. The SEALs drag the body to the remaining Black Hawk. The damaged helicopter is destroyed. It took 10 years, but justice was done.",
			},
			Choices: []Choice{
				{ID: "seal_assault", Label: "Assault the compound — Neptune Spear", Next: "a7_end_terror", MinLevel: 8, XP: 1000, Reputation: 3},
				{ID: "intel_hunt", Label: "Intel analyst — track the courier for years", Next: "a7_end_terror", XP: 500},
			},
		},
		"a7_abbottabad_break": {
			ID: "a7_abbottabad_break", Act: "ACT VII: WAR ON TERROR — FOREVER WAR", Title: "Geronimo",
			Briefing: "You're on the assault team. The helo crash-lands hard. Your shoulder dislocates but you keep moving. Through the compound, through the fire. Third floor. The man in the doorway. The shot. 'FOR GOD AND COUNTRY — GERONIMO.' It's over. The world's longest manhunt ends in a room in Abbottabad. The SEALs extract. The body is bagged. As the helicopter lifts off, you look down at the compound. Ten years of war, thousands of lives, two invasions — it all came down to this single moment.",
			Choices: []Choice{
				{ID: "isis_next", Label: "From the ashes of Al-Qaeda — ISIS rises", Next: "a7_end_terror", XP: 200},
			},
		},
		"a7_end_terror": {
			ID: "a7_end_terror", Act: "ACT VII: WAR ON TERROR — FOREVER WAR", Title: "ISIS — ACT VII END",
			Briefing: "2014. From the chaos of the Syrian civil war and the collapse of Iraqi security forces, a new enemy rises: ISIS. The Islamic State captures Mosul, declares a caliphate, and begins a campaign of genocide against Yazidis and other minorities. The US returns to Iraq. Air strikes begin. On the ground, Kurdish Peshmerga and Iraqi forces fight back. The Battle of Mosul — nine months of urban combat. ISIS uses suicide bombers, human shields, and the internet to spread terror worldwide. The War on Terror that began with 9/11 has lasted longer than both World Wars combined. And it's not over. It has simply evolved into a new form — the forever war.",
			Ending: "survival",
			Choices: []Choice{
				{ID: "next_israel", Label: "The Middle East cauldron — Israel 1948-2026", Next: "a8_1948_war", XP: 500},
			},
		},
	}

	// ═════════════════════════════════════════════════════════════════════
	// ACT VIII: ISRAEL / MIDDLE EAST — THE PROMISED LAND (1948-2026)
	// Boss: Egyptian General Abdel Nasser — Six-Day War
	// Boss: Palestinian commanders / Hezbollah / Iran
	// Weapons: Merkava tanks, Iron Dome, F-35I Adir, Trophy APS
	// ═════════════════════════════════════════════════════════════════════

	act8History := map[string]Node{
		"a8_1948_war": {
			ID: "a8_1948_war", Act: "ACT VIII: THE PROMISED LAND — ISRAEL CONFLICTS", Title: "Independence",
			Briefing: "May 14, 1948. David Ben-Gurion declares the State of Israel. The next day, five Arab armies — Egypt, Jordan, Syria, Lebanon, Iraq — invade. The War of Independence. 600,000 Jews face 40 million Arabs. The IDF is formed from the militias: Haganah, Irgun, Palmach. You fight in the battle for Jerusalem. The Old City falls to Jordan. The road to Jerusalem is cut. A desperate convoy fights through the Latrun pass. By 1949, Israel has survived. Armistice lines are drawn. Jordan holds the West Bank. Egypt holds Gaza. Jerusalem is divided. 700,000 Palestinians become refugees — the Nakba, the catastrophe. The conflict that defines the modern Middle East has begun.",
			Choices: []Choice{
				{ID: "idf_1948", Label: "Fight for Israel — defend the new nation", Next: "a8_sinai", XP: 500, Reputation: 2},
				{ID: "arab_1948", Label: "Fight with the Arab armies", Next: "a8_sinai", XP: 300, Reputation: -2},
			},
		},
		"a8_sinai": {
			ID: "a8_sinai", Act: "ACT VIII: THE PROMISED LAND — ISRAEL CONFLICTS", Title: "The Sinai Campaign — 1956",
			Briefing: "1956. Egypt's Nasser nationalizes the Suez Canal. Israel, Britain, and France conspire. Israel invades the Sinai. The IDF, under Moshe Dayan, crushes the Egyptian army in seven days. The paratroopers capture the Mitla Pass. The armor reaches the canal. The world forces Israel to withdraw. But the campaign establishes a lesson: Israel can win, but it cannot hold. The price of victory is international isolation. Nasser emerges as a hero of the Arab world. The stage is set for the next round.",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "The Sinai desert. Israeli paratroopers drop into the Mitla Pass. The French provide Mystère fighters.",
				"alarm":    "Egyptian artillery opens fire. The IDF pushes through.",
				"combat":   "Israeli armor smashes through Egyptian positions. The canal is days away.",
				"resolved": "The UN forces a ceasefire. Israel withdraws. But Nasser's prestige soars.",
			},
			Choices: []Choice{
				{ID: "paratrooper", Label: "Paratrooper — drop into Sinai", Next: "a8_six_day", XP: 500, Reputation: 2},
				{ID: "armor_advance", Label: "Armor — race to the canal", Next: "a8_six_day", XP: 400},
			},
		},
		"a8_six_day": {
			ID: "a8_six_day", Act: "ACT VIII: THE PROMISED LAND — ISRAEL CONFLICTS", Title: "Six-Day War — 1967",
			Briefing: "June 5, 1967. Israel faces annihilation. Nasser blockades the Straits of Tiran. Egyptian troops mass in the Sinai. Jordan and Syria prepare to attack. Israel launches a preemptive strike. The entire Egyptian air force is destroyed on the ground in three hours. The IDF smashes into Gaza, the Sinai, the West Bank, the Golan Heights. In six days, Israel triples its territory. You fight on the Jerusalem front. The paratroopers reach the Western Wall. For the first time in 19 years, Jews pray at their holiest site. But victory brings occupation. A million Palestinians come under Israeli control. The occupation that continues to this day.",
			TimedMS: 8000, TimeoutNext: "a8_six_day_break", TimeoutKills: "paratrooper",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "June 5, 1967, 0745. Israeli jets streak west over the Mediterranean. They drop to deck level, below Egyptian radar. The entire Egyptian air force is destroyed.",
				"alarm":    "The ground war begins. Israeli tanks pour into the Sinai. The Egyptian line crumbles.",
				"combat":   "Jerusalem. The Old City. Jordanian Legionnaires fight house to house. The paratroopers reach the Temple Mount. The Western Wall.",
				"resolved": "Six days. Israel wins the greatest military victory in its history. But the seeds of future wars are sown. Occupation. Resistance. The cycle continues.",
			},
			Choices: []Choice{
				{ID: "western_wall", Label: "Liberate Jerusalem — reach the Wall", Next: "a8_yom_kippur", MinLevel: 6, XP: 800, Reputation: 2},
				{ID: "golan", Label: "Take the Golan — secure the north", Next: "a8_yom_kippur", XP: 700},
			},
		},
		"a8_six_day_break": {
			ID: "a8_six_day_break", Act: "ACT VIII: THE PROMISED LAND — ISRAEL CONFLICTS", Title: "The Lions' Gate",
			Briefing: "You fall at the Lions' Gate. When you come to, you're inside the Old City. Your battalion commander lies dead. A young lieutenant rallies the survivors. 'Follow me!' They fight through the narrow alleys. Suddenly, there it is: the Western Wall. Men weep. They touch the ancient stones. For 19 years, Jews were forbidden from this place. Now it's ours. The paratroopers embrace the stones. But in the streets behind them, the shopkeepers are closing their doors, wondering if they will ever see their homes again.",
			Choices: []Choice{
				{ID: "occupy", Label: "The occupation begins — the price of victory", Next: "a8_yom_kippur", XP: 200},
			},
		},
		"a8_yom_kippur": {
			ID: "a8_yom_kippur", Act: "ACT VIII: THE PROMISED LAND — ISRAEL CONFLICTS", Title: "Yom Kippur War — 1973",
			Briefing: "October 6, 1973. Yom Kippur, the holiest day of the Jewish year. Egypt and Syria attack simultaneously. The Bar-Lev Line in the Sinai is overrun. The Golan Heights is nearly lost. Israeli intelligence failed. The entire nation is at risk. The IDF mobilizes reserves. Tanks rush to the fronts. On the Golan, 150 Israeli tanks face 1,400 Syrian tanks. They hold. In the Sinai, Ariel Sharon counterattacks across the canal. The IDF surrounds the Egyptian Third Army. The US resupplies Israel in the largest airlift since the Berlin Blockade. The Soviet Union threatens intervention. The world edges toward superpower confrontation. A ceasefire ends the war. Israel survives again, but the surprise of 1973 shatters its confidence. The peace process begins. Sadat travels to Jerusalem. The Egypt-Israel peace treaty follows.",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "The Suez Canal. Egyptian engineers cross under a smoke screen. The Bar-Lev line is breached. The surprise is total.",
				"alarm":    "The Golan. Syrian T-55s pour through the Purple Line. The Israeli reserve tanks rush to the front still unpainted.",
				"combat":   "The Valley of Tears. Tanks fight without infantry support. The Israelis lose 60 tanks. The Syrians lose 500. The line holds.",
				"resolved": "Sharon crosses the canal. The Egyptian Third Army is surrounded. The ceasefire comes into effect. Israel's closest call since 1948.",
			},
			Choices: []Choice{
				{ID: "golan_tank", Label: "Tank commander — Valley of Tears", Next: "a8_lebanon", MinLevel: 7, XP: 800, Reputation: 2},
				{ID: "canal_cross", Label: "Cross the canal — with Sharon", Next: "a8_lebanon", MinLevel: 7, XP: 900, Reputation: 3},
			},
		},
		"a8_lebanon": {
			ID: "a8_lebanon", Act: "ACT VIII: THE PROMISED LAND — ISRAEL CONFLICTS", Title: "Lebanon — 1982 & 2006",
			Briefing: "1982. Israel invades Lebanon to stop PLO rocket attacks. The IDF reaches Beirut. The PLO evacuates. But Israel remains in southern Lebanon, and a new enemy emerges: Hezbollah — the Party of God. Iranian-trained, ideologically driven, they pioneer the use of IEDs against Israeli armor. The conflict in Lebanon becomes Israel's Vietnam — a guerrilla war that conventional armies cannot win. 2006. Hezbollah is stronger. They fire 4,000 rockets into northern Israel in 34 days. The IDF invades again but fails to destroy Hezbollah. The war ends in a draw. Hezbollah claims victory. The Lebanese conflict reveals the limits of conventional military power against asymmetric enemies.",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "Southern Lebanon. Hezbollah stronghold. The terrain is perfect for ambush: wadis, olive groves, and villages.",
				"alarm":    "An IED destroys a Merkava. The heaviest tank in the world is penetrated by a shaped charge.",
				"combat":   "House to house in Bint Jbeil. Hezbollah fighters are skilled, motivated, and know every alley.",
				"resolved": "The ceasefire. Hezbollah is weakened but not destroyed. The war ends without a clear victor.",
			},
			Choices: []Choice{
				{ID: "merit_kfir", Label: "Serve with the Golani Brigade — elite infantry", Next: "a8_iron_dome", XP: 700, Reputation: 2},
				{ID: "intel_israel", Label: "Intelligence — Mossad operations", Next: "a8_iron_dome", XP: 500, Reputation: 3},
			},
		},
		"a8_iron_dome": {
			ID: "a8_iron_dome", Act: "ACT VIII: THE PROMISED LAND — ISRAEL CONFLICTS", Title: "Iron Dome — 2012-2026",
			Briefing: "2012-2026. The era of missile defense. Hamas in Gaza fires thousands of rockets at Israeli cities. Hezbollah in Lebanon has 150,000 precision-guided missiles aimed at Israeli infrastructure. Iran threatens with nuclear weapons. Israel develops a multi-layered defense: Iron Dome (short range), David's Sling (medium range), Arrow (long range), and Iron Beam (laser). The Iron Dome intercepts 90% of incoming rockets. It changes the strategic calculus. But the threat evolves: drones from Iran, precision-guided missiles from Syria, underground tunnels from Gaza. The conflicts in Gaza — Operation Cast Lead (2008), Pillar of Defense (2012), Protective Edge (2014), Guardian of the Walls (2021) — demonstrate the pattern: wars every few years, no sustainable solution. The IDF develops smart autonomous systems: the Harop loitering munition, the Iron Sting precision mortar, and AI-enabled targeting systems. The future of warfare is here, in the cauldron of the Middle East.",
			TimedMS: 9000, TimeoutNext: "a8_iron_dome_break", TimeoutKills: "iron_dome_tech",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "Sderot. A red alert siren. Civilians have 15 seconds to reach shelter. Rockets streak overhead. Iron Dome batteries rotate.",
				"alarm":    "Interceptors launch. The sky fills with contrails. One by one, the rockets are destroyed. The system works.",
				"combat":   "Gaza. Tunnel warfare. The IDF uncovers attack tunnels stretching into Israel. Smart drones map the underground network.",
				"resolved": "The ceasefire. Both sides count costs. Israel's Iron Dome has saved thousands of lives. But the political solution remains elusive.",
			},
			Choices: []Choice{
				{ID: "iron_dome_operator", Label: "Operate Iron Dome — guardian of the skies", Next: "a8_end_israel", MinLevel: 7, XP: 800, Reputation: 3},
				{ID: "tunnel_rat", Label: "Clear the tunnels — underground warfare", Next: "a8_end_israel", MinLevel: 8, XP: 700, Reputation: 2},
			},
		},
		"a8_iron_dome_break": {
			ID: "a8_iron_dome_break", Act: "ACT VIII: THE PROMISED LAND — ISRAEL CONFLICTS", Title: "The Iron Beam",
			Briefing: "You're at an Iron Dome battery when the siren sounds. 100 rockets inbound. The system tracks them all. One by one, they fall. But the battery is overwhelmed — too many targets. The last rocket slips through. It hits a school. The battery commander, a 24-year-old woman, watches the smoke rise. 'We need more batteries. We need the Iron Beam.' The laser defense system, still in development, can shoot down rockets at the speed of light — with unlimited ammunition. The future of missile defense is here. But it's not ready yet.",
			Choices: []Choice{
				{ID: "develop_laser", Label: "Develop the Iron Beam — laser defense", Next: "a8_end_israel", XP: 300},
			},
		},
		"a8_end_israel": {
			ID: "a8_end_israel", Act: "ACT VIII: THE PROMISED LAND — ISRAEL CONFLICTS", Title: "THE CROSSROADS — ACT VIII END",
			Briefing: "2026. Israel and the Middle East remain at the crossroads. The Abraham Accords normalized relations with some Arab states. Iran's nuclear program drives a covert war of assassinations, cyberattacks, and sabotage. The Palestinian question remains unresolved. The West Bank occupation continues. Gaza cycles through war and ceasefire. The conflict that began with the 1948 War of Independence has lasted 78 years and shows no signs of ending. But the era of autonomous weapons has arrived. The next war will be fought by AI-targeting systems, drone swarms, and laser defenses. The region that pioneered religious warfare and missile terrorism is also pioneering the future of military technology. The question: will technology solve the conflict, or give it new, more dangerous forms?",
			Ending: "survival",
			Choices: []Choice{
				{ID: "drone_future", Label: "The Future of War — Drones, AI, and Autonomy 2026+", Next: "a9_ukraine", XP: 500},
			},
		},
	}

	// ═════════════════════════════════════════════════════════════════════
	// ACT IX: DRONE WARFARE / UKRAINE-RUSSIA (2014-2026)
	// Boss: Russian commanders / Autonomous drone swarms
	// Weapons: Bayraktar TB2, Switchblade, Javelin, HIMARS, Starlink
	// ═════════════════════════════════════════════════════════════════════

	act9History := map[string]Node{
		"a9_ukraine": {
			ID: "a9_ukraine", Act: "ACT IX: THE DRONE AGE — UKRAINE TO 2026", Title: "Crimea — 2014",
			Briefing: "February 2014. Russia annexes Crimea. 'Little green men' — Russian soldiers without insignia — seize strategic positions across the peninsula. The world watches in shock. The post-Cold War order is shattered. War returns to Europe. In the Donbas, Russian-backed separatists fight the Ukrainian army. The Minsk agreements fail. Both sides prepare for the next round. You are a Ukrainian volunteer, joining a territorial defense battalion. You train with obsolete Soviet weapons, but you have something the Russians don't: the will to defend your homeland. The war that will redefine modern warfare is about to begin.",
			Choices: []Choice{
				{ID: "ukraine_volunteer", Label: "Join Ukrainian territorial defense", Next: "a9_donbas", XP: 500, Reputation: 3},
				{ID: "observer", Label: "International observer — document the war", Next: "a9_donbas", XP: 300},
			},
		},
		"a9_donbas": {
			ID: "a9_donbas", Act: "ACT IX: THE DRONE AGE — UKRAINE TO 2026", Title: "The Donbas — 2014-2021",
			Briefing: "Eight years of grinding war in the Donbas. Trenches. Snipers. Artillery duels. The front line barely moves. Drones appear over the battlefield — commercial quadcopters modified for reconnaissance. The Ukrainians learn fast. They build FPV (first-person view) drones that can carry RPG warheads. The Russians have electronic warfare that jams GPS. The cat-and-mouse game of drone warfare is born. You fight at the Donetsk airport — the 'cyborgs' hold the terminal for 242 days against Russian-backed forces. The airport falls, but the legend of Ukrainian resistance is born. The world is watching, learning the lessons of this hybrid war. But the big war hasn't come yet.",
			EncounterPreset: "trench_assault",
			PhaseDialogue: map[string]string{
				"sighting": "The Donetsk airport. A shattered terminal. Ukrainian defenders hold the lower floors. Russians hold the upper floors.",
				"alarm":    "A Russian drone spots movement. Mortars zero in. The building shakes.",
				"combat":   "Fighting room to room in the ruins. The 'cyborgs' hold for 242 days. They never surrender.",
				"resolved": "The airport is lost. But the defenders march out under their own power. They held longer than anyone thought possible.",
			},
			Choices: []Choice{
				{ID: "cyborg_defense", Label: "Hold the airport — become a cyborg", Next: "a9_full_invasion", MinLevel: 6, XP: 700, Reputation: 3},
				{ID: "drone_learn", Label: "Learn drone warfare — the future of combat", Next: "a9_full_invasion", XP: 500},
			},
		},
		"a9_full_invasion": {
			ID: "a9_full_invasion", Act: "ACT IX: THE DRONE AGE — UKRAINE TO 2026", Title: "The Invasion — 2022",
			Briefing: "February 24, 2022. Putin launches a 'Special Military Operation.' The largest invasion in Europe since World War II. 200,000 Russian soldiers cross the border. The initial target: Kyiv. Russian airborne troops land at Hostomel Airport. Tank columns race toward the capital. The Ukrainian army, outnumbered and outgunned, fights for its existence. But President Zelensky refuses evacuation: 'I need ammunition, not a ride.' The world watches on smartphones. Drone footage of Russian columns being destroyed by Javelin missiles goes viral. Bayraktar TB2 drones hunt Russian armor from above. The Russian army, expected to take Kyiv in three days, is stopped at the gates. The Battle of Kyiv is won. The war is far from over.",
			TimedMS: 10000, TimeoutNext: "a9_invasion_break", TimeoutKills: "ukrainian_soldier",
			EncounterPreset: "elite_stronghold",
			PhaseDialogue: map[string]string{
				"sighting": "Hostomel Airport. Russian helicopters fly low toward the runway. Spetsnaz troops fast-rope. The battle for Kyiv begins.",
				"alarm":    "A 40-mile Russian column advances on Kyiv. Javelin teams stalk the flanks. Drones guide artillery.",
				"combat":   "The column is ambushed at every intersection. Fuel trucks burn. Tanks are abandoned. The Russian logistics collapse.",
				"resolved": "The Russian withdrawal from Kyiv. They leave behind burnt armor, dead comrades, and shattered dreams of a quick victory.",
			},
			Choices: []Choice{
				{ID: "kyiv_defense", Label: "Defend Kyiv — stop the Russian column", Next: "a9_bakhmut", MinLevel: 7, XP: 900, Reputation: 3},
				{ID: "javelin_team", Label: "Javelin team — hunt Russian armor", Next: "a9_bakhmut", MinLevel: 6, XP: 800, Reputation: 2},
			},
		},
		"a9_invasion_break": {
			ID: "a9_invasion_break", Act: "ACT IX: THE DRONE AGE — UKRAINE TO 2026", Title: "Hostomel",
			Briefing: "You fall at Hostomel Airport. Russian paratroopers hold the runway. Ukrainian forces counterattack. The battle rages for days. When you wake in a field hospital, the news is incredible: the Russians have retreated from Kyiv. The invasion has failed. But the war continues in the east and south. Mariupol is under siege. The Azovstal steel plant becomes a symbol of Ukrainian resistance. The war is entering its second phase: the war of attrition.",
			Choices: []Choice{
				{ID: "azovstal", Label: "The siege of Mariupol — Azovstal", Next: "a9_bakhmut", XP: 200},
			},
		},
		"a9_bakhmut": {
			ID: "a9_bakhmut", Act: "ACT IX: THE DRONE AGE — UKRAINE TO 2026", Title: "Bakhmut — The Meat Grinder",
			Briefing: "2023. Bakhmut. A small city in the Donbas that becomes the Verdun of the 21st century. The Wagner Group — Russian mercenaries — lead the assault. The battle becomes a meat grinder. Thousands die for every block taken. The city is destroyed, reduced to rubble. The drone war intensifies. FPV drones hunt individual soldiers. Artillery is directed by commercial quadcopters. The 'Drone War' is no longer a future concept — it's the reality of Bakhmut. You fight in the industrial zone, where every building is a fortress and every street is a kill zone. The Ukrainians hold for months, bleeding the Russian offensive white. Bakhmut falls, but the Russian offensive has exhausted itself. The counteroffensive begins.",
			TimedMS: 9000, TimeoutNext: "a9_bakhmut_break", TimeoutKills: "wagner",
			EncounterPreset: "nightmare_gauntlet",
			PhaseDialogue: map[string]string{
				"sighting": "Bakhmut. A skeleton city. Every building is a fortress. The Wagner Group sends wave after wave of assault troops.",
				"alarm":    "FPV drones swarm overhead. A drone spots you. Mortars arrive in 30 seconds.",
				"combat":   "Fighting in the industrial zone. The munitions factory is a multi-level fortress. Hand to hand. Room to room.",
				"resolved": "The city falls. But the Russian offensive is broken. Ukraine prepares to counterattack.",
			},
			Choices: []Choice{
				{ID: "hold_bakhmut", Label: "Hold Bakhmut — bleed the Wagnerites", Next: "a9_counteroffensive", MinLevel: 8, XP: 900, Reputation: 3},
				{ID: "drone_operator", Label: "Drone operator — the new face of war", Next: "a9_counteroffensive", MinLevel: 7, XP: 700, Reputation: 2},
			},
		},
		"a9_bakhmut_break": {
			ID: "a9_bakhmut_break", Act: "ACT IX: THE DRONE AGE — UKRAINE TO 2026", Title: "Wagner",
			Briefing: "You fall in the industrial zone. A Wagner fighter, a former convict, tries to finish you with a shovel. Your comrade shoots him first. You owe your life to a man you barely know. That's Bakhmut: strangers saving strangers in a war that neither started. The city is lost. But the Ukrainian army lives to fight another day.",
			Choices: []Choice{
				{ID: "counter_attack", Label: "The counteroffensive — take back the land", Next: "a9_counteroffensive", XP: 200},
			},
		},
		"a9_counteroffensive": {
			ID: "a9_counteroffensive", Act: "ACT IX: THE DRONE AGE — UKRAINE TO 2026", Title: "The Counteroffensive — 2023-2024",
			Briefing: "Summer 2023. Ukraine launches its counteroffensive. Western equipment — Leopard 2 tanks, Bradley IFVs, HIMARS rockets — finally arrives. The doctrine is new: combined arms, but adapted for the drone age. Every movement is observed by Russian drones. Every formation is targeted by artillery. The advance is slow, methodical, costly. HIMARS changes the equation — Russian supply depots, command posts, and troop concentrations are destroyed with precision from 50 miles away. The Russian line bends but doesn't break. By 2024, the war settles into a new phase: positional warfare with high-tech weapons. Drones are everywhere. The soldier in the trench is both more connected and more vulnerable than ever before in history.",
			EncounterPreset: "armored_convoy",
			PhaseDialogue: map[string]string{
				"sighting": "A Leopard 2 advances through a minefield. A Russian drone watches from above. The crew knows they're seen.",
				"alarm":    "The Leopard is hit by a Lancet drone. The crew bails out. Another vehicle takes its place.",
				"combat":   "Bradley IFVs engage Russian positions. The combination of Western training and equipment is effective. But every step of the advance is contested by drones.",
				"resolved": "The line moves forward, meter by meter. The Russians fall back to prepared positions. The war of drones and artillery continues.",
			},
			Choices: []Choice{
				{ID: "combined_arms", Label: "Combined arms — Leopards, Bradleys, and drones", Next: "a9_2025_war", MinLevel: 8, XP: 900, Reputation: 2},
				{ID: "himmars", Label: "HIMARS operator — precision from distance", Next: "a9_2025_war", MinLevel: 7, XP: 800, Reputation: 3},
			},
		},
		"a9_2025_war": {
			ID: "a9_2025_war", Act: "ACT IX: THE DRONE AGE — UKRAINE TO 2026", Title: "2025 — The Autonomous Battlefield",
			Briefing: "2025. The war enters its fourth year. Both sides have adapted. The Russians mass-produce Lancet loitering munitions. The Ukrainians field AI-guided drone swarms that can locate and engage targets without human intervention. Electronic warfare is everywhere — drones are jammed, GPS is spoofed, communications are intercepted. The front line is a 1,000-kilometer laboratory of future warfare. Autonomous systems make targeting decisions in milliseconds. Human soldiers are becoming supervisors of AI-driven combat systems. The ethical lines blur as machines decide who lives and who dies. You're part of an experimental 'Drone Corps' unit — operating a swarm of 20 autonomous drones that can clear a building or destroy a tank column without a single human in the loop. The future has arrived. And it's terrifying.",
			TimedMS: 8000, TimeoutNext: "a9_2025_break", TimeoutKills: "drone_tech",
			EncounterPreset: "boss_arena",
			PhaseDialogue: map[string]string{
				"sighting": "A swarm of 20 autonomous drones launches from a shipping container. They spread into a search pattern, communicating with each other.",
				"alarm":    "The swarm finds a Russian mortar position. The AI prioritizes the target. The drones attack simultaneously.",
				"combat":   "The swarm operates without human input. Jamming doesn't work — they have onboard navigation. GPS spoofing fails — they use terrain recognition.",
				"resolved": "The target is destroyed. The swarm returns. The operator reviews the footage. The future of war has arrived.",
			},
			Choices: []Choice{
				{ID: "drone_swarm", Label: "Command a drone swarm — the future of war", Next: "a9_2026_synthetic", MinLevel: 9, XP: 1000, Reputation: 3},
				{ID: "anti_drone", Label: "Anti-drone warfare — defend against the swarm", Next: "a9_2026_synthetic", MinLevel: 8, XP: 800, Reputation: 2},
			},
		},
		"a9_2025_break": {
			ID: "a9_2025_break", Act: "ACT IX: THE DRONE AGE — UKRAINE TO 2026", Title: "The Swarm",
			Briefing: "The swarm finds you. Not enemy drones — your own. A targeting glitch. The AI can't distinguish friend from foe. You run for cover as your own autonomous weapons hunt you. The experience is the stuff of nightmares: being killed by a machine you yourself commanded. The swarm is recalled just in time. The glitch is patched. But the question haunts you: what happens when the glitch isn't patched in time?",
			Choices: []Choice{
				{ID: "continue_2026", Label: "The war continues — 2026 and beyond", Next: "a9_2026_synthetic", XP: 200},
			},
		},
		"a9_2026_synthetic": {
			ID: "a9_2026_synthetic", Act: "ACT IX: THE DRONE AGE — UKRAINE TO 2026", Title: "2026 — The Year of Living Autonomously",
			Briefing: "2026. The war grinds on. Both sides have developed autonomous systems that can operate independently for weeks. The skies are filled with observation drones, attack drones, and counter-drones. The first fully autonomous air-to-air combat occurs — a Ukrainian drone downs a Russian drone without human input. The era of manned aviation is ending. The Russian military has lost 50% of its pre-war tank fleet. Ukraine has lost 30% of its population. The war has no end in sight. The Donbas is a wasteland. Cities are ruins. Millions are refugees. And the entire world has learned the lesson: the age of human-centric warfare is over. Autonomous systems are now the decisive factor. The nation that masters drone swarms, AI targeting, and electronic warfare will dominate the 21st century battlefield.",
			Ending: "survival",
			Choices: []Choice{
				{ID: "final_future", Label: "The Final Frontier — Synthetic Warfare 2030+", Next: "a10_first_light", XP: 500},
			},
		},
		"a9_end_drone": {
			ID: "a9_end_drone", Act: "ACT IX: THE DRONE AGE — UKRAINE TO 2026", Title: "THE SYNTHETIC BATTLEFIELD — ACT IX END",
			Briefing: "The war has transformed warfare itself. Drones are now standard infantry equipment. AI targets faster than humans. Electronic warfare is as important as artillery. The boundaries between human and machine, between combatant and civilian, between war and peace, have blurred. The next war will not be fought by soldiers alone — it will be fought by algorithms, swarms, and autonomous systems operating at machine speed. The human role is shifting from fighter to supervisor. From warrior to ethical guardian. And some fear that humanity will not be ready for the responsibility.",
			Ending: "survival",
			Choices: []Choice{}, // Label only — not a real node
		},
	}

	// ─── Merge All Historical Acts into Global Nodes Map ────────────
	allActs := []map[string]Node{
		act1History, act2History, act3History, act4History,
		act5History, act6History, act7History, act8History, act9History,
	}
	for _, act := range allActs {
		for id, node := range act {
			if _, exists := Nodes[id]; exists {
				panic("duplicate campaign node ID: " + id)
			}
			Nodes[id] = node
		}
	}
}
