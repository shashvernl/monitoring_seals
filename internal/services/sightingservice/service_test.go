package sightingservice

import (
	"github.com/shashvernl/monitoring_seals/internal/models"
)

type storageStub struct {
	returnedID uint64
	err        error
	calls      int
	received   *models.SealSighting
}

var _ Storage = (*storageStub)(nil)
