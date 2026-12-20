package sightingservice

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

var (
	ErrNilSighting = errors.New(
		"наблюдение не передано",
	)
	ErrInvalidSpeciesID = errors.New(
		"некорректный идентификатор вида",
	)
	ErrInvalidRegionID = errors.New(
		"некорректный идентификатор региона",
	)
	ErrInvalidCount = errors.New(
		"некорректное количество тюленей",
	)
	ErrMissingSightingDate = errors.New(
		"дата наблюдения не указана",
	)
	ErrFutureSightingDate = errors.New(
		"дата наблюдения не может быть в будущем",
	)
	ErrInvalidLatitude = errors.New(
		"некорректная широта",
	)
	ErrInvalidLongitude = errors.New(
		"некорректная долгота",
	)
)

func (service *Service) validateSighting(
	sighting *models.SealSighting,
) error {
	if sighting == nil {
		return ErrNilSighting
	}
	if sighting.SpeciesID == 0 {
		return ErrInvalidSpeciesID
	}
	if sighting.RegionID == 0 {
		return ErrInvalidRegionID
	}

	if sighting.Count < service.minCount {
		return fmt.Errorf(
			"%w: минимальное количество — %d",
			ErrInvalidCount,
			service.minCount,
		)
	}
	if sighting.SightingDate.IsZero() {
		return ErrMissingSightingDate
	}

	if sighting.SightingDate.After(time.Now()) {
		return ErrFutureSightingDate
	}
	if math.IsNaN(sighting.Latitude) ||
		sighting.Latitude < -90 ||
		sighting.Latitude > 90 {
		return ErrInvalidLatitude
	}
	if math.IsNaN(sighting.Longitude) ||
		sighting.Longitude < -180 ||
		sighting.Longitude > 180 {
		return ErrInvalidLongitude
	}

	return nil
}

var (
	ErrInvalidSightingID = errors.New(
		"некорректный идентификатор наблюдения",
	)

	ErrInvalidDateRange = errors.New(
		"начальная дата не может быть позже конечной",
	)
)

func (service *Service) validateFilter(
	filter models.SealSightingFilter,
) error {
	if filter.ID != nil && *filter.ID == 0 {
		return ErrInvalidSightingID
	}

	if filter.SpeciesID != nil && *filter.SpeciesID == 0 {
		return ErrInvalidSpeciesID
	}

	if filter.RegionID != nil && *filter.RegionID == 0 {
		return ErrInvalidRegionID
	}

	if filter.DateFrom != nil &&
		filter.DateTo != nil &&
		filter.DateFrom.After(*filter.DateTo) {
		return ErrInvalidDateRange
	}

	return nil
}
