package handler

import (
	"net/http"
	"time"

	"github.com/mailit-dev/mailit/internal/dto"
	"github.com/mailit-dev/mailit/internal/pkg"
	"github.com/mailit-dev/mailit/internal/server/middleware"
	"github.com/mailit-dev/mailit/internal/service"
)

type MetricsHandler struct {
	service service.MetricsService
}

func NewMetricsHandler(s service.MetricsService) *MetricsHandler {
	return &MetricsHandler{service: s}
}

// Get handles GET /metrics?period=7d|30d|24h or /metrics?day=YYYY-MM-DD (UTC).
func (h *MetricsHandler) Get(w http.ResponseWriter, r *http.Request) {
	auth := middleware.GetAuth(r.Context())
	if auth == nil {
		pkg.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	query := r.URL.Query()
	var resp *dto.MetricsResponse
	var err error
	if dates, ok := query["day"]; ok {
		day, parseErr := time.Parse(time.DateOnly, dates[0])
		if parseErr != nil || day.Year() == 0 || len(dates) != 1 || query.Has("period") {
			pkg.Error(w, http.StatusBadRequest, "use a single UTC day (YYYY-MM-DD) without period")
			return
		}
		resp, err = h.service.Day(r.Context(), auth.TeamID, day)
	} else {
		period := query.Get("period")
		if period == "" {
			period = "7d"
		}
		resp, err = h.service.Get(r.Context(), auth.TeamID, period)
	}
	if err != nil {
		pkg.HandleError(w, err)
		return
	}
	pkg.JSON(w, http.StatusOK, resp)
}
