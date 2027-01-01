package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/mailit-dev/mailit/internal/dto"
	"github.com/mailit-dev/mailit/internal/model"
)

type metricsReader struct {
	writes            []model.EmailMetrics
	series            []model.EmailMetrics
	err               error
	lists, aggregates int
	team              uuid.UUID
	kind              string
	from, to          time.Time
}

func (r *metricsReader) ListByTeam(_ context.Context, team uuid.UUID, kind string, from, to time.Time) ([]model.EmailMetrics, error) {
	r.lists++
	r.team, r.kind, r.from, r.to = team, kind, from, to
	return r.series, r.err
}

func (r *metricsReader) AggregateTotals(context.Context, uuid.UUID, string, time.Time, time.Time) (*model.EmailMetrics, error) {
	r.aggregates++
	var total model.EmailMetrics
	for _, m := range r.series {
		total.Sent += m.Sent
		total.Delivered += m.Delivered
		total.Bounced += m.Bounced
		total.Failed += m.Failed
		total.Opened += m.Opened
		total.Clicked += m.Clicked
		total.Complained += m.Complained
	}
	return &total, nil
}

func (r *metricsReader) Increment(_ context.Context, delta model.EmailMetrics) error {
	r.writes = append(r.writes, delta)
	return r.err
}

func (*metricsReader) ReconcileHour(context.Context, time.Time) error {
	panic("unexpected metrics reconciliation")
}

func (*metricsReader) Upsert(context.Context, *model.EmailMetrics) error {
	panic("unexpected metrics write")
}

func TestMetricsGetSingleRead(t *testing.T) {
	team := uuid.UUID{1}
	for _, tc := range []struct {
		request, period, kind string
		span, step            time.Duration
		first, last           string
	}{
		{"24h", "24h", "hourly", 24 * time.Hour, time.Hour, "23:00", "01:00"},
		{"7d", "7d", "daily", 7 * 24 * time.Hour, 24 * time.Hour, "Dec 31", "Jan 2"},
		{"30d", "30d", "daily", 30 * 24 * time.Hour, 24 * time.Hour, "Dec 31", "Jan 2"},
		{"unknown", "7d", "daily", 7 * 24 * time.Hour, 24 * time.Hour, "Dec 31", "Jan 2"},
	} {
		t.Run(tc.request, func(t *testing.T) {
			start := time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC).Truncate(tc.step)
			repo := &metricsReader{series: []model.EmailMetrics{
				{PeriodStart: start, Sent: 12, Delivered: 10, Bounced: 2, Opened: 7, Clicked: 3},
				{PeriodStart: start.Add(2 * tc.step), Sent: 8, Delivered: 5, Bounced: 1, Failed: 2, Opened: 3, Clicked: 1, Complained: 1},
			}}
			got, err := NewMetricsService(repo).Get(t.Context(), team, tc.request)
			require.NoError(t, err)
			require.Equal(t, team, repo.team)
			require.Equal(t, tc.kind, repo.kind)
			require.Equal(t, tc.period, got.Period)
			require.Equal(t, time.UTC, got.To.Location())
			require.Equal(t, got.To.Add(-tc.span).Truncate(tc.step), got.From)
			require.Equal(t, got.From, repo.from)
			require.Equal(t, got.To, repo.to)
			require.Equal(t, []dto.MetricsDataPoint{
				{PeriodStart: start, Date: tc.first, Sent: 12, Delivered: 10, Bounced: 2, Opened: 7, Clicked: 3},
				{PeriodStart: start.Add(2 * tc.step), Date: tc.last, Sent: 8, Delivered: 5, Bounced: 1, Failed: 2, Opened: 3, Clicked: 1, Complained: 1},
			}, got.Data)
			require.Equal(t, dto.MetricsTotals{
				Sent: 20, Delivered: 15, Bounced: 3, Failed: 2, Opened: 10, Clicked: 4, Complained: 1,
				DeliveryRate: 75, OpenRate: 50, BounceRate: 15,
			}, got.Totals)
			require.Equal(t, 1, repo.lists)
			require.Zero(t, repo.aggregates, "totals must come from the same read as the chart")
		})
	}
}

func TestMetricsGetEmptyAndZeroSent(t *testing.T) {
	repo := &metricsReader{}
	svc := NewMetricsService(repo)
	empty, err := svc.Get(t.Context(), uuid.Nil, "")
	require.NoError(t, err)
	require.Equal(t, "7d", empty.Period)
	require.Equal(t, []dto.MetricsDataPoint{}, empty.Data)
	require.Equal(t, dto.MetricsTotals{}, empty.Totals)

	repo.series = []model.EmailMetrics{{Opened: 3, Clicked: 2, Bounced: 1}}
	got, err := svc.Get(t.Context(), uuid.Nil, "24h")
	require.NoError(t, err)
	require.Equal(t, dto.MetricsTotals{Opened: 3, Clicked: 2, Bounced: 1}, got.Totals)
	require.Equal(t, 2, repo.lists)
	require.Zero(t, repo.aggregates)
}

func TestMetricsGetWideTotals(t *testing.T) {
	repo := &metricsReader{series: []model.EmailMetrics{
		{Sent: 2_000_000_000, Delivered: 1_500_000_000},
		{Sent: 2_000_000_000, Delivered: 1_500_000_000},
	}}
	got, err := NewMetricsService(repo).Get(t.Context(), uuid.Nil, "30d")
	require.NoError(t, err)
	require.Equal(t, dto.MetricsTotals{
		Sent: 4_000_000_000, Delivered: 3_000_000_000, DeliveryRate: 75,
	}, got.Totals)
}

func TestMetricsGetListError(t *testing.T) {
	repo := &metricsReader{err: errors.New("synthetic read failure")}
	got, err := NewMetricsService(repo).Get(t.Context(), uuid.Nil, "7d")
	require.ErrorIs(t, err, repo.err)
	require.Nil(t, got)
	require.Equal(t, 1, repo.lists)
	require.Zero(t, repo.aggregates)
}

// Benchmark the service alone. Repository reads operate on in-memory buckets.
func BenchmarkMetricsGet(b *testing.B) {
	for _, tc := range []struct {
		period  string
		buckets int
		step    time.Duration
	}{
		{"7d", 8, 24 * time.Hour},
		{"24h", 25, time.Hour},
		{"30d", 31, 24 * time.Hour},
	} {
		b.Run(tc.period, func(b *testing.B) {
			repo := &metricsReader{series: make([]model.EmailMetrics, tc.buckets)}
			start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			for i := range repo.series {
				repo.series[i] = model.EmailMetrics{
					PeriodStart: start.Add(time.Duration(i) * tc.step),
					Sent:        20, Delivered: 15, Bounced: 3, Failed: 2, Opened: 10, Clicked: 4, Complained: 1,
				}
			}
			svc := NewMetricsService(repo)
			ctx := b.Context()
			b.ReportAllocs()
			for b.Loop() {
				resp, err := svc.Get(ctx, uuid.Nil, tc.period)
				if err != nil || int64(resp.Totals.Sent) != 20*int64(tc.buckets) || len(resp.Data) != tc.buckets {
					b.Fatal("unexpected metrics response", err)
				}
			}
			b.ReportMetric(float64(repo.lists+repo.aggregates)/float64(b.N), "reads/op")
		})
	}
}

func TestHourlyMetricsKeepDistinctUTCStarts(t *testing.T) {
	// The partial first and last hours in a rolling window can share a label.
	start := time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC)
	local := time.FixedZone("fixture", 2*60*60)
	repo := &metricsReader{series: []model.EmailMetrics{
		{PeriodStart: start.In(local), Failed: 1},
		{PeriodStart: start.Add(24 * time.Hour).In(local), Bounced: 2},
	}}
	got, err := NewMetricsService(repo).Get(t.Context(), uuid.UUID{1}, "24h")
	require.NoError(t, err)
	require.Len(t, got.Data, 2)
	require.Equal(t, "23:00", got.Data[0].Date)
	require.Equal(t, got.Data[0].Date, got.Data[1].Date)
	require.Equal(t, start, got.Data[0].PeriodStart)
	require.Equal(t, start.Add(24*time.Hour), got.Data[1].PeriodStart)
	require.Equal(t, 1, repo.lists)
}

func TestMetricsIncrementUsesOneWrite(t *testing.T) {
	for name, expected := range map[string]model.EmailMetrics{
		model.EventSent: {Sent: 1}, model.EventDelivered: {Delivered: 1}, model.EventFailed: {Failed: 1},
		model.EventClicked: {Clicked: 1}, model.EventOpened: {Opened: 1}, model.EventBounced: {Bounced: 1},
		model.EventComplained: {Complained: 1},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &metricsReader{}
			expected.TeamID = uuid.New()
			before := time.Now().UTC()
			require.NoError(t, NewMetricsService(repo).IncrementCounter(t.Context(), expected.TeamID, name))
			require.Len(t, repo.writes, 1)
			expected.PeriodStart = repo.writes[0].PeriodStart
			require.Equal(t, time.UTC, expected.PeriodStart.Location())
			require.False(t, expected.PeriodStart.Before(before))
			require.Equal(t, expected, repo.writes[0])
		})
	}
	repo := &metricsReader{err: errors.New("write failure")}
	svc := NewMetricsService(repo)
	require.NoError(t, svc.IncrementCounter(t.Context(), uuid.New(), "queued"))
	require.Empty(t, repo.writes)
	require.ErrorIs(t, svc.IncrementCounter(t.Context(), uuid.New(), model.EventSent), repo.err)
	require.Len(t, repo.writes, 1)
}

func TestMetricsDayUsesCalendarRange(t *testing.T) {
	start := time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)
	team := uuid.New()
	repo := &metricsReader{series: []model.EmailMetrics{
		{PeriodStart: start, Failed: 2}, {PeriodStart: start.Add(23 * time.Hour), Failed: 3},
	}}
	got, err := NewMetricsService(repo).Day(t.Context(), team, start.Add(23*time.Hour).In(time.FixedZone("east", 5*3600)))
	require.NoError(t, err)
	require.Equal(t, team, repo.team)
	require.Equal(t, "hourly", repo.kind)
	require.Equal(t, start, repo.from)
	require.Equal(t, time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC), repo.to)
	require.Equal(t, "day", got.Period)
	require.Equal(t, repo.from, got.From)
	require.Equal(t, repo.to, got.To)
	require.Equal(t, "23:00", got.Data[1].Date)
	require.EqualValues(t, 5, got.Totals.Failed)
	require.Equal(t, 1, repo.lists)
	require.Zero(t, repo.aggregates)
}
