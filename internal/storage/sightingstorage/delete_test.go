package sightingstorage

import (
	"context"
	"testing"
)

func TestDeleteQuery(t *testing.T) {
	storage := &Storage{}
	tests := []struct {
		name string
		id   uint64
	}{
		{
			name: "Удаление наблюдения с ID 1",
			id:   1,
		},
		{
			name: "Удаление наблюдения с ID 15",
			id:   15,
		},
		{
			name: "Удаление наблюдения с большим ID",
			id:   100000,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := storage.deleteQuery(tt.id)

			queryText, args, err := query.ToSql()
			if err != nil {
				t.Fatalf(
					"ошибка построения запроса: %v",
					err,
				)
			}
			expectedQuery := "DELETE FROM seal_sightings WHERE id = $1"
			if queryText != expectedQuery {
				t.Errorf(
					"ожидался запрос %s, получено %s",
					expectedQuery,
					queryText,
				)
			}
			if len(args) != 1 {
				t.Fatalf(
					"ожидался 1 аргумент, получено %d",
					len(args),
				)
			}
			if args[0] != tt.id {
				t.Errorf(
					"ожидался ID %d, получено %v",
					tt.id,
					args[0],
				)
			}
		})
	}
}

func TestDeleteSealSightingZeroID(t *testing.T) {
	storage := &Storage{}
	err := storage.DeleteSealSighting(
		context.Background(),
		0,
	)
	if err == nil {
		t.Fatal("ожидалась ошибка при передаче нулевого ID")
	}
}
