package seal_sighting_consumer

import (
	"context"
	"errors"
	"testing"

	"github.com/segmentio/kafka-go"
)

type mockStatisticsService struct {
	calls int
	err   error
}

func (mock *mockStatisticsService) InvalidateStatistics(
	ctx context.Context,
) error {
	mock.calls++

	return mock.err
}

type mockReader struct {
	messages    []kafka.Message
	committed   []kafka.Message
	fetchErr    error
	commitErr   error
	closeErr    error
	closed      bool
	fetchCalls  int
	commitCalls int
	cancel      context.CancelFunc
}

func (mock *mockReader) FetchMessage(
	ctx context.Context,
) (kafka.Message, error) {
	mock.fetchCalls++

	if mock.fetchErr != nil {
		return kafka.Message{}, mock.fetchErr
	}

	if len(mock.messages) == 0 {
		<-ctx.Done()

		return kafka.Message{}, ctx.Err()
	}

	message := mock.messages[0]
	mock.messages = mock.messages[1:]

	return message, nil
}

func (mock *mockReader) CommitMessages(
	ctx context.Context,
	messages ...kafka.Message,
) error {
	mock.commitCalls++

	if mock.commitErr != nil {
		return mock.commitErr
	}

	mock.committed = append(
		mock.committed,
		messages...,
	)

	if mock.cancel != nil {
		mock.cancel()
	}

	return nil
}

func (mock *mockReader) Close() error {
	mock.closed = true

	return mock.closeErr
}

func TestNewConsumer(t *testing.T) {
	service := &mockStatisticsService{}

	consumer, err := New(
		"localhost:19092",
		"seal_sightings.events",
		"seal_statistics_group",
		service,
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if consumer == nil {
		t.Fatal("Consumer не должен быть nil")
	}

	defer consumer.Close()

	if consumer.reader == nil {
		t.Fatal("Reader не создан")
	}

	if consumer.service != service {
		t.Error("сервис статистики передан некорректно")
	}

	reader, ok := consumer.reader.(*kafka.Reader)
	if !ok {
		t.Fatal("неверный тип Reader")
	}

	config := reader.Config()

	if config.Topic != "seal_sightings.events" {
		t.Error("неверное название топика")
	}

	if config.GroupID != "seal_statistics_group" {
		t.Error("неверное название группы")
	}

	if config.StartOffset != kafka.FirstOffset {
		t.Error("неверный начальный offset")
	}

	if config.CommitInterval != 0 {
		t.Error("ожидалось синхронное подтверждение")
	}
}

func TestNewConsumerInvalidParameters(t *testing.T) {
	service := &mockStatisticsService{}

	tests := []struct {
		name    string
		address string
		topic   string
		groupID string
		service StatisticsService
	}{
		{
			name:    "Пустой адрес",
			address: "",
			topic:   "seal_sightings.events",
			groupID: "seal_statistics_group",
			service: service,
		},
		{
			name:    "Пустой топик",
			address: "localhost:19092",
			topic:   "",
			groupID: "seal_statistics_group",
			service: service,
		},
		{
			name:    "Пустая группа потребителей",
			address: "localhost:19092",
			topic:   "seal_sightings.events",
			groupID: "   ",
			service: service,
		},
		{
			name:    "Отсутствует сервис статистики",
			address: "localhost:19092",
			topic:   "seal_sightings.events",
			groupID: "seal_statistics_group",
			service: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			consumer, err := New(
				test.address,
				test.topic,
				test.groupID,
				test.service,
			)

			if err == nil {
				t.Fatal("ожидалась ошибка")
			}

			if consumer != nil {
				t.Error("Consumer должен быть nil")
			}
		})
	}
}

func TestConsumerClose(t *testing.T) {
	reader := &mockReader{}

	consumer := &Consumer{
		reader: reader,
	}

	err := consumer.Close()
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if !reader.closed {
		t.Error("Reader не был закрыт")
	}
}

func TestConsumerCloseError(t *testing.T) {
	expectedError := errors.New(
		"ошибка закрытия Kafka Reader",
	)

	reader := &mockReader{
		closeErr: expectedError,
	}

	consumer := &Consumer{
		reader: reader,
	}

	err := consumer.Close()

	if !errors.Is(err, expectedError) {
		t.Errorf("неверная ошибка: %v", err)
	}
}
