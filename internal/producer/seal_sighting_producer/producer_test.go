package seal_sighting_producer

import (
	"errors"
	"testing"

	"github.com/segmentio/kafka-go"
)

func TestNewProducer(t *testing.T) {
	producer, err := New(
		"localhost:19092",
		"seal_sightings.events",
	)

	if err != nil {
		t.Fatalf(
			"не удалось создать Producer: %v",
			err,
		)
	}

	if producer == nil {
		t.Fatal("Producer не должен быть nil")
	}

	defer func() {
		if err := producer.Close(); err != nil {
			t.Errorf(
				"ошибка закрытия Producer: %v",
				err,
			)
		}
	}()

	if producer.writer == nil {
		t.Fatal("Writer не создан")
	}

	writer, ok := producer.writer.(*kafka.Writer)
	if !ok {
		t.Fatal("неверный тип Writer")
	}

	if writer.Topic != "seal_sightings.events" {
		t.Errorf(
			"неверное название топика: %s",
			writer.Topic,
		)
	}

	if writer.RequiredAcks != kafka.RequireAll {
		t.Error("неверная настройка RequiredAcks")
	}

	if writer.MaxAttempts != 3 {
		t.Error("неверное количество попыток отправки")
	}

	if writer.Async {
		t.Error("ожидалось подтверждение записи сообщения")
	}

	if _, ok := writer.Balancer.(*kafka.Hash); !ok {
		t.Error("ожидался балансировщик Hash")
	}
}

func TestNewProducerInvalidParameters(t *testing.T) {
	tests := []struct {
		name    string
		address string
		topic   string
	}{
		{
			name:    "Пустой адрес брокера",
			address: "",
			topic:   "seal_sightings.events",
		},
		{
			name:    "Адрес из пробелов",
			address: "   ",
			topic:   "seal_sightings.events",
		},
		{
			name:    "Пустой топик",
			address: "localhost:19092",
			topic:   "",
		},
		{
			name:    "Топик из пробелов",
			address: "localhost:19092",
			topic:   "   ",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			producer, err := New(
				test.address,
				test.topic,
			)

			if err == nil {
				t.Fatal("ожидалась ошибка")
			}

			if producer != nil {
				t.Error("Producer должен быть nil")
			}
		})
	}
}

func TestProducerClose(t *testing.T) {
	writer := &mockWriter{}

	producer := &Producer{
		writer: writer,
	}

	err := producer.Close()
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if !writer.closed {
		t.Error("Writer не был закрыт")
	}
}

func TestProducerCloseError(t *testing.T) {
	expectedError := errors.New(
		"ошибка закрытия Kafka Writer",
	)

	writer := &mockWriter{
		closeErr: expectedError,
	}

	producer := &Producer{
		writer: writer,
	}

	err := producer.Close()

	if !errors.Is(err, expectedError) {
		t.Errorf(
			"ожидалась ошибка %v, получено %v",
			expectedError,
			err,
		)
	}
}
