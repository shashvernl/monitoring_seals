//go:build integration

package storage_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/shashvernl/monitoring_seals/config"
	"github.com/shashvernl/monitoring_seals/internal/bootstrap"
	"github.com/shashvernl/monitoring_seals/internal/models"
	"github.com/shashvernl/monitoring_seals/internal/services/statisticsservice"
)

func TestRedisIntegration(t *testing.T) {
	if os.Getenv("REDIS_INTEGRATION") != "1" {
		t.Skip("интеграционный тест Redis отключён")
	}

	t.Chdir("../..")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		t.Fatalf("ошибка загрузки конфигурации: %v", err)
	}

	cfg.Redis.Host = "127.0.0.1"
	cfg.Redis.Port = 16380
	cfg.Redis.DB = 0

	redisStorage, err := bootstrap.InitRedisStorage(cfg)
	if err != nil {
		t.Fatalf("ошибка инициализации Redis: %v", err)
	}
	defer redisStorage.Close()

	err = redisStorage.Ping(ctx)
	if err != nil {
		t.Fatalf("Redis недоступен: %v", err)
	}

	t.Log("подключение к Redis установлено")

	statisticsStorage, err := bootstrap.InitStatisticsStorage(cfg)
	if err != nil {
		t.Fatalf("ошибка подключения к PostgreSQL: %v", err)
	}
	defer statisticsStorage.Close()

	t.Log("подключение к PostgreSQL установлено")

	service := statisticsservice.New(
		statisticsStorage,
		redisStorage,
	)

	filter := models.SealSightingFilter{}

	err = service.InvalidateStatistics(ctx)
	if err != nil {
		t.Fatalf("ошибка начальной инвалидации: %v", err)
	}

	_, found, version, err := redisStorage.Get(ctx, filter)
	if err != nil {
		t.Fatal(err)
	}

	if found {
		t.Fatal("кэш должен быть пустым")
	}

	t.Logf("начальная версия кэша: %d", version)

	firstResult, err := service.GetSealStatistics(
		ctx,
		filter,
	)
	if err != nil {
		t.Fatalf("ошибка получения статистики: %v", err)
	}

	if firstResult == nil {
		t.Fatal("статистика не получена")
	}

	t.Logf(
		"Первый запрос — статистика из PostgreSQL: %+v",
		firstResult,
	)

	cachedResult, found, _, err := redisStorage.Get(
		ctx,
		filter,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !found || cachedResult == nil {
		t.Fatal("статистика не сохранилась в Redis")
	}

	if *cachedResult != *firstResult {
		t.Fatal("данные PostgreSQL и Redis отличаются")
	}

	t.Log("Статистика успешно сохранена в Redis")

	secondResult, err := service.GetSealStatistics(
		ctx,
		filter,
	)
	if err != nil {
		t.Fatal(err)
	}

	if secondResult == nil || *secondResult != *firstResult {
		t.Fatal("результаты запросов отличаются")
	}

	t.Logf("Повторный запрос: %+v", secondResult)

	err = service.InvalidateStatistics(ctx)
	if err != nil {
		t.Fatalf("ошибка инвалидации: %v", err)
	}

	_, found, newVersion, err := redisStorage.Get(
		ctx,
		filter,
	)
	if err != nil {
		t.Fatal(err)
	}
	if found {
		t.Fatal("устаревшая статистика доступна после инвалидации")
	}
	if newVersion != version+1 {
		t.Fatalf(
			"ожидалась версия %d, получено %d",
			version+1,
			newVersion,
		)
	}
	t.Logf("Кэш инвалидирован, новая версия: %d", newVersion)
	thirdResult, err := service.GetSealStatistics(
		ctx,
		filter,
	)
	if err != nil {
		t.Fatal(err)
	}
	if thirdResult == nil {
		t.Fatal("статистика после инвалидации не получена")
	}
	_, found, _, err = redisStorage.Get(ctx, filter)
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatal("кэш не заполнен повторно")
	}
	t.Log("Статистика повторно получена и закэширована")
}
