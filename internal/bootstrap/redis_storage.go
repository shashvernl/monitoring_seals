package bootstrap

import (
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/shashvernl/monitoring_seals/config"
	"github.com/shashvernl/monitoring_seals/internal/storage/redisstorage"
)

func InitRedisStorage(
	cfg *config.Config,
) (*redisstorage.Redis, error) {
	addr := net.JoinHostPort(
		cfg.Redis.Host,
		strconv.Itoa(cfg.Redis.Port),
	)
	ttl := time.Duration(
		cfg.SealStatisticsServiceSettings.CacheTTLSeconds,
	) * time.Second
	storage, err := redisstorage.New(
		addr,
		cfg.Redis.DB,
		ttl,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка инициализации Redis: %w",
			err,
		)
	}
	return storage, nil
}
