package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/muhammadidrusalawi/soundtify/internal/model"
	"github.com/muhammadidrusalawi/soundtify/provider/cache"
	"github.com/muhammadidrusalawi/soundtify/provider/stream"
)

var youtubeProvider *stream.YouTubeProvider

func SetYouTubeProvider(yp *stream.YouTubeProvider) {
	youtubeProvider = yp
}

func SearchSong(query string) ([]model.Song, error) {
	if youtubeProvider == nil {
		return nil, errors.New("youtube provider not initialized")
	}

	ctx := context.Background()
	cacheKey := "search:" + query

	val, err := cache.Client.Get(ctx, cacheKey).Result()
	if err == nil {
		var songs []model.Song
		if err := json.Unmarshal([]byte(val), &songs); err == nil {
			return songs, nil
		}
	}

	results, err := youtubeProvider.SearchSongs(ctx, query, 20)
	if err != nil {
		return nil, err
	}

	var songs []model.Song
	for _, item := range results {
		songs = append(songs, model.Song{
			ID:        item.Id.VideoId,
			Title:     item.Snippet.Title,
			Artist:    item.Snippet.ChannelTitle,
			YoutubeID: item.Id.VideoId,
		})
	}

	if data, err := json.Marshal(songs); err == nil {
		cache.Client.Set(ctx, cacheKey, data, 3600*time.Second)
	}

	return songs, nil
}

func GetPodcasts() ([]model.Song, error) {
	if youtubeProvider == nil {
		return nil, errors.New("youtube provider not initialized")
	}

	ctx := context.Background()
	cacheKey := "podcasts"

	val, err := cache.Client.Get(ctx, cacheKey).Result()
	if err == nil {
		var songs []model.Song
		if err := json.Unmarshal([]byte(val), &songs); err == nil {
			return songs, nil
		}
	}

	results, err := youtubeProvider.SearchSongs(ctx, "podcast", 50)
	if err != nil {
		return nil, err
	}

	songs := make([]model.Song, 0, len(results))
	for _, item := range results {
		songs = append(songs, model.Song{
			ID:        item.Id.VideoId,
			Title:     item.Snippet.Title,
			Artist:    item.Snippet.ChannelTitle,
			YoutubeID: item.Id.VideoId,
		})
	}

	if data, err := json.Marshal(songs); err == nil {
		cache.Client.Set(ctx, cacheKey, data, 12*time.Hour)
	}

	return songs, nil
}
