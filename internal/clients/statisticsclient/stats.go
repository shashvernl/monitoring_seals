package statisticsclient

import (
	"context"
	"time"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const requestTimeout = 5 * time.Second

func (client *Client) GetSealStatistics(
	ctx context.Context,
	filter *pbmodels.SealSightingFilter,
) (*pbmodels.SealStatistics, error) {
	if filter == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"фильтр наблюдений не передан",
		)
	}

	ctx, cancel := context.WithTimeout(
		ctx,
		requestTimeout,
	)
	defer cancel()

	statistics, err := client.client.GetSealStatistics(
		ctx,
		filter,
	)
	if err != nil {
		return nil, err
	}

	if statistics == nil {
		return nil, status.Error(
			codes.Internal,
			"сервис статистики вернул пустой результат",
		)
	}

	return statistics, nil
}
