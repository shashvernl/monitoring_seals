package redisstorage

import (
	"testing"
	"time"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func TestBuildStatisticsKey(t *testing.T) {
	id := uint64(15)
	speciesID := uint64(1)
	regionID := uint64(2)
	dateFrom := time.Date(
		2025, 1, 1, 0, 0, 0, 0, time.UTC,
	)
	dateTo := time.Date(
		2025, 12, 31, 0, 0, 0, 0, time.UTC,
	)

	tests := []struct {
		name     string
		filter   models.SealSightingFilter
		version  uint64
		expected string
	}{
		{
			name:    "Общая статистика",
			filter:  models.SealSightingFilter{},
			version: 1,
			expected: "sealbase:statistics:v1:id:all:" +
				"species:all:region:all:from:all:to:all",
		},
		{
			name: "Фильтр по виду",
			filter: models.SealSightingFilter{
				SpeciesID: &speciesID,
			},
			version: 1,
			expected: "sealbase:statistics:v1:id:all:" +
				"species:1:region:all:from:all:to:all",
		},
		{
			name: "Фильтр по региону",
			filter: models.SealSightingFilter{
				RegionID: &regionID,
			},
			version: 1,
			expected: "sealbase:statistics:v1:id:all:" +
				"species:all:region:2:from:all:to:all",
		},
		{
			name: "Фильтр по ID",
			filter: models.SealSightingFilter{
				ID: &id,
			},
			version: 1,
			expected: "sealbase:statistics:v1:id:15:" +
				"species:all:region:all:from:all:to:all",
		},
		{
			name: "Фильтр по периоду",
			filter: models.SealSightingFilter{
				DateFrom: &dateFrom,
				DateTo:   &dateTo,
			},
			version: 1,
			expected: "sealbase:statistics:v1:id:all:" +
				"species:all:region:all:" +
				"from:2025-01-01T00:00:00Z:" +
				"to:2025-12-31T00:00:00Z",
		},
		{
			name:    "Изменение версии кэша",
			filter:  models.SealSightingFilter{},
			version: 2,
			expected: "sealbase:statistics:v2:id:all:" +
				"species:all:region:all:from:all:to:all",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildStatisticsKey(
				tt.filter,
				tt.version,
			)
			if result != tt.expected {
				t.Errorf(
					"ожидался ключ %s, получено %s",
					tt.expected,
					result,
				)
			}
		})
	}
}

func TestFormatDateDifferentTimeZones(t *testing.T) {
	utcDate := time.Date(
		2025, 5, 1, 12, 0, 0, 0, time.UTC,
	)

	location := time.FixedZone("MSK", 3*60*60)

	localDate := time.Date(
		2025, 5, 1, 15, 0, 0, 0, location,
	)

	if formatDate(&utcDate) != formatDate(&localDate) {
		t.Error(
			"одинаковые моменты времени должны иметь одинаковый ключ",
		)
	}
}

func TestNewRedisInvalidTTL(t *testing.T) {
	storage, err := New("localhost:16379", 0, 0)
	if err == nil {
		t.Fatal("ожидалась ошибка некорректного TTL")
	}
	if storage != nil {
		t.Error("ожидалось отсутствие хранилища")
	}
}
