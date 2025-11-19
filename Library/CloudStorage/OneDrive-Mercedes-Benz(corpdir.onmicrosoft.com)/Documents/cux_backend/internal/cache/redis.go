package cache

import (
	"github.com/redis/go-redis/v9"
	"github.com/you/content-aggregator/internal/config"
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisClient(cfg *config.Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
}
