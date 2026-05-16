package response

import "time"

type PlaylistSongResponse struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Artist    string     `json:"artist"`
	YoutubeID string     `json:"youtubeId"`
	AddedAt   *time.Time `json:"added_at,omitempty"`
}
