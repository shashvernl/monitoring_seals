package redisstorage

import (
	"context"
	"fmt"
)

func (storage *Redis) Invalidate(
	ctx context.Context,
) error {
	err := storage.client.Incr(
		ctx,
		statisticsVersionKey,
	).Err()
	if err != nil {
		return fmt.Errorf(
			"ошибка инвалидации кэша статистики: %w",
			err,
		)
	}
	return nil
}
