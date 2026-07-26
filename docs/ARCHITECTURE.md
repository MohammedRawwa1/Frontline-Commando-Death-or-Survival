# Technical Architecture

Six-layer architecture for Frontline Commando: Death or Survival.

## 1. Client Layer

- Android app + desktop client with shared progression
- GPU-optimized rendering, adaptive performance scaling (Android 8.0–16.0)
- AR overlays, haptic feedback, cloud streaming support
- Thin client principle: no trusted game state on the client

## 2. Server Layer

- Secure REST/WebSocket APIs behind an API gateway
- Matchmaking service
- Anti-cheat validation service (authoritative server model)
- Cloud saves with conflict resolution
- AI-driven NPC behavior services

## 3. Database Layer

- Encrypted storage (at rest) for player data, telemetry, and transactions
- Separate stores: player profiles, match history, telemetry events, billing records
- Principle of least privilege for all service accounts

## 4. Security Layer

- End-to-end encryption (TLS 1.3 in transit, AES-256 at rest)
- OAuth2 + biometrics + two-factor authentication
- Runtime integrity checks & code obfuscation on clients
- GDPR/CCPA compliance: data minimization, right to erasure, consent management
- Google Play Billing / PayPal / carrier billing via PCI-compliant processors only
- Play App Signing with key rotation

See [SECURITY.md](SECURITY.md) for the OWASP Top 10 mapping.

## 5. Deployment Layer

- GitLab CI/CD pipelines: automated builds, testing, staged rollouts
- Environments: staging → beta channel → production
- A/B testing via feature flags
- Secure caching for assets, updates, and transactions (CDN with signed URLs)

## 6. Monitoring Layer

- Crash reporting (Crashlytics or equivalent)
- Fraud detection on transactions and gameplay telemetry
- Telemetry dashboards for balancing, engagement, and live ops
- Alerting on anomalies (auth failures, cheat signals, error spikes)

## Data Flow

```
Client (Android/Desktop)
   │  TLS 1.3, OAuth2 tokens
   ▼
API Gateway ──► Auth Service (OAuth2/2FA)
   │
   ├──► Game API (progression, loot, crafting)
   ├──► Matchmaking Service
   ├──► Anti-Cheat Validator (authoritative checks)
   └──► Telemetry Ingest ──► Dashboards / Fraud Detection
   │
   ▼
Encrypted Database Layer (players / matches / billing / telemetry)
```
