package auth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"flowGopher/internal/database"
	"flowGopher/internal/gitlabTools"
	"flowGopher/internal/tools"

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

func GetGitlabOauthConfig() *oauth2.Config {
	return gitlabOauthConfig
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
	err_str := r.URL.Query().Get("error")
	if err_str != "" {
		err_desc := r.URL.Query().Get("error_description")
		log.Printf("GitLab OAuth error: %s", err_desc)
		http.Error(w, "GitLab OAuth error: "+err_desc, http.StatusBadRequest)
		return
	}

	cookie, err := r.Cookie("oauth_state")
	if err != nil || cookie == nil || r.URL.Query().Get("state") != cookie.Value {
		http.Error(w, "Missing or invalid oauth_state cookie", http.StatusBadRequest)
		return
	}

	code := r.URL.Query().Get("code")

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

	if err := RefreshGitlabToken(&user, w, r); err != nil {
		log.Printf("Failed to refresh GitLab token: %v", err)
		return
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

func RefreshGitlabToken(user *database.User, w http.ResponseWriter, r *http.Request) error {
	if !user.TokenExpiry.Before(time.Now()) {
		return nil
	}

	log.Printf("GitLab OAuth token expired, attempting refresh for user %s", user.Username)

	if user.RefreshToken == "" {
		if w != nil {
			http.Error(w, "OAuth token expired and no refresh token available. Please re-authenticate", http.StatusUnauthorized)
		}
		return fmt.Errorf("no refresh token available")
	}

	token := &oauth2.Token{
		AccessToken:  user.AccessToken,
		RefreshToken: user.RefreshToken,
		Expiry:       user.TokenExpiry,
	}

	newToken, err := gitlabOauthConfig.TokenSource(r.Context(), token).Token()
	if err != nil {
		log.Printf("Failed to refresh GitLab OAuth token: %v", err)
		if w != nil {
			http.Error(w, "Failed to refresh OAuth token. Please re-authenticate", http.StatusUnauthorized)
		}
		return fmt.Errorf("failed to refresh token: %w", err)
	}

	user.AccessToken = newToken.AccessToken
	user.RefreshToken = newToken.RefreshToken
	user.TokenExpiry = newToken.Expiry
	user.LastTokenRefresh = time.Now()

	if err := database.DB.Save(user).Error; err != nil {
		log.Printf("Failed to save refreshed tokens: %v", err)
		return fmt.Errorf("failed to save tokens: %w", err)
	}

	log.Printf("Successfully refreshed GitLab OAuth token for user %s", user.Username)
	return nil
}
