package bootstrap

import (
	"fmt"
	"net"
	"net/url"
	"strconv"

	"github.com/shashvernl/monitoring_seals/config"
	"github.com/shashvernl/monitoring_seals/internal/storage/sightingstorage"
)

func InitSightingStorage(
	cfg *config.Config,
) (*sightingstorage.Storage, error) {
	dbConfig := cfg.Database
	connectionURL := url.URL{
		Scheme: "postgres",
		User: url.UserPassword(
			dbConfig.Username,
			dbConfig.Password,
		),
		Host: net.JoinHostPort(
			dbConfig.Host,
			strconv.Itoa(dbConfig.Port),
		),
		Path: "/" + dbConfig.DBName,
	}

	query := connectionURL.Query()
	query.Set("sslmode", dbConfig.SSLMode)
	connectionURL.RawQuery = query.Encode()
	storage, err := sightingstorage.New(
		connectionURL.String(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка инициализации хранилища наблюдений: %w",
			err,
		)
	}
	return storage, nil

}
