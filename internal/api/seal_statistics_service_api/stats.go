package seal_statistics_service_api

import (
	"context"
	"errors"
	"log"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"

	"github.com/shashvernl/monitoring_seals/internal/services/statisticsservice"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (api *API) GetSealStatistics(
	ctx context.Context,
	request *pbmodels.SealSightingFilter,
) (*pbmodels.SealStatistics, error) {
	filter, err := convertFilterToModel(request)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			err.Error(),
		)
	}

	statistics, err := api.service.GetSealStatistics(
		ctx,
		filter,
	)
	if err != nil {
		return nil, convertServiceError(err)
	}

	if statistics == nil {
		return nil, status.Error(
			codes.Internal,
			"сервис статистики вернул пустой результат",
		)
	}

	return convertStatisticsToProto(statistics), nil
}

func convertServiceError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(
			codes.Canceled,
			"запрос отменён",
		)

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(
			codes.DeadlineExceeded,
			"превышено время ожидания ответа",
		)

	case errors.Is(err, statisticsservice.ErrInvalidSightingID),
		errors.Is(err, statisticsservice.ErrInvalidSpeciesID),
		errors.Is(err, statisticsservice.ErrInvalidRegionID),
		errors.Is(err, statisticsservice.ErrInvalidDateRange):

		return status.Error(
			codes.InvalidArgument,
			err.Error(),
		)

	default:
		log.Printf(
			"ошибка получения статистики наблюдений: %v",
			err,
		)

		return status.Error(
			codes.Internal,
			"не удалось получить статистику наблюдений",
		)
	}
}
