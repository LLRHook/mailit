package dto

import "time"

// MetricsDataPoint represents a single point in the time-series.
type MetricsDataPoint struct {
	PeriodStart time.Time `json:"period_start"`
	Date        string    `json:"date"`
	Sent        int       `json:"sent"`
	Delivered   int       `json:"delivered"`
	Bounced     int       `json:"bounced"`
	Failed      int       `json:"failed"`
	Opened      int       `json:"opened"`
	Clicked     int       `json:"clicked"`
	Complained  int       `json:"complained"`
}

// MetricsTotals uses 64-bit sums because multiple PostgreSQL INT buckets can
// exceed a single bucket's range, even on a 32-bit host.
type MetricsTotals struct {
	Sent         int64   `json:"sent"`
	Delivered    int64   `json:"delivered"`
	Bounced      int64   `json:"bounced"`
	Failed       int64   `json:"failed"`
	Opened       int64   `json:"opened"`
	Clicked      int64   `json:"clicked"`
	Complained   int64   `json:"complained"`
	DeliveryRate float64 `json:"delivery_rate"`
	OpenRate     float64 `json:"open_rate"`
	BounceRate   float64 `json:"bounce_rate"`
}

// MetricsResponse is the response for GET /metrics.
type MetricsResponse struct {
	Period string             `json:"period"`
	From   time.Time          `json:"from"`
	To     time.Time          `json:"to"`
	Totals MetricsTotals      `json:"totals"`
	Data   []MetricsDataPoint `json:"data"`
}
