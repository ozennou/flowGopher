package middleware

import (
	"context"
	"net/http"
	"time"

	"flowGopher/internal/auth"
	"flowGopher/internal/database"
	"flowGopher/internal/tools"
)

type contextKey string

const UserKey contextKey = "user"

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header missing", http.StatusUnauthorized)
			return
		}

		const bearerPrefix = "Bearer "
		if len(authHeader) <= len(bearerPrefix) || authHeader[:len(bearerPrefix)] != bearerPrefix {
			http.Error(w, "Invalid Authorization header format", http.StatusUnauthorized)
			return
		}
		tokenString := authHeader[len(bearerPrefix):]

		claims, err := tools.VerifyToken(tokenString)
		if err != nil {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		var user database.User
		err = database.DB.Where("gitlab_id = ? AND session_token = ? AND session_expiry > ?",
			claims.UserID,
			tokenString,
			time.Now(),
		).First(&user).Error
		if err != nil {
			http.Error(w, "User not found or session invalid", http.StatusUnauthorized)
			return
		}

		if err := auth.RefreshGitlabToken(&user, nil, r); err != nil {
			http.Error(w, "Failed to refresh GitLab token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), UserKey, &user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
