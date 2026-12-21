package bootstrap

import (
	"context"
	"testing"

	"github.com/shashvernl/monitoring_seals/config"
)

type statisticsServiceStub struct{}

func (stub *statisticsServiceStub) InvalidateStatistics(
	ctx context.Context,
) error {
	return nil
}

func kafkaTestConfig() *config.Config {
	return &config.Config{
		Kafka: config.KafkaConfig{
			Host:                       "localhost",
			Port:                       19092,
			SealSightingEventTopicName: "seal_sightings.events",
			ConsumerGroupID:            "seal_statistics_test_group",
		},
	}
}

func TestInitKafkaProducer(t *testing.T) {
	cfg := kafkaTestConfig()

	producer, err := InitKafkaProducer(cfg)

	if err != nil {
		t.Fatalf(
			"ошибка создания Producer: %v",
			err,
		)
	}

	if producer == nil {
		t.Fatal("Producer не должен быть nil")
	}

	if err := producer.Close(); err != nil {
		t.Errorf("ошибка закрытия Producer: %v", err)
	}
}

func TestInitKafkaProducerInvalidTopic(t *testing.T) {
	cfg := kafkaTestConfig()
	cfg.Kafka.SealSightingEventTopicName = ""

	producer, err := InitKafkaProducer(cfg)

	if err == nil {
		t.Fatal("ожидалась ошибка")
	}

	if producer != nil {
		t.Error("Producer должен быть nil")
	}
}

func TestInitKafkaConsumer(t *testing.T) {
	cfg := kafkaTestConfig()

	service := &statisticsServiceStub{}

	consumer, err := InitKafkaConsumer(
		cfg,
		service,
	)

	if err != nil {
		t.Fatalf(
			"ошибка создания Consumer: %v",
			err,
		)
	}

	if consumer == nil {
		t.Fatal("Consumer не должен быть nil")
	}

	if err := consumer.Close(); err != nil {
		t.Errorf("ошибка закрытия Consumer: %v", err)
	}
}

func TestInitKafkaConsumerInvalidGroup(t *testing.T) {
	cfg := kafkaTestConfig()
	cfg.Kafka.ConsumerGroupID = ""

	service := &statisticsServiceStub{}

	consumer, err := InitKafkaConsumer(
		cfg,
		service,
	)

	if err == nil {
		t.Fatal("ожидалась ошибка")
	}

	if consumer != nil {
		t.Error("Consumer должен быть nil")
	}
}

func TestInitKafkaConsumerNilService(t *testing.T) {
	cfg := kafkaTestConfig()

	consumer, err := InitKafkaConsumer(
		cfg,
		nil,
	)

	if err == nil {
		t.Fatal("ожидалась ошибка")
	}

	if consumer != nil {
		t.Error("Consumer должен быть nil")
	}
}
