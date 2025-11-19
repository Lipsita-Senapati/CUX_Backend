package providers

import (
	"context"
	"time"

	"github.com/you/content-aggregator/internal/domain"
)

type Cache interface {
	Get(key string) (map[string][]domain.ContentItem, bool)
	Set(key string, val map[string][]domain.ContentItem, ttl time.Duration)
}

type CacheDecorator struct {
	inner ProviderStrategy
	cache Cache
}

func NewCacheDecorator(inner ProviderStrategy, cache Cache) ProviderStrategy {
	return &CacheDecorator{inner: inner, cache: cache}
}

func (c *CacheDecorator) FetchContent(ctx context.Context, req domain.ProviderRequest) (map[string][]domain.ContentItem, error) {
	key := "content:" + req.Provider + ":" + req.UserID

	if v, ok := c.cache.Get(key); ok {
		return v, nil
	}

	data, err := c.inner.FetchContent(ctx, req)
	if err == nil {
		c.cache.Set(key, data, 5*time.Minute)
	}

	return data, err
}
