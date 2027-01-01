package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestClosedHour(t *testing.T) {
	now := time.Date(2027, 1, 1, 2, 20, 0, 0, time.FixedZone("east", 2*3600))
	got, err := closedHour("2026-12-31T23:00Z", now)
	require.NoError(t, err)
	require.Equal(t, time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC), got)
	for _, raw := range []string{"", "2027-01-01T00:00Z", "2027-01-01T01:00Z", "2026-12-31T23:15Z", "2026-12-31T23:00+03:00", "2026-12-31T3:00Z", "2026-02-29T15:00Z"} {
		_, err := closedHour(raw, now)
		require.Error(t, err, raw)
	}
}
