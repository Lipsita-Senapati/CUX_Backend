package service

import (
	"context"
	"errors"

	"github.com/you/content-aggregator/internal/domain"
	"github.com/you/content-aggregator/internal/providers"
)

type ContentService struct {
	factory *providers.ProviderFactory
}

func NewContentService(f *providers.ProviderFactory) *ContentService {
	return &ContentService{factory: f}
}

func (c *ContentService) Fetch(req []domain.ProviderRequest) (map[string]any, error) {
	if len(req) == 0 {
		return nil, errors.New("no providers requested")
	}

	result := make(map[string]any)

	for _, p := range req {
		provider := c.factory.GetProvider(p.Provider)
		if provider == nil {
			result[p.Provider] = map[string]any{
				"error": "unsupported provider",
			}
			continue
		}

		data, err := provider.FetchContent(context.Background(), p)
		if err != nil {
			// provider-specific error returned
			result[p.Provider] = map[string]any{
				"error": err.Error(),
			}
			continue
		}

		// success
		result[p.Provider] = data
	}

	return result, nil
}

