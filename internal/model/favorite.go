package model

import "time"

type Favorite struct {
	ID        string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    string `gorm:"not null;index"`
	YoutubeID string `gorm:"not null"`
	Title     string `gorm:"not null"`
	Artist    string `gorm:"not null"`

	User      User
	CreatedAt time.Time
}
