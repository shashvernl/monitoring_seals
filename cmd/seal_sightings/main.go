package main

import (
	"log"
	"os"

	"github.com/shashvernl/monitoring_seals/config"
	"github.com/shashvernl/monitoring_seals/internal/bootstrap/pgstorage"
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

	sealStorage, err := bootstrap.InitPGStorage(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer sealStorage.Close()

	log.Println("подключение к PostgreSQL установлено")
	log.Println("таблицы успешно инициализированы")
	log.Println("справочники видов тюленей и регионов инициализированы")
}
