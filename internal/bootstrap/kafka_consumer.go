package bootstrap

import (
	"fmt"
	"net"
	"strconv"

	"github.com/shashvernl/monitoring_seals/config"

	consumer "github.com/shashvernl/monitoring_seals/internal/consumer/seal_sighting_consumer"
)

func InitKafkaConsumer(
	cfg *config.Config,
	service consumer.StatisticsService,
) (*consumer.Consumer, error) {
	address := net.JoinHostPort(
		cfg.Kafka.Host,
		strconv.Itoa(cfg.Kafka.Port),
	)

	kafkaConsumer, err := consumer.New(
		address,
		cfg.Kafka.SealSightingEventTopicName,
		cfg.Kafka.ConsumerGroupID,
		service,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка инициализации Kafka Consumer: %w",
			err,
		)
	}

	return kafkaConsumer, nil
}
