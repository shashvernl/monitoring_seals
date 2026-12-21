package seal_sighting_consumer

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/segmentio/kafka-go"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func createMessage(
	t *testing.T,
	event models.SealSightingEvent,
) kafka.Message {
	t.Helper()

	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("ошибка сериализации: %v", err)
	}

	return kafka.Message{
		Topic:     "seal_sightings.events",
		Partition: 0,
		Offset:    10,
		Value:     data,
	}
}

func validMessage(t *testing.T) kafka.Message {
	t.Helper()

	return createMessage(
		t,
		models.SealSightingEvent{
			EventType:  models.SealSightingCreated,
			SightingID: 15,
			SpeciesID:  1,
			RegionID:   2,
		},
	)
}

func TestProcessMessageSuccess(t *testing.T) {
	tests := []struct {
		name  string
		event models.SealSightingEvent
	}{
		{
			name: "Создание наблюдения",
			event: models.SealSightingEvent{
				EventType:  models.SealSightingCreated,
				SightingID: 1,
				SpeciesID:  1,
				RegionID:   2,
			},
		},
		{
			name: "Изменение наблюдения",
			event: models.SealSightingEvent{
				EventType:  models.SealSightingUpdated,
				SightingID: 2,
				SpeciesID:  3,
				RegionID:   1,
			},
		},
		{
			name: "Удаление наблюдения",
			event: models.SealSightingEvent{
				EventType:  models.SealSightingDeleted,
				SightingID: 3,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &mockStatisticsService{}

			consumer := &Consumer{
				service: service,
			}

			message := createMessage(t, test.event)

			err := consumer.processMessage(
				context.Background(),
				message,
			)

			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}

			if service.calls != 1 {
				t.Errorf(
					"ожидался один сброс кэша, получено %d",
					service.calls,
				)
			}
		})
	}
}

func TestProcessMessageInvalidEvent(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{
			name: "Некорректный JSON",
			data: "{invalid json",
		},
		{
			name: "Пустое сообщение",
			data: "",
		},
		{
			name: "Отсутствует ID наблюдения",
			data: `{"event_type":"seal_sighting_created"}`,
		},
		{
			name: "Неизвестный тип события",
			data: `{"event_type":"unknown","sighting_id":1}`,
		},
		{
			name: "Отсутствует вид тюленя",
			data: `{
				"event_type":"seal_sighting_created",
				"sighting_id":1,
				"region_id":2
			}`,
		},
		{
			name: "Отсутствует регион",
			data: `{
				"event_type":"seal_sighting_updated",
				"sighting_id":1,
				"species_id":2
			}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &mockStatisticsService{}

			consumer := &Consumer{
				service: service,
			}

			message := kafka.Message{
				Value: []byte(test.data),
			}

			err := consumer.processMessage(
				context.Background(),
				message,
			)

			if !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf(
					"ожидалась ErrInvalidEvent, получено %v",
					err,
				)
			}

			if service.calls != 0 {
				t.Error(
					"кэш не должен инвалидироваться",
				)
			}
		})
	}
}

func TestProcessMessageRedisError(t *testing.T) {
	expectedError := errors.New(
		"Redis недоступен",
	)

	service := &mockStatisticsService{
		err: expectedError,
	}

	consumer := &Consumer{
		service: service,
	}

	err := consumer.processMessage(
		context.Background(),
		validMessage(t),
	)

	if !errors.Is(err, expectedError) {
		t.Fatalf(
			"ожидалась ошибка Redis, получено %v",
			err,
		)
	}

	if errors.Is(err, ErrInvalidEvent) {
		t.Error(
			"ошибка Redis не должна считаться ошибкой события",
		)
	}

	if service.calls != 1 {
		t.Error("сервис статистики не был вызван")
	}
}
