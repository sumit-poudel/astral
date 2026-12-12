-- name: AddUserCategory :exec
INSERT INTO user_categories (uid, category_id) VALUES ($1, $2)
ON CONFLICT (uid, category_id) DO NOTHING;
