package seal_sighting_producer

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
)

type Writer interface {
	WriteMessages(
		ctx context.Context,
		messages ...kafka.Message,
	) error

	Close() error
}

type Producer struct {
	writer Writer
}

func New(
	address string,
	topic string,
) (*Producer, error) {
	address = strings.TrimSpace(address)
	topic = strings.TrimSpace(topic)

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

	writer := &kafka.Writer{
		Addr:         kafka.TCP(address),
		Topic:        topic,
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
		MaxAttempts:  3,
		BatchTimeout: 10 * time.Millisecond,
		WriteTimeout: 5 * time.Second,
		Async:        false,
	}

	return &Producer{
		writer: writer,
	}, nil
}

func (producer *Producer) Close() error {
	return producer.writer.Close()
}
