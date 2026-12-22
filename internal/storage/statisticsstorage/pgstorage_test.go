package statisticsstorage

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/shashvernl/monitoring_seals/internal/models"
)

type statsDB struct {
	pingErr, scanErr error
	closed           bool
	query            string
	args             []any
	result           models.SealStatistics
}

func (d *statsDB) Ping(context.Context) error { return d.pingErr }
func (d *statsDB) Close()                     { d.closed = true }
func (d *statsDB) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	d.query, d.args = query, args
	return d
}
func (d *statsDB) Scan(dest ...any) error {
	if d.scanErr != nil {
		return d.scanErr
	}
	*dest[0].(*uint64) = d.result.TotalSightings
	*dest[1].(*uint64) = d.result.TotalAnimalsObserved
	*dest[2].(*float64) = d.result.AverageCount
	*dest[3].(*int) = d.result.MinCount
	*dest[4].(*int) = d.result.MaxCount
	return nil
}

func TestStorageInit(t *testing.T) {
	if s, err := New("postgres://localhost:bad/seals"); err == nil || s != nil {
		t.Fatal("принят некорректный порт")
	}
	d := &statsDB{pingErr: context.DeadlineExceeded}
	s, err := initStorage(t.Context(), d)
	if !errors.Is(err, d.pingErr) || s != nil || !d.closed {
		t.Fatalf("при ошибке Ping нужно закрыть пул: %+v, %v", d, err)
	}
}

func TestGetSealStatistics(t *testing.T) {
	for name, want := range map[string]models.SealStatistics{
		"нет наблюдений":  {},
		"дробное среднее": {TotalSightings: 2, TotalAnimalsObserved: 15, AverageCount: 7.5, MinCount: 3, MaxCount: 12},
	} {
		t.Run(name, func(t *testing.T) {
			d := &statsDB{result: want}
			s, err := initStorage(t.Context(), d)
			if err != nil {
				t.Fatal(err)
			}
			region := uint64(7)
			got, err := s.GetSealStatistics(t.Context(), models.SealSightingFilter{RegionID: &region})
			s.Close()
			if err != nil || got == nil || *got != want {
				t.Fatalf("получено %+v, ожидалось %+v, ошибка %v", got, want, err)
			}
			if !strings.Contains(d.query, "region_id = $1") || !reflect.DeepEqual(d.args, []any{region}) {
				t.Fatalf("фильтр региона: %s %v", d.query, d.args)
			}
			if !d.closed {
				t.Error("пул не закрыт")
			}
		})
	}
}
func TestStatisticsScanError(t *testing.T) {
	d := &statsDB{scanErr: pgx.ErrNoRows}
	s := &Storage{db: d}
	got, err := s.GetSealStatistics(t.Context(), models.SealSightingFilter{})
	if got != nil || !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("потеряна ошибка Scan: %v, %v", got, err)
	}
}
