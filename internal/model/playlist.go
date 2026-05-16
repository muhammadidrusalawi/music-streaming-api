package model

import "time"

type Playlist struct {
	ID     string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name   string `gorm:"size:255;not null"`
	UserID string `gorm:"not null;index"`

	User  User
	Songs []PlaylistSong `gorm:"foreignKey:PlaylistID;constraint:OnDelete:CASCADE"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
