package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/you/content-aggregator/internal/domain"
	"go.uber.org/zap"
)

type ContentService interface {
	Fetch(req []domain.ProviderRequest) (map[string]any, error)
}

func NewRouter(s ContentService, logger *zap.Logger) http.Handler {
	r := chi.NewRouter()

	r.Post("/content", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var req []domain.ProviderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			logger.Error("invalid request body", zap.Error(err))
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON"})
			return
		}

		resp, err := s.Fetch(req)
		if err != nil {
			logger.Error("fetch failed", zap.Error(err))
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	})

	return r
}
