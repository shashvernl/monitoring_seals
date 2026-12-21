package sightingstorage

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type database interface {
	Ping(ctx context.Context) error

	Exec(
		ctx context.Context,
		sql string,
		args ...any,
	) (pgconn.CommandTag, error)

	Query(
		ctx context.Context,
		sql string,
		args ...any,
	) (pgx.Rows, error)

	QueryRow(
		ctx context.Context,
		sql string,
		args ...any,
	) pgx.Row

	Close()
}

type Storage struct {
	db database
}

func New(connString string) (*Storage, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf(
			"ошибка конфигурации PostgreSQL: %w",
			err,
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
			"ошибка создания пула соединений: %w",
			err,
		)
	}

	return initStorage(ctx, db)
}

func initStorage(
	ctx context.Context,
	db database,
) (*Storage, error) {
	err := db.Ping(ctx)
	if err != nil {
		db.Close()

		return nil, fmt.Errorf(
			"ошибка подключения к PostgreSQL: %w",
			err,
		)
	}

	storage := &Storage{
		db: db,
	}

	err = storage.initTables(ctx)
	if err != nil {
		db.Close()

		return nil, fmt.Errorf(
			"ошибка создания таблиц: %w",
			err,
		)
	}

	err = storage.seedData(ctx)
	if err != nil {
		db.Close()

		return nil, fmt.Errorf(
			"ошибка инициализации справочников: %w",
			err,
		)
	}

	return storage, nil
}

func (s *Storage) initTables(ctx context.Context) error {
	sql := `
        CREATE TABLE IF NOT EXISTS seal_species (
            id BIGSERIAL PRIMARY KEY,
            name VARCHAR(150) NOT NULL UNIQUE,
            latin_name VARCHAR(150) NOT NULL UNIQUE,
            description TEXT NOT NULL DEFAULT '',
            habitat TEXT NOT NULL DEFAULT ''
        );

        CREATE TABLE IF NOT EXISTS observation_regions (
            id BIGSERIAL PRIMARY KEY,
            name VARCHAR(150) NOT NULL UNIQUE,
            latitude DOUBLE PRECISION NOT NULL
                CHECK (latitude BETWEEN -90 AND 90),
            longitude DOUBLE PRECISION NOT NULL
                CHECK (longitude BETWEEN -180 AND 180)
        );

        CREATE TABLE IF NOT EXISTS seal_sightings (
            id BIGSERIAL PRIMARY KEY,
            species_id BIGINT NOT NULL
                REFERENCES seal_species(id),
            region_id BIGINT NOT NULL
                REFERENCES observation_regions(id),
            sighting_date TIMESTAMPTZ NOT NULL,
            count INTEGER NOT NULL CHECK (count >= 0),
            latitude DOUBLE PRECISION NOT NULL
                CHECK (latitude BETWEEN -90 AND 90),
            longitude DOUBLE PRECISION NOT NULL
                CHECK (longitude BETWEEN -180 AND 180),
            notes TEXT NOT NULL DEFAULT ''
        );

        CREATE INDEX IF NOT EXISTS idx_seal_sightings_species_id
            ON seal_sightings(species_id);

        CREATE INDEX IF NOT EXISTS idx_seal_sightings_region_id
            ON seal_sightings(region_id);

        CREATE INDEX IF NOT EXISTS idx_seal_sightings_date
            ON seal_sightings(sighting_date);
    `

	_, err := s.db.Exec(ctx, sql)
	if err != nil {
		return fmt.Errorf("ошибка выполнения SQL-запроса: %w", err)

	}

	return nil

}

func (s *Storage) Close() {
	s.db.Close()
}
