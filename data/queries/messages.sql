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

-- name: CheckRoomExists :one
SELECT EXISTS (
    SELECT 1
    FROM room_participants
    WHERE roomid = $1
) AS exists;

-- name: AddRoomParticipant :exec
INSERT INTO room_participants (roomid, uid)
VALUES ($1, $2)
ON CONFLICT (roomid, uid) DO NOTHING;
