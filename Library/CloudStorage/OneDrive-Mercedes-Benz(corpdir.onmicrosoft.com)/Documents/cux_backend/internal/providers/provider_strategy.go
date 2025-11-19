package providers

import (
	"context"

	"github.com/you/content-aggregator/internal/domain"
)

type ProviderStrategy interface {
	FetchContent(ctx context.Context, req domain.ProviderRequest) (map[string][]domain.ContentItem, error)
}
