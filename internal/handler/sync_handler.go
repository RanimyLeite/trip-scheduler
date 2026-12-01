package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/RanimyLeite/trip-scheduler/internal/dto"
	"github.com/RanimyLeite/trip-scheduler/internal/service"
)

type SyncHandler struct {
	syncService *service.SyncService
}

func NewSyncHandler(syncService *service.SyncService) *SyncHandler {
	return &SyncHandler{
		syncService: syncService,
	}
}

func (h *SyncHandler) SyncTrips(
	w http.ResponseWriter,
	r *http.Request,
) {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)

	var request dto.SyncTripsRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		http.Error(
			w,
			"invalid request body: "+err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	// Impede que o corpo contenha um segundo JSON após o primeiro.
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		http.Error(
			w,
			"request must contain only one JSON object",
			http.StatusBadRequest,
		)
		return
	}

	if len(request.Trips) == 0 {
		http.Error(
			w,
			"trips must contain at least one item",
			http.StatusBadRequest,
		)
		return
	}

	if len(request.Trips) > 500 {
		http.Error(
			w,
			"maximum batch size is 500 trips",
			http.StatusBadRequest,
		)
		return
	}

	response := h.syncService.SyncTrips(r.Context(), request)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(response)
}
