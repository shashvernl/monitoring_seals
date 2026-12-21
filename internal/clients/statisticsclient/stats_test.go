package statisticsclient

import (
	"context"
	"testing"
	"time"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

type mockStatisticsClient struct {
	statistics  *pbmodels.SealStatistics
	err         error
	called      bool
	filter      *pbmodels.SealSightingFilter
	deadline    time.Time
	hasDeadline bool
}

func (mock *mockStatisticsClient) GetSealStatistics(
	ctx context.Context,
	filter *pbmodels.SealSightingFilter,
	opts ...grpc.CallOption,
) (*pbmodels.SealStatistics, error) {
	mock.called = true
	mock.filter = filter

	mock.deadline, mock.hasDeadline = ctx.Deadline()

	if err := ctx.Err(); err != nil {
		return nil, status.FromContextError(err).Err()
	}

	return mock.statistics, mock.err
}

func TestGetSealStatisticsSuccess(t *testing.T) {
	speciesID := uint64(1)
	regionID := uint64(2)

	filter := &pbmodels.SealSightingFilter{
		SpeciesId: &speciesID,
		RegionId:  &regionID,
	}

	expected := &pbmodels.SealStatistics{
		TotalSightings:       10,
		TotalAnimalsObserved: 120,
		AverageCount:         12,
		MinCount:             2,
		MaxCount:             22,
	}

	mock := &mockStatisticsClient{
		statistics: expected,
	}

	client := &Client{
		client: mock,
	}

	result, err := client.GetSealStatistics(
		context.Background(),
		filter,
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if !mock.called {
		t.Fatal("gRPC-метод не был вызван")
	}

	if !proto.Equal(mock.filter, filter) {
		t.Error("фильтр передан некорректно")
	}

	if !proto.Equal(result, expected) {
		t.Errorf(
			"получено %v, ожидалось %v",
			result,
			expected,
		)
	}

	if !mock.hasDeadline {
		t.Fatal("таймаут запроса не установлен")
	}

	if time.Until(mock.deadline) > requestTimeout {
		t.Error("таймаут превышает установленное значение")
	}
}

func TestGetSealStatisticsNilFilter(t *testing.T) {
	mock := &mockStatisticsClient{}

	client := &Client{
		client: mock,
	}

	result, err := client.GetSealStatistics(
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
		t.Error("результат должен быть nil")
	}

	if mock.called {
		t.Error("gRPC-метод не должен вызываться")
	}
}

func TestGetSealStatisticsErrors(t *testing.T) {
	tests := []struct {
		name string
		code codes.Code
	}{
		{
			name: "Сервис недоступен",
			code: codes.Unavailable,
		},
		{
			name: "Некорректный фильтр",
			code: codes.InvalidArgument,
		},
		{
			name: "Внутренняя ошибка сервиса",
			code: codes.Internal,
		},
		{
			name: "Превышено время ожидания",
			code: codes.DeadlineExceeded,
		},
		{
			name: "Запрос отменён",
			code: codes.Canceled,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mock := &mockStatisticsClient{
				err: status.Error(
					test.code,
					"тестовая ошибка",
				),
			}

			client := &Client{
				client: mock,
			}

			result, err := client.GetSealStatistics(
				context.Background(),
				&pbmodels.SealSightingFilter{},
			)

			if err == nil {
				t.Fatal("ожидалась ошибка")
			}

			if status.Code(err) != test.code {
				t.Errorf(
					"получен код %v, ожидался %v",
					status.Code(err),
					test.code,
				)
			}

			if result != nil {
				t.Error("результат должен быть nil")
			}

			if !mock.called {
				t.Error("gRPC-метод не был вызван")
			}
		})
	}
}

func TestGetSealStatisticsNilResponse(t *testing.T) {
	mock := &mockStatisticsClient{
		statistics: nil,
		err:        nil,
	}

	client := &Client{
		client: mock,
	}

	result, err := client.GetSealStatistics(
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
		t.Error("результат должен быть nil")
	}
}

func TestGetSealStatisticsCanceledContext(t *testing.T) {
	mock := &mockStatisticsClient{}

	client := &Client{
		client: mock,
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	result, err := client.GetSealStatistics(
		ctx,
		&pbmodels.SealSightingFilter{},
	)

	if status.Code(err) != codes.Canceled {
		t.Fatalf(
			"ожидался Canceled, получено %v",
			err,
		)
	}

	if result != nil {
		t.Error("результат должен быть nil")
	}
}

func TestGetSealStatisticsExpiredDeadline(t *testing.T) {
	mock := &mockStatisticsClient{}

	client := &Client{
		client: mock,
	}

	ctx, cancel := context.WithDeadline(
		context.Background(),
		time.Now().Add(-time.Second),
	)
	defer cancel()

	result, err := client.GetSealStatistics(
		ctx,
		&pbmodels.SealSightingFilter{},
	)

	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf(
			"ожидался DeadlineExceeded, получено %v",
			err,
		)
	}

	if result != nil {
		t.Error("результат должен быть nil")
	}
}

func TestGetSealStatisticsEmptyResult(t *testing.T) {
	mock := &mockStatisticsClient{
		statistics: &pbmodels.SealStatistics{},
	}

	client := &Client{
		client: mock,
	}

	result, err := client.GetSealStatistics(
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
