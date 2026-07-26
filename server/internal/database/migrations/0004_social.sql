-- ═══════════════════════════════════════════════════════════════════
-- FRONTLINE COMMANDO — SOCIAL, MODERATION & SEMAPHORE STATE
-- ═══════════════════════════════════════════════════════════════════
--
-- This migration creates the player-to-player social layer:
--   • player_bans        — tiered ban system (chat, matchmaking, full)
--   • player_reports     — report categories + custom inline text
--   • player_suggestions — bug reports / feature requests / feedback
--   • player_friends     — bidirectional friend list
--   • player_invites     — party/game invites with expiry
--   • player_parties     — semaphore-locked party state machine
--   • player_online      — real-time online status tracking
--   • player_search_idx  — full-text search for friend invites
--
-- Semaphore approach: each party has a state field (tinyint)
-- that only one player can transition at a time via advisory lock.
-- ═══════════════════════════════════════════════════════════════════

-- ─── 1. PLAYER BANS (Tiered) ───────────────────────────────────────

CREATE TYPE ban_tier AS ENUM (
  'chat',           -- cannot send chat messages (24h-7d)
  'matchmaking',    -- cannot queue for matches (48h-14d)
  'trade',           -- cannot use shop/exchange (7d-30d)
  'full'            -- all features locked (permanent or timed)
);

CREATE TABLE player_bans (
  id            BIGSERIAL PRIMARY KEY,
  player_id     BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
  issued_by     BIGINT NOT NULL REFERENCES players(id),       -- moderator/admin
  tier          ban_tier NOT NULL DEFAULT 'chat',
  reason        TEXT NOT NULL,
  evidence      TEXT,                                          -- optional: match ID, chat log excerpt
  expires_at    TIMESTAMPTZ,                                   -- NULL = permanent
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  lifted_at     TIMESTAMPTZ,                                   -- when manually lifted
  lifted_by     BIGINT REFERENCES players(id),                 -- who lifted it

  CONSTRAINT unique_active_ban UNIQUE (player_id, tier)  -- one active ban per tier per player
);

CREATE INDEX idx_bans_player ON player_bans(player_id, lifted_at);
CREATE INDEX idx_bans_expires ON player_bans(expires_at) WHERE expires_at IS NOT NULL;

-- ─── 2. PLAYER REPORTS ─────────────────────────────────────────────

CREATE TYPE report_category AS ENUM (
  'cheating',        -- aimbot, wallhack, speed hack
  'harassment',      -- hate speech, threats, toxicity
  'griefing',        -- team killing, throwing matches
  'exploiting',      -- abusing bugs, unintended mechanics
  'offensive_name',  -- inappropriate username/clan name
  'custom'           -- player-typed custom reason (inline text)
);

CREATE TABLE player_reports (
  id            BIGSERIAL PRIMARY KEY,
  reporter_id   BIGINT NOT NULL REFERENCES players(id),
  target_id     BIGINT NOT NULL REFERENCES players(id),
  category      report_category NOT NULL,
  custom_reason TEXT,                              -- required if category = 'custom'; max 500 chars
  match_id      BIGINT,                            -- optional: the match where the incident occurred
  evidence      TEXT,                              -- optional: text transcript, screenshot URL
  status        TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','reviewed','actioned','dismissed')),
  reviewed_by   BIGINT REFERENCES players(id),     -- moderator who reviewed this
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  resolved_at   TIMESTAMPTZ
);

CREATE INDEX idx_reports_status ON player_reports(status, created_at);
CREATE INDEX idx_reports_target ON player_reports(target_id, created_at);

-- ─── 3. PLAYER SUGGESTIONS ─────────────────────────────────────────

CREATE TYPE suggestion_category AS ENUM (
  'bug_report',       -- something is broken
  'feature_request',  -- new feature idea
  'gameplay',         -- balance, map, weapon tuning
  'performance',      -- lag, crashes, FPS issues
  'ui_ux',            -- interface, usability
  'other'             -- catch-all
);

CREATE TABLE player_suggestions (
  id            BIGSERIAL PRIMARY KEY,
  player_id     BIGINT NOT NULL REFERENCES players(id),
  category      suggestion_category NOT NULL,
  title         VARCHAR(120) NOT NULL,
  body          TEXT NOT NULL,                     -- inline text input (touch keyboard)
  attachments   TEXT,                              -- optional: comma-separated URLs
  status        TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open','under_review','planned','implemented','declined')),
  votes         INT NOT NULL DEFAULT 0,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_suggestions_status ON player_suggestions(status, votes DESC);
CREATE INDEX idx_suggestions_player ON player_suggestions(player_id);

-- ─── 4. PLAYER FRIENDS (Bidirectional) ─────────────────────────────

CREATE TYPE friend_status AS ENUM (
  'pending',      -- friend request sent, awaiting acceptance
  'accepted',     -- mutual friendship
  'blocked'       -- blocked (one-way: requester blocked the target)
);

CREATE TABLE player_friends (
  requester_id  BIGINT NOT NULL REFERENCES players(id),
  target_id     BIGINT NOT NULL REFERENCES players(id),
  status        friend_status NOT NULL DEFAULT 'pending',
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),

  PRIMARY KEY (requester_id, target_id),
  CHECK (requester_id != target_id)  -- cannot friend yourself
);

CREATE INDEX idx_friends_target ON player_friends(target_id, status);
CREATE INDEX idx_friends_requester ON player_friends(requester_id, status);

-- ─── 5. PLAYER INVITES (Party/Game) ────────────────────────────────

CREATE TYPE invite_type AS ENUM (
  'party',       -- invite to join a party
  'game',        -- invite to join a specific game session
  'clan'         -- invite to join a clan
);

CREATE TABLE player_invites (
  id            BIGSERIAL PRIMARY KEY,
  inviter_id    BIGINT NOT NULL REFERENCES players(id),
  invitee_id    BIGINT NOT NULL REFERENCES players(id),
  type          invite_type NOT NULL,
  target_id     BIGINT,                            -- party_id, session_id, or clan_id
  message       VARCHAR(200),                      -- optional custom message ("Join my squad!")
  status        TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','accepted','declined','expired','cancelled')),
  expires_at    TIMESTAMPTZ NOT NULL DEFAULT (now() + interval '60 seconds'),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  responded_at  TIMESTAMPTZ
);

CREATE INDEX idx_invites_invitee ON player_invites(invitee_id, status, expires_at);
CREATE INDEX idx_invites_inviter ON player_invites(inviter_id, created_at DESC);

-- ─── 6. PLAYER PARTIES (Semaphore-Locked State Machine) ─────────────

CREATE TYPE party_state AS ENUM (
  'idle',         -- party created, waiting for members
  'inviting',     -- actively sending/receiving invites
  'ready',        -- all members ready to start matchmaking
  'matchmaking',  -- in queue for a match
  'in_game',      -- party members are in an active game
  'disbanded'     -- party has been dissolved
);

CREATE TABLE player_parties (
  id            BIGSERIAL PRIMARY KEY,
  leader_id     BIGINT NOT NULL REFERENCES players(id),
  state         party_state NOT NULL DEFAULT 'idle',
  min_players   INT NOT NULL DEFAULT 2,
  max_players   INT NOT NULL DEFAULT 4,
  invite_only   BOOLEAN NOT NULL DEFAULT TRUE,     -- TRUE = only invited players can join
  game_mode     TEXT,                               -- optional: preferred game mode
  map_vote      TEXT,                               -- optional: voted map
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_parties_state ON player_parties(state);

CREATE TABLE party_members (
  party_id      BIGINT NOT NULL REFERENCES player_parties(id) ON DELETE CASCADE,
  player_id     BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
  is_leader     BOOLEAN NOT NULL DEFAULT FALSE,
  is_ready      BOOLEAN NOT NULL DEFAULT FALSE,
  joined_at     TIMESTAMPTZ NOT NULL DEFAULT now(),

  PRIMARY KEY (party_id, player_id)
);

CREATE INDEX idx_party_members_player ON party_members(player_id);

-- ─── 7. PLAYER ONLINE STATUS ───────────────────────────────────────

CREATE TABLE player_online (
  player_id     BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
  is_online     BOOLEAN NOT NULL DEFAULT FALSE,
  current_party_id BIGINT REFERENCES player_parties(id),
  current_session_id BIGINT,                       -- game session ID, if in-game
  last_seen_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  status_text   VARCHAR(100),                      -- custom status ("In Combat", "AFK", "In Menu")
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_online_status ON player_online(is_online) WHERE is_online = TRUE;

-- ─── 8. PLAYER SEARCH INDEX ────────────────────────────────────────

CREATE TABLE player_search_idx (
  player_id     BIGINT PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
  username      VARCHAR(32) NOT NULL,
  username_lower VARCHAR(32) NOT NULL,             -- lowercase for case-insensitive search
  faction       VARCHAR(32),
  level         INT NOT NULL DEFAULT 1,
  is_online     BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX idx_search_username ON player_search_idx(username_lower);
