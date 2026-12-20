package sightingservice

import (
	"context"
	"fmt"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func (service *Service) UpsertSealSighting(
	ctx context.Context,
	sighting *models.SealSighting,
) (uint64, error) {
	err := service.validateSighting(sighting)
	if err != nil {
		return 0, fmt.Errorf(
			"ошибка валидации наблюдения: %w", err,
		)
	}

	id, err := service.storage.UpsertSealSighting(
		ctx,
		sighting,
	)
	if err != nil {
		return 0, fmt.Errorf(
			"ошибка сохранения наблюдения: %w", err,
		)
	}

	return id, nil
}
