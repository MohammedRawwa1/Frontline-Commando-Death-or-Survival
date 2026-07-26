-- Migration 0005: Social Systems (Chat, Clan Join Requests, Voice)
--
-- Adds tables for:
--   - chat_messages: persistent chat history for global, team, clan channels
--   - clan_join_requests: player join requests for clans with approval workflow

BEGIN;

-- ─── Chat Messages ─────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS chat_messages (
    id          BIGSERIAL PRIMARY KEY,
    channel     TEXT NOT NULL DEFAULT 'global',   -- global, team, clan, whisper, system
    sender_id   BIGINT NOT NULL DEFAULT 0,
    sender      TEXT NOT NULL DEFAULT 'SYSTEM',
    content     TEXT NOT NULL,
    team        INT NOT NULL DEFAULT 0,
    clan_id     BIGINT NOT NULL DEFAULT 0,
    recipient_id BIGINT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_chat_messages_channel ON chat_messages(channel, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_chat_messages_clan ON chat_messages(clan_id, created_at DESC) WHERE channel = 'clan';

-- ─── Clan Join Requests ────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS clan_join_requests (
    id           BIGSERIAL PRIMARY KEY,
    clan_id      BIGINT NOT NULL REFERENCES clans(id) ON DELETE CASCADE,
    player_id    BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    username     TEXT NOT NULL DEFAULT '',
    status       TEXT NOT NULL DEFAULT 'pending', -- pending, approved, rejected
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    responded_at TIMESTAMPTZ,
    UNIQUE(clan_id, player_id, status)
);

CREATE INDEX IF NOT EXISTS idx_clan_join_requests_clan ON clan_join_requests(clan_id, status);
CREATE INDEX IF NOT EXISTS idx_clan_join_requests_player ON clan_join_requests(player_id);

COMMIT;
