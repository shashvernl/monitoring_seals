package statisticsservice

import (
	"errors"
	"testing"
	"time"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func TestValidateFilter(t *testing.T) {
	service := New(nil, nil)

	zero := uint64(0)
	validID := uint64(1)

	dateFrom := time.Date(
		2025, 1, 1, 0, 0, 0, 0, time.UTC,
	)

	dateTo := time.Date(
		2025, 12, 31, 0, 0, 0, 0, time.UTC,
	)

	tests := []struct {
		name        string
		filter      models.SealSightingFilter
		expectedErr error
	}{
		{
			name:   "Пустой фильтр",
			filter: models.SealSightingFilter{},
		},
		{
			name: "Корректный фильтр",
			filter: models.SealSightingFilter{
				ID:        &validID,
				SpeciesID: &validID,
				RegionID:  &validID,
				DateFrom:  &dateFrom,
				DateTo:    &dateTo,
			},
		},
		{
			name: "Некорректный ID наблюдения",
			filter: models.SealSightingFilter{
				ID: &zero,
			},
			expectedErr: ErrInvalidSightingID,
		},
		{
			name: "Некорректный вид",
			filter: models.SealSightingFilter{
				SpeciesID: &zero,
			},
			expectedErr: ErrInvalidSpeciesID,
		},
		{
			name: "Некорректный регион",
			filter: models.SealSightingFilter{
				RegionID: &zero,
			},
			expectedErr: ErrInvalidRegionID,
		},
		{
			name: "Некорректный период",
			filter: models.SealSightingFilter{
				DateFrom: &dateTo,
				DateTo:   &dateFrom,
			},
			expectedErr: ErrInvalidDateRange,
		},
		{
			name: "Одинаковые даты",
			filter: models.SealSightingFilter{
				DateFrom: &dateFrom,
				DateTo:   &dateFrom,
			},
		},
		{
			name: "Только начальная дата",
			filter: models.SealSightingFilter{
				DateFrom: &dateFrom,
			},
		},
		{
			name: "Только конечная дата",
			filter: models.SealSightingFilter{
				DateTo: &dateTo,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.validateFilter(tt.filter)

			if !errors.Is(err, tt.expectedErr) {
				t.Errorf(
					"ожидалось %v, получено %v",
					tt.expectedErr,
					err,
				)
			}
		})
	}
}
