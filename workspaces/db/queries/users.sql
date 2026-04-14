-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByVKID :one
SELECT * FROM users WHERE vk_id = $1;

-- name: CreateUser :one
INSERT INTO users (vk_id, display_name, avatar_url, is_guest)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpsertUserByVKID :one
INSERT INTO users (vk_id, display_name, avatar_url)
VALUES ($1, $2, $3)
ON CONFLICT (vk_id) DO UPDATE SET
    display_name = EXCLUDED.display_name,
    avatar_url = EXCLUDED.avatar_url
RETURNING *;

-- name: CreateGuestUser :one
INSERT INTO users (display_name, avatar_url, is_guest)
VALUES ($1, $2, true)
RETURNING *;
