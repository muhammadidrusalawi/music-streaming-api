package response

import "time"

type PlaylistResponse struct {
	ID        string                 `json:"id"`
	Name      string                 `json:"name"`
	Songs     []PlaylistSongResponse `json:"songs,omitempty"`
	CreatedAt *time.Time             `json:"created_at,omitempty"`
	UpdatedAt *time.Time             `json:"updated_at,omitempty"`
}
