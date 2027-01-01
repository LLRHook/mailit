package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
)

type recordingReconciler struct {
	hours []time.Time
	err   error
}

func (r *recordingReconciler) ReconcileHour(_ context.Context, hour time.Time) error {
	r.hours = append(r.hours, hour)
	return r.err
}

func TestMetricsRetryKeepsOriginalHour(t *testing.T) {
	ctx := t.Context()
	r := &recordingReconciler{err: errors.New("fixture unavailable")}
	h := NewMetricsAggregateHandler(r)
	task := asynq.NewTask(TaskMetricsAggregate, []byte(`{"hour_start":"2027-01-01T01:00:00+02:00"}`))
	require.ErrorIs(t, h.ProcessTask(ctx, task), r.err)
	r.err = nil
	require.NoError(t, h.ProcessTask(ctx, task))
	expected := time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC)
	require.Equal(t, []time.Time{expected, expected}, r.hours)
	for _, bad := range []string{"{}", "garbage", "null"} {
		require.ErrorIs(t, h.ProcessTask(ctx, asynq.NewTask(TaskMetricsAggregate, []byte(bad))), asynq.SkipRetry)
	}
	require.Len(t, r.hours, 2)
}

func TestMetricsTargetLastCompleteHour(t *testing.T) {
	before := previousHour(time.Now())
	task, err := NewMetricsAggregateTask()
	require.NoError(t, err)
	require.Equal(t, TaskMetricsAggregate, task.Type())
	require.NotEmpty(t, task.Payload())
	repo := &recordingReconciler{}
	h := NewMetricsAggregateHandler(repo)
	for _, job := range []*asynq.Task{task, asynq.NewTask(TaskMetricsAggregate, nil)} {
		require.NoError(t, h.ProcessTask(t.Context(), job))
	}
	require.Len(t, repo.hours, 2)
	for _, hour := range repo.hours {
		require.Equal(t, time.UTC, hour.Location())
		require.Equal(t, hour.Truncate(time.Hour), hour)
		require.False(t, hour.Before(before) || hour.After(previousHour(time.Now())))
	}
}
