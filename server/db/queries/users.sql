
-- name: CreateUser :one
INSERT INTO users (
    github_id,
    username,
    email,
    avatar_url
)
VALUES ($1, $2, $3, $4)
RETURNING *;


-- name: GetUserByID :one
SELECT *
FROM users
WHERE id = $1
LIMIT 1;


-- name: GetUserByGitHubID :one
SELECT *
FROM users
WHERE github_id = $1
LIMIT 1;

-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE email = $1
LIMIT 1;


-- name: ListUsers :many
SELECT *
FROM users
ORDER BY id DESC;


-- name: UpdateUser :one
UPDATE users
SET
    username = $2,
    email = $3,
    avatar_url = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING *;


-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;


-- name: UpsertUser :one
INSERT INTO users (github_id, username, email, avatar_url)
VALUES ($1, $2, $3, $4)
ON CONFLICT (github_id)
DO UPDATE SET
    username = EXCLUDED.username,
    email = EXCLUDED.email,
    avatar_url = EXCLUDED.avatar_url,
    updated_at = NOW()
RETURNING *;
