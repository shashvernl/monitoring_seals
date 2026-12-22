package statisticsstorage

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type database interface {
	Ping(context.Context) error
	QueryRow(context.Context, string, ...any) pgx.Row
	Close()
}

type Storage struct {
	db database
}

func New(connString string) (*Storage, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка конфигурации PostgreSQL: %w", err,
		)
	}
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка создания пула подключений: %w", err,
		)
	}
	return initStorage(ctx, db)
}

func initStorage(ctx context.Context, db database) (*Storage, error) {
	if err := db.Ping(ctx); err != nil {
		db.Close()

		return nil, fmt.Errorf(
			"ошибка подключения к PostgreSQL: %w", err,
		)
	}
	return &Storage{
		db: db,
	}, nil
}

func (storage *Storage) Close() {
	storage.db.Close()
}
