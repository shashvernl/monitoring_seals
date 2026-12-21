package sightingservice

import (
	"context"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

type storageStub struct {
	returnedID uint64
	err        error
	calls      int
	received   *models.SealSighting
}

var _ Storage = (*storageStub)(nil)

type producerStub struct {
	events []models.SealSightingEvent
	err    error
	calls  int
}

var _ Producer = (*producerStub)(nil)

func (stub *producerStub) Publish(
	ctx context.Context,
	event models.SealSightingEvent,
) error {
	stub.calls++

	stub.events = append(
		stub.events,
		event,
	)

	return stub.err
}
