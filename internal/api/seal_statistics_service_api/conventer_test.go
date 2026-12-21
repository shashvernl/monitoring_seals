package seal_statistics_service_api

import (
	"reflect"
	"testing"
	"time"

	"github.com/shashvernl/monitoring_seals/internal/models"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestConvertFilterToModel(t *testing.T) {
	id := uint64(1)
	speciesID := uint64(2)
	regionID := uint64(3)

	dateFrom := time.Date(
		2026, 1, 1, 0, 0, 0, 0, time.UTC,
	)

	dateTo := time.Date(
		2026, 12, 1, 0, 0, 0, 0, time.UTC,
	)

	invalidTimestamp := &timestamppb.Timestamp{
		Seconds: 253402300800,
	}

	tests := []struct {
		name      string
		filter    *pbmodels.SealSightingFilter
		expected  models.SealSightingFilter
		wantError bool
	}{
		{
			name:     "Пустой фильтр",
			filter:   &pbmodels.SealSightingFilter{},
			expected: models.SealSightingFilter{},
		},
		{
			name: "Все поля фильтра",
			filter: &pbmodels.SealSightingFilter{
				Id:        &id,
				SpeciesId: &speciesID,
				RegionId:  &regionID,
				DateFrom:  timestamppb.New(dateFrom),
				DateTo:    timestamppb.New(dateTo),
			},
			expected: models.SealSightingFilter{
				ID:        &id,
				SpeciesID: &speciesID,
				RegionID:  &regionID,
				DateFrom:  &dateFrom,
				DateTo:    &dateTo,
			},
		},
		{
			name: "Только вид тюленя",
			filter: &pbmodels.SealSightingFilter{
				SpeciesId: &speciesID,
			},
			expected: models.SealSightingFilter{
				SpeciesID: &speciesID,
			},
		},
		{
			name:      "Фильтр равен nil",
			filter:    nil,
			wantError: true,
		},
		{
			name: "Некорректная начальная дата",
			filter: &pbmodels.SealSightingFilter{
				DateFrom: invalidTimestamp,
			},
			wantError: true,
		},
		{
			name: "Некорректная конечная дата",
			filter: &pbmodels.SealSightingFilter{
				DateTo: invalidTimestamp,
			},
			wantError: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := convertFilterToModel(
				test.filter,
			)

			if (err != nil) != test.wantError {
				t.Fatalf(
					"неожиданный результат ошибки: %v",
					err,
				)
			}

			if test.wantError {
				return
			}

			if !reflect.DeepEqual(result, test.expected) {
				t.Errorf(
					"получено %+v, ожидалось %+v",
					result,
					test.expected,
				)
			}
		})
	}
}

func TestConvertStatisticsToProto(t *testing.T) {
	statistics := &models.SealStatistics{
		TotalSightings:       10,
		TotalAnimalsObserved: 150,
		AverageCount:         15.0,
		MinCount:             3,
		MaxCount:             27,
	}

	expected := &pbmodels.SealStatistics{
		TotalSightings:       10,
		TotalAnimalsObserved: 150,
		AverageCount:         15.0,
		MinCount:             3,
		MaxCount:             27,
	}

	result := convertStatisticsToProto(statistics)

	if !proto.Equal(result, expected) {
		t.Errorf(
			"получено %v, ожидалось %v",
			result,
			expected,
		)
	}
}

func TestConvertStatisticsToProtoNil(t *testing.T) {
	result := convertStatisticsToProto(nil)

	if result != nil {
		t.Error("ожидался nil")
	}
}
