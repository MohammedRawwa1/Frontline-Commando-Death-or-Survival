# FRONTLINE COMMANDO — Death or Survival

**A mobile-first tactical shooter with RPG progression.**  
Built with Go + PostgreSQL + Redis + HTML5 Canvas.  
Designed for mobile browsers and desktop, with a native Android build at `client/android/`.

---

## 🎯 Quick Start

```bash
# 1. Clone and enter the project
git clone <repo-url> frontline-commando
cd frontline-commando

# 2. Configure environment
cp .env.example .env

# 3. Launch with Docker Compose
docker compose up -d

# 4. Open the game
open http://localhost:8081
```

### Manual Setup (no Docker)

```bash
# Prerequisites: Go 1.23+, PostgreSQL 16+, Redis 7+

# Install Go dependencies
cd server && go mod download

# Start PostgreSQL and Redis (adjust .env URLs accordingly)
# Then run:
go run ./cmd/api
```

Open `client/web/index.html` in a browser (or serve it via any static server).

---

## 🏗 Architecture

```
┌──────────────────────────────────────────────────────┐
│                    CLIENT                             │
│  HTML5 Canvas + WebSocket                            │
│  Touch/Mouse/KB controls                            │
│  33 JS modules — game loop, HUD, audio, weapons     │
└──────────────────────┬───────────────────────────────┘
                       │ REST + WebSocket
┌──────────────────────▼───────────────────────────────┐
│              GO API SERVER (port 8080)                │
│                                                       │
│  ┌─────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ │
│  │  Auth   │ │ Handlers │ │ WebSocket│ │Middleware│ │
│  │ JWT/BCrp│ │ 30+ rest │ │  Hub     │ │ RateLim  │ │
│  └─────────┘ └──────────┘ └──────────┘ └──────────┘ │
│                                                       │
│  ┌───────────────────────────────────────────────┐   │
│  │          GAME ENGINES (82 .go files)           │   │
│  │  Session  │ Encounter │ Bot AI │ Weapons     │   │
│  │  PvE FSM  │ Survival  │ Crates │ Missions    │   │
│  │  Prestige │ BattlePass│ Ranked │ Chat        │   │
│  │  Clans    │ Economy   │ Shop   │ Lobby       │   │
│  │  Killstrk │ Vehicles  │ Report │ Anticheat   │   │
│  └───────────────────────────────────────────────┘   │
└──────────────────────┬───────────────────────────────┘
                       │
┌──────────────────────▼───────────────────────────────┐
│         DATA LAYER                                    │
│  ┌──────────────┐          ┌──────────────┐          │
│  │  PostgreSQL   │          │    Redis      │         │
│  │  16-alpine    │          │  7-alpine     │         │
│  │  (21 migrations)│       │ (sessions,    │         │
│  │  Players, ecnmy│        │  matchmaking, │         │
│  │  Story, clans │          │  rate limits) │         │
│  └──────────────┘          └──────────────┘          │
└──────────────────────────────────────────────────────┘
```

---

## 🎮 Features

### Campaign — 10 Acts, 169 Missions
94 combat encounters across 10 story acts spanning 1800s→2026. Branching narrative with timed decisions, squad management, and 6 distinct endings. Weapon-to-mission mapping for required/recommended loadouts.

### PvP Multiplayer — Lobby System
Browser lobbies with team assignment (2-4 teams), map voting, ready check, and WebSocket session launch. Friends list with invite system.

### Survival Mode — Endless Waves
Wave-based PvE with 3 loadouts (Assault/Stealth/Demolitions), increasing difficulty, and encounter boss waves (tanks, helicopters).

### Ranked Seasons
8-tier SR system (Bronze→Legend) with placement matches, SR decay, division tracking, and end-of-season rewards. Top 500 leaderboard with around-me mode.

### Weapons & Gunsmith
60+ weapons across 13 categories (pistols, SMGs, ARs, shotguns, snipers, DMRs, LMGs, launchers, energy, special, grenades, deployables, melee). 6-slot attachment system (optic, barrel, underbarrel, magazine, perk, ammunition) with hidden stat modifiers.

### Progression Systems
- **Leveling**: 100 levels, server-authoritative XP validation
- **Prestige**: 10 levels, exclusive rewards per level
- **Battle Pass**: 100 tiers, free + premium tracks
- **Weapon Mastery**: Level up individual weapons
- **Daily/Weekly Missions**: Rotating challenges
- **Service Record**: Lifetime stats tracking

### Lootbox System
4 crate tiers (Standard→Legendary) with weighted drops and Genshin-style pity mechanics (guaranteed rare at 5, epic at 15, legendary at 40).

### Economy
Dual-currency: 🪙 Coins (`war-cn`, soft earnable) + 💎 Diamonds (`war-$$`, premium). Shop with 9 categories, bundles, daily deals. One-way coin→diamond exchange.

### Killstreaks
UAV (500 score), Airstrike (750), Chopper Gunner (1000), Nuke (1500). Deployable in PvP sessions.

### Enemies & AI
5 enemy types (Grunt, Heavy, Sniper, Commander, Vehicle) with 4 difficulty tiers (Recruit→Elite). 5-phase encounter FSM (Idle→Patrol→Suspicious→Alert→Combat). Noise propagation, reinforcement waves.

### Social
Global chat, clan system with wars, friend requests, player presence tracking, report/moderation system.

### Anti-Cheat
Multi-layer: server-authoritative game state, XP rate limiting, client-side debugger detection, integrity checks, input sanitization, WebSocket message validation.

---

## 🐳 Docker

```bash
docker compose up -d
```

| Service | Port | Description |
|---------|------|-------------|
| `api` | 8080 | Go game server (REST + WebSocket) |
| `web` | 8081 | Nginx serving static client + proxying API |
| `postgres` | 5432 | Player data, economy, story state |
| `redis` | 6379 | Rate limiting, matchmaking, session cache |

### docker-compose.yml
```yaml
services:
  api:    # Go server — build from ./server/Dockerfile
  web:    # Nginx — serves ./client/web, proxies /api/ and /ws
  postgres: # PostgreSQL 16 with health check
  redis:    # Redis 7 with health check
```

---

## 🗄 Database

21 migrations in `server/internal/database/migrations/`:
- `0001_init.sql` — Players, progression events, telemetry
- `0002_story.sql` — Campaign state engine
- `0003_weapons_loot.sql` — Weapon/armor definitions + loot tables
- `0004_games_clans.sql` — Game sessions + clan system
- `0005_seed_data.sql` — 60+ weapons, armor, shop items
- `0013_currency_rebrand.sql` — Dual-currency wallet + shop system
- `0019_ranked_seasons.sql` — Ranked SR tiers, match history

---

## 📁 Project Structure

```
server/                        # Go backend
├── cmd/api/main.go            # Entry point
├── internal/
│   ├── auth/                  # JWT, bcrypt, rate limiting
│   ├── config/                # Environment config
│   ├── database/              # PostgreSQL pool + migrations
│   ├── game/                  # 40+ game system packages
│   ├── httpserver/            # 30 handler files + WS hub
│   └── story/                 # Campaign engine + 10 acts
├── Dockerfile
└── go.mod

client/web/                    # HTML5 game client
├── index.html                 # Main game UI
├── game.html                  # Standalone game client
├── css/
│   ├── 4d-ui.css              # Glassmorphism UI framework
│   └── mobile.css             # Touch-optimized styles
└── js/
    ├── app.js                 # Main app (login, nav, panels)
    ├── game.js                # Game loop + state management
    ├── renderer.js            # Canvas rendering
    ├── hud.js                 # Heads-up display
    ├── input.js               # Mouse/keyboard/touch
    ├── lobby.js               # Multiplayer lobby
    ├── world.js               # Map + minimap rendering
    └── 25+ more modules       # Weapons, vehicles, social, etc.
```

---

## 🔌 API Endpoints

| Category | Endpoints |
|----------|-----------|
| **Auth** | `POST /auth/register`, `POST /auth/login` |
| **Profile** | `GET /profile`, `POST /profile/name` |
| **Wallet** | `GET /economy/wallet`, `POST /economy/exchange` |
| **Shop** | `GET /shop/items`, `POST /shop/buy` |
| **Inventory** | `GET /inventory`, `POST /inventory/equip` |
| **Campaign** | `GET /story/state`, `POST /story/choice`, `GET /story/nodes` |
| **Sessions** | `POST /sessions/create`, `POST /sessions/join` |
| **WebSocket** | `GET /ws` (real-time game state) |
| **Ranked** | `GET /ranked/status`, `GET /ranked/leaderboard`, `POST /ranked/match` |
| **Missions** | `GET /missions`, `POST /missions/claim` |
| **Battle Pass** | `GET /battle-pass/status`, `POST /battle-pass/claim` |
| **Crates** | `GET /crates`, `POST /crates/open`, `GET /crates/history` |
| **Gunsmith** | `GET /attachments`, `POST /attachments/attach` |
| **Prestige** | `GET /prestige`, `POST /prestige/activate` |
| **Clans** | `GET /clans`, `POST /clans/create` |
| **Friends** | `GET /friends`, `POST /friends/add` |
| **Lobby** | `POST /lobby/create`, `GET /lobby/list`, `POST /lobby/join` |
| **Reports** | `POST /report` |
| **Moderation** | `POST /moderation/ban` |

---

## 🧪 Testing

```bash
# Unit-testable packages (no external deps)
cd server && go test ./internal/auth/... ./internal/game/... -v

# Integration tests (require Postgres + Redis running)
cd server && go test ./internal/httpserver/... -v

# Fuzz tests
cd server && go test ./internal/auth/ -fuzz=FuzzJWT

# Web client tests (Node.js only, no server needed)
cd client/web && node --test tests/*.test.mjs
```

---

## 🔐 Security

| Layer | Implementation |
|-------|---------------|
| Authentication | JWT access tokens, bcrypt password hashing |
| Rate Limiting | Redis-backed token bucket per endpoint |
| Input Validation | Server-side sanitization, type checking |
| Game State | Server-authoritative — client cannot spoof health/damage/XP |
| Anti-Cheat | Multi-layer detection + server verification |
| Headers | X-Frame-Options, X-Content-Type-Options, CSP |
| Database | Parameterized queries (no SQL injection) |

---

## 🎯 Roadmap

- [x] Core game loop (session management, tick, combat)
- [x] Campaign story engine (10 acts, 169 nodes)
- [x] PvP lobbies with map voting
- [x] PvE survival mode (wave-based)
- [x] Weapons system (60+ weapons, 13 categories)
- [x] Gunsmith attachments (6 slots, hidden stats)
- [x] Ranked seasons (SR tiers, leaderboard)
- [x] Battle pass (100 tiers)
- [x] Crate/lootbox system (pity mechanics)
- [x] Clan system with wars
- [x] Friend system + presence
- [x] Dual-currency economy
- [x] Killstreak/scorestreak system
- [x] Anti-cheat (server + client side)
- [ ] iOS client
- [ ] Push notifications
- [ ] In-app purchases
- [ ] Spectator mode
- [ ] Clan wars 2.0
- [ ] Weapon skins/camos
- [ ] Event system (seasonal)

---

## 📄 License

Proprietary — All rights reserved.
