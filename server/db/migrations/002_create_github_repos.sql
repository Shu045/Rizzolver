CREATE TABLE github_repos (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    github_repo_id BIGINT NOT NULL,
    repo_name TEXT NOT NULL,
    full_name TEXT NOT NULL,
    private BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (user_id, github_repo_id)
);

CREATE INDEX idx_github_repos_user_id
    ON github_repos(user_id);
