package sightingstorage

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func TestGetQuery(t *testing.T) {
	storage := &Storage{}

	id := uint64(10)
	speciesID := uint64(1)
	regionID := uint64(2)

	dateFrom := time.Date(
		2025, 1, 1, 0, 0, 0, 0, time.UTC,
	)

	dateTo := time.Date(
		2025, 12, 31, 23, 59, 59, 0, time.UTC,
	)

	tests := []struct {
		name          string
		filter        models.SealSightingFilter
		expectedWhere string
		expectedArgs  []any
	}{
		{
			name:          "Без фильтров",
			filter:        models.SealSightingFilter{},
			expectedWhere: "",
		},
		{
			name: "Фильтр по ID",
			filter: models.SealSightingFilter{
				ID: &id,
			},
			expectedWhere: "WHERE id = $1",
			expectedArgs:  []any{id},
		},
		{
			name: "Фильтр по виду",
			filter: models.SealSightingFilter{
				SpeciesID: &speciesID,
			},
			expectedWhere: "WHERE species_id = $1",
			expectedArgs:  []any{speciesID},
		},
		{
			name: "Фильтр по региону",
			filter: models.SealSightingFilter{
				RegionID: &regionID,
			},
			expectedWhere: "WHERE region_id = $1",
			expectedArgs:  []any{regionID},
		},
		{
			name: "Фильтр по начальной дате",
			filter: models.SealSightingFilter{
				DateFrom: &dateFrom,
			},
			expectedWhere: "WHERE sighting_date >= $1",
			expectedArgs:  []any{dateFrom},
		},
		{
			name: "Фильтр по конечной дате",
			filter: models.SealSightingFilter{
				DateTo: &dateTo,
			},
			expectedWhere: "WHERE sighting_date <= $1",
			expectedArgs:  []any{dateTo},
		},
		{
			name: "Фильтр по виду и региону",
			filter: models.SealSightingFilter{
				SpeciesID: &speciesID,
				RegionID:  &regionID,
			},
			expectedWhere: "WHERE species_id = $1 AND region_id = $2",
			expectedArgs:  []any{speciesID, regionID},
		},
		{
			name: "Фильтр по периоду",
			filter: models.SealSightingFilter{
				DateFrom: &dateFrom,
				DateTo:   &dateTo,
			},
			expectedWhere: "WHERE sighting_date >= $1 AND sighting_date <= $2",
			expectedArgs:  []any{dateFrom, dateTo},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := storage.getQuery(tt.filter)

			queryText, args, err := query.ToSql()
			if err != nil {
				t.Fatalf("ошибка построения запроса: %v", err)
			}

			if !strings.Contains(queryText, "FROM seal_sightings") {
				t.Error("неверное название таблицы")
			}

			if tt.expectedWhere == "" {
				if strings.Contains(queryText, "WHERE") {
					t.Error("неожиданное условие WHERE")
				}
			} else if !strings.Contains(queryText, tt.expectedWhere) {
				t.Errorf(
					"ожидалось условие %s, получено %s",
					tt.expectedWhere,
					queryText,
				)
			}

			if len(args) != len(tt.expectedArgs) ||
				(len(args) > 0 && !reflect.DeepEqual(args, tt.expectedArgs)) {
				t.Errorf(
					"ожидались аргументы %v, получено %v",
					tt.expectedArgs,
					args,
				)
			}

			if !strings.Contains(
				queryText,
				"ORDER BY sighting_date DESC, id DESC",
			) {
				t.Error("отсутствует правильная сортировка")
			}
		})
	}
}
