# FRONTLINE COMMANDO: DEATH OR SURVIVAL
# — COMPLETE SYSTEMS ARCHITECTURE & INDUSTRY RESEARCH —

**Version:** 3.0 — MW3 INTEGRATION EDITION  
**Stack:** Go 1.23 + PostgreSQL + Redis + WebSocket + HTML5 Canvas  
**Type:** Mobile-First Top-Down Shooter (PvP, PvE, Campaign)  
**Genre:** Military Tactical Shooter with RPG Progression  
**Analysed Reference:** Call of Duty: Modern Warfare 3 (Infinity Ward, 2011)

---

## TABLE OF CONTENTS

1. [INDUSTRY RESEARCH](#1-industry-research)
2. [CALL OF DUTY MW3 — FULL FEATURE DECOMPILATION](#2-call-of-duty-mw3--full-feature-decompilation)
3. [GAP ANALYSIS — MW3 vs FRONTLINE COMMANDO](#3-gap-analysis--mw3-vs-frontline-commando)
4. [ARCHITECTURE OVERVIEW](#4-architecture-overview)
5. [GAME ENGINES & SYSTEMS (BUILT)](#5-game-engines--systems-built)
6. [MONETIZATION & ECONOMY (BUILT)](#6-monetization--economy-built)
7. [PROGRESSION SYSTEMS (BUILT)](#7-progression-systems-built)
8. [NETWORK & REAL-TIME (BUILT)](#8-network--real-time-built)
9. [MW3 FEATURES TO INTEGRATE — ROADMAP](#9-mw3-features-to-integrate--roadmap)
10. [SECURITY & ANTI-CHEAT](#10-security--anti-cheat)
11. [FINAL CHECKLIST](#11-final-checklist)

---

## 1. INDUSTRY RESEARCH

### 1.1 The War Game Giants — Revenue Fingerprints

#### Activision / Call of Duty Mobile ($1B+/year)

**Core Loop:**
- 3-act mission structure with named campaigns
- Prestige system (10 levels, each resetting rank)
- Gunsmith (5 attachment slots with hidden stats)
- Battle Pass (free + premium tracks)
- Seasonal events (2-month cadence)
- Scorestreaks (UAV, Care Package, Predator Missile, Chopper Gunner, Nuke)
- Camos grind (100+ headshots per weapon = Gold, Diamond, Damascus, Dark Matter)

**Money Extraction:**
- **Battle Pass** ($9.99/season) — FOMO-driven (missed items gone "forever")
- **Crate/Lucky Draw** — $100+ for legendary weapon (0.08% base odds)
- **Seasonal Bundles** — $19.99 for limited skins
- **Bundles** — Direct purchase at premium prices
- **CP (COD Points)** — Premium currency that obfuscates real cost

**Psychological Levers:**
- Daily missions 💀 3 per day, reset at specific hour (FOMO)
- Weekly missions 💀 7 per week, bigger rewards
- Season pass with 100+ tiers
- Ranked seasons with exclusive rewards
- Event-only items (cannot be obtained later)
- Proximity-based matchmaking notification when friends play

#### Garena Free Fire ($1.5B+/year, dominant in emerging markets)

**Core Loop:**
- Battle Royale (50 players, 10 minutes)
- Ranked mode
- Clash Squad (4v4)
- Character abilities (mobile hero shooter hybrid)
- Guild system with wars
- Pet system

**Money Extraction:**
- **Elite Pass** ($4.99) — cheap entry point for emerging markets
- **Lucky Spin** — $0.50 per spin (low barrier to entry)
- **Character vouchers** — Direct character unlock
- **Weapon Royale** — Slot machine mechanics
- **Weekly subscription** ($2.99/week for daily bonuses)

**Why It Works:**
- Lower device requirements (runs on $100 phones)
- Shorter match time (10 min vs 30 min PUBG)
- Character abilities create variety without new maps
- Aggressive local event marketing in SE Asia, India, LATAM

#### PUBG Mobile ($2B+/year)

**Core Loop:**
- Battle Royale (100 players)
- Payload mode, Arena mode, Zombie mode
- Weapon mastery + attachments
- Vehicle system
- Crate opening animations (lengthy, building anticipation)

**Money Extraction:**
- **Royale Pass** ($9.99)
- **Crates/Mystery Boxes** — 0.6% legendary odds
- **Material bundles** — Upgrade weapon skins
- **Cheer Park** — Social hub with emotes
- **Subscription** — Prime/Prime Plus

#### Genshin Impact ($4B+/year — not a shooter but system design gold)

**Applicable Systems:**
- **Pity system** — Guaranteed 5-star after 90 pulls (hard pity), 75 pulls soft pity
- **50/50 system** — 50% chance to get featured character, lose = guaranteed next
- **Daily commissions** — 4 per day, predictable reward structure
- **Resin system** — Staged energy cap (artificial scarcity)
- **Battle Pass** — 50 tiers, BP-only weapons
- **Welkin Moon** — $4.99/month subscription (30 days of daily premium currency)
- **Genesis Crystal** — Direct purchase (top-up bonus resets annually)

#### Gameloft (Modern Combat Series)

**Core Loop:**
- Linear campaign with checkpoints
- Multiplayer (classic FPS modes)
- Weapon unlock trees
- Character classes with abilities

**What They Did Right:**
- Console-quality graphics on mobile (2011-2015 era)
- Smooth controls optimized for touch
- Story mode as primary draw

**What They Got Wrong:**
- No seasonal content model
- Minimal live operations
- No social/guild features
- Paid apps in free-to-play era

#### Glu Mobile (Contract Killer, Deer Hunter)

**Core Loop:**
- Sniper missions with time limits
- Weapon upgrades (damage, mag, scope, stock)
- Headshot bonus system
- Contract missions

**Money Extraction:**
- Energy system (5 energy, 4 min recharge per unit)
- Premium weapon contracts
- Gold (premium) + Cash (soft) dual currency
- Time-skip mechanics

#### Krafton / Battlegrounds Mobile India

**What They Do:**
- Regionalized PUBG Mobile (India-specific)
- Data localization (servers in India)
- 3-hour gameplay restrictions for minors
- Parental controls built in
- Collaboration events (BTS, Spider-Man, etc.)

### 1.2 Engagement Loop Design Patterns

**The Morning Routine (retention pattern):**
```
Login → Collect daily rewards → Complete 3 daily missions
→ Spend energy/resin → Check shop refresh → PvP match → Logout
```
Total: 10-15 minutes. Enough to build habit, not enough to burn out.

**The Evening Session (engagement pattern):**
```
Open app → Check battle pass progress → Play 3-5 matches
→ Open earned crates → Equip new items → Check clan → Logout
```
Total: 30-45 minutes. Core gameplay loop.

**The Weekend Grind (monetization pattern):**
```
Play 2+ hours → Hit rank ceiling → Want progression shortcut
→ Buy battle pass tiers → Buy crate keys → Grind event missions
```

### 1.3 Monetization Best Practices

| Pattern | Conversion | Example | Implementation in This Game |
|---------|-----------|---------|---------------------------|
| Battle Pass | 15-25% of MAU | $9.99/season | `battle_pass.go` — free + premium tracks |
| Daily Bundle | 5-10% of DAU | $0.99/day | Shop items with daily refresh |
| Crate/Lootbox | 3-8% of DAU | $1-$5 per open | `crates.go` — weighted odds + pity |
| Subscription | 2-5% of MAU | $4.99/month | Planned: credits subscription |
| Direct Purchase | 1-3% of MAU | $19.99 | `economy.go` — shop buying |
| Skin/Cosmetic | 10-15% of MAU | $5-$50 | Planned via attachment skins |
| Rank Reset | All competitive | Free | `prestige.go` — 10 prestige levels |
| XP Boosts | 3-8% of players | $1.99/24h | Planned: double XP tokens |

**Key Principle:** Never sell power directly. Sell *time compression* (XP boosts, instant unlock) and *prestige* (skins, camos, titles). Pay-to-win kills games. Pay-to-progress-faster is tolerated.

---

## 2. CALL OF DUTY MW3 — FULL FEATURE DECOMPILATION

> **Source:** `D:\R.G. Mechanics\Call of Duty - Modern Warfare 3` — Actual installation analysis

### 2.1 EXECUTABLE & ENGINE

| Component | MW3 File | Notes |
|-----------|---------|-------|
| Game Executable | `iw5sp.exe` | IW5 engine (Infinity Ward 5.0) |
| Steam DRM | `steam_api.dll`, `SteamAPIUpdater.dll`, `steamclient.dll` | Valve anti-piracy |
| Video Codec | `binkw32.dll` | Bink Video playback (`.bik` files) |
| Audio Middleware | `mss32.dll`, `miles/*.flt`, `miles/*.asi` | Miles Sound System (RAD Game Tools) |
| Engine Libs | `tier0_s.dll`, `vstdlib_s.dll` | Source engine tier libraries |
| Auth Cert | `dw-dev-ca.crt` | Development certificate |

### 2.2 FILE SYSTEM & ASSET PIPELINE

| System | MW3 Format | Our Equivalent | Gap |
|--------|-----------|---------------|-----|
| **Level Data** | `.ff` (FastFile) — `zone/english/*.ff` | `encounter.go` presets | ❌ No binary level format |
| **Textures** | `.iwi` (IW Image) — thousands of files | Canvas 2D draw calls | ❌ No texture pipeline |
| **Audio** | Miles Sound System — .flt filters, .asi plugins | `audio.js` — Web Audio API | ⚠️ Basic Web Audio only |
| **Video** | `.bik` (Bink Video) — 30+ cutscenes | None | ❌ No cutscene system |
| **Sound** | Directory-per-type: `weapons/`, `footsteps/`, `voiceovers/`, `music/`, `explosions/`, `ambient/`, `battlechatter/`, `vehicles/`, `doors/`, `glass/`, `foley/`, `items/`, `user_interface/` | `audio.js` procedural | ❌ No asset-backed audio |
| **Player Config** | `.cfg`, `.dsr` (custom game defaults) | None | ❌ No config system |
| **Player Stats** | `.stat` files (per-player binaries) | PostgreSQL tables | ✅ DB-backed |
| **Save Data** | `save/` directory, `settings_*.zip.iw5` | PostgreSQL | ✅ DB-backed |

### 2.3 MW3 MAPS & LEVELS

#### Single-Player Campaign (14 missions)
```
berlin.ff, dubai.ff, hamburg.ff, london.ff, ny_harbor.ff,
paris_a.ff, paris_b.ff, prague.ff, sierra.ff, paris.ff,
castle.ff, nyc.ff, paris.ff, berlin.ff
```
**Our equivalent:** 169 nodes across 10 acts ✅ (More content, but 2D only)

#### Multiplayer Maps (16+ maps)
```
mp_bootleg.ff, mp_dome.ff, mp_fallen.ff, mp_hardhat.ff,
mp_interchange.ff, mp_ lockdown.ff, mp_metro.ff, mp_mog.ff,
mp_outpost.ff, mp_paris.ff, mp_plaza2.ff, mp_radar.ff,
mp_seatown.ff, mp_underground.ff, mp_village.ff
```
**Our equivalent:** Single 1000x1000 map ❌ We need multiple maps

#### Special Ops (20+ missions)
```
so_*.ff — Co-op specific missions
common_specialops.ff — Shared assets
```
**Our equivalent:** `survival.go` ⚠️ Basic wave mode only

#### Custom Game Modes
```
CTF_default.dsr — Capture The Flag (custom ruleset)
DOM_default.dsr — Domination (flag capture points)
FFA_default.dsr — Free For All
```
**Our equivalent:** PvP sessions only ❌ No custom game modes

### 2.4 MW3 CONFIG SYSTEM — ALL CVARS CATEGORIZED

> Extracted from `players2/config.cfg` — 140+ console variables

#### Controls & Input
```ini
bind TAB "+scores"              # Scoreboard
bind SPACE "+gostand"           # Stand up from prone/crouch
bind 1 "weapnext"               # Next weapon
bind C "togglecrouch"           # Toggle crouch
bind CTRL "toggleprone"         # Toggle prone
bind SHIFT "+breath_sprint"     # Hold breath / sprint
bind E "+melee_zoom"            # Melee attack / zoom toggle
bind F "+activate"              # Use/Interact
bind G "+frag"                  # Throw frag grenade
bind Q "+smoke"                 # Throw smoke grenade
bind R "+reload"                # Reload weapon
bind N "+actionslot 1"          # Action slot 1 (equipment)
bind 3 "+actionslot 3"          # Action slot 3
bind 4 "+actionslot 4"          # Action slot 4
bind 5 "+actionslot 2"          # Action slot 2
bind MOUSE1 "+attack"           # Fire weapon
bind MOUSE2 "+toggleads_throw"  # ADS / throw equipment
bind MOUSE3 "+frag"             # Middle mouse = grenade
bind F5 "skip"                  # Skip cutscene
seta cl_freelook "1"            # Free look (look around without turning)
seta cl_mouseAccel "0"          # Mouse acceleration
seta in_mouse "1"               # Raw mouse input
seta sensitivity "5"            # Mouse sensitivity
seta m_pitch "0.022"            # Mouse vertical sensitivity
seta m_yaw "0.022"              # Mouse horizontal sensitivity
seta m_forward "0.25"           # Mouse forward movement
seta m_side "0.25"              # Mouse strafe movement
seta m_vehMouseSteerSensitivity "2"  # Vehicle steering sensitivity
seta ui_mousePitch "0"          # Inverted mouse in UI
```

**Our equivalent:** WASD + click-to-move in `input.js` ⚠️ Basic, missing:
- ❌ ADS toggle/hold differentiation
- ❌ Prone stance
- ❌ Breath-hold for sniping
- ❌ Action slots (3-4 equipment slots)
- ❌ Vehicle controls
- ❌ Freelook
- ❌ Melee button
- ❌ Mouse sensitivity settings
- ❌ Controller support

#### HUD & UI
```ini
seta cg_blood "1"                   # Blood effects enabled
seta cg_bloodLimit "0"              # Blood persistence limit
seta cg_bloodLimitMsec "330"        # Blood fade time
seta cg_brass "1"                   # Shell casings
seta cg_drawFPS "Off"               # FPS counter
seta cg_drawMantleHint "1"          # Mantle/climb hint
seta cg_drawTurretCrosshair "1"     # Turret crosshair
seta cg_hudDamageIconHeight "64"    # Damage direction indicator size
seta cg_hudDamageIconInScope "0"    # Show damage indicator while scoped
seta cg_hudDamageIconOffset "128"   # Damage indicator distance from center
seta cg_hudDamageIconTime "6000"    # Damage indicator visible time
seta cg_hudDamageIconWidth "128"    # Damage indicator width
seta cg_hudGrenadeIconEnabledFlash "0"  # Flashbang icon
seta cg_hudGrenadeIconInScope "1"   # Show grenade indicator scoped
seta cg_hudGrenadeIconMaxHeight "104"   # Max height for grenade indicator
seta cg_hudGrenadeIconMaxRangeFlash "500"  # Flashbang detection range
seta cg_hudGrenadeIconMaxRangeFrag "256"   # Frag detection range
seta cg_hudStanceHintPrints "0"     # Stance change HUD message
seta cg_laserlight "1"              # Laser sight visible
seta cg_sprintMeterDisabledColor "0.8 0.1 0.1 0.2"  # Empty sprint color
seta cg_sprintMeterFullColor "0.8 0.8 0.8 0.8"      # Full sprint color
seta cg_waterSheeting_distortionScaleFactor "0.021961 1 0 0"
seta cg_waterSheeting_magnitude "0.0655388"
seta cg_waterSheeting_radius "4.44051"
seta compassSize "1"                # Minimap compass size
seta hud_deathQuoteFadeTime "1000"  # Death quote fade time
seta hud_fade_healthbar "2"         # Health bar fade time
seta hud_fade_sprint "1.7"          # Sprint meter fade time
seta hud_health_pulserate_critical "0.5"  # Critical health pulse speed
seta hud_health_pulserate_injured "1"     # Injured health pulse speed
seta hud_health_startpulse_critical "0.33" # Critical health start threshold
seta hud_health_startpulse_injured "1"     # Injured health start threshold
seta hud_letterBoxFadeTime "1000"   # Letterbox fade time (cutscenes)
seta laserLight "1"                 # Laser light enabled
seta laserLightWithoutNightvision "0" # Laser without NV
```

**Our equivalent:** Basic HUD in `hud.js` ✅ Partial. Missing:
- ❌ Damage direction indicator (arc pointing to attacker)
- ❌ Grenade proximity indicator (icons show nearby frags/flashbangs)
- ❌ Stance indicator (standing/crouching/prone)
- ❌ Sprint meter with color gradient
- ❌ Compass at top of screen
- ❌ Shell casing ejection effects
- ❌ Blood effects on hit
- ❌ Water sheeting on camera
- ❌ Laser sight visual
- ❌ Health pulsing at critical/injured thresholds
- ❌ Death quotes (loading screen tips on death)
- ❌ Letterbox fade during cutscenes

#### Console/Message System
```ini
seta con_gameMsgWindow0LineCount "6"      # Kill feed lines
seta con_gameMsgWindow0MsgTime "5"         # Kill feed display time
seta con_gameMsgWindow0Filter "gamenotify obituary"  # Kill feed filter
seta con_gameMsgWindow1Filter "boldgame"   # Bold game messages (objectives)
seta con_gameMsgWindow2Filter "subtitle"   # Subtitle window
seta con_gameMsgWindow3Filter ""           # Debug/info window
seta con_typewriterPrintSpeed "50"         # Subtitle typewriter speed
seta con_typewriterDecayDuration "700"     # Subtitle fade duration
seta con_typewriterDecayStartTime "6000"   # Subtitle hold time
seta con_typewriterColorGlowCheckpoint "0.6 0.5 0.6 1"  # Checkpoint color
seta con_typewriterColorGlowCompleted "0 0.3 0.8 1"     # Completed objective
seta con_typewriterColorGlowFailed "0.8 0 0 1"          # Failed objective
seta con_typewriterColorGlowUpdated "0 0.6 0.18 1"      # Updated objective
```

**Our equivalent:** Basic kill feed ✅ Partial. Missing:
- ❌ Color-coded objective messages
- ❌ Typewriter subtitle system
- ❌ Multiple message channels (killfeed, objectives, subtitles, debug)
- ❌ Objective complete/fail/update notifications

#### Physics & Effects
```ini
seta fx_marks "1"                       # Bullet holes / decals
seta fx_marks_ents "1"                  # Decals on entities
seta fx_marks_smodels "1"               # Decals on static models
seta glass_angular_vel "5 35"           # Glass shard angular velocity
seta glass_edge_angle "5 10"            # Glass fracture edge angle
seta glass_fall_delay "0.2 0.9"         # Glass shard fall delay
seta glass_fall_gravity "800"           # Glass fall gravity
seta glass_fall_ratio "1.5 3"           # Glass fall spread ratio
seta glass_fringe_maxcoverage "0.2"     # Glass fringe coverage
seta glass_fringe_maxsize "150"         # Glass fringe max size
seta glass_fx_chance "0.25"             # Glass particle effect chance
seta glass_hinge_friction "50"          # Glass hinge friction
seta glass_linear_vel "200 400"         # Glass shard linear velocity
seta glass_max_pieces_per_frame "100"   # Max glass pieces per frame
seta glass_max_shatter_fx_per_frame "6" # Max glass effects per frame
seta glass_physics_chance "0.15"        # Glass physics chance
seta glass_physics_maxdist "512"        # Glass physics max distance
seta glass_shard_maxsize "300"          # Glass shard max size
seta glass_shattered_scale "48"         # Glass shattered texture scale
seta glass_trace_interval "100"         # Glass trace interval
seta ragdoll_enable "1"                 # Ragdoll physics enabled
seta ragdoll_max_simulating "16"        # Max simultaneous ragdolls
seta g_deathDelay "3000"                # Death delay (ms before respawn)
seta r_distortion "1"                   # Screen distortion effects
seta r_dof_enable "1"                   # Depth of field
seta r_glow_allowed "1"                 # Bloom/glow
seta r_ssao "2_High"                    # Screen-space ambient occlusion
seta r_aaMaxQuality "0"                 # Anti-aliasing max quality
seta r_aaSamples "4"                    # MSAA samples
seta sm_enable "1"                      # Shadow mapping
seta sm_maxLights "4"                   # Max shadow-casting lights
seta r_drawSun "1"                      # Sun rendering
seta r_drawWater "1"                    # Water rendering
seta r_zFeather "1"                     # Soft particle edges
```

**Our equivalent:** `particles.js`, `destruction.js`, `effects.js` ✅ Basic. Missing:
- ❌ Glass shatter physics (15+ tuning parameters)
- ❌ Ragdoll physics
- ❌ Screen distortion
- ❌ Depth of field
- ❌ Screen-space ambient occlusion
- ❌ Shadow mapping
- ❌ Water rendering
- ❌ Sun/lighting system
- ❌ Bullet hole decals
- ❌ MSAA anti-aliasing

#### Audio
```ini
seta snd_khz "44"                       # Audio sample rate (44kHz)
seta snd_volume "0.8"                   # Master volume
seta snd_cinematicVolumeScale "0.5"     # Cinematic volume reduction
seta snd_enableEq "1"                   # Audio EQ enabled
seta snd_outputConfiguration "Windows default"  # Audio output device
seta snd_touchStreamFilesOnLoad "0"     # Stream audio on load
```

**Our equivalent:** `audio.js` with Web Audio API ⚠️ Basic. Missing:
- ❌ Miles Sound System integration
- ❌ Per-sound-type volume control (SFX, Music, Voice, UI)
- ❌ Audio equalizer
- ❌ 3D positional audio
- ❌ Cinematic ducking (reduce other sounds during cutscenes)
- ❌ Streaming audio from disk
- ❌ Environmental reverb (ambient emitters)

#### Network
```ini
seta cl_maxpackets "1000"               # Max packets per second
seta cl_packetdup "0"                   # Packet duplication for reliability
seta net_noipx "0"                      # No IPX protocol
seta net_noudp "0"                      # UDP networking
seta net_socksEnabled "0"               # SOCKS proxy
seta net_socksPort "1080"
seta net_socksServer ""
```

**Our equivalent:** WebSocket + REST ✅ Missing:
- ❌ UDP-based game protocol (faster than WebSocket)
- ❌ Packet duplication (reliability)
- ❌ Bandwidth limiting options
- ❌ Proxy support

#### Gameplay
```ini
seta ai_badPathSpam "0"                 # AI pathfinding debug
seta ai_corpseCount "16"                # Max corpses in world
seta ai_ShowCanshootChecks "0"          # AI line-of-sight debug
seta cg_cursorHints "3"                 # Cursor hint style
seta cg_headIconMinScreenRadius "0.02"  # Head icon min size
seta cg_hintFadeTime "100"              # Context hint fade speed
seta cg_invalidCmdHintBlinkInterval "600"    # Error blink rate
seta cg_invalidCmdHintDuration "1800"   # Error display duration
seta cg_subtitleMinTime "3"             # Min subtitle display time
seta cg_viewZSmoothingMax "16"          # Camera Z smoothing
seta cg_viewZSmoothingMin "1"
seta cg_viewZSmoothingTime "0.1"
seta cg_weaponCycleDelay "0"            # Weapon switch delay
seta disable_tank_shock_minspec "0"     # Tank shockwave on low spec
seta dynEnt_active "1"                  # Dynamic entities
seta invasion_minspec "0"               # Invasion mode min spec
seta min_spec_ai "0"                    # Minimum AI spec level
```

**Our equivalent:** Various ✅/⚠️/❌

### 2.5 MW3 SOUND ARCHITECTURE — FULL DECOMPILATION

From `main/sound/` directory analysis:

```
sound/
├── amb_elements/        # Environmental audio elements (drips, creaks, wind)
├── amb_emitters/        # Positioned ambient sound sources (generators, HVAC)
├── amb_walla/           # Background walla (distant battle, city hum)
├── ambient/             # General ambient atmosphere
├── animal/              # Animal sounds (dogs, birds)
├── battlechatter/       # NPC combat callouts ("Contact!", "Reloading!", "Grenade!")
├── doors/               # Door open/close/lock sounds
├── Explosions/          # All explosive audio (grenades, RPGs, airstrikes)
├── fire/                # Fire sounds (flammable environments)
├── foley/               # Player movement sounds (clothing rustle, gear clink)
├── Footsteps/           # Footstep sounds per surface type (concrete, grass, metal, wood)
├── glass/               # Glass break sounds
├── items/               # Item pickup/drop sounds
├── level/               # Level-specific audio (reverb zones, ambiences)
├── misc/                # Miscellaneous
├── music/               # Background music tracks
├── raven/               # Raven Software contributions
├── shg/                 # Sledgehammer Games contributions
├── user_interface/      # Menu sounds, button clicks, notifications
├── vehicles/            # Engine, horn, tread, tire sounds
├── voiceovers/          # Character dialogue lines
├── walla/               # Crowd/group ambiance
└── weapons/             # Per-weapon fire, reload, inspect sounds
```

**Our equivalent:** `audio.js` with procedurally generated sounds using Web Audio API oscillators ❌ Missing:
- ❌ No per-weapon audio samples (all weapons sound same)
- ❌ No footstep surface detection
- ❌ No NPC battle chatter
- ❌ No voiceover system
- ❌ No ambient emitters (positioned world sounds)
- ❌ No vehicle engine sounds
- ❌ No music system (no background tracks)
- ❌ No reverb zones
- ❌ No foley sounds
- ❌ No UI sound variety

### 2.6 MW3 VIDEO & CUTSCENE SYSTEM

From `main/video/` directory:

```
video/
├── startup.bik                    # Boot/logo animation
├── opening.bik                    # Opening cinematic
├── india_flashback_1_1.bik       # Flashback sequences
├── india_flashback_2_1.bik
├── india_flashback_3_1.bik
├── india_flashback_4_1.bik
├── india_flashback_5_1.bik
├── castle_load.bik                # Level loading screens
├── hamburg_load.bik
├── london_load.bik
├── sp_paris_a_load.bik
├── sp_warlord_load.bik
├── castle_securitycam.bik         # In-game security camera footage
├── dubai_pip01.bik                # Picture-in-picture (UAV feed, helmet cam)
├── uav_fadeIn.bik                 # UAV transition animation
├── ugv_startup.bik                # UGV robot startup sequence
├── black.bik                      # Black screen (transitions)
├── default.bik                    # Default/fallback
```

**Our equivalent:** ❌ No video/cutscene system at all
- No loading screens
- No cinematic transitions
- No picture-in-picture (UAV, killcam)
- No flashback sequences
- No intro/outro sequences

### 2.7 MW3 TEXTURE/IMAGE SYSTEM

From `main/images/` — thousands of `.iwi` files:

**Texture Types:**
| Suffix | Meaning | Example |
|--------|---------|---------|
| `_spc` | Specular map | `car_military_spc.iwi` |
| `_nrm` | Normal map | `concrete_wall_nrm.iwi` |
| `_d` | Diffuse/albedo | `metal_plate_d.iwi` |
| `_col` | Color map | `wood_floor_col.iwi` |
| (none) | Default/base | `brick_wall.iwi` |

**Categories Found:**
- Architecture: brick, cement, stone, wall, siding, window
- Terrain: dirt, mud, rock, gravel, grass, thatch
- Props: furniture, tires, batteries, drums, vents, ducts, pipes, signs
- Character: militia, airborne, skin, clothing, gear, gas mask
- Vehicles: car, military, landing gear
- Decals: graffiti, posters, bullet holes
- UI: compass, crosshair, icons
- Sky: skybox textures
- Water: water surface, caustics

**Our equivalent:** ❌ No texture system — everything is Canvas 2D primitives

---

## 3. GAP ANALYSIS — MW3 vs FRONTLINE COMMANDO

### 3.1 SYSTEMS WE HAVE (✅) vs MW3 STANDARD

| System | MW3 | Our Status | Notes |
|--------|-----|-----------|-------|
| Campaign/Story | 14 missions | ✅ 169 nodes, 10 acts | We have MORE content |
| Weapon System | 40+ weapons | ✅ 30+ weapon presets | Good coverage |
| Attachment/Gunsmith | 2 slots (MW3 2011) | ✅ 6 slots | We have more depth |
| Dual Currency | COD Points + Cash | ✅ war-cn + war-$$ | Well implemented |
| Crate/Lootbox | Yes | ✅ Weighted + pity | Genshin-style pity |
| Battle Pass | Yes | ✅ 100 tiers | Free + premium tracks |
| Prestige | 10 levels | ✅ 10 levels | Same as COD |
| Daily/Weekly Missions | Yes | ✅ Auto-assigned | Well implemented |
| Killstreaks | UAV→Nuke | ✅ 4 scorestreaks | Good |
| Ranked Seasons | Yes (earlier) | ✅ Bronze→Legend | 8 tiers, SR decay |
| Weapon Camos | Yes (hundreds) | ✅ 22 camos + shop | Room to grow to 100+ |
| Clan System | No (MW3 2011) | ✅ Clans + wars | Actually beyond MW3 |
| Service Record | Yes | ✅ War chronicle | Good |
| Exotic Weapons | No (MW3) | ✅ Perk system | Beyond MW3 standard |
| Bot AI | Yes | ✅ 4 tiers | Good |
| Encounter FSM | Yes | ✅ 5-phase FSM | Good |
| Anti-Cheat | Server auth | ✅ Server-authoritative | Good |

### 3.2 SYSTEMS WE PARTIALLY HAVE (⚠️) vs MW3 STANDARD

| System | MW3 | Our Status | What's Missing |
|--------|-----|-----------|----------------|
| HUD | Detailed compass, damage indicators, stance, sprint | ⚠️ Basic | Damage direction indicator, grenade proximity, stance indicator, compass, sprint meter colors, health pulsing, death quotes |
| Audio | Miles Sound System, 20+ sound categories | ⚠️ Basic Web Audio | Per-weapon sounds, footsteps, battle chatter, voiceovers, music system, ambient emitters, reverb zones, UI sounds, 3D positional audio |
| Controls | Full FPS: ADS, prone, breath, freelook, action slots | ⚠️ WASD + click | ADS toggle/hold, prone, breath-hold, freelook, action slots (3-4), melee button, controller support, vehicle controls, sensitivity settings |
| Multiplayer Maps | 16+ maps with .ff zones | ⚠️ Single 1000x1000 | Need 8+ maps with varied layouts |
| Special Ops | 20+ co-op missions | ⚠️ Basic survival | No co-op, no mission variety, no time trials |
| Physics | Ragdoll, glass shatter, water, distortion | ⚠️ Basic particles | Ragdoll fall, glass shatter (15 params), water sheets, screen distortion, decals |
| Video/Cutscenes | Bink .bik, loading screens, PIP, flashbacks | ⚠️ No video system | No cutscenes, no loading screens, no PIP |

### 3.3 SYSTEMS WE DON'T HAVE (❌) vs MW3 STANDARD

| System | MW3 | Priority | Effort | Notes |
|--------|-----|----------|--------|-------|
| **3D Rendering** | Full 3D with IW5 engine | HIGH | Extreme | Requires engine rewrite or Unity/Unreal |
| **Texture Pipeline** | IWI format, normal/spec maps | HIGH | Extreme | Need asset pipeline and artists |
| **Dedicated Servers** | Server browser, listen servers | HIGH | Large | Need headless server mode |
| **Controller Support** | Full gamepad support | HIGH | Medium | Gamepad API + aim assist |
| **Custom Games** | CTF, DOM, FFA with full rulesets | HIGH | Large | 3 game modes with config UI |
| **Split-Screen** | Local multiplayer | MEDIUM | Medium | 2+ player split view |
| **Theater/Killcam** | Match replay system | MEDIUM | Large | Record + playback match data |
| **Mod Support** | Mod tools (later COD titles) | MEDIUM | Extreme | Scripting API |
| **Emotes/Gestures** | Character animations | MEDIUM | Medium | Sprites + animations |
| **Calling Cards/Emblems** | Player customization | MEDIUM | Medium | Image upload + templates |
| **Spectator Mode** | Watch matches live | MEDIUM | Medium | WS stream with camera control |
| **Field Upgrades** | Tactical equipment | MEDIUM | Small | Deployables (ammo box, trophy) |
| **Weapon Inspect** | Animation viewing | LOW | Small | Keybind + animation loop |
| **Battle Chatter** | NPC callouts | LOW | Medium | Audio system + trigger logic |
| **Laser Sight Visual** | Visible laser line | LOW | Small | Canvas line rendering |
| **Water Rendering** | Water surfaces + sheeting | LOW | Medium | Canvas shader or overlay |
| **Map Editor** | Level creation tools | LOW | Extreme | Save/load custom maps |

---

## 4. ARCHITECTURE OVERVIEW

### 4.1 System Diagram

```
┌──────────────────────────────────────────────────────────────┐
│                         CLIENT                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────┐  │
│  │  Android App  │  │  Web Client  │  │  (iOS Future)    │  │
│  │  (Kotlin)     │  │  (HTML5)     │  │                  │  │
│  └──────┬───────┘  └──────┬───────┘  └──────────────────┘  │
│         │                  │                                │
│    REST/WS            REST/WS                               │
└─────────┼──────────────────┼────────────────────────────────┘
          │                  │
          ▼                  ▼
┌──────────────────────────────────────────────────────────────┐
│                      API GATEWAY                             │
│  ┌──────────────────────────────────────────────────────┐   │
│  │              http.ServeMux (Go 1.23)                  │   │
│  │  ┌──────┐ ┌──────┐ ┌──────┐ ┌──────┐ ┌──────────┐   │   │
│  │  │ Auth  │ │Game  │ │Story  │ │Shop  │ │WebSocket│   │   │
│  │  │       │ │Session│ │Campgn│ │Econ  │ │Hub      │   │   │
│  │  └──────┘ └──────┘ └──────┘ └──────┘ └──────────┘   │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │              GAME ENGINES (Go)                         │   │
│  │  ┌────┐ ┌────┐ ┌────┐ ┌────┐ ┌────┐ ┌────┐ ┌────┐  │   │
│  │  │Sess│ │Enc │ │Bot │ │Wpn │ │Atch│ │Clan│ │MM  │  │   │
│  │  │Mgr │ │FSM │ │AI  │ │Sys │ │Gun │ │Sys │ │    │  │   │
│  │  └────┘ └────┘ └────┘ └────┘ └────┘ └────┘ └────┘  │   │
│  │  ┌────┐ ┌────┐ ┌────┐ ┌────┐ ┌────┐ ┌────┐ ┌────┐  │   │
│  │  │Crat│ │Miss│ │Pres│ │Mast│ │BP  │ │Serv│ │Anti│  │   │
│  │  │Loot│ │ions│ │tige│ │ery  │ │Pass│ │Rec │ │Chat│  │   │
│  │  └────┘ └────┘ └────┘ └────┘ └────┘ └────┘ └────┘  │   │
│  └──────────────────────────────────────────────────────┘   │
└──────────┬────────────────────┬─────────────────────────────┘
           │                    │
           ▼                    ▼
┌─────────────────┐  ┌─────────────────┐
│   PostgreSQL     │  │     Redis        │
│   (Durable)      │  │  (In-memory)     │
│                  │  │                  │
│  • Players       │  │  • Rate Limits   │
│  • Inventory     │  │  • Matchmaking   │
│  • Story State   │  │  • Sessions      │
│  • Clan Data     │  │  • Locks         │
│  • Economy       │  │  • Leaderboard   │
│  • Progression   │  │  • 2FA Codes     │
└─────────────────┘  └─────────────────┘
```

### 4.2 File Structure

```
server/
  cmd/api/main.go           → Entrypoint (HTTP + WS)
  internal/
    auth/
      jwt.go                → JWT access tokens
      password.go           → bcrypt hashing/verification
      ratelimit.go          → Redis-backed rate limiter
      fuzz_test.go          → Fuzz tests for JWT
    config/
      config.go             → Env-based configuration
    database/
      database.go           → Connection pool + migration runner
      migrations/           → 24 SQL migrations (0001-0022)
    game/
      anticheat.go          → Server-authoritative XP validation
      anticheat_test.go     → Anti-cheat tests
      attachments.go        → Gunsmith system (6 slots, hidden stats)
      ban.go                → Player ban system
      bot.go                → Bot AI (4 tiers)
      camos.go              → Weapon camo system (22 camos)
      chat.go               → In-game chat system
      clan.go               → Clan CRUD + wars
      clan_upgrade.go       → Clan upgrade trees
      crates.go             → Crate/lootbox system (weighted + pity)
      deployables.go        → Field upgrade deployables
      drone_weapons.go       → Drone-based weapon systems
      economy.go            → Credits, shop, wallet
      encounter.go          → PvE encounter FSM (5 phases)
      encounter_test.go     → Encounter tests
      era_weapons.go        → Historical era weapons
      exotics.go            → Exotic weapons with perks
      friend.go             → Friend system
      heavy_weapons.go      → LMG, DMR, launchers
      heist.go              → Heist game mode
      killstreaks.go        → Scorestreak system
      lineage.go            → Player lineage across acts
      lobby.go              → Lobby/matchmaking system
      loot.go               → Loot drop tables
      matchmaking.go        → Redis-based skill matchmaking
      missions.go           → Daily/weekly mission system
      moderation.go         → Player moderation system
      presence.go           → Player online presence
      prestige.go           → 10-level prestige + mastery
      rating.go             → ELO/MMR skill rating
      report.go             → Player reporting
      security.go           → Security monitoring
      seasons.go            → Ranked seasons (Bronze→Legend)
      service_record.go     → War chronicle + stats
      session.go            → Game session manager + tick loop
      shop.go               → Shop definitions + purchase logic
      survival.go           → Survival mode (wave-based)
      survival_encounter.go → Survival + encounter integration
      tactical.go           → Tactical equipment
      weapons.go            → Weapon/armor definitions + combat
    httpserver/
      attachment_handlers.go→ Attachment endpoints
      battlepass_handlers.go→ Battle pass endpoints
      camo_handlers.go      → Camo system endpoints
      chat_handlers.go      → Chat system endpoints
      clan_handlers.go      → Clan endpoints
      crate_handlers.go     → Crate/lootbox endpoints
      deployable_handlers.go→ Deployable endpoints
      encounter_handlers.go → Encounter endpoints
      friend_handlers.go    → Friend system endpoints
      game_handlers.go      → Shop, economy, inventory, etc.
      handlers.go           → Auth, health, progression
      inventory_handlers.go → Inventory endpoints
      json.go               → JSON helpers
      lobby_handlers.go     → Lobby endpoints
      middleware.go         → Auth + rate limit + security
      mission_handlers.go   → Mission endpoints
      prestige_handlers.go  → Prestige + mastery endpoints
      ranked_handlers.go    → Ranked season endpoints
      report_handlers.go    → Report endpoints
      server.go             → Route registration
      server_test.go        → Integration tests
      session_handlers.go   → Session endpoints
      shop_handlers.go      → Shop purchase endpoints
      story_handlers.go     → Campaign story endpoints
      story_test.go         → Story tests
      survival_handlers.go  → Survival mode endpoints
      vehicle_upgrade_handlers.go → Vehicle upgrade endpoints
      websocket.go          → WebSocket hub
    story/
      campaign.go           → Campaign node definitions
      campaign_acts.go      → Act definitions
      campaign_acts_ext.go  → Extended act nodes
      campaign_acts_ext3.go → Additional nodes
      campaign_acts_history.go → Historical acts
      engine.go             → Story engine (FSM)
  Dockerfile
  go.mod / go.sum

client/
  web/
    index.html              → Main HTML entry
    js/
      4d-engine.js          → 4D UI rendering
      api.js                → REST + WS API client
      app.js                → UI panels (shop, arsenal, etc.)
      assets.js             → Asset manager
      audio.js              → Web Audio sound engine
      bp-unlock.js          → Battle pass unlock UI
      camera_system.js      → Camera controls
      camo-renderer.js      → Camo color rendering
      contextual_chat.js    → Contextual chat messages
      crate-opening.js      → Crate opening animation
      destruction.js        → Destruction effects
      effects.js            → Visual effects
      friend.js             → Friend panel
      game.js               → Core game loop
      gunsmith-tuner.js     → Gunsmith tuning UI
      hud.js                → HUD overlay
      input.js              → Mouse/keyboard input
      lobby.js              → Lobby system
      mobile.js             → Mobile touch controls
      operators.js          → Operator characters
      particles.js          → Particle effects
      ranked-lobby.js       → Ranked lobby
      renderer.js           → Canvas rendering
      report.js             → Report UI
      social.js             → Social panel
      story.js              → Campaign mission browser
      ui_layout.js          → UI layout system
      validation.js         → Input validation
      vehicles.js           → Vehicle system
      wanted.js             → Wanted system
      weapon_sprites.js     → Weapon sprite rendering
      weapon-3d.js          → 3D weapon preview
      world.js              → World chunk rendering
    tests/
      api.test.mjs          → API tests
      validation.test.mjs   → Validation tests
```

---

## 5. GAME ENGINES & SYSTEMS (BUILT)

### 5.1 Session Manager (`session.go`)

**Purpose:** Heart of all real-time gameplay. Manages game sessions, player lifecycle, tick loop, and action processing.

**Architecture:**
```go
SessionManager {
  sessions: map[int64]*GameSession  // In-memory, RWLock-protected
  pool:     *pgxpool.Pool          // For mission progress tracking
}
```

**Session Types:**
| Type | Description | Max Players | Teams |
|------|-------------|------------|-------|
| `pvp` | Player vs Player | 8 | 2 |
| `pve` | Player vs Environment | 4 | 2 (players + enemies) |
| `survival` | Wave-based survival | 1 | 2 |

**Tick Loop (10 ticks/sec):**
1. Tick PvE encounters (FSM advancement + reinforcement spawning)
2. Check win condition (one team eliminated)
3. Broadcast session state via WebSocket
4. Track match/wins/killstreak missions (non-blocking DB writes)

**Player Actions:**
- `move` → Position update (clamped to 1000x1000 map)
- `shoot` → Combat resolution with attachment stats + noise propagation
- `reload` → (implemented client-side timer)
- `use_item` → (future)

**Key Features:**
- ⚡ Real-time: 100ms tick interval
- 🔇 Noise propagation: unsuppressed fire alerts PvE enemies
- 🧩 Session dedup: `FindPlayerCampaignSession()` prevents duplicate PvE sessions
- 🧹 Auto-cleanup: stale sessions cleaned every 5 minutes

**API Endpoints:**
- `POST /sessions/create` — Create new session
- `POST /sessions/join` — Join existing session
- `GET /ws` — WebSocket for real-time state

### 5.2 Encounter FSM (`encounter.go`)

**Purpose:** Powers all PvE combat with a 5-phase finite state machine.

**Phase Progression:**
```
IDLE ──(activate)──→ PATROL ──(noise/sight)──→ SUSPICIOUS
SUSPICIOUS ──(confirm threat)──→ ALERT ──(alarm)──→ COMBAT
COMBAT ──(all enemies dead)──→ RESOLVED
```

**Enemy Types:**
| Type | Health | Damage | Accuracy | Detection | Role |
|------|--------|--------|---------|-----------|------|
| Grunt | 80 | 0.8x | 30% | 300 range | Basic infantry |
| Heavy | 200 | 1.2x | 35% | 250 range | Tank/DPS sponge |
| Sniper | 60 | 1.5x | 70% | 600 range | Long-range threat |
| Commander | 100 | 1.0x | 50% | 350 range | Leader (alerts others) |

**Reinforcement System:**
- Triggers on alarm (typically at Alert or Combat phase)
- Waves: 1 + difficulty tier (Recruit=1, Elite=4)
- First wave at 3s, subsequent waves every 5s
- Wave composition: 50% grunt, 25% heavy, 15% sniper, 10% commander

**Preset Encounters (9 varieties):**
| Preset | Type | Difficulty | Composition |
|--------|------|-----------|-------------|
| `patrol_ambush` | Infantry | Recruit | 3 Grunts |
| `heavily_guarded` | Infantry | Regular | 2 Grunt, 1 Heavy, 1 Sniper |
| `commander_outpost` | Command | Veteran | 2 Grunt, 1 Heavy, 1 Sniper, 1 Commander |
| `elite_stronghold` | Fortified | Elite | 2 Heavy, 2 Sniper, 2 Commander |
| `boss_arena` | Boss | Elite+ | 4 Heavy, 2 Sniper, 2 Commander + waves |
| `tank_assault` | Vehicle | Veteran | Heavy armor squad + grunts |
| `armored_convoy` | Vehicle | Veteran | Moving armor column + escort |
| `chopper_assault` | Air | Elite | Attack helicopter + ground infantry |
| `nightmare_gauntlet` | Gauntlet | Elite | All types, 6+ reinforcement waves |

### 5.3 Bot AI (`bot.go`)

**Purpose:** Controls all non-player characters with configurable difficulty tiers.

**Bot Difficulty Tiers:**
| Tier | Accuracy | Reaction | Aggression | Health | Damage |
|------|---------|----------|-----------|--------|--------|
| Recruit | 25% | 1.5s | 30% | 0.8x | 0.7x |
| Regular | 45% | 1.0s | 50% | 1.0x | 1.0x |
| Veteran | 65% | 0.7s | 70% | 1.2x | 1.15x |
| Elite | 85% | 0.4s | 90% | 1.4x | 1.3x |

### 5.4 Weapons System (`weapons.go`)

**Damage Calculation:**
```
Damage = base × RarityMult × Falloff × (1 − Mitigation) × Variance
- Falloff: linear from 1.0 (point blank) to 0.5 (max range)
- Mitigation: 0.5% per defense point, capped at 80%
- Variance: random ±10%
- Headshot: 2x damage (15% base chance)
- Level bonus: +2% per level, capped at +50%
```

### 5.5 Gunsmith / Attachments (`attachments.go`)

**6 Attachment Slots:**
| Slot | Options | Effect |
|------|---------|--------|
| Optic | Red Dot, Holo, 2x, 4x ACOG, 8x Sniper, Thermal | +Accuracy, +ADS time |
| Barrel | Compensator, Suppressor, Long, Short, Choke, Heavy | ±Damage, ±Range, ±Recoil |
| Underbarrel | Foregrip, Angled, Ranger, Merc, Bipod, Laser | ±Stability, ±Recoil |
| Magazine | Extended, Fast, Extended Fast, Drum, Belt, Quickdraw | +Ammo, ±Handling |
| Perk | Sleight, Focus, FMJ, Lightweight, Stabilizer, Frangible | Special effects |
| Ammunition | Hollow Point, Armor Piercing, Incendiary, Subsonic, Premium, Overpressure | ±Damage, ±Range |

**Hidden Stats Modified:** ADS Speed, Sprint-to-Fire, Damage %, Range %, Accuracy %, Stability %, Recoil %, Bullet Velocity %, Movement Speed %

### 5.6 Campaign Story Engine (169 nodes across 10 acts)

```
━━━ ACT I — ASHES OF THE OLD WORLD ━━━ (28 nodes)
━━━ ACT II — SERPENT'S NEST ━━━ (17 nodes)
━━━ ACT III — DEATH OR SURVIVAL ━━━ (19 nodes)
━━━ ACT IV — GHOST PROTOCOL ━━━ (18 nodes)
━━━ ACT V — CRIMSON DAWN ━━━ (14 nodes)
━━━ ACT VI — THE WOLVES DEN ━━━ (17 nodes)
━━━ ACT VII — FROZEN FRONT ━━━ (14 nodes)
━━━ ACT VIII — SHADOW SYNDICATE ━━━ (12 nodes)
━━━ ACT IX — HELLFIRE ━━━ (12 nodes)
━━━ ACT X — FINAL STAND ━━━ (18 nodes)
```

### 5.7 Survival Mode

Wave-based, server-authoritative. Top-down shooter format.

### 5.8 Killstreak System

| Streak | Score | Effect |
|--------|-------|--------|
| UAV | 500 | Reveal enemies on minimap |
| Airstrike | 750 | Precision air strike |
| Chopper Gunner | 1000 | Attack helicopter |
| Nuke | 1500 | Instant game end |

---

## 6. MONETIZATION & ECONOMY (BUILT)

### 6.1 Dual-Currency Economy

| Currency | Code | Symbol | Type |
|----------|------|--------|------|
| Coins | `war-cn` | 🪙 | Soft (earnable) |
| Diamonds | `war-$$` | 💎 | Hard (premium) |

**Exchange Rate:** 200 🪙 = 1 💎 (one-way)

### 6.2 Crate/Lootbox System

| Crate | Price | Rarity Distribution |
|-------|-------|-------------------|
| Standard | 500 credits | Common 45%, Uncommon 30%, Rare 15%, Epic 8%, Legendary 2% |
| Rare | 1500 credits | Better odds |
| Epic | 4000 credits | Better odds |
| Legendary | 10000 credits | Best odds |

**Pity System:**
- Rare guaranteed: 5 opens max
- Epic guaranteed: 15 opens max
- Legendary guaranteed: 40 opens max

### 6.3 Shop System

9 categories, 40+ items, dual-currency pricing, level-gated, daily rotations.

### 6.4 Battle Pass

100-tier system with free + premium tracks.

---

## 7. PROGRESSION SYSTEMS (BUILT)

- Level system (100 max, capped events)
- Prestige (10 levels with rewards)
- Weapon Mastery (per-weapon XP)
- Camos (22 weapons with challenge-based unlock + shop purchase)
- Missions (daily + weekly with auto-assignment)
- Ranked Seasons (Bronze→Legend, SR tiers, decay, placements)
- Service Record (stats, war chronicle, commendations)

---

## 8. NETWORK & REAL-TIME (BUILT)

- WebSocket hub with session state broadcast
- REST API with 50+ endpoints
- JWT authentication
- Redis-backed rate limiting + matchmaking
- Server-authoritative combat (client cannot inject damage)

---

## 9. MW3 FEATURES TO INTEGRATE — ROADMAP

### PHASE 1: QUICK WINS (1-2 sessions)

#### 1.1 HUD Improvements (from MW3 config analysis)

**Target files:** `hud.js`, `game.js`

Implement MW3's detailed HUD systems:

1. **Damage Direction Indicator** — Arc/arrow on screen edge pointing to last attacker (MW3's `cg_hudDamageIcon`)
   - Already partially implemented in `hud.js` — needs positioning refinement
   - Configurable width/height/offset/duration (import MW3 defaults)
   
2. **Grenade Proximity Indicator** — Icon appears when enemy grenade is within range
   - Frag detection: 256 units (MW3 default)
   - Flashbang detection: 500 units
   - Icon stays at max height 104px from center
   - Shows in scope too (`cg_hudGrenadeIconInScope 1`)

3. **Compass** — Arc compass at top of screen showing direction + objective markers
   - Configurable size via `compassSize` cvar
   - Show enemy indicators when UAV active
   - Objective markers for game modes

4. **Sprint Meter** — Color-coded bar that changes from white → amber → red
   - Colors from MW3: disabled = (0.8, 0.1, 0.1, 0.2), empty = (0.7, 0.5, 0.2, 0.8), full = (0.8, 0.8, 0.8, 0.8)

5. **Health Pulsing** — Screen edge pulses faster at critical health
   - Critical pulse rate: 0.5s (every half second)
   - Injured pulse rate: 1.0s (every second)
   - Start pulse at: critical = 33% health, injured = 100% health

#### 1.2 Controls Upgrade

**Target files:** `input.js`, `game.js`

1. **ADS Toggle/Hold** — `+toggleads_throw` (MW3 default)
   - Separate ADS button (right mouse) from throw equipment
   - Configurable toggle vs hold

2. **Prone + Crouch** — Add prone stance
   - MW3: C = togglecrouch, CTRL = toggleprone
   - Add stance state to game state (standing/crouching/prone)
   - Modify collision/visibility per stance

3. **Action Slots** — 4 equipment slots
   - MW3: 1=weapnext, 2=weapnext, 3=actionslot3, 4=actionslot4, 5=actionslot2, N=actionslot1
   - Allow equipping tactical + lethal grenades + field upgrades

4. **Freelook** — Look around without changing movement direction
   - MW3: `cl_freelook 1`
   - Key: hold + move mouse to look while continuing forward movement

5. **Melee Button** — Dedicated melee attack
   - MW3: E = +melee_zoom (contextual: melee close, zoom with scope)

6. **Sprint + Breath Hold** — Sprint replaces breath-hold when sniping
   - MW3: SHIFT = +breath_sprint
   - Sprint when moving, hold breath when scoped + stationary

#### 1.3 Audio Expansion

**Target files:** `audio.js`

1. **Per-Weapon Sound Profiles** — Different oscillator settings per weapon type
   - ARs: mid-frequency, moderate sustain
   - SMGs: higher pitch, shorter sustain
   - Snipers: low frequency, long echo
   - Shotguns: wide noise burst
   - Suppressed: muffled variants

2. **Footstep System** — Surface detection
   - Define zones on map (concrete, grass, metal, water)
   - Play corresponding footstep sound per zone
   - Volume based on movement speed

3. **UI Sound Variety** — Different clicks per interaction
   - Button hover: subtle tick
   - Button click: confirm/soft/hard variants
   - Panel open: whoosh/slide sound
   - Notification: chime per type (info, warning, reward)

#### 1.4 Multiplayer Maps

**Target:** Create 4-8 map layouts to cycle in matchmaking

Each map = JSON config with:
- `name`, `description`, `bounds` (width, height)
- `spawn_points` array (2 teams)
- `obstacles` (walls, crates, buildings)
- `pickups` (health, ammo)
- `ambient_audio` zone references

Maps to create inspired by MW3:
1. `bootleg` — Tight urban alleys (close quarters)
2. `dome` — Small circular arena (chaotic, high action)
3. `outpost` — Snowy base with long sightlines
4. `underground` — Subway tunnels (medium range)
5. `village` — Rural compound (mixed ranges)
6. `seatown` — Coastal town (verticality)
7. `hardhat` — Construction site (vertical + close)
8. `fallen` — Forest + crashed plane (long range)

---

### PHASE 2: MODERATE EFFORT (3-5 sessions)

#### 2.1 Custom Game Modes

**Target files:** `server/internal/game/modes/` (new directory)

1. **Free For All (FFA)** — Every player for themselves
   - Score limit: 30 kills
   - Time limit: 10 minutes
   - No teams

2. **Capture The Flag (CTF)** — Capture enemy flag, return to base
   - 2 teams, 4v4
   - First to 3 captures
   - Flag respawn: 30s
   - MW3 config import: `CTF_default.dsr`

3. **Domination (DOM)** — Hold capture points for score
   - 3 flags (A, B, C)
   - Score ticks every 5s per flag held
   - First to 200 points
   - MW3 config import: `DOM_default.dsr`

4. **Kill Confirmed (KC)** — Collect dog tags from kills
   - Kill enemy → collect their tag (+1 point)
   - Teammate killed → collect their tag (deny enemy point)

**Config System:** Create `.dsr`-style configs with full ruleset parameters.

#### 2.2 Particle & Physics Overhaul

**Target files:** `particles.js`, `destruction.js`, `effects.js`

1. **Glass Shatter** — 15 configurable parameters per MW3
   - Angular velocity, edge angle, fall delay/gravity
   - Shatter direction, piece count (max 100/frame)
   - Fringe coverage + size for spiderweb cracks

2. **Ragdoll Death** — Simple sprite-based ragdoll
   - On death: limb sprites detach and fall with physics
   - Max 16 simultaneous ragdolls (MW3 default)
   - Corpse fade after time

3. **Screen Distortion** — Post-processing effects
   - Damage: red vignette + slight warp
   - Explosion: screen shake + brief distortion
   - Suppressor near: heat shimmer
   - Depth of field: blur distant enemies when ADS

4. **Bullet Decals** — Temporary impact marks
   - Bullet holes on walls (fade after 30s)
   - Blood splatter on hit
   - Max decals: configurable

#### 2.3 Vehicle System Expansion

**Target files:** `vehicles.js`, `server/internal/game/heavy_weapons.go`

1. **Vehicle Physics** — Not just sprites, but physics-based movement
   - Acceleration, friction, turning radius
   - Terrain resistance (mud, road, grass)
   - Collision damage based on speed
   - Vehicle health + destruction states

2. **Vehicle Weapons** — Mounted guns
   - Tank: main cannon (AoE) + coaxial MG
   - Helicopter: rockets + minigun
   - Technical: mounted HMG
   - APC: grenade launcher

3. **Vehicle Enter/Exit Animation** — +use to enter, press again to exit
   - Exit position offset from vehicle
   - Eject on destruction
   - Entry/exit delay (1.5s)

#### 2.4 Cutscene System

**Target files:** `cutscene.js` (new), integration with campaign engine

1. **Text-Based Cutscenes** — Canvas-drawn story sequences
   - Letterbox bars (top/bottom, fade 1000ms)
   - Typewriter subtitle text (MW3 style)
   - Background art (static images or gradients)
   - Character portraits + dialogue

2. **Transition Effects** — Between scenes
   - Fade to black
   - Slide transitions
   - Security camera overlay effect
   - UAV feed simulation (sweeping radar + grainy overlay)

3. **Loading Screens** — Contextual tips on black background
   - MW3-style loading: mission name + objective + tip
   - Randomized combat tips during load
   - Progress bar (fake or real)

#### 2.5 Battle Chatter System

**Target files:** `audio.js`, `encounter.go` (trigger points)

1. **NPC Callouts** — Triggered by encounter phase changes
   - "Contact!" — First sighting of enemy
   - "Reloading!" — After shooting burst
   - "Grenade!" — When grenade lands near
   - "Man down!" — Ally killed
   - "Moving!" — Phase change to advance
   - "Cover me!" — Suppressed state

2. **Player Callouts** — Contextual squad feedback
   - "Enemy spotted!" — Marked enemy
   - "Reloading" — During reload
   - "Hit marker" — On hit confirmation
   - "Target down" — On kill

---

### PHASE 3: MAJOR INVESTMENT (10+ sessions)

#### 3.1 Player Customization System

1. **Calling Cards** — Unlockable card backgrounds
   - 50+ card designs from achievements
   - Animated variants (premium)
   - Displayed in lobby + killcam

2. **Emblems** — Layer-based emblem creator
   - 100+ shapes/icons/layers
   - Color picker
   - Save/load presets
   - Display on calling card + weapons

3. **Operator Characters** — 8+ unique operators
   - Each with unique model + voice lines
   - Unlockable skins per operator
   - Faction-based (SpecGru vs KorTac)

4. **Weapon Charms** — Small dangling items on weapons
   - 20+ charm models
   - Earned from challenges, crates, battle pass

5. **Weapon Stickers** — Decal placement on weapons
   - 30+ sticker designs
   - Place anywhere on weapon model
   - Adjustable size + rotation

#### 3.2 Theater / Killcam System

1. **Match Recording** — Server-side state recording
   - Record all player actions with timestamps
   - Store as compressed JSON in DB
   - Max 10 recent matches per player

2. **Playback Engine** — Client-side replay
   - Free camera (WASD fly)
   - Follow specific player
   - Speed controls (0.5x, 1x, 2x, 4x)
   - Timeline scrub

3. **Killcam** — Show killer's perspective on death
   - 3-second lookback
   - Overlay with kill info (weapon, distance, attachments)
   - Death location marker on minimap

4. **Highlight Generation** — Auto-detect best moments
   - Long shots
   - Multikills (2+, 3+, 4+, 5+)
   - Killstreak completions
   - Match-winning kills

#### 3.3 Spectator Mode

- Live spectate any match
- Free camera + player follow
- Overhead map view
- Player stats overlay (KDA, score, streak)
- Chat access for spectators

#### 3.4 Map Editor

- Tile-based editor with save/load
- Place obstacles, spawns, pickups, zones
- Define map bounds + ambient audio
- Export as JSON config
- Community map sharing (future)

#### 3.5 Events System

- Seasonal events (2-month cadence)
- Limited-time modes (infected, gun game, prop hunt)
- Event-specific rewards track
- Double XP weekends
- Community challenges (global kill count)

---

## 10. SECURITY & ANTI-CHEAT

### 10.1 Current Protections

| Protection | Status | Implementation |
|-----------|--------|---------------|
| Rate limiting | ✅ | Redis token bucket per endpoint |
| XP validation | ✅ | Server-only calculation + caps |
| Combat auth | ✅ | All damage calculated server-side |
| Movement clamping | ✅ | Positions clamped to map bounds |
| JWT auth | ✅ | Access + refresh tokens |
| Input sanitization | ✅ | JSON parsing + type validation |
| SQL injection | ✅ | Parameterized queries (pgx) |

### 10.2 Critical Protections Still Needed

| Protection | Priority | Implementation |
|-----------|----------|---------------|
| **Speed hack detection** | 🔴 HIGH | Reject position >250 units from last position per 100ms |
| **God mode detection** | 🔴 HIGH | Server validates health changes, rejects impossible survival |
| **Packet replay** | 🟡 MED | Timestamped nonce per action, reject duplicates |
| **Wallhack prevention** | 🟡 MED | LOS checks from server for damage validation |
| **Memory scan detection** | 🟢 LOW | Client-side checksum of JS files, report to server |
| **Auto-aim detection** | 🟡 MED | Flag impossibly consistent headshot rates |

### 10.3 Moderation System

| Feature | Status | Description |
|---------|--------|-------------|
| Player reporting | ✅ | Report with reason, evidence text |
| Ban system | ✅ | Permanent + temporary bans |
| Chat moderation | ✅ | Message filtering + mute |
| Report types | ✅ | Cheating, harassment, toxicity, exploit |
| Appeal system | 🔴 TODO | Allow banned players to appeal |

### 10.4 User ID Security

Every API handler performs owner validation:
```go
// Extract authenticated player ID from context
playerID := GetPlayerIDFromContext(r.Context())
// Verify requested resource belongs to this player
if req.PlayerID != playerID {
    writeJSON(w, http.StatusForbidden, ErrorResponse("access denied"))
    return
}
```

Rate limits applied to critical endpoints:
- Auth: 5/min (login), 3/min (register)
- Economy: 10/min (shop buy), 20/min (inventory)
- Progression: 20/min (XP claims), 10/min (mission claims)
- General: 60/min default, 30/min for write operations

---

## 11. FINAL CHECKLIST

### WHAT'S BUILT ✅

- [x] **Server Core**: Go 1.23 HTTP server with WebSocket
- [x] **Database**: PostgreSQL with 24 migration files
- [x] **Auth**: JWT + bcrypt + rate limiting
- [x] **Combat**: Server-authoritative damage calculation with 30+ weapons
- [x] **Gunsmith**: 6 attachment slots with hidden stat modifiers
- [x] **Campaign**: 169-node branching story across 10 historical acts
- [x] **Encounter FSM**: 5-phase PvE combat with 9 encounter presets
- [x] **Economy**: Dual-currency (war-cn 🪙 + war-$$ 💎)
- [x] **Shop**: 40+ items across 9 categories
- [x] **Crates**: Weighted drops with Genshin-style pity system
- [x] **Battle Pass**: 100-tier free + premium tracks
- [x] **Prestige**: 10-level system with rewards
- [x] **Missions**: Daily + weekly rotation
- [x] **Ranked Seasons**: Bronze→Legend with SR decay
- [x] **Camos**: 22 weapon camos with challenges + shop
- [x] **Weapon Mastery**: Per-weapon leveling
- [x] **Killstreaks**: UAV, Airstrike, Chopper, Nuke
- [x] **Exotic Weapons**: Destiny 2-style perks
- [x] **Bot AI**: 4 difficulty tiers (Recruit→Elite)
- [x] **Service Record**: Stats, war chronicle, commendations
- [x] **Clan System**: CRUD + member management + wars
- [x] **Matchmaking**: Redis-based skill pairing
- [x] **Friend System**: Add/remove/presence
- [x] **Chat System**: In-game chat
- [x] **Moderation**: Player reports + bans
- [x] **Web Client**: HTML5 Canvas with 34 JS modules
- [x] **Mobile Controls**: Touch input
- [x] **Operators**: Character selection
- [x] **4D UI**: Dynamic interface rendering
- [x] **Security**: Anti-cheat + rate limiting + owner validation

### WHAT'S PARTIALLY BUILT ⚠️

- [ ] **Audio System**: Web Audio procedural only — needs samples
- [ ] **HUD**: Basic — needs compass, damage indicator, grenade proximity, sprint meter
- [ ] **Controls**: Missing prone, freelook, action slots, melee
- [ ] **Maps**: Single 1000x1000 — needs 4-8 multiplayer maps
- [ ] **Vehicles**: Basic — needs physics, mounted weapons
- [ ] **Particles**: Basic — needs glass shatter, ragdoll, decals
- [ ] **Mobile Testing**: Not verified on actual devices

### WHAT'S MISSING ❌

- [ ] **Multiplayer Maps**: 4-8 map rotation needed
- [ ] **Custom Games**: CTF, DOM, FFA, KC modes
- [ ] **Controller Support**: Gamepad API + aim assist
- [ ] **Cutscenes**: Loading screens, story sequences
- [ ] **Battle Chatter**: NPC + player callouts
- [ ] **Player Customization**: Calling cards, emblems, charms
- [ ] **Theater/Killcam**: Match recording + playback
- [ ] **Spectator Mode**: Live match viewing
- [ ] **Map Editor**: Level creation tools
- [ ] **Split-Screen**: Local multiplayer
- [ ] **Legacy Weapons**: 1800s-vintage era weapons (Act I-II)
- [ ] **Dedicated Server**: Headless binary
- [ ] **End-to-End Tests**: Full game loop validation

### IMMEDIATE NEXT ACTIONS (for next session)

1. **Create 8 multiplayer maps** as JSON config files
2. **Add Compass HUD** + damage direction indicator (MW3-style)
3. **Implement Custom Game Modes** (CTF first, then FFA, DOM)
4. **Add per-weapon audio profiles** to `audio.js`
5. **Import MW3 reference values** for glass shatter physics

---

*Generated from analysis of Call of Duty: Modern Warfare 3 (Infinity Ward, 2011) installation at D:\R.G. Mechanics\Call of Duty - Modern Warfare 3*
*Full config.cfg decompilation, zone file analysis, sound directory mapping, image asset categorization, and video pipeline analysis performed.*
*Comparison against Frontline Commando: Death or Survival codebase (Go server + HTML5 Canvas client)*
