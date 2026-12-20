package statisticsservice

import (
	"context"
	"fmt"
	"log"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func (service *Service) GetSealStatistics(
	ctx context.Context,
	filter models.SealSightingFilter,
) (*models.SealStatistics, error) {
	err := service.validateFilter(filter)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка валидации фильтра статистики: %w",
			err,
		)
	}

	statistics, found, version, cacheErr := service.cache.Get(
		ctx,
		filter,
	)

	if cacheErr != nil {
		log.Printf("ошибка чтения кэша: %v", cacheErr)
	} else if found {
		log.Println("Cache Hit: статистика получена из Redis")

		return statistics, nil
	} else {
		log.Println("Cache Miss: статистика отсутствует в Redis")
	}

	statistics, err = service.storage.GetSealStatistics(
		ctx,
		filter,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка получения статистики из PostgreSQL: %w",
			err,
		)
	}

	if cacheErr == nil {
		err = service.cache.Set(
			ctx,
			filter,
			statistics,
			version,
		)

		if err != nil {
			log.Printf(
				"ошибка сохранения статистики в кэш: %v",
				err,
			)
		}
	}

	return statistics, nil
}

func (service *Service) InvalidateStatistics(
	ctx context.Context,
) error {
	err := service.cache.Invalidate(ctx)
	if err != nil {
		return fmt.Errorf(
			"ошибка сброса кэша статистики: %w", err,
		)
	}

	return nil
}
