-- name: SendDM :one
WITH dm AS (
    INSERT INTO room (dm_key, last_message_at)
    VALUES (sqlc.arg(dm_key)::text, now())
    ON CONFLICT (dm_key) DO UPDATE SET last_message_at = now()
    RETURNING roomid
), participants AS (
    INSERT INTO room_participants (roomid, uid)
    SELECT roomid, sqlc.arg(sender)::int FROM dm
    UNION ALL
    SELECT roomid, sqlc.arg(recipient)::int FROM dm
    ON CONFLICT (roomid, uid) DO NOTHING
)
INSERT INTO conversation (roomid, uid, message)
SELECT roomid, sqlc.arg(sender)::int, sqlc.arg(message)::text FROM dm
RETURNING messageid, roomid, uid, message, created_at;

-- name: GetDMSidebar :many
SELECT
    r.roomid,
    r.last_message_at as last_time,
    u.name AS other_name,
    COALESCE((
        SELECT c.message FROM conversation c
        WHERE c.roomid = r.roomid
        ORDER BY c.messageid DESC
        LIMIT 1
    ), '')::text AS last_message
FROM room_participants me
JOIN room r ON r.roomid = me.roomid AND r.dm_key IS NOT NULL
JOIN room_participants other ON other.roomid = r.roomid AND other.uid <> me.uid
JOIN users u ON u.uid = other.uid
WHERE me.uid = $1
ORDER BY r.last_message_at DESC NULLS LAST, r.roomid DESC
LIMIT $2;

-- name: GetRoomPeer :one
SELECT u.uid, u.name, u.handle
FROM room_participants me
JOIN room_participants other ON other.roomid = me.roomid AND other.uid <> me.uid
JOIN users u ON u.uid = other.uid
WHERE me.roomid = $1 AND me.uid = $2;

-- name: GetDMRoomBetweenUsers :one
SELECT me.roomid
FROM room_participants me
JOIN room_participants other ON other.roomid = me.roomid AND other.uid <> me.uid
WHERE me.uid = $1 AND other.uid = $2;

-- name: GetRoomMessages :many
SELECT * FROM conversation
WHERE roomid = sqlc.arg(roomid)
ORDER BY messageid DESC
LIMIT sqlc.arg(lim)::int
OFFSET sqlc.arg(ofset)::int;

-- name: MarkRoomRead :exec
UPDATE room_participants rp
SET last_read_messageid = (
    SELECT COALESCE(MAX(c.messageid), 0) FROM conversation c
    WHERE c.roomid = rp.roomid
)
WHERE rp.roomid = $1 AND rp.uid = $2;
