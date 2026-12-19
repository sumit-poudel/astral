-- +goose Up

CREATE TABLE IF NOT EXISTS room (
    roomid          TEXT PRIMARY KEY DEFAULT gen_random_uuid()::text,
    -- for DMs: "<min_uid>:<max_uid>", NULL for group rooms
    dm_key          TEXT UNIQUE,
    last_message_at TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS room_participants (
    roomid               TEXT NOT NULL,
    uid                  INT NOT NULL,
    last_read_messageid  BIGINT,
    joined_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_room_participants PRIMARY KEY (roomid, uid),

    CONSTRAINT fk_participant_room
        FOREIGN KEY (roomid)
        REFERENCES room(roomid)
        ON DELETE CASCADE,

    CONSTRAINT fk_participant_user
        FOREIGN KEY (uid)
        REFERENCES users(uid)
        ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS conversation (
    messageid   BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    roomid      TEXT NOT NULL,
    uid         INT NOT NULL,
    message     TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_conversation_message
        CHECK (length(btrim(message)) > 0 AND length(message) <= 2000),

    CONSTRAINT fk_conversation_room
        FOREIGN KEY (roomid)
        REFERENCES room(roomid)
        ON DELETE CASCADE,

    -- no ON DELETE: users are never hard-deleted, so this blocks it on purpose
    CONSTRAINT fk_conversation_user
        FOREIGN KEY (uid)
        REFERENCES users(uid)
);

-- history pagination: WHERE roomid = $1 AND messageid < $2 ORDER BY messageid DESC LIMIT 50
CREATE INDEX idx_conversation_room_msgid
    ON conversation (roomid, messageid DESC);

-- "which rooms is this user in"
CREATE INDEX idx_room_participants_uid
    ON room_participants (uid);

-- +goose Down

DROP TABLE IF EXISTS conversation;
DROP TABLE IF EXISTS room_participants;
DROP TABLE IF EXISTS room;
