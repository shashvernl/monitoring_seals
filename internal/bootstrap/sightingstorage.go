package bootstrap

import (
	"fmt"

	"github.com/shashvernl/monitoring_seals/config"
	"github.com/shashvernl/monitoring_seals/internal/storage/sightingstorage"
)

func InitSightingStorage(
	cfg *config.Config,
) (*sightingstorage.Storage, error) {
	connString := buildConnectionString(cfg.Database)
	storage, err := sightingstorage.New(connString)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка инициализации хранилища наблюдений: %w",
			err,
		)
	}
	return storage, nil
}
