package github

import (
	"context"
	"errors"
	"net/http"

	"github.com/Shu045/Rezzolver/internal/db"
	"github.com/Shu045/Rezzolver/internal/utils"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"
)

type GitHubHandler struct {
	OAuth *oauth2.Config
	pool  *db.Queries
}

func NewGitHubHandler(oauth *oauth2.Config, pool *db.Queries) *GitHubHandler {
	return &GitHubHandler{OAuth: oauth, pool: pool}
}
func (h *GitHubHandler) Login(w http.ResponseWriter, r *http.Request) {
	state, err := utils.RandomState()
	if err != nil {
		http.Error(w, "Could not start login", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   600,
	})

	url := h.OAuth.AuthCodeURL(state)
	http.Redirect(w, r, url, http.StatusFound)
}

func (h *GitHubHandler) Callback(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("oauth_state")
	if err != nil || cookie.Value == "" || cookie.Value != r.URL.Query().Get("state") {
		http.Error(w, "Invalid login state", http.StatusBadRequest)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "oauth_state",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	if r.URL.Query().Get("error") != "" {
		http.Error(w, "GitHub login was cancelled", http.StatusBadRequest)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Missing authorization code", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	token, err := h.OAuth.Exchange(ctx, code)
	if err != nil {
		http.Error(w, "Login failed", http.StatusBadGateway)
		return
	}

	githubUser, err := GetUser(ctx, token.AccessToken)
	if err != nil {
		http.Error(w, "Failed to fetch user", http.StatusNotFound)
		return
	}
	existingUser, err := h.pool.GetUserByEmail(ctx, githubUser.Email)

	if err == nil {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("Successfully logged in as " + existingUser.Username))
		return
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	user, err := h.pool.CreateUser(ctx, db.CreateUserParams{
		GithubID:  githubUser.ID,
		Username:  githubUser.Login,
		Email:     githubUser.Email,
		AvatarUrl: githubUser.AvatarURL,
	})

	if err != nil {
		http.Error(w, "Failed to create user : "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("ContentType", "text/plain")
	w.Write([]byte("Successfully logged in as " + user.Username))
}
