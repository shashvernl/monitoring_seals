package sealstatistics

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/shashvernl/monitoring_seals/config"
	api "github.com/shashvernl/monitoring_seals/internal/api/seal_statistics_service_api"
	"github.com/shashvernl/monitoring_seals/internal/app/endpoints"
	"github.com/shashvernl/monitoring_seals/internal/bootstrap"
	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_statistics_api"
	"github.com/shashvernl/monitoring_seals/internal/services/statisticsservice"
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

	handler := api.New(service)
	pb.RegisterSealStatisticsServiceServer(server, handler)
	defer listener.Close()
	router, err := newRouter(ctx, handler)
	if err != nil {
		return err
	}
	httpAddr := cfg.SealStatisticsServiceSettings.HTTPAddr
	if httpAddr == "" {
		return errors.New("не задан httpAddr")
	}
	web, err := net.Listen("tcp", httpAddr)
	if err != nil {
		return fmt.Errorf("HTTP %s: %w", httpAddr, err)
	}
	defer web.Close()
	httpServer := &http.Server{Handler: router, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Kafka Consumer для %s", cfg.Kafka.SealSightingEventTopicName)
	return endpoints.Serve(ctx, server, httpServer, listener, web, consumer.Consume)
}
