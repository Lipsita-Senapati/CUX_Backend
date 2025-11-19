package strategies

import (
	"context"

	"github.com/you/content-aggregator/internal/domain"
)

type TwitchStrategy struct{}

func NewTwitchStrategy() *TwitchStrategy {
	return &TwitchStrategy{}
}

func (t *TwitchStrategy) FetchContent(ctx context.Context, req domain.ProviderRequest) (map[string]any, error) {
	return map[string]any{
		"message": "twitch content ok",
	}, nil
}
