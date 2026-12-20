package redisstorage

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func (storage *Redis) Set(
	ctx context.Context,
	filter models.SealSightingFilter,
	statistics *models.SealStatistics,
	version uint64,
) error {
	if statistics == nil {
		return fmt.Errorf(
			"невозможно сохранить пустую статистику",
		)
	}
	key := buildStatisticsKey(filter, version)
	data, err := json.Marshal(statistics)
	if err != nil {
		return fmt.Errorf(
			"ошибка сериализации статистики: %w",
			err,
		)
	}
	err = storage.client.Set(
		ctx,
		key,
		data,
		storage.ttl,
	).Err()
	if err != nil {
		return fmt.Errorf(
			"ошибка сохранения статистики в Redis: %w",
			err,
		)
	}
	return nil
}
