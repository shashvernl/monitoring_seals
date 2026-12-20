package redisstorage

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	client *redis.Client
	ttl    time.Duration
}

func New(
	addr string,
	db int,
	ttl time.Duration,
) (*Redis, error) {
	if ttl <= 0 {
		return nil, fmt.Errorf(
			"время жизни кэша должно быть больше нуля",
		)
	}

	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		DB:           db,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 1 * time.Second,
		MaxRetries:   -1,
	})
	return &Redis{
		client: client,
		ttl:    ttl,
	}, nil
}

func (storage *Redis) Ping(ctx context.Context) error {
	err := storage.client.Ping(ctx).Err()
	if err != nil {
		return fmt.Errorf(
			"ошибка подключения к Redis: %w", err,
		)
	}
	return nil
}

func (storage *Redis) Close() error {
	return storage.client.Close()
}
