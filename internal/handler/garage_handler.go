package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/RanimyLeite/trip-scheduler/internal/repository"
	"github.com/RanimyLeite/trip-scheduler/internal/service"
)

type GarageHandler struct {
	dailyScheduleService *service.DailyScheduleService
}

func NewGarageHandler(
	dailyScheduleService *service.DailyScheduleService,
) *GarageHandler {
	return &GarageHandler{
		dailyScheduleService: dailyScheduleService,
	}
}

func (h *GarageHandler) GetDailySchedule(
	w http.ResponseWriter,
	r *http.Request,
) {
	garageCode := strings.TrimSpace(
		chi.URLParam(r, "code"),
	)

	date := strings.TrimSpace(
		r.URL.Query().Get("date"),
	)

	if garageCode == "" {
		writeError(
			w,
			http.StatusBadRequest,
			"garage code is required",
		)
		return
	}

	if date == "" {
		writeError(
			w,
			http.StatusBadRequest,
			"date is required",
		)
		return
	}

	response, err := h.dailyScheduleService.GetDailySchedule(
		r.Context(),
		garageCode,
		date,
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrGarageNotFound):
			writeError(
				w,
				http.StatusNotFound,
				"garage not found",
			)

		case errors.Is(err, service.ErrInvalidScheduleDate):
			writeError(
				w,
				http.StatusBadRequest,
				"invalid date: expected YYYY-MM-DD",
			)

		default:
			writeError(
				w,
				http.StatusInternalServerError,
				"internal server error",
			)
		}

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(response)
}
