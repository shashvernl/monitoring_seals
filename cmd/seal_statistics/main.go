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

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	done := make(chan error, 2)

	go func() {
		err := consumer.Consume(ctx)

		if errors.Is(err, context.Canceled) &&
			ctx.Err() != nil {
			err = nil
		}

		done <- err

		cancel()
	}()

	go func() {
		done <- server.Serve(listener)

		cancel()
	}()

	log.Printf(
		"gRPC слушает %s, Kafka Consumer запущен для %s",
		listener.Addr(),
		cfg.Kafka.SealSightingEventTopicName,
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
