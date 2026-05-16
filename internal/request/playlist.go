package request

type CreatePlaylistRequest struct {
	Name string `json:"name" validate:"required,max=255"`
}

type UpdatePlaylistRequest struct {
	Name *string `json:"name" validate:"omitempty,max=255"`
}

type AddSongToPlaylistRequest struct {
	YoutubeID string `json:"youtube_id" validate:"required"`
	Title     string `json:"title" validate:"required"`
	Artist    string `json:"artist" validate:"required"`
}
