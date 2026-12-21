package seal_statistics_service_api

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/shashvernl/monitoring_seals/internal/models"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"

	"github.com/shashvernl/monitoring_seals/internal/services/statisticsservice"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

type mockStatisticsService struct {
	statistics *models.SealStatistics
	err        error
	called     bool
	filter     models.SealSightingFilter
}

func (mock *mockStatisticsService) GetSealStatistics(
	ctx context.Context,
	filter models.SealSightingFilter,
) (*models.SealStatistics, error) {
	mock.called = true
	mock.filter = filter

	return mock.statistics, mock.err
}

func TestGetSealStatisticsSuccess(t *testing.T) {
	speciesID := uint64(1)

	mock := &mockStatisticsService{
		statistics: &models.SealStatistics{
			TotalSightings:       5,
			TotalAnimalsObserved: 50,
			AverageCount:         10,
			MinCount:             2,
			MaxCount:             18,
		},
	}

	api := New(mock)

	request := &pbmodels.SealSightingFilter{
		SpeciesId: &speciesID,
	}

	result, err := api.GetSealStatistics(
		context.Background(),
		request,
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if !mock.called {
		t.Fatal("сервис статистики не был вызван")
	}

	if mock.filter.SpeciesID == nil ||
		*mock.filter.SpeciesID != speciesID {
		t.Fatal("некорректно передан ID вида тюленя")
	}

	expected := &pbmodels.SealStatistics{
		TotalSightings:       5,
		TotalAnimalsObserved: 50,
		AverageCount:         10,
		MinCount:             2,
		MaxCount:             18,
	}

	if !proto.Equal(result, expected) {
		t.Errorf(
			"получено %v, ожидалось %v",
			result,
			expected,
		)
	}
}

func TestGetSealStatisticsInvalidRequest(t *testing.T) {
	mock := &mockStatisticsService{}

	api := New(mock)

	result, err := api.GetSealStatistics(
		context.Background(),
		nil,
	)

	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf(
			"ожидался InvalidArgument, получено %v",
			err,
		)
	}

	if result != nil {
		t.Error("при ошибке результат должен быть nil")
	}

	if mock.called {
		t.Error("сервис не должен вызываться при ошибке преобразования")
	}
}

func TestGetSealStatisticsServiceErrors(t *testing.T) {
	tests := []struct {
		name         string
		serviceError error
		expectedCode codes.Code
	}{
		{
			name:         "Некорректный ID наблюдения",
			serviceError: statisticsservice.ErrInvalidSightingID,
			expectedCode: codes.InvalidArgument,
		},
		{
			name:         "Некорректный ID вида",
			serviceError: statisticsservice.ErrInvalidSpeciesID,
			expectedCode: codes.InvalidArgument,
		},
		{
			name:         "Некорректный ID региона",
			serviceError: statisticsservice.ErrInvalidRegionID,
			expectedCode: codes.InvalidArgument,
		},
		{
			name:         "Некорректный диапазон дат",
			serviceError: statisticsservice.ErrInvalidDateRange,
			expectedCode: codes.InvalidArgument,
		},
		{
			name: "Обёрнутая ошибка валидации",
			serviceError: fmt.Errorf(
				"ошибка валидации: %w",
				statisticsservice.ErrInvalidSpeciesID,
			),
			expectedCode: codes.InvalidArgument,
		},
		{
			name:         "Ошибка PostgreSQL",
			serviceError: errors.New("ошибка подключения к PostgreSQL"),
			expectedCode: codes.Internal,
		},
		{
			name:         "Отмена запроса",
			serviceError: context.Canceled,
			expectedCode: codes.Canceled,
		},
		{
			name:         "Превышено время ожидания",
			serviceError: context.DeadlineExceeded,
			expectedCode: codes.DeadlineExceeded,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mock := &mockStatisticsService{
				err: test.serviceError,
			}

			api := New(mock)

			result, err := api.GetSealStatistics(
				context.Background(),
				&pbmodels.SealSightingFilter{},
			)

			if err == nil {
				t.Fatal("ожидалась ошибка")
			}

			if status.Code(err) != test.expectedCode {
				t.Errorf(
					"получен код %v, ожидался %v",
					status.Code(err),
					test.expectedCode,
				)
			}

			if result != nil {
				t.Error("при ошибке результат должен быть nil")
			}

			if !mock.called {
				t.Error("сервис статистики не был вызван")
			}
		})
	}
}

func TestGetSealStatisticsNilResult(t *testing.T) {
	mock := &mockStatisticsService{
		statistics: nil,
		err:        nil,
	}

	api := New(mock)

	result, err := api.GetSealStatistics(
		context.Background(),
		&pbmodels.SealSightingFilter{},
	)

	if status.Code(err) != codes.Internal {
		t.Fatalf(
			"ожидался Internal, получено %v",
			err,
		)
	}

	if result != nil {
		t.Error("ожидался nil")
	}
}

func TestGetSealStatisticsEmptyStatistics(t *testing.T) {
	mock := &mockStatisticsService{
		statistics: &models.SealStatistics{},
	}

	api := New(mock)

	result, err := api.GetSealStatistics(
		context.Background(),
		&pbmodels.SealSightingFilter{},
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if !proto.Equal(result, &pbmodels.SealStatistics{}) {
		t.Error("ожидалась статистика с нулевыми значениями")
	}
}
