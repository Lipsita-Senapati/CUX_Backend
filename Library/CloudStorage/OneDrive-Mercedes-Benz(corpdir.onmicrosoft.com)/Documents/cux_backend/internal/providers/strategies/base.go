package strategies

import (
	"context"

	"github.com/you/content-aggregator/internal/domain"
)

type ProviderStrategy interface {
	FetchContent(ctx context.Context, req domain.ProviderRequest) (map[string]any, error)
}
