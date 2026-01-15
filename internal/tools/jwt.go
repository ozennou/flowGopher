package tools

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}

func GenerateJWT(userID int64) (string, int, error) {
	secretKey := os.Getenv("JWT_SECRET")
	if secretKey == "" {
		return "", 0, fmt.Errorf("JWT_SECRET environment variable is not set")
	}

	expiryMins, err := strconv.Atoi(os.Getenv("JWT_EXPIRY_MINS"))
	if err != nil || expiryMins <= 0 {
		expiryMins = 1440
	}
	expiryDuration := time.Minute * time.Duration(expiryMins)
	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiryDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(secretKey))
	return signedToken, expiryMins, err
}

func GenerateRefreshToken(userID int64) (string, int, error) {
	secretKey := os.Getenv("JWT_SECRET")
	if secretKey == "" {
		return "", 0, fmt.Errorf("JWT_SECRET environment variable is not set")
	}

	// Refresh token has longer expiry (default 30 days)
	refreshExpiryDays, err := strconv.Atoi(os.Getenv("JWT_REFRESH_EXPIRY_DAYS"))
	if err != nil || refreshExpiryDays <= 0 {
		refreshExpiryDays = 30
	}
	expiryDuration := time.Hour * 24 * time.Duration(refreshExpiryDays)

	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiryDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(secretKey))
	return signedToken, refreshExpiryDays, err
}

func VerifyToken(tokenString string) (*Claims, error) {
	secret := []byte(os.Getenv("JWT_SECRET"))

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return secret, nil
	})

	if err != nil || token == nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, fmt.Errorf("invalid token claims")
}
