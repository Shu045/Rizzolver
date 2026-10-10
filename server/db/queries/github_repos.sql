-- name: AddGitHubRepo :one
INSERT INTO github_repos (
    user_id,
    github_repo_id,
    repo_name,
    full_name,
    private
)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, github_repo_id)
DO UPDATE SET
    repo_name = EXCLUDED.repo_name,
    full_name = EXCLUDED.full_name,
    private = EXCLUDED.private
RETURNING *;

-- name: ListGitHubReposByUser :many
SELECT *
FROM github_repos
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: GetGitHubRepoByID :one
SELECT *
FROM github_repos
WHERE id = $1 AND user_id = $2
LIMIT 1;

-- name: DeleteGitHubRepo :exec
DELETE FROM github_repos
WHERE id = $1 AND user_id = $2;
