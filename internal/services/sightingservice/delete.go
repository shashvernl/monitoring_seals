package sightingservice

import (
	"context"
	"fmt"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func (service *Service) DeleteSealSighting(
	ctx context.Context,
	id uint64,
) error {
	if id == 0 {
		return ErrInvalidSightingID
	}

	err := service.storage.DeleteSealSighting(ctx, id)
	if err != nil {
		return fmt.Errorf(
			"ошибка удаления наблюдения: %w",
			err,
		)
	}

	event := models.SealSightingEvent{
		EventType:  models.SealSightingDeleted,
		SightingID: id,
	}

	service.publishEvent(ctx, event)

	return nil
}
