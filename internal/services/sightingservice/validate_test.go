package sightingservice

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func validSighting() *models.SealSighting {
	return &models.SealSighting{
		SpeciesID: 1,
		RegionID:  1,
		SightingDate: time.Date(
			2025, 5, 1, 12, 0, 0, 0, time.UTC,
		),
		Count:     15,
		Latitude:  53.55,
		Longitude: 108.15,
		Notes:     "Группа байкальских нерп",
	}
}

func TestValidateSighting(t *testing.T) {
	service := New(nil, 1, &producerStub{})
	tests := []struct {
		name        string
		modify      func(*models.SealSighting)
		expectedErr error
	}{
		{
			name: "Корректное наблюдение",
		},
		{
			name: "Не указан вид",
			modify: func(s *models.SealSighting) {
				s.SpeciesID = 0
			},
			expectedErr: ErrInvalidSpeciesID,
		},
		{
			name: "Не указан регион",
			modify: func(s *models.SealSighting) {
				s.RegionID = 0
			},
			expectedErr: ErrInvalidRegionID,
		},
		{
			name: "Отрицательное количество",
			modify: func(s *models.SealSighting) {
				s.Count = -5
			},
			expectedErr: ErrInvalidCount,
		},
		{
			name: "Нулевое количество",
			modify: func(s *models.SealSighting) {
				s.Count = 0
			},
			expectedErr: ErrInvalidCount,
		},
		{
			name: "Минимальное количество",
			modify: func(s *models.SealSighting) {
				s.Count = 1
			},
		},
		{
			name: "Отсутствует дата",
			modify: func(s *models.SealSighting) {
				s.SightingDate = time.Time{}
			},
			expectedErr: ErrMissingSightingDate,
		},
		{
			name: "Дата в будущем",
			modify: func(s *models.SealSighting) {
				s.SightingDate = time.Now().Add(24 * time.Hour)
			},
			expectedErr: ErrFutureSightingDate,
		},
		{
			name: "Широта меньше -90",
			modify: func(s *models.SealSighting) {
				s.Latitude = -91
			},
			expectedErr: ErrInvalidLatitude,
		},
		{
			name: "Широта больше 90",
			modify: func(s *models.SealSighting) {
				s.Latitude = 91
			},
			expectedErr: ErrInvalidLatitude,
		},
		{
			name: "Некорректная широта NaN",
			modify: func(s *models.SealSighting) {
				s.Latitude = math.NaN()
			},
			expectedErr: ErrInvalidLatitude,
		},
		{
			name: "Долгота меньше -180",
			modify: func(s *models.SealSighting) {
				s.Longitude = -181
			},
			expectedErr: ErrInvalidLongitude,
		},
		{
			name: "Долгота больше 180",
			modify: func(s *models.SealSighting) {
				s.Longitude = 181
			},
			expectedErr: ErrInvalidLongitude,
		},
		{
			name: "Некорректная долгота NaN",
			modify: func(s *models.SealSighting) {
				s.Longitude = math.NaN()
			},
			expectedErr: ErrInvalidLongitude,
		},
		{
			name: "Максимальные допустимые координаты",
			modify: func(s *models.SealSighting) {
				s.Latitude = 90
				s.Longitude = 180
			},
		},
		{
			name: "Минимальные допустимые координаты",
			modify: func(s *models.SealSighting) {
				s.Latitude = -90
				s.Longitude = -180
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sighting := validSighting()

			if tt.modify != nil {
				tt.modify(sighting)
			}

			err := service.validateSighting(sighting)

			if !errors.Is(err, tt.expectedErr) {
				t.Errorf(
					"ожидалась ошибка %v, получено %v",
					tt.expectedErr,
					err,
				)
			}
		})
	}
}

func TestValidateNilSighting(t *testing.T) {
	service := New(nil, 1, &producerStub{})
	err := service.validateSighting(nil)

	if !errors.Is(err, ErrNilSighting) {
		t.Errorf("ожидалась ErrNilSighting, получено %v", err)
	}
}

func TestValidateCustomMinCount(t *testing.T) {
	service := New(nil, 10, &producerStub{})
	sighting := validSighting()
	sighting.Count = 5

	err := service.validateSighting(sighting)

	if !errors.Is(err, ErrInvalidCount) {
		t.Errorf("ожидалась ErrInvalidCount, получено %v", err)
	}
}

func TestValidateFilter(t *testing.T) {
	service := New(nil, 1, &producerStub{})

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
			name: "Некорректный ID вида",
			filter: models.SealSightingFilter{
				SpeciesID: &zero,
			},
			expectedErr: ErrInvalidSpeciesID,
		},
		{
			name: "Некорректный ID региона",
			filter: models.SealSightingFilter{
				RegionID: &zero,
			},
			expectedErr: ErrInvalidRegionID,
		},
		{
			name: "Начальная дата позже конечной",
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
					"ожидалась ошибка %v, получено %v",
					tt.expectedErr,
					err,
				)
			}
		})
	}
}
