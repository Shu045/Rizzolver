package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Shu045/Rezzolver/internal/db"
)

type GitHubProfile struct {
	ID        int64   `json:"id"`
	Login     string  `json:"login"`
	Email     *string `json:"email"`
	AvatarURL *string `json:"avatar_url"`
}

func GetUser(ctx context.Context, accessToken string) (*GitHubProfile, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var profile GitHubProfile
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return nil, err
	}

	return &profile, nil
}

func StoreUser(ctx context.Context, queries *db.Queries, profile *GitHubProfile) error {
	_, err := queries.CreateUser(ctx, db.CreateUserParams{
		GithubID:  profile.ID,
		Username:  profile.Login,
		Email:     profile.Email,
		AvatarUrl: profile.AvatarURL,
	})

	return err
}
