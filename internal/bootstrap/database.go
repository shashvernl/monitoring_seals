package bootstrap

import (
	"net"
	"net/url"
	"strconv"

	"github.com/shashvernl/monitoring_seals/config"
)

func buildConnectionString(
	dbConfig config.DatabaseConfig,
) string {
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
	return connectionURL.String()
}
