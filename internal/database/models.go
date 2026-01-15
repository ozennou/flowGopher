package database

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email               string `gorm:"uniqueIndex"`
	GitlabID            int64  `gorm:"uniqueIndex"`
	Username            string
	AccessToken         string // GitLab OAuth access token (encrypted at rest) //TODO
	RefreshToken        string // GitLab OAuth refresh token (encrypted at rest) //TODO
	TokenExpiry         time.Time
	SessionToken        string    `gorm:"uniqueIndex"` // JWT access token for this app
	SessionExpiry       time.Time // JWT expiry
	RefreshTokenSession string    `gorm:"uniqueIndex"` // JWT refresh token for this app
	RefreshTokenExpiry  time.Time // Refresh token expiry (longer than session)
	LastTokenRefresh    time.Time
}

type Subscription struct {
	gorm.Model
	UserID      int64  `gorm:"uniqueIndex:idx_user_project"`
	ProjectID   int    `gorm:"uniqueIndex:idx_user_project"`
	ProjectPath string `gorm:"index"`
	WebhookID   int64
}
