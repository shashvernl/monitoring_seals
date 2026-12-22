package statisticsclient

import (
	"context"
	"log"
	"time"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"

	"google.golang.org/grpc"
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

	statistics, err := client.readStatistics(ctx, filter)
	// Повтор безопасен только для чтения. Дедлайн вызывающей стороны сохраняется.
	if ctx.Err() == nil && (status.Code(err) == codes.DeadlineExceeded ||
		status.Code(err) == codes.Unavailable) {
		log.Printf("Повтор запроса статистики после %v", err)
		statistics, err = client.readStatistics(ctx, filter)
	}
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

func (client *Client) readStatistics(
	ctx context.Context,
	filter *pbmodels.SealSightingFilter,
) (*pbmodels.SealStatistics, error) {
	attempt, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	return client.client.GetSealStatistics(attempt, filter, grpc.WaitForReady(true))
}
