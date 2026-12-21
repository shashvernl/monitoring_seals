package seal_sighting_consumer

import (
	"context"
	"fmt"
	"strings"

	"github.com/segmentio/kafka-go"
)

type Reader interface {
	FetchMessage(
		ctx context.Context,
	) (kafka.Message, error)

	CommitMessages(
		ctx context.Context,
		messages ...kafka.Message,
	) error

	Close() error
}

type StatisticsService interface {
	InvalidateStatistics(ctx context.Context) error
}

type Consumer struct {
	reader  Reader
	service StatisticsService
}

func New(
	address string,
	topic string,
	groupID string,
	service StatisticsService,
) (*Consumer, error) {
	address = strings.TrimSpace(address)
	topic = strings.TrimSpace(topic)
	groupID = strings.TrimSpace(groupID)

	if address == "" {
		return nil, fmt.Errorf(
			"не указан адрес брокера Kafka",
		)
	}

	if topic == "" {
		return nil, fmt.Errorf(
			"не указано название топика Kafka",
		)
	}

	if groupID == "" {
		return nil, fmt.Errorf(
			"не указан идентификатор группы потребителей",
		)
	}

	if service == nil {
		return nil, fmt.Errorf(
			"не передан сервис статистики",
		)
	}

	reader := kafka.NewReader(
		kafka.ReaderConfig{
			Brokers: []string{address},
			Topic:   topic,
			GroupID: groupID,

			MinBytes: 1,
			MaxBytes: 10e6,

			StartOffset:    kafka.FirstOffset,
			CommitInterval: 0,
		},
	)

	return &Consumer{
		reader:  reader,
		service: service,
	}, nil
}

func (consumer *Consumer) Close() error {
	return consumer.reader.Close()
}
