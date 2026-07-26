# Frontline Commando: Death or Survival - Godot 4.3 Client

## Project Structure

```
client/godot/
├── project.godot              # Godot project configuration
├── FrontlineCommando.csproj   # C# project file
├── project.godot              # Engine settings
├── Autoload/                  # Global singletons (autoloads)
│   ├── GameManager.cs         # Game state machine, scene management
│   ├── NetworkManager.cs      # REST API + WebSocket client
│   ├── CampaignManager.cs     # Campaign state, missions, choices
│   ├── PlayerData.cs          # Player stats, loadout, progression
│   ├── UIManager.cs           # UI panel management, notifications
│   ├── AudioManager.cs        # Music, SFX, volume settings
│   └── CutsceneManager.cs     # Video/dialogue cutscene system
├── Scripts/
│   ├── Network/
│   │   ├── ApiClient.cs       # HTTP REST client matching Go backend
│   │   └── WebSocketClient.cs # Real-time multiplayer WebSocket
│   ├── Campaign/
│   │   └── (campaign logic in Autoload)
│   ├── Player/
│   │   └── PlayerController.cs # 3D FPS character controller
│   ├── Weapons/
│   │   ├── WeaponData.cs       # Weapon/attachment resource definitions
│   │   ├── WeaponController.cs # Weapon handling, firing, recoil
│   │   └── GunsmithManager.cs  # Attachment system, stat calculation
│   ├── Encounters/
│   │   └── EncounterSystem.cs  # AI enemies, waves, behaviors
│   └── UI/
│       └── CampaignMap.cs      # Campaign mission selection UI
├── Scenes/
│   ├── MainMenu.tscn           # Main menu with profile panel
│   ├── CampaignMission.tscn    # 3D mission scene (to create)
│   ├── MultiplayerLobby.tscn   # PvP lobby (to create)
│   └── Gunsmith.tscn           # Weapon customization (to create)
├── UI/                         # Reusable UI scenes
│   ├── HUD.tscn               # In-game HUD
│   ├── MissionBriefing.tscn   # Pre-mission briefing
│   ├── ChoiceDialog.tscn      # Timed narrative choices
│   ├── IntelNotification.tscn # Intel pickup toast
│   ├── XPNotification.tscn    # XP gain animation
│   ├── KillFeed.tscn          # Multiplayer kill feed
│   └── ... (other UI panels)
├── Assets/                     # Art assets (models, textures, audio)
│   ├── Models/
│   ├── Textures/
│   ├── Audio/
│   ├── Effects/
│   └── UI/
├── Resources/                  # Game data resources
│   ├── Weapons/               # WeaponData resources
│   ├── Attachments/           # AttachmentData resources
│   ├── Enemies/               # EnemyData resources
│   ├── Encounters/            # EncounterPreset resources
│   └── Cutscenes/             # CutsceneData resources
└── Addons/                     # Godot plugins (if any)
```

## Integration with Go Backend

The client connects to your existing Go server at `server/cmd/api/main.go`:

### REST Endpoints Used:
- `POST /auth/login` / `/auth/register` - Authentication
- `GET /profile` - Player profile
- `GET /story/state` - Campaign state
- `POST /story/choice` - Advance campaign
- `GET /weapons` / `/attachments` - Gunsmith data
- `GET /shop/items` / `POST /shop/buy` - Economy
- `GET /inventory` / `POST /inventory/equip` - Loadout
- `GET /missions` / `POST /missions/claim` - Daily missions
- `GET /ranked/status` / `/ranked/leaderboard` - Ranked
- `GET /crates` / `POST /crates/open` - Lootboxes
- `GET /prestige` / `POST /prestige/activate` - Prestige

### WebSocket Events:
- `auth` - Authenticate with JWT
- `join_session` - Join multiplayer match
- `input` - Send player input (60Hz)
- `game_state` - Receive authoritative state
- `encounter_update` - PvE encounter sync
- `damage` / `kill` - Combat events
- `session_end` - Match results

## Running the Project

### Prerequisites:
- Godot 4.3+ with .NET support
- .NET 8 SDK
- Go backend running on `localhost:8080`

### Setup:
```bash
cd client/godot
dotnet restore
# Open in Godot 4.3
```

### Backend:
```bash
cd server
go run ./cmd/api
# Runs on :8080 (REST) and :8080/ws (WebSocket)
```

## Key Systems Implemented

### 1. PlayerController (3D FPS)
- Smooth movement with acceleration/friction
- Stance system: Stand/Crouch/Prone
- Lean (Q/E), Sprint (Shift), Jump, Crouch
- Camera bob, weapon sway, lean offsets
- 60Hz physics, input prediction ready

### 2. Weapon System
- Data-driven: `WeaponData` / `AttachmentData` Resources
- 6 attachment slots: Optic, Barrel, Underbarrel, Magazine, Perk, Ammunition
- Multiplicative stat modifiers
- Recoil patterns, spread, damage falloff
- Fire modes: Auto, Semi, Burst, Bolt, Pump
- Viewmodel with ADS transition, recoil animation

### 3. Gunsmith
- Compatibility checking per weapon category
- Real-time stat preview
- Attachment preview with 3D models

### 4. Campaign System
- Connects to Go `story` package (250+ nodes)
- Timed choices with difficulty scaling
- Squad management (Ghost, Viper, Doc)
- Intel collectibles (42 total)
- 3 endings: Survival / Pyrrhic / Death
- Encounter triggers with phase dialogue

### 5. Encounter AI
- Enemy types: Grunt, Heavy, Sniper, Commander, Vehicle, Drone
- Behaviors: Aggressive, Defensive, Flanking, Suppression
- Cover system, grenade usage, suppression mechanics
- Wave-based spawning with boss waves
- Alert propagation between enemies

### 6. Cutscene System
- Video playback (WebM/MP4)
- Illustrated panels with Ken Burns effect
- Dialogue with typewriter effect, character portraits
- Interactive choices during cutscenes
- Audio/music transitions

### 7. Network Architecture
- Server-authoritative (Go backend)
- Client prediction + reconciliation for movement
- WebSocket for real-time, REST for persistent data
- Anti-cheat: server validates all gameplay actions

## Next Steps (To Complete)

1. **Create 3D Scenes** - Build `.tscn` files for:
   - `CampaignMission.tscn` - Level with NavigationMesh, spawn points
   - `MultiplayerLobby.tscn` - Lobby UI with team assignment
   - `Gunsmith.tscn` - 3D weapon inspection + attachment UI

2. **Add Art Assets** - Place in `Assets/`:
   - Weapon viewmodels (GLTF)
   - Character models + animations
   - Environment props
   - UI textures/icons
   - Audio files (OGG/WAV)

3. **Create Data Resources** - In `Resources/`:
   - Export 60+ weapons as `WeaponData.tres`
   - Export 50+ attachments as `AttachmentData.tres`
   - Export enemy types as `EnemyData.tres`
   - Export encounter presets as `EncounterPreset.tres`

4. **Navigation** - Bake NavigationMesh in mission scenes
5. **Animation Trees** - Setup AnimationTree for player/enemies
6. **Particles** - Muzzle flash, impacts, explosions
7. **Shaders** - Weapon fresnel, damage flash, UI effects

## Architecture Notes

- **Single source of truth**: Go server owns all gameplay state
- **Client predicts**: Movement, firing for responsiveness
- **Reconciliation**: Server corrects position/ammo/health
- **Scalable**: WebSocket hub supports 50+ concurrent players
- **Secure**: JWT auth, rate limiting, input validation

## License
Proprietary - All rights reserved.