package bootstrap

import (
	"fmt"
	"net"
	"strconv"

	"github.com/shashvernl/monitoring_seals/config"

	producer "github.com/shashvernl/monitoring_seals/internal/producer/seal_sighting_producer"
)

func InitKafkaProducer(
	cfg *config.Config,
) (*producer.Producer, error) {
	address := net.JoinHostPort(
		cfg.Kafka.Host,
		strconv.Itoa(cfg.Kafka.Port),
	)

	kafkaProducer, err := producer.New(
		address,
		cfg.Kafka.SealSightingEventTopicName,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка инициализации Kafka Producer: %w",
			err,
		)
	}

	return kafkaProducer, nil
}
