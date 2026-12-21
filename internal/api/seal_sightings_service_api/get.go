package seal_sightings_service_api

import (
	"context"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"
	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_sightings_api"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (api *API) GetSealSightings(
	ctx context.Context,
	request *pbmodels.SealSightingFilter,
) (*pb.GetSealSightingsResponse, error) {
	filter, err := convertFilterToModel(request)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			err.Error(),
		)
	}

	sightings, err := api.service.GetSealSightings(
		ctx,
		filter,
	)
	if err != nil {
		return nil, convertServiceError(err)
	}

	result := make(
		[]*pbmodels.SealSighting,
		0,
		len(sightings),
	)

	for _, sighting := range sightings {
		result = append(
			result,
			convertSightingToProto(sighting),
		)
	}

	return &pb.GetSealSightingsResponse{
		Sightings: result,
	}, nil
}

func (api *API) GetSealSpecies(
	ctx context.Context,
	_ *emptypb.Empty,
) (*pb.GetSealSpeciesResponse, error) {
	species, err := api.service.GetSealSpecies(ctx)
	if err != nil {
		return nil, convertServiceError(err)
	}

	result := make(
		[]*pbmodels.SealSpecies,
		0,
		len(species),
	)

	for _, item := range species {
		result = append(
			result,
			convertSpeciesToProto(item),
		)
	}

	return &pb.GetSealSpeciesResponse{
		Species: result,
	}, nil
}

func (api *API) GetObservationRegions(
	ctx context.Context,
	_ *emptypb.Empty,
) (*pb.GetObservationRegionsResponse, error) {
	regions, err := api.service.GetObservationRegions(ctx)
	if err != nil {
		return nil, convertServiceError(err)
	}

	result := make(
		[]*pbmodels.ObservationRegion,
		0,
		len(regions),
	)

	for _, region := range regions {
		result = append(
			result,
			convertRegionToProto(region),
		)
	}

	return &pb.GetObservationRegionsResponse{
		Regions: result,
	}, nil
}
