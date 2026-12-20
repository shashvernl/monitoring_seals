package statisticsservice

import (
	"context"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

type Storage interface {
	GetSealStatistics(
		ctx context.Context,
		filter models.SealSightingFilter,
	) (*models.SealStatistics, error)
}

type Cache interface {
	Get(
		ctx context.Context,
		filter models.SealSightingFilter,
	) (*models.SealStatistics, bool, uint64, error)

	Set(
		ctx context.Context,
		filter models.SealSightingFilter,
		statistics *models.SealStatistics,
		version uint64,
	) error

	Invalidate(ctx context.Context) error
}

type Service struct {
	storage Storage
	cache   Cache
}

func New(storage Storage, cache Cache) *Service {
	return &Service{
		storage: storage,
		cache:   cache,
	}
}
