package sightingservice

import (
	"context"
	"errors"
	"testing"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func TestPublishCreatedEvent(t *testing.T) {
	storage := &storageStub{
		returnedID: 15,
	}

	producer := &producerStub{}

	service := New(storage, 1, producer)

	sighting := validSighting()
	sighting.ID = 0

	id, err := service.UpsertSealSighting(
		context.Background(),
		sighting,
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if id != 15 {
		t.Fatalf("ожидался ID 15, получен %d", id)
	}

	if producer.calls != 1 {
		t.Fatalf(
			"ожидалась одна публикация, получено %d",
			producer.calls,
		)
	}

	if len(producer.events) != 1 {
		t.Fatal("событие не сохранено")
	}

	expected := models.SealSightingEvent{
		EventType:  models.SealSightingCreated,
		SightingID: 15,
		SpeciesID:  sighting.SpeciesID,
		RegionID:   sighting.RegionID,
	}

	if producer.events[0] != expected {
		t.Errorf(
			"получено %+v, ожидалось %+v",
			producer.events[0],
			expected,
		)
	}
}

func TestPublishUpdatedEvent(t *testing.T) {
	storage := &storageStub{
		returnedID: 25,
	}

	producer := &producerStub{}

	service := New(storage, 1, producer)

	sighting := validSighting()
	sighting.ID = 25

	_, err := service.UpsertSealSighting(
		context.Background(),
		sighting,
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(producer.events) != 1 {
		t.Fatal("ожидалось одно событие")
	}

	event := producer.events[0]

	if event.EventType != models.SealSightingUpdated {
		t.Errorf(
			"неверный тип события: %s",
			event.EventType,
		)
	}

	if event.SightingID != 25 {
		t.Error("неверный ID наблюдения")
	}

	if event.SpeciesID != sighting.SpeciesID ||
		event.RegionID != sighting.RegionID {
		t.Error("неверные данные события")
	}
}

func TestPublishDeletedEvent(t *testing.T) {
	storage := &storageStub{}
	producer := &producerStub{}

	service := New(storage, 1, producer)

	err := service.DeleteSealSighting(
		context.Background(),
		10,
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(producer.events) != 1 {
		t.Fatal("ожидалось одно событие")
	}

	expected := models.SealSightingEvent{
		EventType:  models.SealSightingDeleted,
		SightingID: 10,
	}

	if producer.events[0] != expected {
		t.Errorf(
			"получено %+v, ожидалось %+v",
			producer.events[0],
			expected,
		)
	}
}

func TestNoPublishOnUpsertStorageError(t *testing.T) {
	storage := &storageStub{
		err: errors.New("ошибка PostgreSQL"),
	}

	producer := &producerStub{}

	service := New(storage, 1, producer)

	_, err := service.UpsertSealSighting(
		context.Background(),
		validSighting(),
	)

	if err == nil {
		t.Fatal("ожидалась ошибка хранилища")
	}

	if producer.calls != 0 {
		t.Error(
			"событие не должно публиковаться при ошибке БД",
		)
	}
}

func TestNoPublishOnDeleteStorageError(t *testing.T) {
	storage := &storageStub{
		err: errors.New("ошибка удаления"),
	}

	producer := &producerStub{}

	service := New(storage, 1, producer)

	err := service.DeleteSealSighting(
		context.Background(),
		15,
	)

	if err == nil {
		t.Fatal("ожидалась ошибка удаления")
	}

	if producer.calls != 0 {
		t.Error(
			"событие не должно публиковаться при ошибке удаления",
		)
	}
}

func TestNoPublishOnValidationError(t *testing.T) {
	storage := &storageStub{}
	producer := &producerStub{}

	service := New(storage, 1, producer)

	sighting := validSighting()
	sighting.Count = 0

	_, err := service.UpsertSealSighting(
		context.Background(),
		sighting,
	)

	if err == nil {
		t.Fatal("ожидалась ошибка валидации")
	}

	if storage.calls != 0 {
		t.Error("хранилище не должно вызываться")
	}

	if producer.calls != 0 {
		t.Error("Producer не должен вызываться")
	}
}

func TestNoPublishOnInvalidDeleteID(t *testing.T) {
	storage := &storageStub{}
	producer := &producerStub{}

	service := New(storage, 1, producer)

	err := service.DeleteSealSighting(
		context.Background(),
		0,
	)

	if !errors.Is(err, ErrInvalidSightingID) {
		t.Fatalf("неверная ошибка: %v", err)
	}

	if producer.calls != 0 {
		t.Error("Producer не должен вызываться")
	}
}

func TestUpsertKafkaError(t *testing.T) {
	storage := &storageStub{
		returnedID: 50,
	}

	producer := &producerStub{
		err: errors.New("Kafka недоступна"),
	}

	service := New(storage, 1, producer)

	id, err := service.UpsertSealSighting(
		context.Background(),
		validSighting(),
	)

	if err != nil {
		t.Fatalf(
			"сохранённое наблюдение должно вернуть успешный результат: %v",
			err,
		)
	}

	if id != 50 {
		t.Error("потерян ID сохранённого наблюдения")
	}

	if producer.calls != 1 {
		t.Error("ожидалась попытка публикации")
	}

	if storage.calls != 1 {
		t.Error("повторная запись в БД недопустима")
	}
}

func TestDeleteKafkaError(t *testing.T) {
	storage := &storageStub{}

	producer := &producerStub{
		err: errors.New("Kafka недоступна"),
	}

	service := New(storage, 1, producer)

	err := service.DeleteSealSighting(
		context.Background(),
		10,
	)

	if err != nil {
		t.Fatalf(
			"успешное удаление не должно возвращать ошибку Kafka: %v",
			err,
		)
	}

	if producer.calls != 1 {
		t.Error("ожидалась попытка публикации")
	}

	if storage.calls != 1 {
		t.Error("повторное удаление недопустимо")
	}
}
