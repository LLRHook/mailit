package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

// MetricsIncrementFunc is called to increment a metrics counter in real-time.
type MetricsIncrementFunc func(ctx context.Context, teamID uuid.UUID, eventType string)

type metricsReconciler interface {
	ReconcileHour(context.Context, time.Time) error
}

// MetricsAggregateHandler processes the periodic metrics:aggregate task.
type MetricsAggregateHandler struct {
	repo metricsReconciler
}

func NewMetricsAggregateHandler(repo metricsReconciler) *MetricsAggregateHandler {
	return &MetricsAggregateHandler{repo: repo}
}

func previousHour(now time.Time) time.Time {
	return now.UTC().Truncate(time.Hour).Add(-time.Hour)
}

func (h *MetricsAggregateHandler) ProcessTask(ctx context.Context, task *asynq.Task) error {
	// Older queued tasks carry no timestamp. New tasks keep their target
	// across retries and queue delays, even when the UTC date changes.
	start := previousHour(time.Now())
	if task != nil && len(task.Payload()) > 0 {
		var payload metricsAggregatePayload
		if err := json.Unmarshal(task.Payload(), &payload); err != nil || payload.HourStart.IsZero() {
			return fmt.Errorf("invalid metrics hour: %w", asynq.SkipRetry)
		}
		start = payload.HourStart.UTC().Truncate(time.Hour)
	}
	if err := h.repo.ReconcileHour(ctx, start); err != nil {
		return fmt.Errorf("reconciling metrics for %s: %w", start.Format(time.RFC3339), err)
	}
	return nil
}
