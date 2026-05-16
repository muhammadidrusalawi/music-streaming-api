package model

type Song struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Artist    string `json:"artist"`
	YoutubeID string `json:"youtubeId"`
}
