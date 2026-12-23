package sealstatistics

import (
	"context"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/shashvernl/monitoring_seals/internal/app/endpoints"
	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_statistics_api"
)

const specPath = "internal/pb/swagger/seal_statistics_api/seal_statistics.swagger.json"

func newRouter(ctx context.Context, handler pb.SealStatisticsServiceServer) (http.Handler, error) {
	gateway := runtime.NewServeMux()
	if err := pb.RegisterSealStatisticsServiceHandlerServer(ctx, gateway, handler); err != nil {
		return nil, err
	}
	return endpoints.Router(gateway, specPath, "Статистика")
}
