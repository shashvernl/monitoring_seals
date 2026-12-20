package statisticsservice

import (
	"errors"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

var (
	ErrInvalidSightingID = errors.New(
		"некорректный идентификатор наблюдения",
	)

	ErrInvalidSpeciesID = errors.New(
		"некорректный идентификатор вида",
	)

	ErrInvalidRegionID = errors.New(
		"некорректный идентификатор региона",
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
