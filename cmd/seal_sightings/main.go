package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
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

	return serveEndpoints(ctx, server, httpServer, listener, web)
}

func serveEndpoints(ctx context.Context, server *grpc.Server, httpServer *http.Server, listener, web net.Listener) error {
	done := make(chan error, 2)

	go func() {
		err := server.Serve(listener)
		// Остановка может начаться до первого вызова Serve.
		if errors.Is(err, grpc.ErrServerStopped) && ctx.Err() != nil {
			err = nil
		}
		done <- err
	}()

	go func() {
		err := httpServer.Serve(web)

		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}

		done <- err
	}()

	log.Printf(
		"gRPC %s, HTTP %s",
		listener.Addr(),
		web.Addr(),
	)

	remaining := 2

	var result error

	select {
	case result = <-done:
		remaining--

	case <-ctx.Done():
	}

	shutdown, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	timer := time.AfterFunc(
		5*time.Second,
		server.Stop,
	)

	if err := httpServer.Shutdown(shutdown); err != nil {
		httpServer.Close()

		result = errors.Join(
			result,
			err,
		)
	}

	server.GracefulStop()

	timer.Stop()

	for range remaining {
		result = errors.Join(
			result,
			<-done,
		)
	}

	return result
}
