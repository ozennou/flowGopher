package auth

import (
	"context"
	// "log"
	"net/http"

	"flowGopher/internal/database"
	"flowGopher/internal/tools"
)

type contextKey string

const UserKey contextKey = "user"

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Get the Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header missing", http.StatusUnauthorized)
			return
		}

		// 2. Check if it starts with "Bearer " and extract the token
		// (We need to strip the "Bearer " prefix)
		const bearerPrefix = "Bearer "
		if len(authHeader) <= len(bearerPrefix) || authHeader[:len(bearerPrefix)] != bearerPrefix {
			http.Error(w, "Invalid Authorization header format", http.StatusUnauthorized)
			return
		}
		tokenString := authHeader[len(bearerPrefix):]

		// 3. Verify the JWT signature using VerifyToken(tokenString)
		claims, err := tools.VerifyToken(tokenString)
		if err != nil {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		// 4. Query the DB: Find the User by the ID in the claims
		// and check if user.SessionToken == tokenString
		// (Assuming you have a function GetUserByID in your database package)
		var user database.User
		err = database.DB.Where("gitlab_id = ? AND session_token = ?", claims.UserID, tokenString).First(&user).Error
		if err != nil {
			http.Error(w, "User not found or session invalid", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), UserKey, &user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
