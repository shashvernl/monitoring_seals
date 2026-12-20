package sightingservice

import (
	"context"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

type Storage interface {
	UpsertSealSighting(
		ctx context.Context,
		sighting *models.SealSighting,
	) (uint64, error)
	GetSealSightings(
		ctx context.Context,
		filter models.SealSightingFilter,
	) ([]*models.SealSighting, error)
	DeleteSealSighting(
		ctx context.Context,
		id uint64,
	) error
	GetSealSpecies(
		ctx context.Context,
	) ([]*models.SealSpecies, error)

	GetObservationRegions(
		ctx context.Context,
	) ([]*models.ObservationRegion, error)
}

type Service struct {
	storage  Storage
	minCount int
}

func New(storage Storage, minCount int) *Service {
	return &Service{
		storage:  storage,
		minCount: minCount,
	}
}
