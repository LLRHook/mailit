package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/mailit-dev/mailit/internal/dto"
	"github.com/mailit-dev/mailit/internal/model"
	"github.com/mailit-dev/mailit/internal/repository/postgres"
)

// MetricsService defines operations for querying email metrics.
type MetricsService interface {
	Day(ctx context.Context, teamID uuid.UUID, day time.Time) (*dto.MetricsResponse, error)
	Get(ctx context.Context, teamID uuid.UUID, period string) (*dto.MetricsResponse, error)
	IncrementCounter(ctx context.Context, teamID uuid.UUID, eventType string) error
}

type metricsService struct {
	metricsRepo postgres.MetricsRepository
}

// NewMetricsService creates a new MetricsService.
func NewMetricsService(metricsRepo postgres.MetricsRepository) MetricsService {
	return &metricsService{
		metricsRepo: metricsRepo,
	}
}

func (s *metricsService) Get(ctx context.Context, teamID uuid.UUID, period string) (*dto.MetricsResponse, error) {
	now := time.Now().UTC()
	var from time.Time
	var periodType string
	var dateFormat string

	switch period {
	case "24h":
		from = now.Add(-24 * time.Hour).Truncate(time.Hour)
		periodType = model.PeriodTypeHourly
		dateFormat = "15:04"
	case "30d":
		from = now.AddDate(0, 0, -30).Truncate(24 * time.Hour)
		periodType = model.PeriodTypeDaily
		dateFormat = "Jan 2"
	default: // "7d"
		period = "7d"
		from = now.AddDate(0, 0, -7).Truncate(24 * time.Hour)
		periodType = model.PeriodTypeDaily
		dateFormat = "Jan 2"
	}

	return s.window(ctx, teamID, period, periodType, dateFormat, from, now)
}

// Day reads a calendar date, including midnight and excluding the next midnight.
func (s *metricsService) Day(ctx context.Context, teamID uuid.UUID, day time.Time) (*dto.MetricsResponse, error) {
	from := day.UTC().Truncate(24 * time.Hour)
	return s.window(ctx, teamID, "day", model.PeriodTypeHourly, "15:04", from, from.Add(24*time.Hour))
}

func (s *metricsService) window(ctx context.Context, teamID uuid.UUID, period, periodType, dateFormat string, from, to time.Time) (*dto.MetricsResponse, error) {
	timeSeries, err := s.metricsRepo.ListByTeam(ctx, teamID, periodType, from, to)
	if err != nil {
		return nil, fmt.Errorf("listing metrics: %w", err)
	}

	resp := &dto.MetricsResponse{
		Period: period,
		From:   from,
		To:     to,
		Data:   make([]dto.MetricsDataPoint, len(timeSeries)),
	}

	// ListByTeam returns the full window. Sum those same buckets so a concurrent
	// update can't leave the dashboard totals out of sync with the chart.
	totals := &resp.Totals
	for i := range timeSeries {
		m := &timeSeries[i]
		resp.Data[i] = dto.MetricsDataPoint{
			PeriodStart: m.PeriodStart.UTC(),
			Date:        m.PeriodStart.UTC().Format(dateFormat),
			Sent:        m.Sent,
			Delivered:   m.Delivered,
			Bounced:     m.Bounced,
			Failed:      m.Failed,
			Opened:      m.Opened,
			Clicked:     m.Clicked,
			Complained:  m.Complained,
		}
		totals.Sent += int64(m.Sent)
		totals.Delivered += int64(m.Delivered)
		totals.Bounced += int64(m.Bounced)
		totals.Failed += int64(m.Failed)
		totals.Opened += int64(m.Opened)
		totals.Clicked += int64(m.Clicked)
		totals.Complained += int64(m.Complained)
	}

	if totals.Sent > 0 {
		totals.DeliveryRate = float64(totals.Delivered) / float64(totals.Sent) * 100
		totals.OpenRate = float64(totals.Opened) / float64(totals.Sent) * 100
		totals.BounceRate = float64(totals.Bounced) / float64(totals.Sent) * 100
	}

	return resp, nil
}

func (s *metricsService) IncrementCounter(ctx context.Context, teamID uuid.UUID, eventType string) error {
	delta := model.EmailMetrics{TeamID: teamID, PeriodStart: time.Now().UTC()}
	switch eventType {
	case model.EventSent:
		delta.Sent = 1
	case model.EventDelivered:
		delta.Delivered = 1
	case model.EventBounced:
		delta.Bounced = 1
	case model.EventFailed:
		delta.Failed = 1
	case model.EventOpened:
		delta.Opened = 1
	case model.EventClicked:
		delta.Clicked = 1
	case model.EventComplained:
		delta.Complained = 1
	default:
		return nil
	}

	if err := s.metricsRepo.Increment(ctx, delta); err != nil {
		return fmt.Errorf("incrementing metrics for %s: %w", eventType, err)
	}
	return nil
}
