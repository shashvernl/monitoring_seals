package seal_sightings_service_api

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shashvernl/monitoring_seals/internal/models"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"
	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_sightings_api"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type mockSightingService struct {
	id        uint64
	sightings []*models.SealSighting
	species   []*models.SealSpecies
	regions   []*models.ObservationRegion
	err       error

	savedSighting *models.SealSighting
	deletedID     uint64
	filter        models.SealSightingFilter
}

func (mock *mockSightingService) UpsertSealSighting(
	ctx context.Context,
	sighting *models.SealSighting,
) (uint64, error) {
	mock.savedSighting = sighting
	return mock.id, mock.err
}

func (mock *mockSightingService) GetSealSightings(
	ctx context.Context,
	filter models.SealSightingFilter,
) ([]*models.SealSighting, error) {
	mock.filter = filter
	return mock.sightings, mock.err
}

func (mock *mockSightingService) DeleteSealSighting(
	ctx context.Context,
	id uint64,
) error {
	mock.deletedID = id
	return mock.err
}

func (mock *mockSightingService) GetSealSpecies(
	ctx context.Context,
) ([]*models.SealSpecies, error) {
	return mock.species, mock.err
}

func (mock *mockSightingService) GetObservationRegions(
	ctx context.Context,
) ([]*models.ObservationRegion, error) {
	return mock.regions, mock.err
}

type mockStatisticsClient struct {
	statistics *pbmodels.SealStatistics
	err        error
	called     bool
	filter     *pbmodels.SealSightingFilter
}

func (mock *mockStatisticsClient) GetSealStatistics(
	ctx context.Context,
	filter *pbmodels.SealSightingFilter,
) (*pbmodels.SealStatistics, error) {
	mock.called = true
	mock.filter = filter

	return mock.statistics, mock.err
}

func validSighting() *pbmodels.SealSighting {
	return &pbmodels.SealSighting{
		SpeciesId: 1,
		RegionId:  1,
		SightingDate: timestamppb.New(
			time.Date(
				2025, 6, 15, 12, 0, 0, 0, time.UTC,
			),
		),
		Count:     15,
		Latitude:  53.5,
		Longitude: 108.1,
		Notes:     "Группа байкальских нерп",
	}
}

func TestUpsertSealSighting(t *testing.T) {
	mock := &mockSightingService{
		id: 10,
	}

	api := New(mock, nil)

	request := &pb.UpsertSealSightingRequest{
		Sighting: validSighting(),
	}

	result, err := api.UpsertSealSighting(
		context.Background(),
		request,
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if result.Id != 10 {
		t.Errorf("ожидался ID 10, получен %d", result.Id)
	}

	if mock.savedSighting == nil {
		t.Fatal("наблюдение не передано в сервис")
	}

	if mock.savedSighting.Count != 15 {
		t.Error("неверное количество тюленей")
	}
}

func TestUpsertSealSightingErrors(t *testing.T) {
	tests := []struct {
		name    string
		request *pb.UpsertSealSightingRequest
		err     error
		code    codes.Code
	}{
		{
			name:    "Запрос равен nil",
			request: nil,
			code:    codes.InvalidArgument,
		},
		{
			name:    "Наблюдение отсутствует",
			request: &pb.UpsertSealSightingRequest{},
			code:    codes.InvalidArgument,
		},
		{
			name: "Ошибка сохранения",
			request: &pb.UpsertSealSightingRequest{
				Sighting: validSighting(),
			},
			err:  errors.New("ошибка PostgreSQL"),
			code: codes.Internal,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mock := &mockSightingService{
				err: test.err,
			}

			api := New(mock, nil)

			result, err := api.UpsertSealSighting(
				context.Background(),
				test.request,
			)

			if status.Code(err) != test.code {
				t.Fatalf(
					"ожидался код %v, получено %v",
					test.code,
					err,
				)
			}

			if result != nil {
				t.Error("результат должен быть nil")
			}
		})
	}
}

func TestGetSealSightings(t *testing.T) {
	speciesID := uint64(1)

	mock := &mockSightingService{
		sightings: []*models.SealSighting{
			{
				ID:           1,
				SpeciesID:    1,
				RegionID:     1,
				SightingDate: time.Now(),
				Count:        15,
			},
		},
	}

	api := New(mock, nil)

	result, err := api.GetSealSightings(
		context.Background(),
		&pbmodels.SealSightingFilter{
			SpeciesId: &speciesID,
		},
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(result.Sightings) != 1 {
		t.Fatal("ожидалось одно наблюдение")
	}

	if result.Sightings[0].Count != 15 {
		t.Error("неверное количество тюленей")
	}

	if mock.filter.SpeciesID == nil ||
		*mock.filter.SpeciesID != speciesID {
		t.Error("неверно передан фильтр по виду")
	}
}

func TestGetSealSightingsInvalidFilter(t *testing.T) {
	api := New(&mockSightingService{}, nil)

	_, err := api.GetSealSightings(
		context.Background(),
		nil,
	)

	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("ожидался InvalidArgument, получено %v", err)
	}
}

func TestGetSealSightingsEmpty(t *testing.T) {
	api := New(&mockSightingService{}, nil)

	result, err := api.GetSealSightings(
		context.Background(),
		&pbmodels.SealSightingFilter{},
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(result.Sightings) != 0 {
		t.Error("ожидался пустой список наблюдений")
	}
}

func TestGetSealSpecies(t *testing.T) {
	mock := &mockSightingService{
		species: []*models.SealSpecies{
			{
				ID:        1,
				Name:      "Байкальская нерпа",
				LatinName: "Pusa sibirica",
			},
		},
	}

	api := New(mock, nil)

	result, err := api.GetSealSpecies(
		context.Background(),
		&emptypb.Empty{},
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(result.Species) != 1 {
		t.Fatal("ожидался один вид")
	}

	if result.Species[0].Name != "Байкальская нерпа" {
		t.Error("некорректное название вида")
	}
}

func TestGetObservationRegions(t *testing.T) {
	mock := &mockSightingService{
		regions: []*models.ObservationRegion{
			{
				ID:        1,
				Name:      "Озеро Байкал",
				Latitude:  53.5,
				Longitude: 108.1,
			},
		},
	}

	api := New(mock, nil)

	result, err := api.GetObservationRegions(
		context.Background(),
		&emptypb.Empty{},
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if len(result.Regions) != 1 {
		t.Fatal("ожидался один регион")
	}

	if result.Regions[0].Name != "Озеро Байкал" {
		t.Error("некорректное название региона")
	}
}

func TestDeleteSealSighting(t *testing.T) {
	mock := &mockSightingService{}

	api := New(mock, nil)

	result, err := api.DeleteSealSighting(
		context.Background(),
		&pb.DeleteSealSightingRequest{
			Id: 15,
		},
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if result == nil {
		t.Fatal("ожидался успешный ответ")
	}

	if mock.deletedID != 15 {
		t.Error("передан неверный ID наблюдения")
	}
}

func TestDeleteSealSightingNilRequest(t *testing.T) {
	api := New(&mockSightingService{}, nil)

	_, err := api.DeleteSealSighting(
		context.Background(),
		nil,
	)

	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("ожидался InvalidArgument, получено %v", err)
	}
}

func TestServiceErrors(t *testing.T) {
	mock := &mockSightingService{
		err: errors.New("ошибка PostgreSQL"),
	}

	api := New(mock, nil)
	ctx := context.Background()

	t.Run("Ошибка получения наблюдений", func(t *testing.T) {
		_, err := api.GetSealSightings(
			ctx,
			&pbmodels.SealSightingFilter{},
		)

		if status.Code(err) != codes.Internal {
			t.Errorf("ожидался Internal, получено %v", err)
		}
	})

	t.Run("Ошибка получения видов", func(t *testing.T) {
		_, err := api.GetSealSpecies(
			ctx,
			&emptypb.Empty{},
		)

		if status.Code(err) != codes.Internal {
			t.Errorf("ожидался Internal, получено %v", err)
		}
	})

	t.Run("Ошибка получения регионов", func(t *testing.T) {
		_, err := api.GetObservationRegions(
			ctx,
			&emptypb.Empty{},
		)

		if status.Code(err) != codes.Internal {
			t.Errorf("ожидался Internal, получено %v", err)
		}
	})

	t.Run("Ошибка удаления", func(t *testing.T) {
		_, err := api.DeleteSealSighting(
			ctx,
			&pb.DeleteSealSightingRequest{Id: 1},
		)

		if status.Code(err) != codes.Internal {
			t.Errorf("ожидался Internal, получено %v", err)
		}
	})
}

func TestGetSealStatistics(t *testing.T) {
	speciesID := uint64(1)

	filter := &pbmodels.SealSightingFilter{
		SpeciesId: &speciesID,
	}

	expected := &pbmodels.SealStatistics{
		TotalSightings:       10,
		TotalAnimalsObserved: 100,
		AverageCount:         10,
		MinCount:             2,
		MaxCount:             18,
	}

	mock := &mockStatisticsClient{
		statistics: expected,
	}

	api := New(nil, mock)

	result, err := api.GetSealStatistics(
		context.Background(),
		filter,
	)

	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if !mock.called {
		t.Fatal("gRPC-клиент не был вызван")
	}

	if !proto.Equal(mock.filter, filter) {
		t.Error("неверно передан фильтр статистики")
	}

	if !proto.Equal(result, expected) {
		t.Error("получена некорректная статистика")
	}
}

func TestGetSealStatisticsNilRequest(t *testing.T) {
	mock := &mockStatisticsClient{}

	api := New(nil, mock)

	_, err := api.GetSealStatistics(
		context.Background(),
		nil,
	)

	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("ожидался InvalidArgument, получено %v", err)
	}

	if mock.called {
		t.Error("gRPC-клиент не должен вызываться")
	}
}

func TestGetSealStatisticsUnavailable(t *testing.T) {
	mock := &mockStatisticsClient{
		err: status.Error(
			codes.Unavailable,
			"сервис статистики недоступен",
		),
	}

	api := New(nil, mock)

	_, err := api.GetSealStatistics(
		context.Background(),
		&pbmodels.SealSightingFilter{},
	)

	if status.Code(err) != codes.Unavailable {
		t.Fatalf("ожидался Unavailable, получено %v", err)
	}
}
