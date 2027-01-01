package postgres

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/mailit-dev/mailit/internal/model"
)

// metricRows exercises the actual pgx collection loop without a database.
type metricRows struct {
	pgx.Rows
	data             []model.EmailMetrics
	closed           bool
	scanErr, rowsErr error
}

func (r *metricRows) Close()     { r.closed = true }
func (r *metricRows) Next() bool { return len(r.data) > 0 }
func (r *metricRows) Err() error { return r.rowsErr }

func (r *metricRows) Scan(dest ...any) error {
	if r.scanErr != nil {
		return r.scanErr
	}
	m := r.data[0]
	r.data = r.data[1:]
	*dest[0].(*uuid.UUID) = m.ID
	*dest[1].(*uuid.UUID) = m.TeamID
	*dest[2].(*time.Time) = m.PeriodStart
	*dest[3].(*string) = m.PeriodType
	*dest[4].(*int) = m.Sent
	*dest[5].(*int) = m.Delivered
	*dest[6].(*int) = m.Bounced
	*dest[7].(*int) = m.Failed
	*dest[8].(*int) = m.Opened
	*dest[9].(*int) = m.Clicked
	*dest[10].(*int) = m.Complained
	return nil
}

func TestCollectMetrics(t *testing.T) {
	want := []model.EmailMetrics{
		{ID: uuid.UUID{1}, TeamID: uuid.UUID{2}, PeriodStart: time.Unix(0, 0), PeriodType: "hourly",
			Sent: 7, Delivered: 6, Bounced: 5, Failed: 4, Opened: 3, Clicked: 2, Complained: 1},
		{ID: uuid.UUID{3}, TeamID: uuid.UUID{2}, PeriodStart: time.Unix(3600, 0), PeriodType: "hourly"},
	}
	rows := &metricRows{data: want}
	got, err := collectMetrics(rows)
	require.NoError(t, err)
	require.True(t, rows.closed)
	require.Equal(t, want, got)

	empty := &metricRows{}
	got, err = collectMetrics(empty)
	require.NoError(t, err)
	require.True(t, empty.closed)
	require.Equal(t, []model.EmailMetrics{}, got)

	failure := errors.New("synthetic row error")
	for _, bad := range []*metricRows{
		{data: want, scanErr: failure},
		{data: want, rowsErr: failure},
	} {
		got, err = collectMetrics(bad)
		require.ErrorIs(t, err, failure)
		require.Nil(t, got)
		require.True(t, bad.closed)
	}
}

func BenchmarkCollectMetrics(b *testing.B) {
	for _, n := range []int{0, 8, 25, 31} {
		b.Run(fmt.Sprintf("%d_rows", n), func(b *testing.B) {
			data := make([]model.EmailMetrics, n)
			rows := &metricRows{}
			b.ReportAllocs()
			for b.Loop() {
				rows.data, rows.closed = data, false
				got, err := collectMetrics(rows)
				if err != nil || len(got) != n {
					b.Fatal("unexpected metrics collection", err)
				}
			}
		})
	}
}
