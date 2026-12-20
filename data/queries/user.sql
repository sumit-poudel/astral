-- name: LoginUser :one
SELECT uid, name, password, handle, bio FROM users WHERE email = $1;

-- name: SignupUser :one
INSERT INTO users (name,email,password,handle) VALUES ($1,$2,$3,$4) RETURNING uid ;

-- name: CheckUserExists :one
SELECT
    EXISTS (SELECT 1 FROM users u WHERE u.email = $1) AS email_exists,
    EXISTS (SELECT 1 FROM users u WHERE u.handle = $2) AS handle_exists;

-- name: FetchUser :one
SELECT uid, name, handle FROM users WHERE uid = $1;

-- name: FetchUserByHandle :one
SELECT uid, name, handle FROM users WHERE handle = $1;

-- name: GetPublicProfile :one
SELECT u.uid, u.name, u.handle, u.bio,
       (SELECT COUNT(*) FROM product p WHERE p.seller_id = u.uid) AS asset_count,
       (SELECT COUNT(*) FROM sales s JOIN product p ON p.pid = s.pid
         WHERE p.seller_id = u.uid AND s.is_paid) AS sales_count
FROM users u
WHERE u.handle = $1;

-- name: UpdateProfile :exec
UPDATE users
SET name = $1, handle = $2, bio = $3
WHERE uid = $4;

-- name: HandleTakenByOther :one
SELECT EXISTS (
    SELECT 1 FROM users u
    WHERE u.handle = $1 AND u.uid <> $2
);
