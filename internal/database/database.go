package database

import (
	"fmt"
	"log"
	"os"

	gitlab "gitlab.com/gitlab-org/api/client-go"
	"flowGopher/internal/tools"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	tools.LoadEnv()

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

func SaveToken(git *gitlab.Client, token interface{}) {
	// username, email, err := gitlabTools.FetchUserInfoFromClaims(git)
	// if err != nil {
	// 	log.Printf("Failed to fetch user info: %v", err)
	// 	return
	// }

	// user := User{
	// 	Username:    username,
	// 	Email:       email,
	// 	AccessToken: token.AccessToken,
	// }
}
