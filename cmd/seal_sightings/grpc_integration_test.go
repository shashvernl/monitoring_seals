//go:build integration

package main

import (
	"context"
	"os"
	"testing"
	"time"

	m "github.com/shashvernl/monitoring_seals/internal/pb/models"
	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_sightings_api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestSightingsGRPC(t *testing.T) {
	if os.Getenv("SEALS_E2E") != "1" {
		t.Skip("задай SEALS_E2E=1")
	}

	conn, err := grpc.NewClient(
		"127.0.0.1:50051",
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	client := pb.NewSealSightingsServiceClient(conn)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		45*time.Second,
	)
	defer cancel()

	s := &m.SealSighting{
		SpeciesId: 1,
		RegionId:  1,
		SightingDate: timestamppb.New(
			time.Now().UTC().Add(-1 * time.Hour),
		),
		Count:     15,
		Latitude:  53.5,
		Longitude: 108.1,
		Notes:     "Тест gRPC",
	}

	save := func() uint64 {
		t.Helper()

		r, err := client.UpsertSealSighting(
			ctx,
			&pb.UpsertSealSightingRequest{
				Sighting: s,
			},
		)
		if err != nil {
			t.Fatal(err)
		}

		if r.Id == 0 {
			t.Fatal("получен ID 0")
		}

		return r.Id
	}

	id := save()

	t.Logf(
		"Создано наблюдение ID=%d",
		id,
	)

	defer func() {
		cleanup, stop := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer stop()

		_, err := client.DeleteSealSighting(
			cleanup,
			&pb.DeleteSealSightingRequest{
				Id: id,
			},
		)

		if err != nil {
			t.Errorf(
				"не удалось удалить тестовое наблюдение %d: %v",
				id,
				err,
			)
		}
	}()

	filter := &m.SealSightingFilter{
		Id: &id,
	}

	check := func(want uint64) {
		t.Helper()

		for {
			r, err := client.GetSealStatistics(
				ctx,
				filter,
			)
			if err != nil {
				t.Fatal(err)
			}

			if r.TotalSightings == 1 &&
				r.TotalAnimalsObserved == want {

				t.Logf(
					"Статистика по ID %d: %d тюленей",
					id,
					want,
				)

				return
			}

			select {
			case <-ctx.Done():
				t.Fatalf(
					"ожидали %d, получили %v",
					want,
					r,
				)

			case <-time.After(300 * time.Millisecond):
			}
		}
	}

	check(15)

	s.Id = id
	s.Count = 20

	if save() != id {
		t.Fatal("при обновлении изменился ID")
	}

	check(20)
}
