# Security Baseline & OWASP Top 10 Mapping

## Principles

1. **Authoritative server**: the client is never trusted; all gameplay-affecting actions are validated server-side.
2. **Defense in depth**: encryption, authentication, validation, and monitoring at every layer.
3. **Compliance by design**: GDPR/CCPA and Google Play policies enforced from day one.

## OWASP Top 10 (2021) Controls

| # | Risk | Control in this project |
|---|------|------------------------|
| A01 | Broken Access Control | Role-based access on all API endpoints; deny-by-default; server-side ownership checks on player resources |
| A02 | Cryptographic Failures | TLS 1.3 in transit, AES-256 at rest; no custom crypto; secrets in CI/CD variables, never in code |
| A03 | Injection | Parameterized queries only; input validation on all endpoints; SAST in pipeline |
| A04 | Insecure Design | Threat modeling per feature; authoritative server model; anti-cheat as a design constraint |
| A05 | Security Misconfiguration | Hardened defaults; no debug endpoints in production; IaC-reviewed configs |
| A06 | Vulnerable & Outdated Components | Dependency Scanning in CI; scheduled dependency updates |
| A07 | Identification & Auth Failures | OAuth2 + 2FA + biometrics; rate limiting; token expiry & rotation |
| A08 | Software & Data Integrity Failures | Play App Signing with key rotation; signed updates; protected branches & reviewed MRs |
| A09 | Security Logging & Monitoring Failures | Centralized logs; fraud detection; alerting on auth anomalies |
| A10 | Server-Side Request Forgery | Allow-list for outbound server requests; no user-controlled URLs fetched server-side |

## Pipeline Security Gates (Phase 4)

- SAST (static analysis)
- Secret Detection
- Dependency Scanning
- Container Scanning
- DAST against staging
- Merge blocked on critical findings

## Data Protection (GDPR/CCPA)

- Data minimization: collect only what gameplay/billing requires
- Consent management for analytics/telemetry
- Right to access & erasure endpoints
- Data retention policies per data class
- Encrypted cloud saves

## Anti-Cheat

- Server-side validation of movement, damage, loot, and economy actions
- Runtime integrity checks on clients
- Code obfuscation for client builds
- Telemetry-based anomaly detection (statistical outlier flagging)

## Reporting a Vulnerability

Open a confidential issue in this project with the `security` label.
