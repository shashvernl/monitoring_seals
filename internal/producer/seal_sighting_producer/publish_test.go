package seal_sighting_producer

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

type mockWriter struct {
	messages    []kafka.Message
	writeErr    error
	closeErr    error
	closed      bool
	called      bool
	hasDeadline bool
	deadline    time.Time
}

func (mock *mockWriter) WriteMessages(
	ctx context.Context,
	messages ...kafka.Message,
) error {
	mock.called = true

	mock.deadline, mock.hasDeadline = ctx.Deadline()

	if err := ctx.Err(); err != nil {
		return err
	}

	if mock.writeErr != nil {
		return mock.writeErr
	}

	mock.messages = append(
		mock.messages,
		messages...,
	)

	return nil
}

func (mock *mockWriter) Close() error {
	mock.closed = true

	return mock.closeErr
}

func validEvent() models.SealSightingEvent {
	return models.SealSightingEvent{
		EventType:  models.SealSightingCreated,
		SightingID: 15,
		SpeciesID:  1,
		RegionID:   2,
	}
}

func TestPublishSuccess(t *testing.T) {
	tests := []struct {
		name  string
		event models.SealSightingEvent
	}{
		{
			name:  "Создание наблюдения",
			event: validEvent(),
		},
		{
			name: "Изменение наблюдения",
			event: models.SealSightingEvent{
				EventType:  models.SealSightingUpdated,
				SightingID: 15,
				SpeciesID:  2,
				RegionID:   3,
			},
		},
		{
			name: "Удаление наблюдения",
			event: models.SealSightingEvent{
				EventType:  models.SealSightingDeleted,
				SightingID: 15,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			writer := &mockWriter{}

			producer := &Producer{
				writer: writer,
			}

			err := producer.Publish(
				context.Background(),
				test.event,
			)

			if err != nil {
				t.Fatalf(
					"неожиданная ошибка: %v",
					err,
				)
			}

			if !writer.called {
				t.Fatal("Writer не был вызван")
			}

			if len(writer.messages) != 1 {
				t.Fatalf(
					"ожидалось одно сообщение, получено %d",
					len(writer.messages),
				)
			}

			message := writer.messages[0]

			if string(message.Key) != "15" {
				t.Errorf(
					"неверный ключ сообщения: %s",
					message.Key,
				)
			}

			if message.Time.IsZero() {
				t.Error("не указано время сообщения")
			}

			if !writer.hasDeadline {
				t.Error("таймаут отправки не установлен")
			}

			if time.Until(writer.deadline) > publishTimeout {
				t.Error("превышен допустимый таймаут")
			}

			var received models.SealSightingEvent

			err = json.Unmarshal(
				message.Value,
				&received,
			)
			if err != nil {
				t.Fatalf(
					"ошибка десериализации: %v",
					err,
				)
			}

			if received != test.event {
				t.Errorf(
					"получено %+v, ожидалось %+v",
					received,
					test.event,
				)
			}
		})
	}
}

func TestPublishInvalidEvent(t *testing.T) {
	tests := []struct {
		name  string
		event models.SealSightingEvent
	}{
		{
			name: "Нулевой ID наблюдения",
			event: models.SealSightingEvent{
				EventType: models.SealSightingCreated,
				SpeciesID: 1,
				RegionID:  1,
			},
		},
		{
			name: "Нулевой ID вида",
			event: models.SealSightingEvent{
				EventType:  models.SealSightingCreated,
				SightingID: 1,
				RegionID:   1,
			},
		},
		{
			name: "Нулевой ID региона",
			event: models.SealSightingEvent{
				EventType:  models.SealSightingUpdated,
				SightingID: 1,
				SpeciesID:  1,
			},
		},
		{
			name: "Неизвестный тип события",
			event: models.SealSightingEvent{
				EventType:  "unknown_event",
				SightingID: 1,
			},
		},
		{
			name: "Пустой тип события",
			event: models.SealSightingEvent{
				SightingID: 1,
			},
		},
		{
			name: "Удаление без ID",
			event: models.SealSightingEvent{
				EventType: models.SealSightingDeleted,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			writer := &mockWriter{}

			producer := &Producer{
				writer: writer,
			}

			err := producer.Publish(
				context.Background(),
				test.event,
			)

			if err == nil {
				t.Fatal("ожидалась ошибка валидации")
			}

			if writer.called {
				t.Error(
					"некорректное событие не должно отправляться",
				)
			}

			if len(writer.messages) != 0 {
				t.Error("сообщение не должно сохраняться")
			}
		})
	}
}

func TestPublishWriterError(t *testing.T) {
	expectedError := errors.New(
		"брокер Kafka недоступен",
	)

	writer := &mockWriter{
		writeErr: expectedError,
	}

	producer := &Producer{
		writer: writer,
	}

	err := producer.Publish(
		context.Background(),
		validEvent(),
	)

	if !errors.Is(err, expectedError) {
		t.Fatalf(
			"ожидалась ошибка %v, получено %v",
			expectedError,
			err,
		)
	}

	if !writer.called {
		t.Error("Writer не был вызван")
	}
}

func TestPublishCanceledContext(t *testing.T) {
	writer := &mockWriter{}

	producer := &Producer{
		writer: writer,
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	err := producer.Publish(ctx, validEvent())

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"ожидался context.Canceled, получено %v",
			err,
		)
	}

	if len(writer.messages) != 0 {
		t.Error("сообщение не должно быть отправлено")
	}
}

func TestPublishExpiredDeadline(t *testing.T) {
	writer := &mockWriter{}

	producer := &Producer{
		writer: writer,
	}

	ctx, cancel := context.WithDeadline(
		context.Background(),
		time.Now().Add(-time.Second),
	)
	defer cancel()

	err := producer.Publish(ctx, validEvent())

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf(
			"ожидался context.DeadlineExceeded, получено %v",
			err,
		)
	}
}

func TestPublishDeletedEventJSON(t *testing.T) {
	writer := &mockWriter{}

	producer := &Producer{
		writer: writer,
	}

	event := models.SealSightingEvent{
		EventType:  models.SealSightingDeleted,
		SightingID: 25,
	}

	err := producer.Publish(
		context.Background(),
		event,
	)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(writer.messages) != 1 {
		t.Fatal("ожидалось одно сообщение")
	}

	var data map[string]any

	err = json.Unmarshal(
		writer.messages[0].Value,
		&data,
	)
	if err != nil {
		t.Fatalf("ошибка чтения JSON: %v", err)
	}

	if _, exists := data["species_id"]; exists {
		t.Error("поле species_id должно отсутствовать")
	}

	if _, exists := data["region_id"]; exists {
		t.Error("поле region_id должно отсутствовать")
	}

	if data["event_type"] != models.SealSightingDeleted {
		t.Error("неверный тип события")
	}

	if string(writer.messages[0].Key) != "25" {
		t.Error("неверный ключ сообщения")
	}
}
