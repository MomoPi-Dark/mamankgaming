package redisclient

import (
	"context"
	"fmt"

	"github.com/MomoPi-Dark/boilerplate/pkg/configs"
	"github.com/MomoPi-Dark/boilerplate/pkg/utils"
	"github.com/fatih/color"
	"github.com/redis/go-redis/v9"
)

func New(cfg *configs.AppConfig) (*redis.Client, error) {
	log = log.WithPrefix("redis").WithPrefixColor(color.FgRed)

	addr := utils.GetAddress(cfg.Redis.Host, cfg.Redis.Port)

	rdb := redis.NewClient(&redis.Options{
		Addr:         addr.String(),
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		DialTimeout:  dialTimeout,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	})

	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.With(
		map[string]any{
			"host": addr.String(),
			"db":   cfg.Redis.DB,
		},
	).Info("Connected to Redis")

	return rdb, nil
}
