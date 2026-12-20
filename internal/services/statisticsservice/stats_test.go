package statisticsservice

import (
	"context"
	"errors"
	"testing"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func TestGetStatisticsCacheHit(t *testing.T) {
	expected := validStatistics()

	storage := &storageStub{}

	cache := &cacheStub{
		statistics: expected,
		found:      true,
	}

	service := New(storage, cache)

	result, err := service.GetSealStatistics(
		context.Background(),
		models.SealSightingFilter{},
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if result == nil || *result != *expected {
		t.Error("получена неверная статистика")
	}

	if storage.calls != 0 {
		t.Error("при Cache Hit PostgreSQL не должен вызываться")
	}

	if cache.getCalls != 1 {
		t.Error("ожидался один запрос к кэшу")
	}

	if cache.setCalls != 0 {
		t.Error("повторное сохранение в кэш не требуется")
	}
}

func TestGetStatisticsCacheMiss(t *testing.T) {
	expected := validStatistics()
	storage := &storageStub{
		statistics: expected,
	}
	cache := &cacheStub{
		found: false,
	}
	service := New(storage, cache)
	result, err := service.GetSealStatistics(
		context.Background(),
		models.SealSightingFilter{},
	)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if result == nil || *result != *expected {
		t.Error("получена неверная статистика")
	}
	if storage.calls != 1 {
		t.Error("ожидался один запрос к PostgreSQL")
	}
	if cache.setCalls != 1 {
		t.Error("статистика должна сохраниться в кэш")
	}
	if cache.savedStatistics == nil ||
		*cache.savedStatistics != *expected {
		t.Error("в кэш переданы неверные данные")
	}
}

func TestGetStatisticsCacheReadError(t *testing.T) {
	expected := validStatistics()
	storage := &storageStub{
		statistics: expected,
	}
	cache := &cacheStub{
		getErr: errors.New("Redis недоступен"),
	}
	service := New(storage, cache)
	result, err := service.GetSealStatistics(
		context.Background(),
		models.SealSightingFilter{},
	)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if result == nil || *result != *expected {
		t.Error("статистика должна быть получена из БД")
	}
	if storage.calls != 1 {
		t.Error("PostgreSQL должен быть вызван")
	}
}

func TestGetStatisticsCacheWriteError(t *testing.T) {
	expected := validStatistics()
	storage := &storageStub{
		statistics: expected,
	}
	cache := &cacheStub{
		setErr: errors.New("ошибка записи Redis"),
	}
	service := New(storage, cache)
	result, err := service.GetSealStatistics(
		context.Background(),
		models.SealSightingFilter{},
	)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if result == nil || *result != *expected {
		t.Error("статистика должна быть возвращена")
	}
	if cache.setCalls != 1 {
		t.Error("ожидалась попытка записи в кэш")
	}
}

func TestGetStatisticsStorageError(t *testing.T) {
	storageError := errors.New("PostgreSQL недоступен")
	storage := &storageStub{
		err: storageError,
	}
	cache := &cacheStub{}
	service := New(storage, cache)
	result, err := service.GetSealStatistics(
		context.Background(),
		models.SealSightingFilter{},
	)
	if !errors.Is(err, storageError) {
		t.Errorf("ожидалась ошибка PostgreSQL: %v", err)
	}
	if result != nil {
		t.Error("ожидался nil")
	}
	if cache.setCalls != 0 {
		t.Error("нельзя кэшировать результат ошибки")
	}
}

func TestGetStatisticsInvalidFilter(t *testing.T) {
	storage := &storageStub{}
	cache := &cacheStub{}
	service := New(storage, cache)
	zero := uint64(0)
	filter := models.SealSightingFilter{
		SpeciesID: &zero,
	}
	result, err := service.GetSealStatistics(
		context.Background(),
		filter,
	)
	if !errors.Is(err, ErrInvalidSpeciesID) {
		t.Errorf("неверная ошибка: %v", err)
	}
	if result != nil {
		t.Error("ожидался nil")
	}
	if storage.calls != 0 || cache.getCalls != 0 {
		t.Error("при ошибке валидации хранилища не должны вызываться")
	}
}

func TestInvalidateStatisticsSuccess(t *testing.T) {
	cache := &cacheStub{}
	service := New(&storageStub{}, cache)
	err := service.InvalidateStatistics(
		context.Background(),
	)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if cache.invalidateCalls != 1 {
		t.Error("ожидался один сброс кэша")
	}
}

func TestInvalidateStatisticsError(t *testing.T) {
	cacheError := errors.New("ошибка очистки Redis")
	cache := &cacheStub{
		invalidateErr: cacheError,
	}
	service := New(&storageStub{}, cache)
	err := service.InvalidateStatistics(
		context.Background(),
	)
	if !errors.Is(err, cacheError) {
		t.Errorf("ожидалась ошибка Redis: %v", err)
	}
}

func TestGetStatisticsPreservesCacheVersion(t *testing.T) {
	storage := &storageStub{
		statistics: validStatistics(),
	}

	cache := &cacheStub{
		found:   false,
		version: 7,
	}

	service := New(storage, cache)

	_, err := service.GetSealStatistics(
		context.Background(),
		models.SealSightingFilter{},
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if cache.savedVersion != 7 {
		t.Errorf(
			"ожидалась версия кэша 7, получено %d",
			cache.savedVersion,
		)
	}
}
