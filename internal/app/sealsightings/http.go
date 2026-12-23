package sealsightings

import (
	"context"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/shashvernl/monitoring_seals/internal/app/endpoints"
	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_sightings_api"
)

const specPath = "internal/pb/swagger/seal_sightings_api/seal_sightings.swagger.json"

func newRouter(ctx context.Context, handler pb.SealSightingsServiceServer) (http.Handler, error) {
	gateway := runtime.NewServeMux()
	if err := pb.RegisterSealSightingsServiceHandlerServer(ctx, gateway, handler); err != nil {
		return nil, err
	}
	return endpoints.Router(gateway, specPath, "Наблюдения")
}
