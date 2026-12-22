package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shashvernl/monitoring_seals/config"
	api "github.com/shashvernl/monitoring_seals/internal/api/seal_statistics_service_api"
	"github.com/shashvernl/monitoring_seals/internal/bootstrap"
	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_statistics_api"
	"github.com/shashvernl/monitoring_seals/internal/services/statisticsservice"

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

	log.Println("Сервис статистики остановлен")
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

	addr := cfg.SealStatisticsServiceSettings.GRPCAddr

	if addr == "" {
		return errors.New(
			"не задан grpcAddr сервиса статистики",
		)
	}

	db, err := bootstrap.InitStatisticsStorage(cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	return serve(ctx, cfg, db)
}

func serve(ctx context.Context, cfg *config.Config, db statisticsservice.Storage) error {
	addr := cfg.SealStatisticsServiceSettings.GRPCAddr

	cache, err := bootstrap.InitRedisStorage(cfg)
	if err != nil {
		return err
	}
	defer cache.Close()

	if err := cache.Ping(ctx); err != nil {
		return err
	}

	log.Println("PostgreSQL и Redis доступны")

	service := statisticsservice.New(
		db,
		cache,
	)

	consumer, err := bootstrap.InitKafkaConsumer(
		cfg,
		service,
	)
	if err != nil {
		return err
	}
	defer consumer.Close()

	listener, err := net.Listen(
		"tcp",
		addr,
	)
	if err != nil {
		return fmt.Errorf(
			"gRPC %s: %w",
			addr,
			err,
		)
	}

	server := grpc.NewServer()

	pb.RegisterSealStatisticsServiceServer(
		server,
		api.New(service),
	)

	log.Printf("Kafka Consumer для %s", cfg.Kafka.SealSightingEventTopicName)
	return serveEndpoints(ctx, server, listener, consumer.Consume)
}

func serveEndpoints(ctx context.Context, server *grpc.Server, listener net.Listener, consume func(context.Context) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	done := make(chan error, 2)

	go func() {
		err := consume(ctx)

		if errors.Is(err, context.Canceled) &&
			ctx.Err() != nil {
			err = nil
		}

		done <- err

		cancel()
	}()

	go func() {
		err := server.Serve(listener)
		// Остановка может начаться до первого вызова Serve.
		if errors.Is(err, grpc.ErrServerStopped) && ctx.Err() != nil {
			err = nil
		}
		done <- err

		cancel()
	}()

	log.Printf(
		"gRPC слушает %s",
		listener.Addr(),
	)

	<-ctx.Done()

	timer := time.AfterFunc(
		5*time.Second,
		server.Stop,
	)

	server.GracefulStop()

	timer.Stop()

	return errors.Join(
		<-done,
		<-done,
	)
}
