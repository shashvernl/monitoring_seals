package sightingservice

import (
	"context"
	"errors"
	"testing"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func (stub *storageStub) GetSealSightings(
	ctx context.Context,
	filter models.SealSightingFilter,
) ([]*models.SealSighting, error) {
	stub.calls++

	if stub.err != nil {
		return nil, stub.err
	}

	return []*models.SealSighting{
		validSighting(),
	}, nil
}

func (stub *storageStub) GetSealSpecies(
	ctx context.Context,
) ([]*models.SealSpecies, error) {
	stub.calls++

	if stub.err != nil {
		return nil, stub.err
	}

	return []*models.SealSpecies{
		{
			ID:        1,
			Name:      "Байкальская нерпа",
			LatinName: "Pusa sibirica",
		},
	}, nil
}

func (stub *storageStub) GetObservationRegions(
	ctx context.Context,
) ([]*models.ObservationRegion, error) {
	stub.calls++

	if stub.err != nil {
		return nil, stub.err
	}

	return []*models.ObservationRegion{
		{
			ID:   1,
			Name: "Озеро Байкал",
		},
	}, nil
}

func TestGetSealSightingsSuccess(t *testing.T) {
	storage := &storageStub{}
	service := New(storage, 1, &producerStub{})

	sightings, err := service.GetSealSightings(
		context.Background(),
		models.SealSightingFilter{},
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(sightings) != 1 {
		t.Fatalf(
			"ожидалось одно наблюдение, получено %d",
			len(sightings),
		)
	}

	if sightings[0].Count != 15 {
		t.Error("некорректное количество животных")
	}

	if storage.calls != 1 {
		t.Error("хранилище должно вызываться один раз")
	}
}

func TestGetSealSightingsInvalidFilter(t *testing.T) {
	storage := &storageStub{}
	service := New(storage, 1, &producerStub{})

	zero := uint64(0)

	filter := models.SealSightingFilter{
		SpeciesID: &zero,
	}

	result, err := service.GetSealSightings(
		context.Background(),
		filter,
	)

	if !errors.Is(err, ErrInvalidSpeciesID) {
		t.Errorf("неверная ошибка: %v", err)
	}

	if result != nil {
		t.Error("ожидался пустой результат")
	}

	if storage.calls != 0 {
		t.Error("хранилище не должно вызываться")
	}
}

func TestGetSealSightingsStorageError(t *testing.T) {
	storageError := errors.New("ошибка PostgreSQL")

	storage := &storageStub{
		err: storageError,
	}

	service := New(storage, 1, &producerStub{})

	_, err := service.GetSealSightings(
		context.Background(),
		models.SealSightingFilter{},
	)

	if !errors.Is(err, storageError) {
		t.Errorf("ожидалась ошибка хранилища: %v", err)
	}
}

func TestGetSealSpeciesSuccess(t *testing.T) {
	storage := &storageStub{}
	service := New(storage, 1, &producerStub{})

	species, err := service.GetSealSpecies(
		context.Background(),
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(species) != 1 {
		t.Fatal("неверное количество видов")
	}

	if species[0].Name != "Байкальская нерпа" {
		t.Error("неверное название вида")
	}
}

func TestGetSealSpeciesError(t *testing.T) {
	storageError := errors.New("ошибка получения видов")

	storage := &storageStub{
		err: storageError,
	}

	service := New(storage, 1, &producerStub{})

	_, err := service.GetSealSpecies(context.Background())

	if !errors.Is(err, storageError) {
		t.Errorf("ожидалась ошибка хранилища: %v", err)
	}
}

func TestGetObservationRegionsSuccess(t *testing.T) {
	storage := &storageStub{}
	service := New(storage, 1, &producerStub{})

	regions, err := service.GetObservationRegions(
		context.Background(),
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(regions) != 1 {
		t.Fatal("неверное количество регионов")
	}

	if regions[0].Name != "Озеро Байкал" {
		t.Error("неверное название региона")
	}
}

func TestGetObservationRegionsError(t *testing.T) {
	storageError := errors.New("ошибка получения регионов")

	storage := &storageStub{
		err: storageError,
	}

	service := New(storage, 1, &producerStub{})

	_, err := service.GetObservationRegions(
		context.Background(),
	)

	if !errors.Is(err, storageError) {
		t.Errorf("ожидалась ошибка хранилища: %v", err)
	}
}
