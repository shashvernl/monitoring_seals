package pgstorage

import (

	"context"
	"strings"
	"testing"
	"time"

	
	"github.com/shashvernl/monitoring_seals/internal/models"
)

func TestUpsertQueryInsert(t *testing.T) {
	storage := &PGstorage{}

	sighting := &models.SealSighting{
		SpeciesID: 1,
		RegionID:  1,
		SightingDate: time.Date(
			2025, 5, 1, 12, 0, 0, 0, time.UTC,
		),
		Count:     15,
		Latitude:  53.5587,
		Longitude: 108.1654,
		Notes:     "Группа нерп на льду",
	}
	query := storage.upsertQuery(sighting)

	queryText, args, err := query.ToSql()
	if err != nil {
		t.Fatalf("ошибка построения запроса: %v", err)
	}

	if !strings.HasPrefix(queryText, "INSERT INTO seal_sightings") {
		t.Errorf("ожидался INSERT, получено: %s", queryText)
	}

	if !strings.Contains(queryText, "RETURNING id") {
		t.Error("отсутствует RETURNING id")
	}
	if len(args) != 7 {
		t.Fatalf("ожидалось 7 аргументов, получено %d", len(args))
	}
	if args[3] != 15 {
		t.Errorf("неверное количество тюленей: %v", args[3])
	}
}

func TestUpsertQueryUpdate(t *testing.T) {
	storage := &PGstorage{}
	sighting := &models.SealSighting{
		ID:        10,
		SpeciesID: 1,
		RegionID:  1,
		SightingDate: time.Date(
			2025, 5, 1, 12, 0, 0, 0, time.UTC,
		),
		Count:     20,
		Latitude:  53.5587,
		Longitude: 108.1654,
		Notes:     "Количество уточнено",
	}
	query := storage.upsertQuery(sighting)

	queryText, args, err := query.ToSql()
	if err != nil {
		t.Fatalf("ошибка построения запроса: %v", err)
	}
	if !strings.HasPrefix(queryText, "UPDATE seal_sightings") {
		t.Errorf("ожидался UPDATE, получено: %s", queryText)
	}
	if !strings.Contains(queryText, "WHERE id = $8") {
		t.Error("отсутствует корректное условие WHERE")
	}
	if !strings.Contains(queryText, "RETURNING id") {
		t.Error("отсутствует RETURNING id")
	}
	if len(args) != 8 {
		t.Fatalf("ожидалось 8 аргументов, получено %d", len(args))
	}
	if args[7] != uint64(10) {
		t.Errorf("неверный ID наблюдения: %v", args[7])
	}
}

func TestUpsertSealSightingNil(t *testing.T) {
	storage := &PGstorage{}
	id, err := storage.UpsertSealSighting(
		context.Background(),
		nil,
	)
	if err == nil {
		t.Error("ожидалась ошибка при передаче nil")
	}
	if id != 0 {
		t.Errorf("ожидался ID 0, получено %d", id)
	}
}
