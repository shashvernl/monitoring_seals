package seal_sighting_consumer

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

const retryInterval = time.Second

func (consumer *Consumer) Consume(
	ctx context.Context,
) error {
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		message, err := consumer.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			log.Printf(
				"ошибка чтения сообщения Kafka: %v",
				err,
			)

			if err := waitRetry(ctx); err != nil {
				return err
			}

			continue
		}

		err = consumer.processWithRetry(ctx, message)
		if err != nil {
			return err
		}

		err = consumer.commitWithRetry(ctx, message)
		if err != nil {
			return err
		}

		log.Printf(
			"сообщение Kafka обработано: topic=%s partition=%d offset=%d",
			message.Topic,
			message.Partition,
			message.Offset,
		)
	}
}

func (consumer *Consumer) processWithRetry(
	ctx context.Context,
	message kafka.Message,
) error {
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		err := consumer.processMessage(ctx, message)

		if err == nil {
			return nil
		}

		if errors.Is(err, ErrInvalidEvent) {
			log.Printf(
				"пропущено некорректное событие Kafka: offset=%d, ошибка=%v",
				message.Offset,
				err,
			)

			return nil
		}

		log.Printf(
			"ошибка обработки события Kafka, повторная попытка: %v",
			err,
		)

		if err := waitRetry(ctx); err != nil {
			return err
		}
	}
}

func (consumer *Consumer) commitWithRetry(
	ctx context.Context,
	message kafka.Message,
) error {
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		err := consumer.reader.CommitMessages(
			ctx,
			message,
		)

		if err == nil {
			return nil
		}

		log.Printf(
			"ошибка подтверждения сообщения Kafka: %v",
			err,
		)

		if err := waitRetry(ctx); err != nil {
			return err
		}
	}
}

func waitRetry(ctx context.Context) error {
	timer := time.NewTimer(retryInterval)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()

	case <-timer.C:
		return nil
	}
}
