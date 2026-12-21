package seal_sighting_consumer

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
)

func TestConsumeSuccess(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer cancel()

	reader := &mockReader{
		messages: []kafka.Message{
			validMessage(t),
		},
		cancel: cancel,
	}

	service := &mockStatisticsService{}

	consumer := &Consumer{
		reader:  reader,
		service: service,
	}

	err := consumer.Consume(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"ожидалась отмена контекста, получено %v",
			err,
		)
	}

	if service.calls != 1 {
		t.Error("кэш должен быть инвалидирован один раз")
	}

	if len(reader.committed) != 1 {
		t.Fatal("сообщение не подтверждено")
	}

	if reader.committed[0].Offset != 10 {
		t.Error("подтверждено неверное сообщение")
	}
}

func TestConsumeInvalidMessage(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer cancel()

	reader := &mockReader{
		messages: []kafka.Message{
			{
				Value:  []byte("invalid json"),
				Offset: 5,
			},
		},
		cancel: cancel,
	}

	service := &mockStatisticsService{}

	consumer := &Consumer{
		reader:  reader,
		service: service,
	}

	err := consumer.Consume(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if service.calls != 0 {
		t.Error("кэш не должен инвалидироваться")
	}

	if len(reader.committed) != 1 {
		t.Error("некорректное сообщение должно быть пропущено")
	}
}

func TestConsumeCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	reader := &mockReader{}

	consumer := &Consumer{
		reader:  reader,
		service: &mockStatisticsService{},
	}

	err := consumer.Consume(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ожидался context.Canceled, получено %v", err)
	}

	if reader.fetchCalls != 0 {
		t.Error("чтение не должно начинаться")
	}
}

func TestConsumeFetchError(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	reader := &mockReader{
		fetchErr: errors.New("Kafka недоступна"),
	}

	consumer := &Consumer{
		reader:  reader,
		service: &mockStatisticsService{},
	}

	err := consumer.Consume(ctx)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if reader.fetchCalls == 0 {
		t.Error("не было попытки чтения Kafka")
	}

	if reader.commitCalls != 0 {
		t.Error("подтверждение не должно выполняться")
	}
}

func TestConsumeRedisError(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	reader := &mockReader{
		messages: []kafka.Message{
			validMessage(t),
		},
	}

	service := &mockStatisticsService{
		err: errors.New("Redis недоступен"),
	}

	consumer := &Consumer{
		reader:  reader,
		service: service,
	}

	err := consumer.Consume(ctx)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if service.calls == 0 {
		t.Error("не было попытки инвалидации")
	}

	if reader.commitCalls != 0 {
		t.Error(
			"сообщение нельзя подтверждать при ошибке Redis",
		)
	}

	if reader.fetchCalls != 1 {
		t.Error(
			"нельзя переходить к следующему сообщению",
		)
	}
}

func TestConsumeCommitError(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	reader := &mockReader{
		messages: []kafka.Message{
			validMessage(t),
		},
		commitErr: errors.New("ошибка подтверждения"),
	}

	service := &mockStatisticsService{}

	consumer := &Consumer{
		reader:  reader,
		service: service,
	}

	err := consumer.Consume(ctx)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if service.calls != 1 {
		t.Error("событие должно быть обработано один раз")
	}

	if reader.commitCalls == 0 {
		t.Error("не было попытки подтверждения")
	}

	if len(reader.committed) != 0 {
		t.Error("сообщение не должно быть подтверждено")
	}
}

func TestConsumeWaitingForMessage(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	reader := &mockReader{}

	consumer := &Consumer{
		reader:  reader,
		service: &mockStatisticsService{},
	}

	err := consumer.Consume(ctx)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if reader.fetchCalls != 1 {
		t.Error("ожидался один вызов FetchMessage")
	}
}

func TestWaitRetry(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	err := waitRetry(ctx)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
}

func TestProcessWithRetryCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	consumer := &Consumer{}

	err := consumer.processWithRetry(
		ctx,
		validMessage(t),
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("ожидался context.Canceled, получено %v", err)
	}
}

func TestCommitWithRetryCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	consumer := &Consumer{}

	err := consumer.commitWithRetry(
		ctx,
		validMessage(t),
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("ожидался context.Canceled, получено %v", err)
	}
}
