package statisticsstorage

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func TestStatsQuery(t *testing.T) {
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
			name:   "Общая статистика",
			filter: models.SealSightingFilter{},
		},
		{
			name: "Статистика по ID наблюдения",
			filter: models.SealSightingFilter{
				ID: &id,
			},
			expectedWhere: "WHERE id = $1",
			expectedArgs:  []any{id},
		},
		{
			name: "Статистика по виду",
			filter: models.SealSightingFilter{
				SpeciesID: &speciesID,
			},
			expectedWhere: "WHERE species_id = $1",
			expectedArgs:  []any{speciesID},
		},
		{
			name: "Статистика по региону",
			filter: models.SealSightingFilter{
				RegionID: &regionID,
			},
			expectedWhere: "WHERE region_id = $1",
			expectedArgs:  []any{regionID},
		},
		{
			name: "Статистика по периоду",
			filter: models.SealSightingFilter{
				DateFrom: &dateFrom,
				DateTo:   &dateTo,
			},
			expectedWhere: "WHERE sighting_date >= $1 AND sighting_date <= $2",
			expectedArgs:  []any{dateFrom, dateTo},
		},
		{
			name: "Статистика по виду и региону",
			filter: models.SealSightingFilter{
				SpeciesID: &speciesID,
				RegionID:  &regionID,
			},
			expectedWhere: "WHERE species_id = $1 AND region_id = $2",
			expectedArgs:  []any{speciesID, regionID},
		},
		{
			name: "Статистика со всеми фильтрами",
			filter: models.SealSightingFilter{
				ID:        &id,
				SpeciesID: &speciesID,
				RegionID:  &regionID,
				DateFrom:  &dateFrom,
				DateTo:    &dateTo,
			},
			expectedWhere: "WHERE id = $1 AND species_id = $2 AND region_id = $3 AND sighting_date >= $4 AND sighting_date <= $5",
			expectedArgs: []any{
				id,
				speciesID,
				regionID,
				dateFrom,
				dateTo,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := storage.statsQuery(tt.filter)

			queryText, args, err := query.ToSql()
			if err != nil {
				t.Fatalf(
					"ошибка построения запроса: %v",
					err,
				)
			}

			expectedSQL := "SELECT COUNT(*), " +
				"COALESCE(SUM(count), 0), " +
				"COALESCE(AVG(count), 0)::float8, " +
				"COALESCE(MIN(count), 0), " +
				"COALESCE(MAX(count), 0) " +
				"FROM seal_sightings"

			if tt.expectedWhere != "" {
				expectedSQL += " " + tt.expectedWhere
			}
			if strings.TrimSpace(queryText) != expectedSQL {
				t.Errorf(
					"ожидался запрос:\n%s\nполучено:\n%s",
					expectedSQL,
					queryText,
				)
			}
			if len(args) != len(tt.expectedArgs) {
				t.Fatalf(
					"ожидалось %d аргументов, получено %d",
					len(tt.expectedArgs),
					len(args),
				)
			}
			if len(args) > 0 &&
				!reflect.DeepEqual(args, tt.expectedArgs) {
				t.Errorf(
					"ожидались аргументы %v, получено %v",
					tt.expectedArgs,
					args,
				)
			}
		})
	}
}
