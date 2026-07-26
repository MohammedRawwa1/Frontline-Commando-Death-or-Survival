-- ═════════════════════════════════════════════════════════════════════
-- FRONTLINE COMMANDO — MIGRATION 0024
-- Casino + Custom Game Modes + Map Config
-- ═════════════════════════════════════════════════════════════════════

-- ─── Casino: Jackpot Win History ──────────────────────────────────

CREATE TABLE IF NOT EXISTS casino_jackpot_wins (
    id          BIGSERIAL PRIMARY KEY,
    player_id   BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    amount      BIGINT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_casino_wins_player
    ON casino_jackpot_wins(player_id, created_at DESC);

-- ─── Casino: Betting History ──────────────────────────────────────

CREATE TABLE IF NOT EXISTS casino_bet_history (
    id              BIGSERIAL PRIMARY KEY,
    player_id       BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    game_type       TEXT NOT NULL,     -- coin_flip, dice_roll, slots, jackpot
    bet_amount      BIGINT NOT NULL,
    currency_type   TEXT NOT NULL,     -- war-cn or war-$$
    won             BOOLEAN NOT NULL DEFAULT FALSE,
    payout_amount   BIGINT NOT NULL DEFAULT 0,
    details         JSONB,            -- game-specific details (reels, roll, etc.)
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_casino_bets_player
    ON casino_bet_history(player_id, created_at DESC);

-- ─── Game Mode: Player Preferences ─────────────────────────────────

CREATE TABLE IF NOT EXISTS player_game_mode_prefs (
    player_id       BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    preferred_mode  TEXT NOT NULL DEFAULT 'ffa',
    preferred_map   TEXT NOT NULL DEFAULT 'bootleg',
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
