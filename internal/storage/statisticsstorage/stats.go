package statisticsstorage

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/shashvernl/monitoring_seals/internal/models"
)

const (
	sealSightingsTableName = "seal_sightings"

	IDColumnName           = "id"
	SpeciesIDColumnName    = "species_id"
	RegionIDColumnName     = "region_id"
	SightingDateColumnName = "sighting_date"
	CountColumnName        = "count"
)

func (storage *Storage) GetSealStatistics(
	ctx context.Context,
	filter models.SealSightingFilter,
) (*models.SealStatistics, error) {
	query := storage.statsQuery(filter)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка построения запроса статистики: %w", err,
		)
	}
	var statistics models.SealStatistics
	err = storage.db.QueryRow(
		ctx,
		queryText,
		args...,
	).Scan(
		&statistics.TotalSightings,
		&statistics.TotalAnimalsObserved,
		&statistics.AverageCount,
		&statistics.MinCount,
		&statistics.MaxCount,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка получения статистики наблюдений: %w", err,
		)
	}
	return &statistics, nil
}

func (storage *Storage) statsQuery(
	filter models.SealSightingFilter,
) squirrel.Sqlizer {
	query := squirrel.
		Select(
			"COUNT(*)",
			"COALESCE(SUM("+CountColumnName+"), 0)",
			"COALESCE(AVG("+CountColumnName+"), 0)::float8",
			"COALESCE(MIN("+CountColumnName+"), 0)",
			"COALESCE(MAX("+CountColumnName+"), 0)",
		).
		From(sealSightingsTableName).
		PlaceholderFormat(squirrel.Dollar)
	if filter.ID != nil {
		query = query.Where(
			squirrel.Eq{
				IDColumnName: *filter.ID,
			},
		)
	}
	if filter.SpeciesID != nil {
		query = query.Where(
			squirrel.Eq{
				SpeciesIDColumnName: *filter.SpeciesID,
			},
		)
	}
	if filter.RegionID != nil {
		query = query.Where(
			squirrel.Eq{
				RegionIDColumnName: *filter.RegionID,
			},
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
	return query
}
