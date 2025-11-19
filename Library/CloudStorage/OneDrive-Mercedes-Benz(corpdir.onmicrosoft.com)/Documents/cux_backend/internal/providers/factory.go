package providers

import (
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/you/content-aggregator/internal/providers/strategies"
)

type ProviderFactory struct {
	redis  *redis.Client
	logger *zap.Logger
}

func NewProviderFactory(redis *redis.Client, logger *zap.Logger) *ProviderFactory {
	return &ProviderFactory{
		redis:  redis,
		logger: logger,
	}
}

func (f *ProviderFactory) GetProvider(name string) strategies.ProviderStrategy {
	switch name {
	case "youtube":
		return strategies.NewYouTubeStrategy()
	case "twitch":
		return strategies.NewTwitchStrategy()
	default:
		f.logger.Warn("unknown provider", zap.String("provider", name))
		return nil
	}
}
