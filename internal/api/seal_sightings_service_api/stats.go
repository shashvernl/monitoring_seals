package seal_sightings_service_api

import (
	"context"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (api *API) GetSealStatistics(
	ctx context.Context,
	request *pbmodels.SealSightingFilter,
) (*pbmodels.SealStatistics, error) {
	if request == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"фильтр статистики не передан",
		)
	}

	statistics, err := api.statisticsClient.GetSealStatistics(
		ctx,
		request,
	)
	if err != nil {
		return nil, err
	}

	return statistics, nil
}
