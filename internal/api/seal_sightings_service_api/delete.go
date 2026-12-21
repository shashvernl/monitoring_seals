package seal_sightings_service_api

import (
	"context"

	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_sightings_api"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (api *API) DeleteSealSighting(
	ctx context.Context,
	request *pb.DeleteSealSightingRequest,
) (*emptypb.Empty, error) {
	if request == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"запрос не передан",
		)
	}

	err := api.service.DeleteSealSighting(
		ctx,
		request.Id,
	)
	if err != nil {
		return nil, convertServiceError(err)
	}

	return &emptypb.Empty{}, nil
}
