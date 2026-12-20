package sightingservice

import (
	"context"
	"errors"
	"testing"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

type storageStub struct {
	Storage
	returnedID uint64
	err        error
	calls      int
	received   *models.SealSighting
}

func (stub *storageStub) UpsertSealSighting(
	ctx context.Context,
	sighting *models.SealSighting,
) (uint64, error) {
	stub.calls++
	stub.received = sighting

	return stub.returnedID, stub.err
}

func TestUpsertSealSightingSuccess(t *testing.T) {
	storage := &storageStub{
		returnedID: 15,
	}

	service := New(storage, 1)

	sighting := validSighting()

	id, err := service.UpsertSealSighting(
		context.Background(),
		sighting,
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if id != 15 {
		t.Errorf("ожидался ID 15, получено %d", id)
	}

	if storage.calls != 1 {
		t.Errorf(
			"ожидался один вызов хранилища, получено %d",
			storage.calls,
		)
	}

	if storage.received != sighting {
		t.Error("в хранилище передано другое наблюдение")
	}
}

func TestUpsertSealSightingStorageError(t *testing.T) {
	storageError := errors.New("ошибка PostgreSQL")

	storage := &storageStub{
		err: storageError,
	}

	service := New(storage, 1)

	id, err := service.UpsertSealSighting(
		context.Background(),
		validSighting(),
	)

	if !errors.Is(err, storageError) {
		t.Errorf(
			"ожидалась ошибка хранилища, получено %v",
			err,
		)
	}

	if id != 0 {
		t.Errorf("ожидался ID 0, получено %d", id)
	}
}

func TestUpsertSealSightingValidationError(t *testing.T) {
	storage := &storageStub{}
	service := New(storage, 1)
	sighting := validSighting()
	sighting.Count = -10

	id, err := service.UpsertSealSighting(
		context.Background(),
		sighting,
	)

	if !errors.Is(err, ErrInvalidCount) {
		t.Errorf(
			"ожидалась ошибка количества, получено %v",
			err,
		)
	}
	if id != 0 {
		t.Errorf("ожидался ID 0, получено %d", id)
	}
	if storage.calls != 0 {
		t.Error("хранилище вызвано при некорректных данных")
	}
}
