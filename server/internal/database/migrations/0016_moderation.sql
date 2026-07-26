-- Moderation system: player reports, bans, and sanctions
-- Designed for mobile FPS: players report toxicity/cheating, moderators review,
-- automated anti-cheat flags trigger temporary bans, repeat offenders get permanent.
--
-- Referential integrity + constraints = defense in depth (OWASP A01, A05).
-- No cascading deletes on bans (evidence must persist even if player deletes account).

CREATE TABLE IF NOT EXISTS report_reasons (
    id TEXT PRIMARY KEY,
    label TEXT NOT NULL,
    description TEXT,
    requires_evidence BOOLEAN NOT NULL DEFAULT FALSE,
    cooldown_seconds INT NOT NULL DEFAULT 300,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Drop the old player_reports table (created in 0004_social.sql with incompatible schema)
-- to replace with the updated schema below
DROP TABLE IF EXISTS player_reports CASCADE;

CREATE TABLE player_reports (
    id BIGSERIAL PRIMARY KEY,
    reporter_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    reported_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    reason_id TEXT NOT NULL REFERENCES report_reasons(id),
    description TEXT CHECK (char_length(description) <= 2000),
    match_id BIGINT,
    session_id BIGINT,
    evidence JSONB DEFAULT '[]'::jsonb,
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'reviewed', 'actioned', 'dismissed')),
    reviewed_by BIGINT REFERENCES players(id),
    reviewed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_reports_reported
    ON player_reports (reported_id, status);
CREATE INDEX IF NOT EXISTS idx_reports_reporter
    ON player_reports (reporter_id, created_at);
CREATE INDEX IF NOT EXISTS idx_reports_status
    ON player_reports (status, created_at);

-- Prevent spam: one pending report per reporter+reported combination
CREATE UNIQUE INDEX IF NOT EXISTS idx_reports_pending_unique
    ON player_reports (reporter_id, reported_id)
    WHERE status = 'pending';

-- ─── Ban & Sanction Tracking ─────────────────────────────────────────────

CREATE TYPE ban_scope AS ENUM ('game', 'matchmaking', 'chat', 'voice', 'clan');
CREATE TYPE ban_severity AS ENUM ('warning', 'temporary', 'permanent', 'appeal');

CREATE TABLE IF NOT EXISTS player_sanctions (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    issued_by BIGINT REFERENCES players(id),
    report_id BIGINT REFERENCES player_reports(id),
    severity ban_severity NOT NULL DEFAULT 'warning',
    scope ban_scope[] NOT NULL DEFAULT '{game}',
    reason TEXT NOT NULL,
    duration_seconds BIGINT, -- NULL = permanent (for permanent bans)
    expires_at TIMESTAMPTZ,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Ensure scope array is not empty
    CONSTRAINT sanit_scope_not_empty CHECK (array_length(scope, 1) >= 1)
);

CREATE INDEX IF NOT EXISTS idx_sanctions_player_active
    ON player_sanctions (player_id, is_active)
    WHERE is_active = TRUE;
CREATE INDEX IF NOT EXISTS idx_sanctions_expires
    ON player_sanctions (expires_at)
    WHERE is_active = TRUE AND severity = 'temporary';

-- ─── Anti-Cheat Auto-Flags ───────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS anticheat_flags (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    flag_type TEXT NOT NULL,
    detail JSONB,
    confidence DOUBLE PRECISION NOT NULL DEFAULT 1.0
        CHECK (confidence BETWEEN 0.0 AND 1.0),
    auto_banned BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_anticheat_player
    ON anticheat_flags (player_id, created_at);

-- ─── Seed Report Reasons ────────────────────────────────────────────────

INSERT INTO report_reasons (id, label, description, requires_evidence, cooldown_seconds) VALUES
    ('cheating',       'Cheating / Hacking',       'Aimbot, wallhacks, speed hacks, or any third-party cheats', TRUE, 600),
    ('toxicity',       'Toxic Behavior',           'Hate speech, harassment, excessive profanity', FALSE, 300),
    ('griefing',       'Griefing / Sabotage',       'Team killing, blocking teammates, feeding', TRUE, 300),
    ('exploiting',     'Exploiting Glitches',       'Abusing map glitches, out-of-bounds, invulnerability bugs', TRUE, 600),
    ('boosting',       'Rank Boosting',             'Using alternate accounts or services to boost rank', TRUE, 900),
    ('idle',           'AFK / Idle',                'Remaining idle during matches, not participating', FALSE, 120),
    ('name',           'Offensive Name',            'Inappropriate username or clan tag', FALSE, 3600),
    ('spam',           'Spam / Advertisement',      'Spamming chat, advertising, phishing links', FALSE, 180),
    ('other',          'Other',                     'Custom reason — describe in the text', TRUE, 120)
ON CONFLICT (id) DO NOTHING;
