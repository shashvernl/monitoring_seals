package sealsightings

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/shashvernl/monitoring_seals/config"
)

func TestRunInvalidConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("POSTGRES_USER", "test")
	t.Setenv("POSTGRES_PASSWORD", "test")
	t.Setenv("POSTGRES_DB", "test")
	t.Setenv("configPath", "missing.yaml")
	if err := Run(t.Context()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("нет файла: %v", err)
	}
	t.Setenv("configPath", "")
	if err := os.WriteFile("config.yaml", []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Run(t.Context()); err == nil || !strings.Contains(err.Error(), "grpcAddr") {
		t.Fatalf("пустой адрес: %v", err)
	}
	data := "database:\n  ssl_mode: invalid\n  host: 127.0.0.1\n  port: 5432\nSealSightingsServiceSettings:\n  grpcAddr: '127.0.0.1:0'\nSealStatisticsServiceSettings:\n  grpcAddr: '127.0.0.1:0'\n"
	if err := os.WriteFile("config.yaml", []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Run(t.Context()); err == nil || !strings.Contains(err.Error(), "sslmode") {
		t.Fatalf("ошибка параметров PostgreSQL: %v", err)
	}
}

func TestServeConfiguration(t *testing.T) {
	t.Chdir("../../..")
	cfg := &config.Config{}
	cfg.Kafka.Host = "127.0.0.1"
	cfg.Kafka.Port = 1
	settings := &cfg.SealSightingsServiceSettings
	settings.GRPCAddr = "127.0.0.1:0"
	check := func(want string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		if err := serve(ctx, cfg, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("ожидали %q, получили %v", want, err)
		}
	}
	check("топик")
	cfg.Kafka.SealSightingEventTopicName = "seals.test"
	check("адрес")
	settings.SealStatisticsAddr = "127.0.0.1:1"
	check("httpAddr")
	settings.HTTPAddr = "invalid"
	check("invalid")
	settings.GRPCAddr = "invalid"
	check("invalid")
	settings.GRPCAddr = "127.0.0.1:0"
	settings.HTTPAddr = "127.0.0.1:0"
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := serve(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err := serve(ctx, cfg, nil); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("отсутствие спецификации: %v", err)
	}
}
