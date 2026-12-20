package sightingstorage

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func (storage *Storage) UpsertSealSighting(
	ctx context.Context,
	sighting *models.SealSighting,
) (uint64, error) {
	if sighting == nil {
		return 0, fmt.Errorf("наблюдение не передано")
	}

	query := storage.upsertQuery(sighting)

	queryText, args, err := query.ToSql()
	if err != nil {
		return 0, fmt.Errorf(
			"ошибка построения SQL-запроса: %w", err,
		)
	}

	var id uint64

	err = storage.db.QueryRow(
		ctx,
		queryText,
		args...,
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf(
			"ошибка сохранения наблюдения: %w", err,
		)
	}

	return id, nil
}

func (storage *Storage) upsertQuery(
	sighting *models.SealSighting,
) squirrel.Sqlizer {
	sealSighting := &SealSighting{
		ID:           sighting.ID,
		SpeciesID:    sighting.SpeciesID,
		RegionID:     sighting.RegionID,
		SightingDate: sighting.SightingDate,
		Count:        sighting.Count,
		Latitude:     sighting.Latitude,
		Longitude:    sighting.Longitude,
		Notes:        sighting.Notes,
	}

	if sealSighting.ID == 0 {
		return squirrel.
			Insert(sealSightingsTableName).
			Columns(
				SpeciesIDColumnName,
				RegionIDColumnName,
				SightingDateColumnName,
				CountColumnName,
				LatitudeColumnName,
				LongitudeColumnName,
				NotesColumnName,
			).
			Values(
				sealSighting.SpeciesID,
				sealSighting.RegionID,
				sealSighting.SightingDate,
				sealSighting.Count,
				sealSighting.Latitude,
				sealSighting.Longitude,
				sealSighting.Notes,
			).
			Suffix("RETURNING " + IDColumnName).
			PlaceholderFormat(squirrel.Dollar)
	}

	return squirrel.
		Update(sealSightingsTableName).
		Set(SpeciesIDColumnName, sealSighting.SpeciesID).
		Set(RegionIDColumnName, sealSighting.RegionID).
		Set(SightingDateColumnName, sealSighting.SightingDate).
		Set(CountColumnName, sealSighting.Count).
		Set(LatitudeColumnName, sealSighting.Latitude).
		Set(LongitudeColumnName, sealSighting.Longitude).
		Set(NotesColumnName, sealSighting.Notes).
		Where(squirrel.Eq{
			IDColumnName: sealSighting.ID,
		}).
		Suffix("RETURNING " + IDColumnName).
		PlaceholderFormat(squirrel.Dollar)
}
