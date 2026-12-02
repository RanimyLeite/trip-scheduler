package handler

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/RanimyLeite/trip-scheduler/internal/repository"
	"github.com/RanimyLeite/trip-scheduler/internal/service"
)

type GarageHandler struct {
	dailyScheduleService *service.DailyScheduleService
	exportService        *service.ExportService
}

func NewGarageHandler(
	dailyScheduleService *service.DailyScheduleService,
	exportService *service.ExportService,
) *GarageHandler {
	return &GarageHandler{
		dailyScheduleService: dailyScheduleService,
		exportService:        exportService,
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

func (h *GarageHandler) ExportSchedule(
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

	content, filename, err := h.exportService.Export(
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

		case errors.Is(err, service.ErrInvalidExportRequest):
			writeError(
				w,
				http.StatusBadRequest,
				"invalid export request",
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

	disposition := mime.FormatMediaType(
		"attachment",
		map[string]string{
			"filename": filename,
		},
	)
	if disposition == "" {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not prepare file download",
		)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=us-ascii")
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Length", strconv.Itoa(len(content)))

	w.WriteHeader(http.StatusOK)

	_, _ = w.Write(content)
}
