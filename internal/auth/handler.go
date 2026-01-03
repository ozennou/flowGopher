package auth

import (
	"crypto/rand"
	"encoding/base64"
	"log"
	"net/http"
	"os"

	"flowGopher/internal/database"
	"flowGopher/internal/gitlabTools"

	"github.com/go-chi/chi/v5"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/gitlab"
)

var gitlabOauthConfig *oauth2.Config

func InitGitlabOauthConfig() {
	if os.Getenv("BASEURL") == "" || os.Getenv("GITLAB_CLIENT_ID") == "" || os.Getenv("GITLAB_CLIENT_SECRET") == "" {
		log.Fatal("Missing required environment variables for GitLab OAuth configuration")
	}

	gitlabOauthConfig = &oauth2.Config{
		RedirectURL:  os.Getenv("BASEURL") + "/auth/gitlab/callback",
		ClientID:     os.Getenv("GITLAB_CLIENT_ID"),
		ClientSecret: os.Getenv("GITLAB_CLIENT_SECRET"),
		Scopes:       []string{"read_user", "api", "read_repository", "write_repository"},
		Endpoint:     gitlab.Endpoint,
	}
}

func GetMeHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(UserKey).(*database.User)
	log.Printf("GetMeHandler: Retrieved user from context: %+v, ok: %v", user, ok)
	if !ok || user == nil {
		http.Error(w, "User not found in context", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := `{"gitlab_id": ` + string(rune(user.GitlabID)) + `, "email": "` + user.Email + `", "username": "` + user.Username + `"}`
	w.Write([]byte(response))
}

func MountHandler(r *chi.Mux) {
	r.Route("/auth", func(r chi.Router) {
		r.Get("/gitlab", GitlabLoginHandler)
		r.Get("/gitlab/callback", GitlabCallbackHandler)
	})
	r.Route("/api", func(r chi.Router) {
		r.Use(AuthMiddleware)

		r.Get("/me", GetMeHandler)
	})
}

func GitlabLoginHandler(w http.ResponseWriter, r *http.Request) {
	b := make([]byte, 32)
	rand.Read(b)
	state := base64.URLEncoding.EncodeToString(b)

	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		HttpOnly: true,
		Secure:   false, // false for localhost HTTP, set to true in production with HTTPS //TODO
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})

	url := gitlabOauthConfig.AuthCodeURL(state)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func GitlabCallbackHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("oauth_state")
	if err != nil || cookie == nil || r.URL.Query().Get("state") != cookie.Value {
		http.Error(w, "Missing or invalid oauth_state cookie", http.StatusBadRequest)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "No authorization code received", http.StatusBadRequest)
		return
	}

	token, err := gitlabOauthConfig.Exchange(r.Context(), code)
	if err != nil {
		log.Printf("Failed to exchange code for token: %v", err)
		http.Error(w, "Failed to exchange authorization code", http.StatusInternalServerError)
		return
	}

	log.Printf("Successfully obtained access token")

	git := gitlabTools.Connect(token.AccessToken)
	if git == nil {
		http.Error(w, "Failed to create GitLab client", http.StatusInternalServerError)
		return
	}

	UserInfo, err := gitlabTools.GetUserInfo(git)
	if err != nil {
		log.Printf("Failed to fetch user info: %v", err)
		http.Error(w, "Failed to fetch user info from GitLab", http.StatusInternalServerError)
		return
	}

	_, sessionToken, err := database.UpsertGitlabUser(UserInfo, token)
	if err != nil {
		http.Error(w, "Failed to upsert user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Authorization", "Bearer "+sessionToken)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message": "GitLab OAuth callback received successfully"}`))
}
