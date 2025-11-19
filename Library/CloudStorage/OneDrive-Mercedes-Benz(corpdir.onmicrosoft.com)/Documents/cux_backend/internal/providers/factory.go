package providers

import (
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/you/content-aggregator/internal/providers/strategies"
	"github.com/you/content-aggregator/internal/providers/strategies/twitch"
	"github.com/you/content-aggregator/internal/providers/strategies/youtube"
)

type ProviderFactory struct {
	redis      *redis.Client
	logger     *zap.Logger
	youtubeKey string
}

func NewProviderFactory(redis *redis.Client, logger *zap.Logger, youtubeKey string) *ProviderFactory {
	return &ProviderFactory{
		redis:      redis,
		logger:     logger,
		youtubeKey: youtubeKey,
	}
}

func (f *ProviderFactory) GetProvider(name string) strategies.ProviderStrategy {
	switch name {
	case "youtube":
		return youtube.NewYouTubeStrategy(f.youtubeKey, f.logger)
	case "twitch":
		return twitch.NewTwitchStrategy()
	default:
		f.logger.Warn("unknown provider", zap.String("provider", name))
		return nil
	}
}
