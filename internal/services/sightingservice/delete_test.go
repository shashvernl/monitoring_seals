package sightingservice

import (
	"context"
	"errors"
	"testing"
)

func (stub *storageStub) DeleteSealSighting(
	ctx context.Context,
	id uint64,
) error {
	stub.calls++

	return stub.err
}

func TestDeleteSealSightingSuccess(t *testing.T) {
	storage := &storageStub{}

	service := New(storage, 1, &producerStub{})

	err := service.DeleteSealSighting(
		context.Background(),
		1,
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if storage.calls != 1 {
		t.Error("ожидался один вызов хранилища")
	}
}

func TestDeleteSealSightingInvalidID(t *testing.T) {
	storage := &storageStub{}

	service := New(storage, 1, &producerStub{})

	err := service.DeleteSealSighting(
		context.Background(),
		0,
	)

	if !errors.Is(err, ErrInvalidSightingID) {
		t.Errorf("неверная ошибка: %v", err)
	}

	if storage.calls != 0 {
		t.Error("хранилище не должно вызываться")
	}
}

func TestDeleteSealSightingStorageError(t *testing.T) {
	storageError := errors.New("ошибка удаления")

	storage := &storageStub{
		err: storageError,
	}

	service := New(storage, 1, &producerStub{})

	err := service.DeleteSealSighting(
		context.Background(),
		15,
	)

	if !errors.Is(err, storageError) {
		t.Errorf(
			"ожидалась ошибка хранилища, получено %v", err,
		)
	}
}
