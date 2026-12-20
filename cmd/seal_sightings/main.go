package main

import (
	"log"
	"os"

	"github.com/shashvernl/monitoring_seals/config"
	"github.com/shashvernl/monitoring_seals/internal/bootstrap"
)

func main() {
	configPath := os.Getenv("configPath")
	if configPath == "" {
		configPath = "config.yaml"
	}
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("конфигурация успешно загружена")
	sightingStorage, err := bootstrap.InitSightingStorage(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer sightingStorage.Close()

	log.Println("подключение к PostgreSQL установлено")
	log.Println("таблицы успешно инициализированы")
	log.Println("справочники видов тюленей и регионов инициализированы")
}
