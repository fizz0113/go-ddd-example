package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type Config struct {
	HostName string
	HostPort uint16
	Password string
	DB       int
}

func NewClient(cfg *Config) *redis.Client {
	addr := fmt.Sprintf("%s:%d", cfg.HostName, cfg.HostPort)
	redisClient := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	_, err := redisClient.Ping(context.Background()).Result()
	if err != nil {
		panic(err)
	}
	return redisClient
}
