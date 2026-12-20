package statisticsservice

import (
	"context"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

type storageStub struct {
	statistics *models.SealStatistics
	err        error
	calls      int
}

func (stub *storageStub) GetSealStatistics(
	ctx context.Context,
	filter models.SealSightingFilter,
) (*models.SealStatistics, error) {
	stub.calls++

	return stub.statistics, stub.err
}

type cacheStub struct {
	statistics    *models.SealStatistics
	found         bool
	getErr        error
	setErr        error
	invalidateErr error

	getCalls        int
	setCalls        int
	invalidateCalls int
	version         uint64
	savedVersion    uint64

	savedStatistics *models.SealStatistics
}

func (stub *cacheStub) Get(
	ctx context.Context,
	filter models.SealSightingFilter,
) (*models.SealStatistics, bool, uint64, error) {
	stub.getCalls++

	return stub.statistics,
		stub.found,
		stub.version,
		stub.getErr
}

func (stub *cacheStub) Set(
	ctx context.Context,
	filter models.SealSightingFilter,
	statistics *models.SealStatistics,
	version uint64,
) error {
	stub.setCalls++
	stub.savedStatistics = statistics
	stub.savedVersion = version

	return stub.setErr
}
func (stub *cacheStub) Invalidate(
	ctx context.Context,
) error {
	stub.invalidateCalls++
	return stub.invalidateErr
}

func validStatistics() *models.SealStatistics {
	return &models.SealStatistics{
		TotalSightings:       5,
		TotalAnimalsObserved: 100,
		AverageCount:         20,
		MinCount:             10,
		MaxCount:             30,
	}
}

var _ Storage = (*storageStub)(nil)
var _ Cache = (*cacheStub)(nil)
