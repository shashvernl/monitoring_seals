package seal_sightings_service_api

import (
	"context"

	"github.com/shashvernl/monitoring_seals/internal/models"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"
	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_sightings_api"
)

type SightingService interface {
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

type StatisticsClient interface {
	GetSealStatistics(
		ctx context.Context,
		filter *pbmodels.SealSightingFilter,
	) (*pbmodels.SealStatistics, error)
}

type API struct {
	pb.UnimplementedSealSightingsServiceServer

	service          SightingService
	statisticsClient StatisticsClient
}

var _ pb.SealSightingsServiceServer = (*API)(nil)

func New(
	service SightingService,
	statisticsClient StatisticsClient,
) *API {
	return &API{
		service:          service,
		statisticsClient: statisticsClient,
	}
}
