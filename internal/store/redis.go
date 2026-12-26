package store

import (
	"context"
	"fmt"
	"go-web-template/config"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewRedis(cfg config.RedisConfig) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Host + ":" + strconv.Itoa(cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
		// Every authenticated request waits for this: 5 dials, about 10s when Redis does not answer. A command retry repeats all 5
		DialTimeout:   2 * time.Second,
		DialerRetries: 5,
		MaxRetries:    -1,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Verify connection
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	return rdb, nil
}
