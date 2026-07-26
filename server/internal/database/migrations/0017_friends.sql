-- Friend system: friend requests, friendships, lobby invites, player search
-- Designed for mobile FPS: real-time friend management with presence tracking.

CREATE TABLE IF NOT EXISTS friendships (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    friend_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'accepted', 'blocked')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Prevent duplicate friendships (player1, player2)
    CONSTRAINT unique_friendship UNIQUE (player_id, friend_id),
    -- Prevent self-friending
    CONSTRAINT no_self_friend CHECK (player_id <> friend_id)
);

CREATE INDEX IF NOT EXISTS idx_friendships_player
    ON friendships (player_id, status);
CREATE INDEX IF NOT EXISTS idx_friendships_friend
    ON friendships (friend_id, status);

-- Lobby invites: player invites friend to join their lobby
CREATE TABLE IF NOT EXISTS lobby_invites (
    id BIGSERIAL PRIMARY KEY,
    lobby_id BIGINT NOT NULL,
    inviter_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    invitee_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'accepted', 'declined', 'expired')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    responded_at TIMESTAMPTZ,

    CONSTRAINT unique_pending_invite UNIQUE (inviter_id, invitee_id, lobby_id)
);

CREATE INDEX IF NOT EXISTS idx_lobby_invites_invitee
    ON lobby_invites (invitee_id, status);
CREATE INDEX IF NOT EXISTS idx_lobby_invites_lobby
    ON lobby_invites (lobby_id, status);
