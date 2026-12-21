package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shashvernl/monitoring_seals/config"
	api "github.com/shashvernl/monitoring_seals/internal/api/seal_sightings_service_api"
	"github.com/shashvernl/monitoring_seals/internal/bootstrap"
	"github.com/shashvernl/monitoring_seals/internal/clients/statisticsclient"
	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_sightings_api"
	"github.com/shashvernl/monitoring_seals/internal/services/sightingservice"

	"google.golang.org/grpc"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if err := run(ctx); err != nil {
		log.Fatal(err)
	}

	log.Println("Сервис наблюдений остановлен")
}

func run(ctx context.Context) error {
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

	service := sightingservice.New(
		db,
		settings.MinCount,
		producer,
	)

	server := grpc.NewServer()

	pb.RegisterSealSightingsServiceServer(
		server,
		api.New(service, stats),
	)

	listener, err := net.Listen(
		"tcp",
		settings.GRPCAddr,
	)
	if err != nil {
		return fmt.Errorf(
			"gRPC наблюдений: %w",
			err,
		)
	}

	done := make(chan error, 1)

	go func() {
		done <- server.Serve(listener)
	}()

	log.Printf(
		"Наблюдения: %s, статистика: %s",
		listener.Addr(),
		settings.SealStatisticsAddr,
	)

	select {
	case err := <-done:
		return err

	case <-ctx.Done():
		timer := time.AfterFunc(
			5*time.Second,
			server.Stop,
		)

		server.GracefulStop()

		timer.Stop()

		return <-done
	}
}
