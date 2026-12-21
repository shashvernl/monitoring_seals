//go:build integration

package storage_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/shashvernl/monitoring_seals/config"
	"github.com/shashvernl/monitoring_seals/internal/bootstrap"
	"github.com/shashvernl/monitoring_seals/internal/models"
	"github.com/shashvernl/monitoring_seals/internal/services/statisticsservice"
)

func TestKafkaRedisIntegration(t *testing.T) {
	topic := os.Getenv("SEALS_TEST_TOPIC")

	if topic == "" {
		t.Skip("не задан SEALS_TEST_TOPIC")
	}

	if !strings.HasPrefix(topic, "seal_sightings.test.") {
		t.Fatal("ожидался отдельный тестовый топик")
	}

	t.Chdir("../..")

	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		t.Fatal(err)
	}

	cfg.Redis.Host = "127.0.0.1"
	cfg.Redis.Port = 16380
	cfg.Redis.DB = 1

	cfg.Kafka.SealSightingEventTopicName = topic
	cfg.Kafka.ConsumerGroupID = topic + ".group"

	ctx, cancel := context.WithTimeout(
		context.Background(),
		45*time.Second,
	)
	defer cancel()

	cache, err := bootstrap.InitRedisStorage(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()

	if err := cache.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	filter := models.SealSightingFilter{}

	_, _, before, err := cache.Get(ctx, filter)
	if err != nil {
		t.Fatal(err)
	}

	stats := &models.SealStatistics{
		TotalSightings:       1,
		TotalAnimalsObserved: 15,
	}

	if err := cache.Set(
		ctx,
		filter,
		stats,
		before,
	); err != nil {
		t.Fatal(err)
	}

	got, found, version, err := cache.Get(
		ctx,
		filter,
	)

	if err != nil ||
		!found ||
		version != before ||
		got == nil ||
		got.TotalAnimalsObserved != 15 {

		t.Fatalf(
			"не удалось заполнить кэш: found=%v version=%d err=%v",
			found,
			version,
			err,
		)
	}

	t.Logf(
		"До события: версия %d, в кэше 15 тюленей",
		before,
	)

	producer, err := bootstrap.InitKafkaProducer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()

	service := statisticsservice.New(nil, cache)

	consumer, err := bootstrap.InitKafkaConsumer(
		cfg,
		service,
	)
	if err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)

	go func() {
		done <- consumer.Consume(ctx)
	}()

	defer func() {
		cancel()

		if err := consumer.Close(); err != nil {
			t.Error(err)
		}

		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf(
					"Consumer завершился неожиданно: %v",
					err,
				)
			}

		case <-time.After(5 * time.Second):
			t.Error("Consumer не завершился")
		}
	}()

	err = producer.Publish(
		ctx,
		models.SealSightingEvent{
			EventType:  models.SealSightingCreated,
			SightingID: 15,
			SpeciesID:  1,
			RegionID:   1,
		},
	)

	if err != nil {
		t.Fatalf(
			"публикация в Kafka: %v",
			err,
		)
	}

	t.Logf("Событие отправлено в %s", topic)

	ticker := time.NewTicker(
		100 * time.Millisecond,
	)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			t.Fatalf(
				"версия кэша не изменилась: %v",
				ctx.Err(),
			)

		case <-ticker.C:
			_, hit, after, err := cache.Get(
				ctx,
				filter,
			)
			if err != nil {
				t.Fatal(err)
			}

			if after > before {
				if hit {
					t.Fatal(
						"после инвалидации кэш всё ещё возвращает данные",
					)
				}

				t.Logf(
					"После события: версия %d, Cache Miss",
					after,
				)

				return
			}
		}
	}
}
