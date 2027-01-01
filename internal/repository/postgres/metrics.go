package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mailit-dev/mailit/internal/model"
)

type metricsRepository struct {
	pool *pgxpool.Pool
}

// NewMetricsRepository creates a new MetricsRepository backed by PostgreSQL.
func NewMetricsRepository(pool *pgxpool.Pool) MetricsRepository {
	return &metricsRepository{pool: pool}
}

const metricsColumns = `id, team_id, period_start, period_type, sent, delivered, bounced, failed, opened, clicked, complained`

const insertMetrics = `
	INSERT INTO email_metrics (team_id, period_start, period_type, sent, delivered, bounced, failed, opened, clicked, complained)
`

const addMetrics = `
	ON CONFLICT (team_id, period_start, period_type) DO UPDATE SET
		sent = COALESCE(email_metrics.sent, 0) + EXCLUDED.sent,
		delivered = COALESCE(email_metrics.delivered, 0) + EXCLUDED.delivered,
		bounced = COALESCE(email_metrics.bounced, 0) + EXCLUDED.bounced,
		failed = COALESCE(email_metrics.failed, 0) + EXCLUDED.failed,
		opened = COALESCE(email_metrics.opened, 0) + EXCLUDED.opened,
		clicked = COALESCE(email_metrics.clicked, 0) + EXCLUDED.clicked,
		complained = COALESCE(email_metrics.complained, 0) + EXCLUDED.complained`

func (r *metricsRepository) Upsert(ctx context.Context, m *model.EmailMetrics) error {
	const query = insertMetrics + `VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)` + addMetrics + ` RETURNING id`
	return r.pool.QueryRow(ctx, query,
		m.TeamID, m.PeriodStart, m.PeriodType,
		m.Sent, m.Delivered, m.Bounced, m.Failed, m.Opened, m.Clicked, m.Complained,
	).Scan(&m.ID)
}

// Increment writes both UTC buckets in the same statement. Always take the
// hourly lock first, in the same order as reconciliation.
func (r *metricsRepository) Increment(ctx context.Context, delta model.EmailMetrics) error {
	const query = insertMetrics + `
		VALUES ($1, $2, 'hourly', $4, $5, $6, $7, $8, $9, $10),
		       ($1, $3, 'daily',  $4, $5, $6, $7, $8, $9, $10)` + addMetrics
	at := delta.PeriodStart.UTC()
	_, err := r.pool.Exec(ctx, query,
		delta.TeamID, at.Truncate(time.Hour), at.Truncate(24*time.Hour),
		delta.Sent, delta.Delivered, delta.Bounced, delta.Failed, delta.Opened, delta.Clicked, delta.Complained,
	)
	return err
}

// Existing real-time counts may include events the log does not have.
// Raise each counter to its observed minimum, skipping unchanged rows on retry.
const raiseMetrics = `
	ON CONFLICT (team_id, period_start, period_type) DO UPDATE SET
		sent = GREATEST(email_metrics.sent, EXCLUDED.sent),
		delivered = GREATEST(email_metrics.delivered, EXCLUDED.delivered),
		bounced = GREATEST(email_metrics.bounced, EXCLUDED.bounced),
		failed = GREATEST(email_metrics.failed, EXCLUDED.failed),
		opened = GREATEST(email_metrics.opened, EXCLUDED.opened),
		clicked = GREATEST(email_metrics.clicked, EXCLUDED.clicked),
		complained = GREATEST(email_metrics.complained, EXCLUDED.complained)
	WHERE EXCLUDED.sent > COALESCE(email_metrics.sent, -1)
	   OR EXCLUDED.delivered > COALESCE(email_metrics.delivered, -1)
	   OR EXCLUDED.bounced > COALESCE(email_metrics.bounced, -1)
	   OR EXCLUDED.failed > COALESCE(email_metrics.failed, -1)
	   OR EXCLUDED.opened > COALESCE(email_metrics.opened, -1)
	   OR EXCLUDED.clicked > COALESCE(email_metrics.clicked, -1)
	   OR EXCLUDED.complained > COALESCE(email_metrics.complained, -1)`

const countedEvents = `
		FROM email_events event
		JOIN emails mail ON mail.id = event.email_id
		WHERE event.created_at >= $1 AND event.created_at < $2
		  AND event.type IN ('sent', 'delivered', 'bounced', 'failed', 'opened', 'clicked', 'complained')
`

// CountMetricEvents previews the source records for an operator-selected hour.
// A team may already have up-to-date metrics or counters ahead of the log.
func CountMetricEvents(ctx context.Context, pool *pgxpool.Pool, at time.Time) (events, teams int64, err error) {
	hour := at.UTC().Truncate(time.Hour)
	err = pool.QueryRow(ctx, "SELECT COUNT(*), COUNT(DISTINCT mail.team_id)"+countedEvents,
		hour, hour.Add(time.Hour)).Scan(&events, &teams)
	return events, teams, err
}

// ReconcileHour repairs one UTC hour and the corresponding day. Derive the
// daily floor from all recorded hours, not a maximum or a repeated increment.
func (r *metricsRepository) ReconcileHour(ctx context.Context, at time.Time) error {
	const hourly = insertMetrics + `
		SELECT mail.team_id, $1::timestamptz, 'hourly',
			COUNT(*) FILTER (WHERE event.type = 'sent'),
			COUNT(*) FILTER (WHERE event.type = 'delivered'),
			COUNT(*) FILTER (WHERE event.type = 'bounced'),
			COUNT(*) FILTER (WHERE event.type = 'failed'),
			COUNT(*) FILTER (WHERE event.type = 'opened'),
			COUNT(*) FILTER (WHERE event.type = 'clicked'),
			COUNT(*) FILTER (WHERE event.type = 'complained')` + countedEvents + `
		GROUP BY mail.team_id
		ORDER BY mail.team_id` + raiseMetrics

	const daily = insertMetrics + `
		SELECT m.team_id, $1::timestamptz, 'daily',
			COALESCE(SUM(m.sent), 0),
			COALESCE(SUM(m.delivered), 0),
			COALESCE(SUM(m.bounced), 0),
			COALESCE(SUM(m.failed), 0),
			COALESCE(SUM(m.opened), 0),
			COALESCE(SUM(m.clicked), 0),
			COALESCE(SUM(m.complained), 0)
		FROM email_metrics m
		WHERE m.period_type = 'hourly' AND m.period_start >= $1 AND m.period_start < $2
		  AND m.team_id IN (
			SELECT team_id FROM email_metrics WHERE period_type = 'hourly' AND period_start = $3
		  )
		GROUP BY m.team_id
		ORDER BY m.team_id` + raiseMetrics

	hour := at.UTC().Truncate(time.Hour)
	day := hour.Truncate(24 * time.Hour)
	// SendBatch uses one implicit transaction. The second statement sees the
	// first one's changes. Close surfaces errors from either statement.
	var batch pgx.Batch
	batch.Queue(hourly, hour, hour.Add(time.Hour))
	batch.Queue(daily, day, day.Add(24*time.Hour), hour)
	return r.pool.SendBatch(ctx, &batch).Close()
}

func (r *metricsRepository) ListByTeam(ctx context.Context, teamID uuid.UUID, periodType string, from, to time.Time) ([]model.EmailMetrics, error) {
	const query = `
		SELECT ` + metricsColumns + ` FROM email_metrics
		WHERE team_id = $1 AND period_type = $2 AND period_start >= $3 AND period_start < $4
		ORDER BY period_start ASC`

	rows, err := r.pool.Query(ctx, query, teamID, periodType, from, to)
	if err != nil {
		return nil, fmt.Errorf("list metrics: %w", err)
	}
	return collectMetrics(rows)
}

func collectMetrics(rows pgx.Rows) ([]model.EmailMetrics, error) {
	// CollectRows closes the cursor and stores a value copy for each bucket.
	// Build the scan destinations once, only if the result has rows.
	var m *model.EmailMetrics
	var dest []any
	metrics, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.EmailMetrics, error) {
		if m == nil {
			m = &model.EmailMetrics{}
			dest = []any{
				&m.ID, &m.TeamID, &m.PeriodStart, &m.PeriodType,
				&m.Sent, &m.Delivered, &m.Bounced, &m.Failed, &m.Opened, &m.Clicked, &m.Complained,
			}
		}
		err := row.Scan(dest...)
		return *m, err
	})
	if err != nil {
		return nil, fmt.Errorf("collect metrics: %w", err)
	}

	return metrics, nil
}

func (r *metricsRepository) AggregateTotals(ctx context.Context, teamID uuid.UUID, periodType string, from, to time.Time) (*model.EmailMetrics, error) {
	query := `
		SELECT
			COALESCE(SUM(sent), 0),
			COALESCE(SUM(delivered), 0),
			COALESCE(SUM(bounced), 0),
			COALESCE(SUM(failed), 0),
			COALESCE(SUM(opened), 0),
			COALESCE(SUM(clicked), 0),
			COALESCE(SUM(complained), 0)
		FROM email_metrics
		WHERE team_id = $1 AND period_type = $2 AND period_start >= $3 AND period_start < $4`

	var m model.EmailMetrics
	m.TeamID = teamID
	m.PeriodType = periodType

	err := r.pool.QueryRow(ctx, query, teamID, periodType, from, to).Scan(
		&m.Sent, &m.Delivered, &m.Bounced, &m.Failed, &m.Opened, &m.Clicked, &m.Complained,
	)
	if err != nil {
		return nil, fmt.Errorf("aggregate metrics: %w", err)
	}

	return &m, nil
}
