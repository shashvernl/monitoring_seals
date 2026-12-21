package seal_sightings_service_api

import (
	"context"
	"errors"
	"log"

	"github.com/shashvernl/monitoring_seals/internal/services/sightingservice"
	"github.com/shashvernl/monitoring_seals/internal/storage/sightingstorage"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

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

	case errors.Is(err, sightingstorage.ErrSealSightingNotFound):
		return status.Error(
			codes.NotFound,
			"наблюдение не найдено",
		)

	case errors.Is(err, sightingservice.ErrNilSighting),
		errors.Is(err, sightingservice.ErrInvalidSpeciesID),
		errors.Is(err, sightingservice.ErrInvalidRegionID),
		errors.Is(err, sightingservice.ErrInvalidCount),
		errors.Is(err, sightingservice.ErrMissingSightingDate),
		errors.Is(err, sightingservice.ErrFutureSightingDate),
		errors.Is(err, sightingservice.ErrInvalidLatitude),
		errors.Is(err, sightingservice.ErrInvalidLongitude),
		errors.Is(err, sightingservice.ErrInvalidSightingID),
		errors.Is(err, sightingservice.ErrInvalidDateRange):

		return status.Error(
			codes.InvalidArgument,
			err.Error(),
		)

	default:
		log.Printf(
			"ошибка обработки наблюдения: %v",
			err,
		)

		return status.Error(
			codes.Internal,
			"не удалось выполнить операцию с наблюдениями",
		)
	}
}
