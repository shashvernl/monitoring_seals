package redisstorage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func (storage *Redis) getVersion(
	ctx context.Context,
) (uint64, error) {
	version, err := storage.client.Get(
		ctx,
		statisticsVersionKey,
	).Uint64()
	if errors.Is(err, redis.Nil) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf(
			"ошибка получения версии кэша: %w", err,
		)
	}
	return version, nil
}

func (storage *Redis) Get(
	ctx context.Context,
	filter models.SealSightingFilter,
) (*models.SealStatistics, bool, uint64, error) {
	version, err := storage.getVersion(ctx)
	if err != nil {
		return nil, false, 0, err
	}
	key := buildStatisticsKey(filter, version)
	data, err := storage.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, version, nil
	}
	if err != nil {
		return nil, false, version, fmt.Errorf(
			"ошибка получения статистики из Redis: %w",
			err,
		)
	}
	var statistics models.SealStatistics
	err = json.Unmarshal(data, &statistics)
	if err != nil {
		return nil, false, version, fmt.Errorf(
			"ошибка десериализации статистики: %w",
			err,
		)
	}

	return &statistics, true, version, nil
}
