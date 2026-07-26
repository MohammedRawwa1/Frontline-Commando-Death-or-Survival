# Delivery Roadmap

## Phase 1 - Foundation (current)

- [x] Replace template README with project blueprint
- [x] Architecture documentation (6 layers)
- [x] Security baseline & OWASP Top 10 mapping
- [x] Game design document
- [x] Lore & worldbuilding document
- [x] Tracking issues for all phases
- [ ] Merge request review & merge to main

## Phase 2 - Backend

- [ ] Server scaffold: REST API (health, auth, player, progression endpoints)
- [ ] Authentication: OAuth2 flow + token validation, 2FA hooks
- [ ] Data layer: encrypted player data models, migrations
- [ ] Anti-cheat: server-side validation of client actions
- [ ] Telemetry ingestion endpoint
- [ ] Unit tests for all endpoints

## Phase 3 - Frontend

- [ ] Client scaffold (web/desktop shell with shared progression API client)
- [ ] Android client project skeleton
- [ ] Login / account sync UI
- [ ] Squad & skill tree UI shell
- [ ] Client-side input validation mirroring server rules
- [ ] Client unit tests

## Phase 4 - CI/CD & Security Hardening

- [ ] Full pipeline: build → test → security scan → staged rollout
- [ ] SAST, Secret Detection, Dependency Scanning, Container Scanning, DAST
- [ ] OWASP Top 10 control verification checklist in CI
- [ ] Staged rollout environments (staging → beta → production)
- [ ] Crash reporting & telemetry dashboards
- [ ] Release automation & versioning
