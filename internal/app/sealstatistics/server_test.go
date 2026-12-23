package sealstatistics

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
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

func TestStatisticsDependencies(t *testing.T) {
	cfg := &config.Config{}
	if err := serve(t.Context(), cfg, nil); err == nil {
		t.Fatal("принят нулевой TTL")
	}
	cfg.SealStatisticsServiceSettings.CacheTTLSeconds = 3
	r := miniredis.RunT(t)
	port, err := strconv.Atoi(r.Port())
	if err != nil {
		t.Fatal(err)
	}
	cfg.Redis.Host = r.Host()
	cfg.Redis.Port = port
	cfg.Kafka.Host = "127.0.0.1"
	cfg.Kafka.Port = 1
	cfg.Kafka.SealSightingEventTopicName = "seals.test"
	if err := serve(t.Context(), cfg, nil); err == nil || !strings.Contains(err.Error(), "групп") {
		t.Fatalf("нет группы: %v", err)
	}
	cfg.Kafka.ConsumerGroupID = "test"
	cfg.SealStatisticsServiceSettings.GRPCAddr = "invalid"
	if err := serve(t.Context(), cfg, nil); err == nil || !strings.Contains(err.Error(), "invalid") {
		t.Fatalf("ошибка слушателя: %v", err)
	}
	r.Close()
	if err := serve(t.Context(), cfg, nil); err == nil || !strings.Contains(err.Error(), "Redis") {
		t.Fatalf("Redis недоступен: %v", err)
	}
}
