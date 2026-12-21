package seal_sightings_service_api

import (
	"context"

	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_sightings_api"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (api *API) UpsertSealSighting(
	ctx context.Context,
	request *pb.UpsertSealSightingRequest,
) (*pb.UpsertSealSightingResponse, error) {
	if request == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"запрос не передан",
		)
	}

	sighting, err := convertSightingToModel(
		request.Sighting,
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			err.Error(),
		)
	}

	id, err := api.service.UpsertSealSighting(
		ctx,
		sighting,
	)
	if err != nil {
		return nil, convertServiceError(err)
	}

	return &pb.UpsertSealSightingResponse{
		Id: id,
	}, nil
}
