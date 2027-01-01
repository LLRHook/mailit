package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mailit-dev/mailit/internal/dto"
	"github.com/mailit-dev/mailit/internal/testutil"
	mockpkg "github.com/mailit-dev/mailit/internal/testutil/mock"
)

func TestMetricsCalendarDay(t *testing.T) {
	svc := new(mockpkg.MockMetricsService)
	h := NewMetricsHandler(svc)
	day := time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)
	svc.On("Day", mock.Anything, testutil.TestTeamID, day).Return(&dto.MetricsResponse{Period: "day", From: day}, nil).Once()
	svc.On("Get", mock.Anything, testutil.TestTeamID, "7d").Return(&dto.MetricsResponse{Period: "7d"}, nil).Once()
	for _, tc := range []struct {
		query  string
		status int
	}{
		{"?day=2024-02-29", 200}, {"", 200}, {"?day=2025-02-29", 400}, {"?day=", 400},
		{"?day=2026-1-01", 400}, {"?day=2024-02-29&period=30d", 400}, {"?day=2024-02-29&day=2024-02-28", 400},
	} {
		req := httptest.NewRequest(http.MethodGet, "/metrics"+tc.query, nil)
		req = testutil.AuthenticatedRequest(req, testutil.TestTeamID, testutil.TestUserID)
		w := httptest.NewRecorder()
		h.Get(w, req)
		require.Equal(t, tc.status, w.Code, tc.query)
	}
	svc.AssertExpectations(t)
}
