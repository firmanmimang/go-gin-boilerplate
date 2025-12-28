package auth

import "time"

type RefreshToken struct {
	ID        uint       `gorm:"primaryKey"`
	Token     string     `gorm:"size:512;uniqueIndex"`
	UserID    uint       `gorm:"index"`
	ExpiresAt time.Time  `gorm:"index"`
	RevokedAt *time.Time `gorm:"index"`
	UserAgent string     `gorm:"size:512"`
	Location  string     `gorm:"size:128"`
	CreatedAt time.Time
}
