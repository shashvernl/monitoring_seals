package sightingservice

import (
	"context"
	"log"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func (service *Service) publishEvent(
	ctx context.Context,
	event models.SealSightingEvent,
) {
	err := service.producer.Publish(ctx, event)
	if err != nil {
		log.Printf(
			"ошибка публикации события Kafka: type=%s sighting_id=%d error=%v",
			event.EventType,
			event.SightingID,
			err,
		)

		return
	}

	log.Printf(
		"событие отправлено в Kafka: type=%s sighting_id=%d",
		event.EventType,
		event.SightingID,
	)
}
