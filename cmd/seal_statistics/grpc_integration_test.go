//go:build integration

package main

import (
	"context"
	"testing"
	"time"

	"github.com/shashvernl/monitoring_seals/internal/clients/statisticsclient"

	pbmodels "github.com/shashvernl/monitoring_seals/internal/pb/models"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestStatisticsGRPC(t *testing.T) {
	client, err := statisticsclient.New(
		"127.0.0.1:50052",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	for i := 1; i <= 2; i++ {
		result, err := client.GetSealStatistics(
			ctx,
			&pbmodels.SealSightingFilter{},
		)
		if err != nil {
			t.Fatal(err)
		}

		t.Logf(
			"Запрос %d: наблюдений %d, тюленей %d",
			i,
			result.TotalSightings,
			result.TotalAnimalsObserved,
		)
	}

	zero := uint64(0)

	_, err = client.GetSealStatistics(
		ctx,
		&pbmodels.SealSightingFilter{
			SpeciesId: &zero,
		},
	)

	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf(
			"ожидался InvalidArgument, получено %v",
			err,
		)
	}
}
