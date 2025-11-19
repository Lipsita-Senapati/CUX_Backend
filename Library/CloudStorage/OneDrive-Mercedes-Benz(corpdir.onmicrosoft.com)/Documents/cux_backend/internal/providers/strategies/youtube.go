package strategies

import (
	"context"

	"github.com/you/content-aggregator/internal/domain"
)

type YouTubeStrategy struct{}

func NewYouTubeStrategy() *YouTubeStrategy {
	return &YouTubeStrategy{}
}

func (y *YouTubeStrategy) FetchContent(ctx context.Context, req domain.ProviderRequest) (map[string]any, error) {
	return map[string]any{
		"message": "youtube content ok",
	}, nil
}
