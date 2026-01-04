package auth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"flowGopher/internal/database"
	"flowGopher/internal/gitlabTools"
	"flowGopher/internal/tools"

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
	if !ok || user == nil {
		http.Error(w, "User not found in context", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]interface{}{
		"gitlab_id": user.GitlabID,
		"email":     user.Email,
		"username":  user.Username,
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

func MountHandler(r *chi.Mux) {
	r.Route("/auth", func(r chi.Router) {
		r.Get("/gitlab", GitlabLoginHandler)
		r.Get("/gitlab/callback", GitlabCallbackHandler)
		r.Post("/refresh", RefreshTokenHandler)
	})
	r.Route("/api", func(r chi.Router) {
		r.Use(AuthMiddleware)

		r.Get("/me", GetMeHandler) //TODO remove this test endpoint later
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

	_, sessionToken, refreshToken, err := database.UpsertGitlabUser(UserInfo, token)
	if err != nil {
		http.Error(w, "Failed to upsert user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message":       "Authentication successful",
		"access_token":  sessionToken,
		"refresh_token": refreshToken,
	})
}

func RefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	var reqBody struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if reqBody.RefreshToken == "" {
		http.Error(w, "Refresh token is required", http.StatusBadRequest)
		return
	}

	claims, err := tools.VerifyToken(reqBody.RefreshToken)
	if err != nil {
		http.Error(w, "Invalid or expired refresh token", http.StatusUnauthorized)
		return
	}

	var user database.User
	err = database.DB.Where("gitlab_id = ? AND refresh_token_session = ? AND refresh_token_expiry > ?",
		claims.UserID,
		reqBody.RefreshToken,
		time.Now(),
	).First(&user).Error
	if err != nil {
		http.Error(w, "Invalid or expired refresh token", http.StatusUnauthorized)
		return
	}

	if user.TokenExpiry.Before(time.Now()) {
		RefreshGitlabToken(&user, w, r)
	}

	newSessionToken, expiryMins, err := tools.GenerateJWT(user.GitlabID)
	if err != nil {
		log.Printf("Failed to generate new JWT: %v", err)
		http.Error(w, "Failed to generate new session token", http.StatusInternalServerError)
		return
	}

	newRefreshToken, refreshDays, err := tools.GenerateRefreshToken(user.GitlabID)
	if err != nil {
		log.Printf("Failed to generate new refresh token: %v", err)
		http.Error(w, "Failed to generate new refresh token", http.StatusInternalServerError)
		return
	}

	user.SessionToken = newSessionToken
	user.SessionExpiry = time.Now().Add(time.Duration(expiryMins) * time.Minute)
	user.RefreshTokenSession = newRefreshToken
	user.RefreshTokenExpiry = time.Now().Add(time.Duration(refreshDays) * 24 * time.Hour)

	if err := database.DB.Save(&user).Error; err != nil {
		log.Printf("Failed to update user session: %v", err)
		http.Error(w, "Failed to update session", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message":       "Token refreshed successfully",
		"access_token":  newSessionToken,
		"refresh_token": newRefreshToken,
	})
}

func RefreshGitlabToken(user *database.User, w http.ResponseWriter, r *http.Request) {
	log.Printf("GitLab OAuth token expired, attempting refresh for user %s", user.Username)

	if user.RefreshToken == "" {
		http.Error(w, "OAuth token expired and no refresh token available. Please re-authenticate", http.StatusUnauthorized)
		return
	}

	token := &oauth2.Token{
		AccessToken:  user.AccessToken,
		RefreshToken: user.RefreshToken,
		Expiry:       user.TokenExpiry,
	}

	newToken, err := gitlabOauthConfig.TokenSource(r.Context(), token).Token()
	if err != nil {
		log.Printf("Failed to refresh GitLab OAuth token: %v", err)
		http.Error(w, "Failed to refresh OAuth token. Please re-authenticate", http.StatusUnauthorized)
		return
	}

	user.AccessToken = newToken.AccessToken
	user.RefreshToken = newToken.RefreshToken
	user.TokenExpiry = newToken.Expiry
	user.LastTokenRefresh = time.Now()

	log.Printf("Successfully refreshed GitLab OAuth token for user %s", user.Username)
}
