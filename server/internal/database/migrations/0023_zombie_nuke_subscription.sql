-- ═════════════════════════════════════════════════════════════════════
-- FRONTLINE COMMANDO — MIGRATION 0023
-- Zombie Survival + Nuclear Weapons + Premium Subscriptions
-- ═════════════════════════════════════════════════════════════════════

-- ─── Zombie Survival Runs ────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS zombie_survival_runs (
    player_id      BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    active         BOOLEAN NOT NULL DEFAULT FALSE,
    wave           INTEGER NOT NULL DEFAULT 0,
    loadout        TEXT NOT NULL DEFAULT 'assault',
    best_wave      INTEGER NOT NULL DEFAULT 0,
    total_kills    INTEGER NOT NULL DEFAULT 0,
    zombie_kills   INTEGER NOT NULL DEFAULT 0,
    special_kills  INTEGER NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ─── Player Subscriptions ────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS player_subscriptions (
    player_id               BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    tier                    TEXT NOT NULL DEFAULT 'free',
    started_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    auto_renew              BOOLEAN NOT NULL DEFAULT FALSE,
    last_daily_claim        TIMESTAMPTZ NOT NULL DEFAULT 'epoch',
    lifetime_days           INTEGER NOT NULL DEFAULT 0,
    consecutive_months      INTEGER NOT NULL DEFAULT 0,
    premium_crates_claimed  INTEGER NOT NULL DEFAULT 0,
    total_spent_usd         REAL NOT NULL DEFAULT 0,
    active                  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Index for finding expiring subscriptions (for renewal checks)
CREATE INDEX IF NOT EXISTS idx_subscriptions_expires
    ON player_subscriptions(expires_at)
    WHERE active = TRUE AND tier != 'free';

-- ─── Subscription Payment History ────────────────────────────────────

CREATE TABLE IF NOT EXISTS subscription_payments (
    id              BIGSERIAL PRIMARY KEY,
    player_id       BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    tier            TEXT NOT NULL,
    amount_usd      REAL NOT NULL,
    payment_method  TEXT NOT NULL DEFAULT 'unknown',
    transaction_id  TEXT,
    duration_days   INTEGER NOT NULL DEFAULT 30,
    status          TEXT NOT NULL DEFAULT 'completed',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sub_payments_player
    ON subscription_payments(player_id, created_at DESC);

-- ─── Player Progress: Zombie Survival Stats (lifetime) ──────────────

CREATE TABLE IF NOT EXISTS player_zombie_stats (
    player_id           BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    total_waves         INTEGER NOT NULL DEFAULT 0,
    total_kills         INTEGER NOT NULL DEFAULT 0,
    total_special_kills INTEGER NOT NULL DEFAULT 0,
    best_wave           INTEGER NOT NULL DEFAULT 0,
    total_runs          INTEGER NOT NULL DEFAULT 0,
    total_coins_earned  BIGINT NOT NULL DEFAULT 0,
    total_diamonds_earned BIGINT NOT NULL DEFAULT 0,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);
