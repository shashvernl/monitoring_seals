package seal_statistics_service_api

import (
	"fmt"
	"time"

	"github.com/shashvernl/monitoring_seals/internal/models"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"

	"google.golang.org/protobuf/types/known/timestamppb"
)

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

func convertStatisticsToProto(
	statistics *models.SealStatistics,
) *pbmodels.SealStatistics {
	if statistics == nil {
		return nil
	}

	return &pbmodels.SealStatistics{
		TotalSightings:       statistics.TotalSightings,
		TotalAnimalsObserved: statistics.TotalAnimalsObserved,
		AverageCount:         statistics.AverageCount,
		MinCount:             int32(statistics.MinCount),
		MaxCount:             int32(statistics.MaxCount),
	}
}
