package sightingstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
)

var ErrSealSightingNotFound = errors.New(
	"наблюдение за тюленями не найдено",
)

func (storage *Storage) DeleteSealSighting(
	ctx context.Context,
	id uint64,
) error {
	if id == 0 {
		return fmt.Errorf(
			"идентификатор наблюдения должен быть больше нуля",
		)
	}
	query := storage.deleteQuery(id)
	queryText, args, err := query.ToSql()

	if err != nil {
		return fmt.Errorf(
			"ошибка построения запроса удаления: %w", err,
		)
	}
	result, err := storage.db.Exec(ctx, queryText, args...)
	if err != nil {
		return fmt.Errorf(
			"ошибка удаления наблюдения: %w", err,
		)
	}
	if result.RowsAffected() == 0 {
		return ErrSealSightingNotFound
	}

	return nil
}

func (storage *Storage) deleteQuery(
	id uint64,
) squirrel.Sqlizer {
	return squirrel.
		Delete(sealSightingsTableName).
		Where(squirrel.Eq{
			IDColumnName: id,
		}).
		PlaceholderFormat(squirrel.Dollar)
}
