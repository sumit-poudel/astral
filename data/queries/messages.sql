-- name: GetDMSidebar :many
SELECT
    r.roomid,
    r.last_message_at,
    u.uid   AS other_uid,
    u.name  AS other_name,
    COALESCE(lm.message, '') AS last_message,
    (
        SELECT COUNT(*)
        FROM conversation c
        WHERE c.roomid = r.roomid
          AND c.uid <> me.uid
          AND c.messageid > COALESCE(me.last_read_messageid, 0)
    ) AS unread
FROM room_participants me
JOIN room r ON r.roomid = me.roomid AND r.dm_key IS NOT NULL
JOIN room_participants other ON other.roomid = r.roomid AND other.uid <> me.uid
JOIN users u ON u.uid = other.uid
LEFT JOIN LATERAL (
    SELECT message
    FROM conversation
    WHERE roomid = r.roomid
    ORDER BY messageid DESC
    LIMIT 1
) lm ON true
WHERE me.uid = $1
ORDER BY r.last_message_at DESC NULLS LAST, r.roomid DESC
LIMIT $2 OFFSET $3;

-- name: GetOrCreateDMRoom :one
INSERT INTO room (dm_key)
VALUES ($1)
ON CONFLICT (dm_key) DO UPDATE SET dm_key = EXCLUDED.dm_key
RETURNING roomid;

-- name: AddRoomParticipant :exec
INSERT INTO room_participants (roomid, uid)
VALUES ($1, $2)
ON CONFLICT (roomid, uid) DO NOTHING;

-- name: InsertConversationMessage :one
INSERT INTO conversation (roomid, uid, message)
VALUES ($1, $2, $3)
RETURNING messageid, roomid, uid, message, created_at;

-- name: UpdateRoomLastMessage :exec
UPDATE room
SET last_message_at = $2
WHERE roomid = $1;

-- name: GetRoomMessages :many
SELECT messageid, roomid, uid, message, created_at
FROM (
    SELECT messageid, roomid, uid, message, created_at
    FROM conversation
    WHERE roomid = $1
    ORDER BY messageid DESC
    LIMIT $2
) recent
ORDER BY messageid ASC;

-- name: IsRoomParticipant :one
SELECT EXISTS (
    SELECT 1
    FROM room_participants
    WHERE roomid = $1 AND uid = $2
) AS is_participant;

-- name: MarkRoomRead :exec
UPDATE room_participants rp
SET last_read_messageid = COALESCE(
    (SELECT MAX(c.messageid) FROM conversation c WHERE c.roomid = $1), 0
)
WHERE rp.roomid = $1 AND rp.uid = $2;

-- name: GetRoomPeer :one
SELECT u.uid, u.name, u.handle
FROM room_participants rp
JOIN users u ON u.uid = rp.uid
WHERE rp.roomid = $1 AND rp.uid <> $2
LIMIT 1;
