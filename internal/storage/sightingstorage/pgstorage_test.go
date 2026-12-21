package sightingstorage

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

var errDB = errors.New("тестовая ошибка PostgreSQL")

type fakeDB struct {
	sql    string
	args   []any
	tag    string
	err    error
	rows   *fakeRows
	closed bool
	failAt int
	calls  int
}

var _ database = (*fakeDB)(nil)

func (d *fakeDB) Close() {
	d.closed = true
}

func (d *fakeDB) Ping(ctx context.Context) error {
	return d.err
}

func (d *fakeDB) Exec(
	_ context.Context,
	query string,
	args ...any,
) (pgconn.CommandTag, error) {
	d.sql = query
	d.args = args
	d.calls++

	if d.calls == d.failAt {
		return pgconn.CommandTag{}, errDB
	}

	return pgconn.NewCommandTag(d.tag), d.err
}

func (d *fakeDB) QueryRow(
	_ context.Context,
	query string,
	args ...any,
) pgx.Row {
	d.sql = query
	d.args = args

	return d
}

func (d *fakeDB) Scan(dest ...any) error {
	if d.err != nil {
		return d.err
	}

	*dest[0].(*uint64) = 42

	return nil
}

func (d *fakeDB) Query(
	_ context.Context,
	query string,
	args ...any,
) (pgx.Rows, error) {
	d.sql = query
	d.args = args

	if d.err != nil {
		return nil, d.err
	}

	return d.rows, nil
}

type fakeRows struct {
	pgx.Rows

	columns string
	values  []any
	read    bool
	closed  bool
}

func (r *fakeRows) Close() {
	r.closed = true
}

func (r *fakeRows) Err() error {
	return nil
}

func (r *fakeRows) Next() bool {
	if r.read || r.closed || r.values == nil {
		return false
	}

	r.read = true

	return true
}

func (r *fakeRows) FieldDescriptions() []pgconn.FieldDescription {
	var fields []pgconn.FieldDescription

	for _, name := range strings.Fields(r.columns) {
		fields = append(
			fields,
			pgconn.FieldDescription{
				Name: name,
			},
		)
	}

	return fields
}

func (r *fakeRows) Scan(dest ...any) error {
	if len(dest) != len(r.values) {
		return errDB
	}

	for i, value := range r.values {
		reflect.ValueOf(dest[i]).Elem().Set(
			reflect.ValueOf(value),
		)
	}

	return nil

}

func TestStorageInit(t *testing.T) {
	_, err := New("postgres://localhost:bad/seals")

	if err == nil {
		t.Fatal("ожидалась ошибка некорректного порта")
	}

	tests := []struct {
		name string
		db   *fakeDB
	}{
		{
			name: "Ошибка подключения PostgreSQL",
			db:   &fakeDB{err: errDB},
		},
		{
			name: "Ошибка создания таблиц",
			db:   &fakeDB{failAt: 1},
		},
		{
			name: "Ошибка заполнения справочников",
			db:   &fakeDB{failAt: 2},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			storage, err := initStorage(
				t.Context(),
				test.db,
			)

			if !errors.Is(err, errDB) {
				t.Fatalf("ожидалась ошибка PostgreSQL: %v", err)
			}

			if storage != nil {
				t.Error("хранилище должно быть nil")
			}

			if !test.db.closed {
				t.Error("соединение должно быть закрыто")
			}
		})
	}

	t.Run("Успешная инициализация", func(t *testing.T) {
		db := &fakeDB{}

		storage, err := initStorage(
			t.Context(),
			db,
		)
		if err != nil {
			t.Fatal(err)
		}

		storage.Close()

		if db.calls != 2 {
			t.Errorf(
				"ожидалось два SQL-запроса, получено %d",
				db.calls,
			)
		}

		if !db.closed {
			t.Error("соединение не закрыто")
		}

		if !strings.Contains(
			db.sql,
			"INSERT INTO seal_species",
		) {
			t.Error("не выполнено заполнение справочников")
		}
	})
}
func TestStorageWrite(t *testing.T) {
	db := &fakeDB{
		tag: "DELETE 1",
	}

	storage := &Storage{
		db: db,
	}

	ctx := t.Context()

	tests := []struct {
		name      string
		id        uint64
		operation string
	}{
		{
			name:      "Добавление наблюдения",
			id:        0,
			operation: "INSERT",
		},
		{
			name:      "Изменение наблюдения",
			id:        42,
			operation: "UPDATE",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			id, err := storage.UpsertSealSighting(
				ctx,
				&models.SealSighting{
					ID:    test.id,
					Count: 15,
				},
			)

			if err != nil {
				t.Fatal(err)
			}

			if id != 42 {
				t.Errorf(
					"ожидался ID 42, получен %d",
					id,
				)
			}

			if !strings.HasPrefix(
				db.sql,
				test.operation,
			) {
				t.Errorf(
					"неверная SQL-операция: %s",
					db.sql,
				)
			}
		})
	}

	t.Run("Удаление наблюдения", func(t *testing.T) {
		err := storage.DeleteSealSighting(ctx, 42)

		if err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(
			db.args,
			[]any{uint64(42)},
		) {
			t.Errorf(
				"неверные аргументы удаления: %v",
				db.args,
			)
		}
	})

	t.Run("Наблюдение не найдено", func(t *testing.T) {
		db.tag = "DELETE 0"

		err := storage.DeleteSealSighting(ctx, 42)

		if !errors.Is(err, ErrSealSightingNotFound) {
			t.Errorf(
				"ожидалась ErrSealSightingNotFound: %v",
				err,
			)
		}
	})

	t.Run("Ошибка удаления", func(t *testing.T) {
		db.err = errDB

		err := storage.DeleteSealSighting(ctx, 42)

		if !errors.Is(err, errDB) {
			t.Errorf("неверная ошибка: %v", err)
		}
	})

	t.Run("Ошибка сохранения", func(t *testing.T) {
		db.err = errDB

		_, err := storage.UpsertSealSighting(
			ctx,
			&models.SealSighting{},
		)

		if !errors.Is(err, errDB) {
			t.Errorf("неверная ошибка: %v", err)
		}
	})
}
func TestStorageRead(t *testing.T) {
	db := &fakeDB{}

	storage := &Storage{
		db: db,
	}

	ctx := t.Context()

	id := uint64(1)
	date := time.Unix(100, 0).UTC()

	t.Run("Получение наблюдений", func(t *testing.T) {
		db.rows = &fakeRows{
			columns: "id species_id region_id sighting_date count latitude longitude notes",
			values: []any{
				id,
				uint64(2),
				uint64(3),
				date,
				15,
				53.5,
				108.1,
				"Нерпа",
			},
		}

		list, err := storage.GetSealSightings(
			ctx,
			models.SealSightingFilter{
				ID: &id,
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		if len(list) != 1 {
			t.Fatal("ожидалось одно наблюдение")
		}

		expected := models.SealSighting{
			ID:           id,
			SpeciesID:    2,
			RegionID:     3,
			SightingDate: date,
			Count:        15,
			Latitude:     53.5,
			Longitude:    108.1,
			Notes:        "Нерпа",
		}

		if *list[0] != expected {
			t.Errorf(
				"получено %+v, ожидалось %+v",
				list[0],
				expected,
			)
		}

		if !db.rows.closed {
			t.Error("результат запроса не закрыт")
		}
	})

	t.Run("Получение видов тюленей", func(t *testing.T) {
		db.rows = &fakeRows{
			columns: "id name latin_name description habitat",
			values: []any{
				id,
				"Байкальская нерпа",
				"Pusa sibirica",
				"Пресноводный тюлень",
				"Байкал",
			},
		}

		species, err := storage.GetSealSpecies(ctx)

		if err != nil {
			t.Fatal(err)
		}

		if len(species) != 1 {
			t.Fatal("ожидался один вид тюленя")
		}

		if species[0].LatinName != "Pusa sibirica" ||
			species[0].Habitat != "Байкал" {
			t.Error("некорректные данные вида")
		}
	})

	t.Run("Получение регионов", func(t *testing.T) {
		db.rows = &fakeRows{
			columns: "id name latitude longitude",
			values: []any{
				id,
				"Байкал",
				53.5,
				108.1,
			},
		}

		regions, err := storage.GetObservationRegions(ctx)

		if err != nil {
			t.Fatal(err)
		}

		if len(regions) != 1 {
			t.Fatal("ожидался один регион")
		}

		if regions[0].Name != "Байкал" ||
			regions[0].Longitude != 108.1 {
			t.Error("некорректные данные региона")
		}
	})

	t.Run("Пустой список наблюдений", func(t *testing.T) {
		db.rows = &fakeRows{}

		result, err := storage.GetSealSightings(
			ctx,
			models.SealSightingFilter{},
		)

		if err != nil {
			t.Fatal(err)
		}

		if len(result) != 0 {
			t.Error("ожидался пустой результат")
		}
	})
}
func TestStorageReadErrors(t *testing.T) {
	ctx := t.Context()

	db := &fakeDB{}

	storage := &Storage{
		db: db,
	}

	tests := []struct {
		name string
		read func() error
	}{
		{
			name: "Получение наблюдений",
			read: func() error {
				_, err := storage.GetSealSightings(
					ctx,
					models.SealSightingFilter{},
				)

				return err
			},
		},
		{
			name: "Получение видов",
			read: func() error {
				_, err := storage.GetSealSpecies(ctx)

				return err
			},
		},
		{
			name: "Получение регионов",
			read: func() error {
				_, err := storage.GetObservationRegions(ctx)

				return err
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db.err = errDB

			err := test.read()

			if !errors.Is(err, errDB) {
				t.Errorf(
					"ожидалась ошибка запроса: %v",
					err,
				)
			}

			db.err = nil

			db.rows = &fakeRows{
				columns: "wrong_column",
				values:  []any{1},
			}

			err = test.read()

			if err == nil {
				t.Error(
					"ожидалась ошибка преобразования строк",
				)
			}

			if !db.rows.closed {
				t.Error(
					"результат запроса должен быть закрыт",
				)
			}
		})
	}
}
