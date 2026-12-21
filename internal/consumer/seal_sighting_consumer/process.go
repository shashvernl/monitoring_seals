package seal_sighting_consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

var ErrInvalidEvent = errors.New(
	"некорректное событие наблюдения",
)

const processTimeout = 5 * time.Second

func (consumer *Consumer) processMessage(
	ctx context.Context,
	message kafka.Message,
) error {
	var event models.SealSightingEvent

	err := json.Unmarshal(
		message.Value,
		&event,
	)
	if err != nil {
		return fmt.Errorf(
			"%w: ошибка десериализации JSON: %v",
			ErrInvalidEvent,
			err,
		)
	}

	if event.SightingID == 0 {
		return fmt.Errorf(
			"%w: отсутствует ID наблюдения",
			ErrInvalidEvent,
		)
	}

	switch event.EventType {
	case models.SealSightingCreated,
		models.SealSightingUpdated:

		if event.SpeciesID == 0 || event.RegionID == 0 {
			return fmt.Errorf(
				"%w: не указан вид или регион",
				ErrInvalidEvent,
			)
		}

	case models.SealSightingDeleted:
		// Для удаления достаточно ID наблюдения.

	default:
		return fmt.Errorf(
			"%w: неизвестный тип события %q",
			ErrInvalidEvent,
			event.EventType,
		)
	}

	ctx, cancel := context.WithTimeout(
		ctx,
		processTimeout,
	)
	defer cancel()

	err = consumer.service.InvalidateStatistics(ctx)
	if err != nil {
		return fmt.Errorf(
			"ошибка инвалидации кэша статистики: %w",
			err,
		)
	}

	return nil
}
