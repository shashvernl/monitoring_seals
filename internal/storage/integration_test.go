//go:build integration

package storage_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shashvernl/monitoring_seals/config"
	"github.com/shashvernl/monitoring_seals/internal/bootstrap"
	"github.com/shashvernl/monitoring_seals/internal/models"
	"github.com/shashvernl/monitoring_seals/internal/storage/sightingstorage"
)

func TestSealSightingIntegration(t *testing.T) {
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
	t.Log("конфигурация загружена")
	sightingStorage, err := bootstrap.InitSightingStorage(cfg)
	if err != nil {
		t.Fatalf("ошибка подключения хранилища наблюдений: %v", err)
	}
	defer sightingStorage.Close()
	statisticsStorage, err := bootstrap.InitStatisticsStorage(cfg)
	if err != nil {
		t.Fatalf("ошибка подключения хранилища статистики: %v", err)
	}
	defer statisticsStorage.Close()
	t.Log("оба хранилища подключены")
	species, err := sightingStorage.GetSealSpecies(ctx)
	if err != nil {
		t.Fatalf("ошибка получения видов: %v", err)
	}
	if len(species) == 0 {
		t.Fatal("справочник видов пуст")
	}
	t.Logf("получено видов тюленей: %d", len(species))
	regions, err := sightingStorage.GetObservationRegions(ctx)
	if err != nil {
		t.Fatalf("ошибка получения регионов: %v", err)
	}
	if len(regions) == 0 {
		t.Fatal("справочник регионов пуст")
	}
	t.Logf("получено регионов: %d", len(regions))
	sighting := &models.SealSighting{
		SpeciesID: species[0].ID,
		RegionID:  regions[0].ID,
		SightingDate: time.Date(
			2025, 5, 1, 12, 0, 0, 0, time.UTC,
		),
		Count:     15,
		Latitude:  53.5587,
		Longitude: 108.1654,
		Notes:     "интеграционный тест SealBase",
	}
	id, err := sightingStorage.UpsertSealSighting(ctx, sighting)
	if err != nil {
		t.Fatalf("ошибка добавления наблюдения: %v", err)
	}
	if id == 0 {
		t.Fatal("получен некорректный ID наблюдения")
	}
	t.Logf("создано наблюдение с ID %d", id)
	deleted := false
	defer func() {
		if deleted {
			return
		}
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cleanupCancel()
		err := sightingStorage.DeleteSealSighting(
			cleanupCtx,
			id,
		)
		if err != nil &&
			!errors.Is(err, sightingstorage.ErrSealSightingNotFound) {
			t.Errorf("ошибка очистки тестовых данных: %v", err)
		}
	}()
	filter := models.SealSightingFilter{
		ID: &id,
	}
	sightings, err := sightingStorage.GetSealSightings(ctx, filter)
	if err != nil {
		t.Fatalf("ошибка получения наблюдения: %v", err)
	}
	if len(sightings) != 1 {
		t.Fatalf(
			"ожидалось одно наблюдение, получено %d",
			len(sightings),
		)
	}
	if sightings[0].Count != 15 {
		t.Fatalf(
			"ожидалось 15 тюленей, получено %d",
			sightings[0].Count,
		)
	}
	t.Log("наблюдение успешно получено из PostgreSQL")
	sighting.ID = id
	sighting.Count = 25
	sighting.Notes = "количество животных уточнено"

	updatedID, err := sightingStorage.UpsertSealSighting(
		ctx,
		sighting,
	)
	if err != nil {
		t.Fatalf("ошибка обновления наблюдения: %v", err)
	}
	if updatedID != id {
		t.Fatalf(
			"ID изменился после обновления: %d",
			updatedID,
		)
	}
	t.Log("наблюдение успешно обновлено")

	statistics, err := statisticsStorage.GetSealStatistics(
		ctx,
		filter,
	)
	if err != nil {
		t.Fatalf("ошибка получения статистики: %v", err)
	}
	if statistics.TotalSightings != 1 {
		t.Errorf(
			"ожидалось 1 наблюдение, получено %d",
			statistics.TotalSightings,
		)
	}
	if statistics.TotalAnimalsObserved != 25 {
		t.Errorf(
			"ожидалось 25 животных, получено %d",
			statistics.TotalAnimalsObserved,
		)
	}
	if statistics.AverageCount != 25 {
		t.Errorf(
			"неверное среднее значение: %f",
			statistics.AverageCount,
		)
	}
	if statistics.MinCount != 25 {
		t.Errorf("неверный минимум: %d", statistics.MinCount)
	}
	if statistics.MaxCount != 25 {
		t.Errorf("неверный максимум: %d", statistics.MaxCount)
	}
	t.Logf("получена статистика: %+v", statistics)
	err = sightingStorage.DeleteSealSighting(ctx, id)
	if err != nil {
		t.Fatalf("ошибка удаления наблюдения: %v", err)
	}
	deleted = true
	t.Log("наблюдение успешно удалено")
	sightings, err = sightingStorage.GetSealSightings(ctx, filter)
	if err != nil {
		t.Fatalf("ошибка проверки удаления: %v", err)
	}

	if len(sightings) != 0 {
		t.Fatal("наблюдение осталось в базе после удаления")
	}

	t.Log("отсутствие наблюдения подтверждено")
	err = sightingStorage.DeleteSealSighting(ctx, id)
	if !errors.Is(err, sightingstorage.ErrSealSightingNotFound) {
		t.Fatalf(
			"при повторном удалении ожидалась ошибка отсутствия записи, получено: %v",
			err,
		)
	}
	t.Log("повторное удаление корректно вернуло ошибку")
	emptyStatistics, err := statisticsStorage.GetSealStatistics(
		ctx,
		filter,
	)
	if err != nil {
		t.Fatalf("ошибка получения пустой статистики: %v", err)
	}
	if *emptyStatistics != (models.SealStatistics{}) {
		t.Errorf(
			"ожидалась пустая статистика, получено: %+v",
			emptyStatistics,
		)
	}
	t.Log("пустая статистика обработана корректно")
}
