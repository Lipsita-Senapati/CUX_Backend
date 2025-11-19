package main

import (
	"net/http"

	"github.com/you/content-aggregator/internal/api"
	"github.com/you/content-aggregator/internal/cache"
	"github.com/you/content-aggregator/internal/config"
	"github.com/you/content-aggregator/internal/providers"
	"github.com/you/content-aggregator/internal/service"
	"github.com/you/content-aggregator/internal/util"

	"go.uber.org/zap"
)

func main() {
	// Initialize structured logger
	logger := util.NewLogger()

	// Load config (env, yaml, etc.)
	cfg := config.Load()

	// Initialize Redis client
	redisClient := cache.NewRedisClient(cfg)

	// Initialize provider factory
	providerFactory := providers.NewProviderFactory(redisClient, logger, cfg.YouTube.ApiKey)

	// Initialize content service layer
	contentService := service.NewContentService(providerFactory)

	// Setup router
	r := api.NewRouter(contentService, logger)

	logger.Info("server starting...", zap.String("port", cfg.HTTP.Port))

	// Start HTTP server
	if err := http.ListenAndServe(":"+cfg.HTTP.Port, r); err != nil {
		logger.Fatal("server failed", zap.Error(err))
	}
}
