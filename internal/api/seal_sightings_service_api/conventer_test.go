package seal_sightings_service_api

import (
	"testing"
	"time"

	"github.com/shashvernl/monitoring_seals/internal/models"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestConvertSightingToModel(t *testing.T) {
	sighting := validSighting()
	sighting.Id = 5

	result, err := convertSightingToModel(sighting)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if result.ID != 5 ||
		result.SpeciesID != 1 ||
		result.RegionID != 1 ||
		result.Count != 15 {
		t.Error("некорректное преобразование наблюдения")
	}

	if !result.SightingDate.Equal(
		sighting.SightingDate.AsTime(),
	) {
		t.Error("некорректная дата наблюдения")
	}

	if result.Latitude != sighting.Latitude ||
		result.Longitude != sighting.Longitude ||
		result.Notes != sighting.Notes {
		t.Error("некорректно преобразованы дополнительные поля")
	}
}

func TestConvertSightingToModelErrors(t *testing.T) {
	tests := []struct {
		name     string
		sighting *pbmodels.SealSighting
	}{
		{
			name:     "Наблюдение равно nil",
			sighting: nil,
		},
		{
			name:     "Дата отсутствует",
			sighting: &pbmodels.SealSighting{},
		},
		{
			name: "Некорректная дата",
			sighting: &pbmodels.SealSighting{
				SightingDate: &timestamppb.Timestamp{
					Seconds: 253402300800,
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := convertSightingToModel(
				test.sighting,
			)

			if err == nil {
				t.Fatal("ожидалась ошибка")
			}

			if result != nil {
				t.Error("результат должен быть nil")
			}
		})
	}
}

func TestConvertSightingRoundTrip(t *testing.T) {
	original := validSighting()
	original.Id = 10

	model, err := convertSightingToModel(original)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	result := convertSightingToProto(model)

	if !proto.Equal(original, result) {
		t.Errorf(
			"после преобразования данные изменились: %v",
			result,
		)
	}
}

func TestConvertFilterToModel(t *testing.T) {
	id := uint64(1)
	speciesID := uint64(2)
	regionID := uint64(3)

	dateFrom := time.Date(
		2025, 1, 1, 0, 0, 0, 0, time.UTC,
	)

	dateTo := time.Date(
		2025, 12, 1, 0, 0, 0, 0, time.UTC,
	)

	filter := &pbmodels.SealSightingFilter{
		Id:        &id,
		SpeciesId: &speciesID,
		RegionId:  &regionID,
		DateFrom:  timestamppb.New(dateFrom),
		DateTo:    timestamppb.New(dateTo),
	}

	result, err := convertFilterToModel(filter)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if result.ID == nil || *result.ID != id {
		t.Error("неверный ID наблюдения")
	}

	if result.SpeciesID == nil ||
		*result.SpeciesID != speciesID {
		t.Error("неверный ID вида")
	}

	if result.RegionID == nil ||
		*result.RegionID != regionID {
		t.Error("неверный ID региона")
	}

	if result.DateFrom == nil ||
		!result.DateFrom.Equal(dateFrom) {
		t.Error("неверная начальная дата")
	}

	if result.DateTo == nil ||
		!result.DateTo.Equal(dateTo) {
		t.Error("неверная конечная дата")
	}
}

func TestConvertFilterToModelErrors(t *testing.T) {
	invalidDate := &timestamppb.Timestamp{
		Seconds: 253402300800,
	}

	tests := []struct {
		name   string
		filter *pbmodels.SealSightingFilter
	}{
		{
			name:   "Фильтр равен nil",
			filter: nil,
		},
		{
			name: "Некорректная начальная дата",
			filter: &pbmodels.SealSightingFilter{
				DateFrom: invalidDate,
			},
		},
		{
			name: "Некорректная конечная дата",
			filter: &pbmodels.SealSightingFilter{
				DateTo: invalidDate,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := convertFilterToModel(test.filter)

			if err == nil {
				t.Error("ожидалась ошибка")
			}
		})
	}
}

func TestConvertSpeciesToProto(t *testing.T) {
	species := &models.SealSpecies{
		ID:          1,
		Name:        "Байкальская нерпа",
		LatinName:   "Pusa sibirica",
		Description: "Пресноводный тюлень",
		Habitat:     "Озеро Байкал",
	}

	result := convertSpeciesToProto(species)

	if result.Id != species.ID ||
		result.Name != species.Name ||
		result.LatinName != species.LatinName ||
		result.Description != species.Description ||
		result.Habitat != species.Habitat {
		t.Error("некорректное преобразование вида")
	}
}

func TestConvertRegionToProto(t *testing.T) {
	region := &models.ObservationRegion{
		ID:        1,
		Name:      "Озеро Байкал",
		Latitude:  53.5,
		Longitude: 108.1,
	}

	result := convertRegionToProto(region)

	if result.Id != region.ID ||
		result.Name != region.Name ||
		result.Latitude != region.Latitude ||
		result.Longitude != region.Longitude {
		t.Error("некорректное преобразование региона")
	}
}

func TestConvertNilModels(t *testing.T) {
	if convertSightingToProto(nil) != nil {
		t.Error("ожидался nil для наблюдения")
	}

	if convertSpeciesToProto(nil) != nil {
		t.Error("ожидался nil для вида")
	}

	if convertRegionToProto(nil) != nil {
		t.Error("ожидался nil для региона")
	}
}
