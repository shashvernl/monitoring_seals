package seal_sightings_service_api

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/shashvernl/monitoring_seals/internal/services/sightingservice"
	"github.com/shashvernl/monitoring_seals/internal/storage/sightingstorage"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestConvertServiceError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code codes.Code
	}{
		{
			name: "Отмена запроса",
			err:  context.Canceled,
			code: codes.Canceled,
		},
		{
			name: "Превышено время ожидания",
			err:  context.DeadlineExceeded,
			code: codes.DeadlineExceeded,
		},
		{
			name: "Наблюдение не найдено",
			err:  sightingstorage.ErrSealSightingNotFound,
			code: codes.NotFound,
		},
		{
			name: "Отсутствует наблюдение",
			err:  sightingservice.ErrNilSighting,
			code: codes.InvalidArgument,
		},
		{
			name: "Некорректный ID вида",
			err:  sightingservice.ErrInvalidSpeciesID,
			code: codes.InvalidArgument,
		},
		{
			name: "Некорректный ID региона",
			err:  sightingservice.ErrInvalidRegionID,
			code: codes.InvalidArgument,
		},
		{
			name: "Некорректное количество",
			err:  sightingservice.ErrInvalidCount,
			code: codes.InvalidArgument,
		},
		{
			name: "Отсутствует дата",
			err:  sightingservice.ErrMissingSightingDate,
			code: codes.InvalidArgument,
		},
		{
			name: "Дата в будущем",
			err:  sightingservice.ErrFutureSightingDate,
			code: codes.InvalidArgument,
		},
		{
			name: "Некорректная широта",
			err:  sightingservice.ErrInvalidLatitude,
			code: codes.InvalidArgument,
		},
		{
			name: "Некорректная долгота",
			err:  sightingservice.ErrInvalidLongitude,
			code: codes.InvalidArgument,
		},
		{
			name: "Некорректный ID наблюдения",
			err:  sightingservice.ErrInvalidSightingID,
			code: codes.InvalidArgument,
		},
		{
			name: "Некорректный диапазон дат",
			err:  sightingservice.ErrInvalidDateRange,
			code: codes.InvalidArgument,
		},
		{
			name: "Обёрнутая ошибка",
			err: fmt.Errorf(
				"ошибка валидации: %w",
				sightingservice.ErrInvalidCount,
			),
			code: codes.InvalidArgument,
		},
		{
			name: "Неизвестная ошибка",
			err:  errors.New("ошибка PostgreSQL"),
			code: codes.Internal,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := convertServiceError(test.err)

			if status.Code(result) != test.code {
				t.Errorf(
					"получен код %v, ожидался %v",
					status.Code(result),
					test.code,
				)
			}
		})
	}
}
