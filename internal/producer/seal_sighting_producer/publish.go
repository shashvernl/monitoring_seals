package seal_sighting_producer

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

const publishTimeout = 5 * time.Second

func (producer *Producer) Publish(
	ctx context.Context,
	event models.SealSightingEvent,
) error {
	if err := validateEvent(event); err != nil {
		return fmt.Errorf(
			"ошибка валидации события: %w",
			err,
		)
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf(
			"ошибка сериализации события наблюдения: %w",
			err,
		)
	}

	message := kafka.Message{
		Key: []byte(
			strconv.FormatUint(event.SightingID, 10),
		),
		Value: data,
		Time:  time.Now().UTC(),
	}

	ctx, cancel := context.WithTimeout(
		ctx,
		publishTimeout,
	)
	defer cancel()

	err = producer.writer.WriteMessages(
		ctx,
		message,
	)
	if err != nil {
		return fmt.Errorf(
			"ошибка отправки события наблюдения в Kafka: %w",
			err,
		)
	}

	return nil
}

func validateEvent(event models.SealSightingEvent) error {
	if event.SightingID == 0 {
		return fmt.Errorf(
			"некорректный идентификатор наблюдения",
		)
	}

	switch event.EventType {
	case models.SealSightingCreated,
		models.SealSightingUpdated:

		if event.SpeciesID == 0 {
			return fmt.Errorf(
				"некорректный идентификатор вида",
			)
		}

		if event.RegionID == 0 {
			return fmt.Errorf(
				"некорректный идентификатор региона",
			)
		}

	case models.SealSightingDeleted:
		return nil

	default:
		return fmt.Errorf(
			"неизвестный тип события: %s",
			event.EventType,
		)
	}

	return nil
}
