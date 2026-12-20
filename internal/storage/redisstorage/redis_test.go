package redisstorage

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"github.com/shashvernl/monitoring_seals/internal/models"
	"github.com/shashvernl/monitoring_seals/internal/services/statisticsservice"
)

var _ statisticsservice.Cache = (*Redis)(nil)

func setupRedis(t *testing.T) (*Redis, *miniredis.Miniredis) {
	t.Helper()

	server := miniredis.RunT(t)

	storage, err := New(
		server.Addr(),
		0,
		300*time.Second,
	)

	if err != nil {
		t.Fatalf("ошибка создания Redis: %v", err)
	}

	t.Cleanup(func() {
		storage.Close()
	})

	return storage, server
}

func testStatistics() *models.SealStatistics {
	return &models.SealStatistics{
		TotalSightings:       5,
		TotalAnimalsObserved: 100,
		AverageCount:         20,
		MinCount:             10,
		MaxCount:             30,
	}
}

func TestRedisPing(t *testing.T) {
	storage, _ := setupRedis(t)

	err := storage.Ping(context.Background())
	if err != nil {
		t.Fatalf("ошибка подключения к Redis: %v", err)
	}
}

func TestRedisSetAndGet(t *testing.T) {
	storage, _ := setupRedis(t)

	ctx := context.Background()

	filter := models.SealSightingFilter{}

	expected := testStatistics()

	err := storage.Set(ctx, filter, expected, 0)
	if err != nil {
		t.Fatalf("ошибка сохранения статистики: %v", err)
	}

	result, found, version, err := storage.Get(ctx, filter)
	if err != nil {
		t.Fatalf("ошибка получения статистики: %v", err)
	}

	if !found {
		t.Fatal("статистика не найдена в Redis")
	}

	if result == nil || *result != *expected {
		t.Error("полученная статистика не совпадает с исходной")
	}

	if version != 0 {
		t.Errorf("ожидалась версия 0, получено %d", version)
	}
}

func TestRedisCacheMiss(t *testing.T) {
	storage, _ := setupRedis(t)

	result, found, version, err := storage.Get(
		context.Background(),
		models.SealSightingFilter{},
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if found {
		t.Error("запись не должна существовать")
	}

	if result != nil {
		t.Error("ожидался nil")
	}

	if version != 0 {
		t.Error("начальная версия должна быть равна 0")
	}
}

func TestRedisSetNilStatistics(t *testing.T) {
	storage, _ := setupRedis(t)

	err := storage.Set(
		context.Background(),
		models.SealSightingFilter{},
		nil,
		0,
	)

	if err == nil {
		t.Fatal("ожидалась ошибка при сохранении nil")
	}
}

func TestRedisTTL(t *testing.T) {
	storage, server := setupRedis(t)

	ctx := context.Background()
	filter := models.SealSightingFilter{}

	err := storage.Set(ctx, filter, testStatistics(), 0)
	if err != nil {
		t.Fatal(err)
	}

	server.FastForward(299 * time.Second)

	_, found, _, err := storage.Get(ctx, filter)
	if err != nil {
		t.Fatal(err)
	}

	if !found {
		t.Fatal("запись удалилась раньше истечения TTL")
	}

	server.FastForward(2 * time.Second)

	_, found, _, err = storage.Get(ctx, filter)
	if err != nil {
		t.Fatal(err)
	}

	if found {
		t.Error("запись должна быть удалена после истечения TTL")
	}
}

func TestRedisInvalidate(t *testing.T) {
	storage, _ := setupRedis(t)

	ctx := context.Background()
	filter := models.SealSightingFilter{}

	err := storage.Set(ctx, filter, testStatistics(), 0)
	if err != nil {
		t.Fatal(err)
	}

	err = storage.Invalidate(ctx)
	if err != nil {
		t.Fatalf("ошибка инвалидации: %v", err)
	}

	result, found, version, err := storage.Get(ctx, filter)
	if err != nil {
		t.Fatal(err)
	}

	if found || result != nil {
		t.Error("устаревшая статистика не должна возвращаться")
	}

	if version != 1 {
		t.Errorf("ожидалась версия 1, получено %d", version)
	}
}

func TestRedisMultipleInvalidations(t *testing.T) {
	storage, _ := setupRedis(t)

	ctx := context.Background()

	for i := 0; i < 3; i++ {
		err := storage.Invalidate(ctx)
		if err != nil {
			t.Fatal(err)
		}
	}

	version, err := storage.getVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if version != 3 {
		t.Errorf("ожидалась версия 3, получено %d", version)
	}
}

func TestRedisDifferentFilters(t *testing.T) {
	storage, _ := setupRedis(t)

	ctx := context.Background()

	firstRegion := uint64(1)
	secondRegion := uint64(2)

	firstFilter := models.SealSightingFilter{
		RegionID: &firstRegion,
	}

	secondFilter := models.SealSightingFilter{
		RegionID: &secondRegion,
	}

	err := storage.Set(
		ctx,
		firstFilter,
		testStatistics(),
		0,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, found, _, err := storage.Get(ctx, secondFilter)
	if err != nil {
		t.Fatal(err)
	}

	if found {
		t.Error("статистика другого региона не должна возвращаться")
	}
}

func TestRedisInvalidJSON(t *testing.T) {
	storage, server := setupRedis(t)

	ctx := context.Background()
	filter := models.SealSightingFilter{}

	key := buildStatisticsKey(filter, 0)

	err := server.Set(key, "invalid json")
	if err != nil {
		t.Fatal(err)
	}

	_, _, _, err = storage.Get(ctx, filter)

	if err == nil {
		t.Fatal("ожидалась ошибка десериализации JSON")
	}
}

func TestRedisInvalidVersion(t *testing.T) {
	storage, server := setupRedis(t)

	err := server.Set(statisticsVersionKey, "invalid")
	if err != nil {
		t.Fatal(err)
	}

	_, _, _, err = storage.Get(
		context.Background(),
		models.SealSightingFilter{},
	)

	if err == nil {
		t.Fatal("ожидалась ошибка получения версии")
	}
}

func TestRedisSerializationError(t *testing.T) {
	storage, _ := setupRedis(t)

	statistics := testStatistics()
	statistics.AverageCount = math.NaN()

	err := storage.Set(
		context.Background(),
		models.SealSightingFilter{},
		statistics,
		0,
	)

	if err == nil {
		t.Fatal("ожидалась ошибка сериализации JSON")
	}
}

func TestRedisConnectionError(t *testing.T) {
	storage, server := setupRedis(t)

	server.Close()

	ctx := context.Background()

	err := storage.Ping(ctx)
	if err == nil {
		t.Error("ожидалась ошибка подключения")
	}

	err = storage.Set(
		ctx,
		models.SealSightingFilter{},
		testStatistics(),
		0,
	)

	if err == nil {
		t.Error("ожидалась ошибка записи")
	}

	err = storage.Invalidate(ctx)
	if err == nil {
		t.Error("ожидалась ошибка инвалидации")
	}

	_, _, _, err = storage.Get(
		ctx,
		models.SealSightingFilter{},
	)

	if err == nil {
		t.Error("ожидалась ошибка чтения")
	}
}
