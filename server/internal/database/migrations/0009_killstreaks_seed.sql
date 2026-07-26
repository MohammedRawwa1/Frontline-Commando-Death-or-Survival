-- Seed killstreak/scorestreak definitions.
-- Score thresholds: UAV=500, Airstrike=1000, Chopper=2000, Nuke=5000
-- Killstreaks can be deployed once per cooldown period during a PvP match.

INSERT INTO killstreak_defs (id, name, type, score_required, cooldown_sec, duration_sec, description, min_level) VALUES
('ks_uav', 'UAV Recon', 'intel', 500, 30, 15, 'Deploy an aerial drone. Reveals all enemy positions on the minimap for 15 seconds.', 1),
('ks_airstrike', 'Precision Airstrike', 'offensive', 1000, 60, 10, 'Call in a precision bombing run. Deals heavy damage to a targeted area.', 10),
('ks_chopper', 'Chopper Support', 'offensive', 2000, 90, 30, 'Deploy an attack helicopter that automatically engages enemies for 30 seconds.', 20),
('ks_nuke', 'Tactical Nuke', 'special', 5000, 300, 0, 'Devastating tactical strike. Instantly eliminates all enemies and ends the match.', 40)
ON CONFLICT (id) DO NOTHING;
