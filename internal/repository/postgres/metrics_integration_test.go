//go:build integration

package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mailit-dev/mailit/internal/model"
)

func TestMetricsRepository_UpsertInsert(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	seedTeam(t, ctx)

	repo := NewMetricsRepository(testPool)

	m := &model.EmailMetrics{
		TeamID:      testTeamID,
		PeriodStart: time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC),
		PeriodType:  model.PeriodTypeHourly,
		Sent:        5,
		Delivered:   3,
		Bounced:     1,
		Failed:      0,
		Opened:      2,
		Clicked:     1,
		Complained:  0,
	}

	err := repo.Upsert(ctx, m)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, m.ID, "ID should be populated after upsert")

	// Verify by listing
	results, err := repo.ListByTeam(ctx, testTeamID, model.PeriodTypeHourly,
		time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 1, 16, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, 5, results[0].Sent)
	assert.Equal(t, 3, results[0].Delivered)
	assert.Equal(t, 1, results[0].Bounced)
}

func TestMetricsRepository_UpsertIncrement(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	seedTeam(t, ctx)

	repo := NewMetricsRepository(testPool)

	periodStart := time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC)

	// First upsert (insert)
	m1 := &model.EmailMetrics{
		TeamID:      testTeamID,
		PeriodStart: periodStart,
		PeriodType:  model.PeriodTypeHourly,
		Sent:        5,
		Delivered:   3,
		Bounced:     1,
		Failed:      0,
		Opened:      2,
		Clicked:     1,
		Complained:  0,
	}
	err := repo.Upsert(ctx, m1)
	require.NoError(t, err)

	// Second upsert (increment via ON CONFLICT)
	m2 := &model.EmailMetrics{
		TeamID:      testTeamID,
		PeriodStart: periodStart,
		PeriodType:  model.PeriodTypeHourly,
		Sent:        3,
		Delivered:   2,
		Bounced:     0,
		Failed:      1,
		Opened:      0,
		Clicked:     0,
		Complained:  1,
	}
	err = repo.Upsert(ctx, m2)
	require.NoError(t, err)

	// Verify the values were added (not replaced)
	results, err := repo.ListByTeam(ctx, testTeamID, model.PeriodTypeHourly,
		time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 1, 16, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, 8, results[0].Sent)       // 5 + 3
	assert.Equal(t, 5, results[0].Delivered)  // 3 + 2
	assert.Equal(t, 1, results[0].Bounced)    // 1 + 0
	assert.Equal(t, 1, results[0].Failed)     // 0 + 1
	assert.Equal(t, 2, results[0].Opened)     // 2 + 0
	assert.Equal(t, 1, results[0].Clicked)    // 1 + 0
	assert.Equal(t, 1, results[0].Complained) // 0 + 1
}

func TestMetricsRepository_ListByTeamWithDateRange(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	seedTeam(t, ctx)

	repo := NewMetricsRepository(testPool)

	// Create metrics for 3 different hours
	for i := 0; i < 3; i++ {
		m := &model.EmailMetrics{
			TeamID:      testTeamID,
			PeriodStart: time.Date(2025, 1, 15, 8+i, 0, 0, 0, time.UTC),
			PeriodType:  model.PeriodTypeHourly,
			Sent:        (i + 1) * 10,
		}
		err := repo.Upsert(ctx, m)
		require.NoError(t, err)
	}

	// Query a range that includes only the first 2 hours
	results, err := repo.ListByTeam(ctx, testTeamID, model.PeriodTypeHourly,
		time.Date(2025, 1, 15, 8, 0, 0, 0, time.UTC),
		time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	assert.Len(t, results, 2)
	// Ordered by period_start ASC
	assert.Equal(t, 10, results[0].Sent)
	assert.Equal(t, 20, results[1].Sent)
}

func TestMetricsRepository_AggregateTotalsEmpty(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	seedTeam(t, ctx)

	repo := NewMetricsRepository(testPool)

	// Query with no data should return zeroes
	totals, err := repo.AggregateTotals(ctx, testTeamID, model.PeriodTypeDaily,
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.NotNil(t, totals)
	assert.Equal(t, 0, totals.Sent)
	assert.Equal(t, 0, totals.Delivered)
	assert.Equal(t, 0, totals.Bounced)
	assert.Equal(t, 0, totals.Failed)
	assert.Equal(t, 0, totals.Opened)
	assert.Equal(t, 0, totals.Clicked)
	assert.Equal(t, 0, totals.Complained)
}

func TestMetricsAnnualBoundaryAndRetry(t *testing.T) {
	truncateAll(t)
	ctx := t.Context()
	seedTeam(t, ctx)
	repo := NewMetricsRepository(testPool)
	day := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	last := day.Add(23 * time.Hour)
	other := uuid.New()
	_, err := testPool.Exec(ctx, `INSERT INTO teams(id,name,slug) VALUES ($1,'other','other')`, other)
	require.NoError(t, err)
	_, err = testPool.Exec(ctx, `INSERT INTO emails(team_id,from_address,to_addresses,subject)
		SELECT id,'a@example.org',ARRAY['b@example.org'],'fixture' FROM teams`)
	require.NoError(t, err)
	_, err = testPool.Exec(ctx, `INSERT INTO email_events(email_id,type,created_at)
		SELECT id,kind,$1::timestamptz+offset_at FROM emails, (VALUES
			('sent',interval '22 hours'), ('sent',interval '22 hours 1 minute'),
			('sent',interval '23 hours'), ('sent',interval '23 hours 1 minute'),
			('sent',interval '24 hours -1 microsecond'), ('sent',interval '24 hours'),
			('clicked',interval '23 hours'), ('opened',interval '23 hours'),
			('delivered',interval '23 hours'), ('failed',interval '22 hours'),
			('complained',interval '23 hours'), ('bounced',interval '23 hours')
		) AS events(kind,offset_at) WHERE team_id=$2`, day, testTeamID)
	require.NoError(t, err)
	require.NoError(t, repo.Increment(ctx, model.EmailMetrics{PeriodStart: last, TeamID: other, Sent: 11}))
	require.NoError(t, repo.Increment(ctx, model.EmailMetrics{PeriodStart: last, TeamID: testTeamID, Delivered: 6}))
	require.NoError(t, repo.ReconcileHour(ctx, last))
	require.NoError(t, repo.ReconcileHour(ctx, last.Add(-time.Hour)))
	require.NoError(t, repo.ReconcileHour(ctx, last.In(time.FixedZone("east", 5*3600))))
	require.NoError(t, repo.ReconcileHour(ctx, last.Add(time.Hour)))

	series, err := repo.ListByTeam(ctx, testTeamID, "daily", day, day.Add(48*time.Hour))
	require.NoError(t, err)
	require.Len(t, series, 2)
	d := series[0]
	assert.True(t, d.PeriodStart.Equal(day))
	assert.Equal(t, []int{5, 6, 1, 1, 1, 1, 1}, []int{d.Sent, d.Delivered, d.Bounced, d.Failed, d.Opened, d.Clicked, d.Complained})
	assert.Equal(t, 1, series[1].Sent)
	assert.Zero(t, series[1].Failed)
	hours, err := repo.ListByTeam(ctx, testTeamID, "hourly", day, day.Add(24*time.Hour))
	require.NoError(t, err)
	require.Len(t, hours, 2)
	assert.Equal(t, 2, hours[0].Sent)
	assert.Equal(t, 3, hours[1].Sent)
	others, err := repo.ListByTeam(ctx, other, "daily", day, day.Add(48*time.Hour))
	require.NoError(t, err)
	require.Len(t, others, 1)
	assert.Equal(t, 11, others[0].Sent)
	assert.Zero(t, others[0].Complained)
}

func TestMetricsRollbackBothBuckets(t *testing.T) {
	truncateAll(t)
	ctx := t.Context()
	seedTeam(t, ctx)
	repo := NewMetricsRepository(testPool)
	day := fixedTime.UTC().Truncate(24 * time.Hour)
	maximum := model.EmailMetrics{TeamID: testTeamID, PeriodStart: day, Sent: 2147483647}
	require.NoError(t, repo.Increment(ctx, maximum))

	// The hour alone would fit but the daily sum overflows a PostgreSQL INT.
	require.Error(t, repo.Increment(ctx, model.EmailMetrics{TeamID: testTeamID, PeriodStart: fixedTime, Sent: 1}))
	_, err := testPool.Exec(ctx, `WITH mail AS (
		INSERT INTO emails(team_id,from_address,to_addresses,subject)
		VALUES ($1,'a@example.org',ARRAY['b@example.org'],'fixture') RETURNING id
	) INSERT INTO email_events(email_id,type,created_at) SELECT id,'sent',$2 FROM mail`, testTeamID, fixedTime)
	require.NoError(t, err)
	require.Error(t, repo.ReconcileHour(ctx, fixedTime))
	for _, kind := range []string{"hourly", "daily"} {
		rows, err := repo.ListByTeam(ctx, testTeamID, kind, day, day.Add(24*time.Hour))
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.Equal(t, maximum.Sent, rows[0].Sent)
	}
}

func TestMetricsConcurrentIncrements(t *testing.T) {
	truncateAll(t)
	ctx := t.Context()
	seedTeam(t, ctx)
	repo := NewMetricsRepository(testPool)
	day := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	instant := day.Add(23*time.Hour + 55*time.Minute).In(time.FixedZone("east", 2*3600))
	const n = 24
	errs := make(chan error, n+4)
	for i := range n {
		if i%6 == 0 {
			go func() { errs <- repo.ReconcileHour(ctx, instant) }()
		}
		go func() {
			errs <- repo.Increment(ctx, model.EmailMetrics{TeamID: testTeamID, PeriodStart: instant, Sent: 1})
		}()
	}
	for range cap(errs) {
		assert.NoError(t, <-errs)
	}
	for _, kind := range []string{"hourly", "daily"} {
		rows, err := repo.ListByTeam(ctx, testTeamID, kind, day, day.Add(24*time.Hour))
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.Equal(t, n, rows[0].Sent)
	}
}
