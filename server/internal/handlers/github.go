package handlers

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"

	"github.com/Shu045/Rezzolver/internal/db"
	"github.com/Shu045/Rezzolver/internal/services"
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
	state, err := randomState()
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

	user, err := services.GetUser(ctx, token.AccessToken)
	if err != nil {
		http.Error(w, "Failed to fetch user", http.StatusNotFound)
		return
	}
	err = services.StoreUser(ctx, h.pool, user)
	if err != nil {
		http.Error(w, "Failed to create user : "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("ContentType", "text/plain")
	w.Write([]byte("Successfully logged in as " + user.Login))
}

func randomState() (string, error) {
	b := make([]byte, 32)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b), nil
}
