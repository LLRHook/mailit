package main

import (
	"context"
	"errors"
	"fmt"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mailit-dev/mailit/internal/config"
	"github.com/mailit-dev/mailit/internal/repository/postgres"
)

const hourLayout = "2006-01-02T15:00Z"

func closedHour(raw string, now time.Time) (time.Time, error) {
	hour, err := time.Parse(hourLayout, raw)
	if err != nil || hour.Year() < 1 || hour.Format(hourLayout) != raw || !hour.Before(now.UTC().Truncate(time.Hour)) {
		return time.Time{}, errors.New("specify a completed UTC hour with --hour YYYY-MM-DDTHH:00Z")
	}
	return hour, nil
}

// runReconcile is a one-shot operation. It does not start the worker, send mail,
// run migrations or load an account. Preview reads the event log only.
func runReconcile(path, raw string, apply bool) error {
	at, err := closedHour(raw, time.Now())
	if err != nil {
		return err
	}
	cfg, err := config.Load(path)
	if err != nil {
		return fmt.Errorf("loading metrics configuration: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, cfg.Database.DSN())
	if err != nil {
		return errors.New("invalid database configuration")
	}
	defer pool.Close()
	if !apply {
		events, teams, err := postgres.CountMetricEvents(ctx, pool, at)
		if err != nil {
			return fmt.Errorf("reading events: %w", err)
		}
		fmt.Printf("%s · Counted events %d · Teams in log %d. No writes. Use --apply to reconcile all teams for this hour.\n", raw, events, teams)
		return nil
	}
	if err := postgres.NewMetricsRepository(pool).ReconcileHour(ctx, at); err != nil {
		return fmt.Errorf("reconciling %s: %w", raw, err)
	}
	fmt.Printf("Reconciled %s and the daily totals for teams with an hourly record.\n", raw)
	return nil
}
