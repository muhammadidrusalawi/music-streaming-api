package model

import "time"

type User struct {
	ID       string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Username string `gorm:"size:255;not null;unique"`
	Password string `gorm:"not null"`

	Playlists []Playlist
	Favorites []Favorite
	History   []History

	CreatedAt time.Time
	UpdatedAt time.Time
}
