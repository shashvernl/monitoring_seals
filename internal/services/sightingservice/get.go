package sightingservice

import (
	"context"
	"fmt"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func (service *Service) GetSealSightings(
	ctx context.Context,
	filter models.SealSightingFilter,
) ([]*models.SealSighting, error) {
	err := service.validateFilter(filter)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка валидации фильтра: %w", err,
		)
	}

	sightings, err := service.storage.GetSealSightings(
		ctx,
		filter,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка получения наблюдений: %w", err,
		)
	}

	return sightings, nil
}

func (service *Service) GetSealSpecies(
	ctx context.Context,
) ([]*models.SealSpecies, error) {
	species, err := service.storage.GetSealSpecies(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка получения видов тюленей: %w", err,
		)
	}

	return species, nil
}

func (service *Service) GetObservationRegions(
	ctx context.Context,
) ([]*models.ObservationRegion, error) {
	regions, err := service.storage.GetObservationRegions(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка получения регионов наблюдений: %w", err,
		)
	}

	return regions, nil
}
