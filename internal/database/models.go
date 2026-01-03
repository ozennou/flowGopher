package database

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email            string `gorm:"uniqueIndex"`
	GitlabID         int    `gorm:"uniqueIndex"`
	Username         string
	AccessToken      string // Encrypted at rest //TODO
	RefreshToken     string // Encrypted at rest
	TokenExpiry      time.Time
	SessionToken     string `gorm:"uniqueIndex"` // JWT token for this app //TODO (stateless or not?)
	SessionExpiry    time.Time
	LastTokenRefresh time.Time
}
