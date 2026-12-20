package pgstorage

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

func (storage *PGstorage) GetSealSightings(
	ctx context.Context,
	filter models.SealSightingFilter,
) ([]*models.SealSighting, error) {
	query := storage.getQuery(filter)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка построения запроса наблюдений: %w", err,
		)
	}
	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка получения наблюдений: %w", err,
		)
	}
	sightings, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[SealSighting],
	)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка чтения наблюдений: %w", err,
		)
	}
	result := make([]*models.SealSighting, 0, len(sightings))

	for _, sighting := range sightings {
		result = append(result, &models.SealSighting{
			ID:           sighting.ID,
			SpeciesID:    sighting.SpeciesID,
			RegionID:     sighting.RegionID,
			SightingDate: sighting.SightingDate,
			Count:        sighting.Count,
			Latitude:     sighting.Latitude,
			Longitude:    sighting.Longitude,
			Notes:        sighting.Notes,
		})
	}

	return result, nil
}

func (storage *PGstorage) getQuery(
	filter models.SealSightingFilter,
) squirrel.Sqlizer {
	query := squirrel.
		Select(
			IDColumnName,
			SpeciesIDColumnName,
			RegionIDColumnName,
			SightingDateColumnName,
			CountColumnName,
			LatitudeColumnName,
			LongitudeColumnName,
			NotesColumnName,
		).
		From(sealSightingsTableName).
		PlaceholderFormat(squirrel.Dollar)
	if filter.ID != nil {
		query = query.Where(
			squirrel.Eq{IDColumnName: *filter.ID},
		)
	}
	if filter.SpeciesID != nil {
		query = query.Where(
			squirrel.Eq{SpeciesIDColumnName: *filter.SpeciesID},
		)
	}
	if filter.RegionID != nil {
		query = query.Where(
			squirrel.Eq{RegionIDColumnName: *filter.RegionID},
		)
	}
	if filter.DateFrom != nil {
		query = query.Where(
			squirrel.GtOrEq{
				SightingDateColumnName: *filter.DateFrom,
			},
		)
	}
	if filter.DateTo != nil {
		query = query.Where(
			squirrel.LtOrEq{
				SightingDateColumnName: *filter.DateTo,
			},
		)
	}
	return query.OrderBy(
		SightingDateColumnName+" DESC",
		IDColumnName+" DESC",
	)
}

func (storage *PGstorage) GetSealSpecies(
	ctx context.Context,
) ([]*models.SealSpecies, error) {
	query := squirrel.
		Select(
			IDColumnName,
			NameColumnName,
			LatinNameColumnName,
			DescriptionColumnName,
			HabitatColumnName,
		).
		From(sealSpeciesTableName).
		OrderBy(IDColumnName).
		PlaceholderFormat(squirrel.Dollar)

	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка построения запроса видов: %w", err,
		)
	}

	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка получения видов тюленей: %w", err,
		)
	}

	speciesList, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[SealSpecies],
	)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка чтения видов тюленей: %w", err,
		)
	}

	result := make([]*models.SealSpecies, 0, len(speciesList))

	for _, species := range speciesList {
		result = append(result, &models.SealSpecies{
			ID:          species.ID,
			Name:        species.Name,
			LatinName:   species.LatinName,
			Description: species.Description,
			Habitat:     species.Habitat,
		})
	}

	return result, nil
}
func (storage *PGstorage) GetObservationRegions(
	ctx context.Context,
) ([]*models.ObservationRegion, error) {
	query := squirrel.
		Select(
			IDColumnName,
			NameColumnName,
			LatitudeColumnName,
			LongitudeColumnName,
		).
		From(observationRegionsTableName).
		OrderBy(IDColumnName).
		PlaceholderFormat(squirrel.Dollar)

	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка построения запроса регионов: %w", err,
		)
	}

	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка получения регионов: %w", err,
		)
	}

	regions, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[ObservationRegion],
	)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка чтения регионов: %w", err,
		)
	}

	result := make([]*models.ObservationRegion, 0, len(regions))

	for _, region := range regions {
		result = append(result, &models.ObservationRegion{
			ID:        region.ID,
			Name:      region.Name,
			Latitude:  region.Latitude,
			Longitude: region.Longitude,
		})
	}

	return result, nil
}
