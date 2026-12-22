package bootstrap

import (
	"net/url"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/shashvernl/monitoring_seals/config"
	"github.com/shashvernl/monitoring_seals/internal/models"
	"strconv"
)

func TestDatabaseURL(t *testing.T) {
	c := config.DatabaseConfig{Host: "::1", Port: 5432, Username: "user@lab", Password: "a:b/?#%", DBName: "seal data", SSLMode: "disable"}
	u, err := url.Parse(buildConnectionString(c))
	if err != nil {
		t.Fatal(err)
	}
	pass, ok := u.User.Password()
	if !ok || pass != c.Password || u.User.Username() != c.Username || u.Host != "[::1]:5432" || u.Path != "/seal data" || u.Query().Get("sslmode") != "disable" || u.Scheme != "postgres" {
		t.Error("потеряны параметры подключения")
	}
}

func TestInvalidDatabaseConfig(t *testing.T) {
	cfg := &config.Config{Database: config.DatabaseConfig{Host: "127.0.0.1", Port: 5432, SSLMode: "invalid"}}
	if db, err := InitSightingStorage(cfg); err == nil || db != nil {
		t.Fatal("принят неверный sslmode для наблюдений")
	}
	if db, err := InitStatisticsStorage(cfg); err == nil || db != nil {
		t.Fatal("принят неверный sslmode для статистики")
	}
}

func TestRedisConfiguration(t *testing.T) {
	r := miniredis.RunT(t)
	port, err := strconv.Atoi(r.Port())
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Redis: config.RedisConfig{Host: r.Host(), Port: port, DB: 2}}
	if cache, err := InitRedisStorage(cfg); err == nil || cache != nil {
		t.Fatal("принят нулевой TTL")
	}
	cfg.SealStatisticsServiceSettings.CacheTTLSeconds = 3
	cache, err := InitRedisStorage(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()
	ctx := t.Context()
	filter := models.SealSightingFilter{}
	if err := cache.Set(ctx, filter, &models.SealStatistics{TotalSightings: 3}, 0); err != nil {
		t.Fatal(err)
	}
	if len(r.DB(2).Keys()) != 1 || len(r.DB(0).Keys()) != 0 {
		t.Fatal("запись попала в неверную базу Redis")
	}
	for i := 0; i <= 3; i++ {
		_, hit, _, err := cache.Get(ctx, filter)
		if err != nil || hit != (i < 3) {
			t.Fatalf("через %d с: hit=%v, err=%v", i, hit, err)
		}
		r.FastForward(time.Second)
	}
}
