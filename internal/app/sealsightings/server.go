package sealsightings

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/shashvernl/monitoring_seals/config"
	api "github.com/shashvernl/monitoring_seals/internal/api/seal_sightings_service_api"
	"github.com/shashvernl/monitoring_seals/internal/app/endpoints"
	"github.com/shashvernl/monitoring_seals/internal/bootstrap"
	"github.com/shashvernl/monitoring_seals/internal/clients/statisticsclient"
	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_sightings_api"
	"github.com/shashvernl/monitoring_seals/internal/services/sightingservice"
	"google.golang.org/grpc"
)

func Run(ctx context.Context) error {
	path := os.Getenv("configPath")

	if path == "" {
		path = "config.yaml"
	}

	cfg, err := config.LoadConfig(path)
	if err != nil {
		return err
	}

	settings := cfg.SealSightingsServiceSettings

	if settings.GRPCAddr == "" {
		return fmt.Errorf(
			"не задан grpcAddr сервиса наблюдений",
		)
	}

	db, err := bootstrap.InitSightingStorage(cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	return serve(ctx, cfg, db)
}

func serve(ctx context.Context, cfg *config.Config, db sightingservice.Storage) error {
	settings := cfg.SealSightingsServiceSettings

	producer, err := bootstrap.InitKafkaProducer(cfg)
	if err != nil {
		return err
	}
	defer producer.Close()

	stats, err := statisticsclient.New(
		settings.SealStatisticsAddr,
	)
	if err != nil {
		return err
	}
	defer stats.Close()
	stats.Connect()

	service := sightingservice.New(
		db,
		settings.MinCount,
		producer,
	)

	handler := api.New(service, stats)

	router, err := newRouter(ctx, handler)
	if err != nil {
		return err
	}

	if settings.HTTPAddr == "" {
		return fmt.Errorf(
			"не задан httpAddr",
		)
	}

	server := grpc.NewServer()

	pb.RegisterSealSightingsServiceServer(
		server,
		handler,
	)

	listener, err := net.Listen(
		"tcp",
		settings.GRPCAddr,
	)
	if err != nil {
		return err
	}
	defer listener.Close()

	web, err := net.Listen(
		"tcp",
		settings.HTTPAddr,
	)
	if err != nil {
		return err
	}
	defer web.Close()

	httpServer := &http.Server{
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return endpoints.Serve(ctx, server, httpServer, listener, web, nil)
}
