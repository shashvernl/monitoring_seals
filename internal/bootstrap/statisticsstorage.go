package bootstrap

import (
	"fmt"

	"github.com/shashvernl/monitoring_seals/config"
	"github.com/shashvernl/monitoring_seals/internal/storage/statisticsstorage"
)

func InitStatisticsStorage(
	cfg *config.Config,
) (*statisticsstorage.Storage, error) {
	connString := buildConnectionString(cfg.Database)
	storage, err := statisticsstorage.New(connString)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка инициализации хранилища статистики: %w",
			err,
		)
	}
	return storage, nil
}
