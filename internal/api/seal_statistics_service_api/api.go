package seal_statistics_service_api

import (
	"context"

	"github.com/shashvernl/monitoring_seals/internal/models"

	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_statistics_api"
)

type StatisticsService interface {
	GetSealStatistics(
		ctx context.Context,
		filter models.SealSightingFilter,
	) (*models.SealStatistics, error)
}

type API struct {
	pb.UnimplementedSealStatisticsServiceServer

	service StatisticsService
}

var _ pb.SealStatisticsServiceServer = (*API)(nil)

func New(service StatisticsService) *API {
	return &API{
		service: service,
	}
}
