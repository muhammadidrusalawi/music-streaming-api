package stream

import (
	"context"
	"fmt"
	"os"

	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

type YouTubeProvider struct {
	service *youtube.Service
	apiKey  string
}

func NewYouTubeProvider() (*YouTubeProvider, error) {
	apiKey := os.Getenv("YOUTUBE_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("YOUTUBE_API_KEY environment variable not set")
	}

	ctx := context.Background()
	service, err := youtube.NewService(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube service: %w", err)
	}

	return &YouTubeProvider{
		service: service,
		apiKey:  apiKey,
	}, nil
}

func (p *YouTubeProvider) SearchSongs(ctx context.Context, query string, maxResults int64) ([]*youtube.SearchResult, error) {
	if maxResults <= 0 || maxResults > 50 {
		maxResults = 20
	}

	call := p.service.Search.List([]string{"snippet"}).
		Q(query).
		Type("video").
		VideoEmbeddable("true").
		VideoDuration("medium").
		MaxResults(maxResults)

	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("YouTube search failed: %w", err)
	}

	return response.Items, nil
}

func (p *YouTubeProvider) GetVideoDetails(ctx context.Context, videoId string) (*youtube.Video, error) {
	call := p.service.Videos.List([]string{"snippet", "contentDetails", "status"}).
		Id(videoId)

	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get video details: %w", err)
	}

	if len(response.Items) == 0 {
		return nil, fmt.Errorf("video not found")
	}

	return response.Items[0], nil
}

func (p *YouTubeProvider) CheckEmbeddable(ctx context.Context, videoId string) (bool, error) {
	video, err := p.GetVideoDetails(ctx, videoId)
	if err != nil {
		return false, err
	}
	return video.Status.Embeddable, nil
}
