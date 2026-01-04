package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"flowGopher/internal/gitlabTools"
	"flowGopher/internal/tools"

	// gitlab "gitlab.com/gitlab-org/api/client-go"

	"golang.org/x/oauth2"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	var err error
	dbType := os.Getenv("DB_TYPE") // "sqlite" or "postgres"
	dsn := os.Getenv("DB_URL")     // Connection string

	switch dbType {
	case "postgres":
		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	case "sqlite":
		DB, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{}) //TODO
	default:
		log.Fatal("DB_TYPE not supported. Use 'postgres' or 'sqlite'")
	}

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	fmt.Printf("Connected to %s database\n", dbType)

	err = DB.AutoMigrate(&User{})
	if err != nil {
		log.Fatalf("Migration failed: %v", err)
	}
}

func UpsertGitlabUser(gitUser *gitlabTools.GitlabUser, token *oauth2.Token) (*User, string, string, error) {
	jwtToken, expiryMins, err := tools.GenerateJWT(gitUser.ID)
	if err != nil {
		log.Printf("Error generating JWT: %v", err)
		return nil, "", "", err
	}

	refreshToken, refreshDays, err := tools.GenerateRefreshToken(gitUser.ID)
	if err != nil {
		log.Printf("Error generating refresh token: %v", err)
		return nil, "", "", err
	}

	var user User
	err = DB.Where(User{GitlabID: gitUser.ID}).
		Assign(User{
			Email:               gitUser.Email,
			Username:            gitUser.Username,
			AccessToken:         token.AccessToken,
			RefreshToken:        token.RefreshToken,
			TokenExpiry:         token.Expiry,
			SessionToken:        jwtToken,
			SessionExpiry:       time.Now().Add(time.Duration(expiryMins) * time.Minute),
			RefreshTokenSession: refreshToken,
			RefreshTokenExpiry:  time.Now().Add(time.Duration(refreshDays) * 24 * time.Hour),
		}).
		FirstOrCreate(&user).Error

	if err != nil {
		log.Printf("Error upserting user: %v", err)
		return nil, "", "", err
	}

	return &user, jwtToken, refreshToken, nil
}
