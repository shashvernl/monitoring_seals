package seal_sightings_service_api

import (
	"fmt"
	"time"

	"github.com/shashvernl/monitoring_seals/internal/models"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func convertTimestamp(
	timestamp *timestamppb.Timestamp,
) (*time.Time, error) {
	if timestamp == nil {
		return nil, nil
	}

	if err := timestamp.CheckValid(); err != nil {
		return nil, fmt.Errorf(
			"некорректное значение времени: %w", err,
		)
	}

	date := timestamp.AsTime()

	return &date, nil
}

func convertSightingToModel(
	sighting *pbmodels.SealSighting,
) (*models.SealSighting, error) {
	if sighting == nil {
		return nil, fmt.Errorf(
			"наблюдение не передано",
		)
	}

	date, err := convertTimestamp(sighting.SightingDate)
	if err != nil {
		return nil, fmt.Errorf(
			"некорректная дата наблюдения: %w", err,
		)
	}

	if date == nil {
		return nil, fmt.Errorf(
			"дата наблюдения не указана",
		)
	}

	return &models.SealSighting{
		ID:           sighting.Id,
		SpeciesID:    sighting.SpeciesId,
		RegionID:     sighting.RegionId,
		SightingDate: *date,
		Count:        int(sighting.Count),
		Latitude:     sighting.Latitude,
		Longitude:    sighting.Longitude,
		Notes:        sighting.Notes,
	}, nil
}

func convertSightingToProto(
	sighting *models.SealSighting,
) *pbmodels.SealSighting {
	if sighting == nil {
		return nil
	}

	return &pbmodels.SealSighting{
		Id:           sighting.ID,
		SpeciesId:    sighting.SpeciesID,
		RegionId:     sighting.RegionID,
		SightingDate: timestamppb.New(sighting.SightingDate),
		Count:        int32(sighting.Count),
		Latitude:     sighting.Latitude,
		Longitude:    sighting.Longitude,
		Notes:        sighting.Notes,
	}
}

func convertFilterToModel(
	filter *pbmodels.SealSightingFilter,
) (models.SealSightingFilter, error) {
	if filter == nil {
		return models.SealSightingFilter{},
			fmt.Errorf("фильтр наблюдений не передан")
	}

	dateFrom, err := convertTimestamp(filter.DateFrom)
	if err != nil {
		return models.SealSightingFilter{},
			fmt.Errorf("некорректная начальная дата: %w", err)
	}

	dateTo, err := convertTimestamp(filter.DateTo)
	if err != nil {
		return models.SealSightingFilter{},
			fmt.Errorf("некорректная конечная дата: %w", err)
	}

	return models.SealSightingFilter{
		ID:        filter.Id,
		SpeciesID: filter.SpeciesId,
		RegionID:  filter.RegionId,
		DateFrom:  dateFrom,
		DateTo:    dateTo,
	}, nil
}

func convertSpeciesToProto(
	species *models.SealSpecies,
) *pbmodels.SealSpecies {
	if species == nil {
		return nil
	}

	return &pbmodels.SealSpecies{
		Id:          species.ID,
		Name:        species.Name,
		LatinName:   species.LatinName,
		Description: species.Description,
		Habitat:     species.Habitat,
	}
}

func convertRegionToProto(
	region *models.ObservationRegion,
) *pbmodels.ObservationRegion {
	if region == nil {
		return nil
	}

	return &pbmodels.ObservationRegion{
		Id:        region.ID,
		Name:      region.Name,
		Latitude:  region.Latitude,
		Longitude: region.Longitude,
	}
}
