package model

import "time"

type PlaylistSong struct {
	ID         string `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	PlaylistID string `gorm:"not null;index"`
	YoutubeID  string `gorm:"not null"`
	Title      string `gorm:"not null"`
	Artist     string `gorm:"not null"`

	Playlist Playlist

	AddedAt time.Time
}
