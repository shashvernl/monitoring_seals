package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	t.Setenv("POSTGRES_USER", "test_user")
	t.Setenv("POSTGRES_PASSWORD", "test_password")
	t.Setenv("POSTGRES_DB", "test_seals")

	data := []byte(`
database:
  host: "localhost"
  port: 15432
  ssl_mode: "disable"

redis:
  host: "localhost"
  port: 16379
  db: 0

kafka:
  host: "localhost"
  port: 19092
  seal_sighting_event_topic_name: "seal_sightings.events"

SealSightingsServiceSettings:
  grpcAddr: ":50051"
  httpAddr: ":8080"
  sealStatisticsAddr: "localhost:50052"
  minCount: 1

SealStatisticsServiceSettings:
  grpcAddr: ":50052"
  cacheTTLSeconds: 300
`)

	filename := filepath.Join(t.TempDir(), "config.yaml")

	err := os.WriteFile(filename, data, 0600)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(filename)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Database.DBName != "test_seals" {
		t.Errorf("unexpected database name: %s", cfg.Database.DBName)
	}

	if cfg.Database.Port != 15432 {
		t.Errorf("unexpected database port: %d", cfg.Database.Port)
	}

	if cfg.Redis.Port != 16379 {
		t.Errorf("unexpected Redis port: %d", cfg.Redis.Port)
	}

	if cfg.Kafka.SealSightingEventTopicName != "seal_sightings.events" {
		t.Error("unexpected Kafka topic")
	}

	if cfg.SealSightingsServiceSettings.MinCount != 1 {
		t.Error("unexpected minimum seal count")
	}

	if cfg.SealStatisticsServiceSettings.CacheTTLSeconds != 300 {
		t.Error("unexpected cache TTL")
	}
}

func TestLoadConfigFileNotFound(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.yaml")

	_, err := LoadConfig(filename)
	if err == nil {
		t.Error("expected file reading error")
	}
}

func TestLoadConfigInvalidYAML(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "config.yaml")

	err := os.WriteFile(filename, []byte("database: ["), 0600)
	if err != nil {
		t.Fatal(err)
	}

	_, err = LoadConfig(filename)
	if err == nil {
		t.Error("expected YAML parsing error")
	}
}

func TestLoadConfigMissingEnvironment(t *testing.T) {
	t.Setenv("POSTGRES_USER", "")
	t.Setenv("POSTGRES_PASSWORD", "")
	t.Setenv("POSTGRES_DB", "")

	filename := filepath.Join(t.TempDir(), "config.yaml")

	err := os.WriteFile(filename, []byte("database: {}"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	_, err = LoadConfig(filename)
	if err == nil {
		t.Error("expected missing environment variables error")
	}
}
