package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/RanimyLeite/trip-scheduler/internal/dto"
	"github.com/RanimyLeite/trip-scheduler/internal/repository"
	"github.com/RanimyLeite/trip-scheduler/internal/service"
)

type TripHandler struct {
	allocationService *service.AllocationService
}

func NewTripHandler(
	allocationService *service.AllocationService,
) *TripHandler {
	return &TripHandler{
		allocationService: allocationService,
	}
}

func (h *TripHandler) Allocate(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Obtém o ID da viagem pela URL.
	tripID, err := strconv.ParseInt(
		chi.URLParam(r, "id"),
		10,
		64,
	)

	if err != nil || tripID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid trip id")
		return
	}

	// 2. Limita o tamanho do corpo.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	// 3. Decodifica o JSON.
	var request dto.AllocateTripRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid request body: "+err.Error(),
		)
		return
	}

	// Impede conteúdo adicional depois do objeto JSON.
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		writeError(
			w,
			http.StatusBadRequest,
			"request must contain only one JSON object",
		)
		return
	}

	// 4. Executa a regra de negócio.
	response, err := h.allocationService.Allocate(
		r.Context(),
		tripID,
		request,
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrTripNotFound):
			writeError(w, http.StatusNotFound, err.Error())

		case errors.Is(err, repository.ErrDriverNotFound):
			writeError(w, http.StatusNotFound, err.Error())

		case errors.Is(err, repository.ErrVehicleNotFound):
			writeError(w, http.StatusNotFound, err.Error())

		case errors.Is(err, repository.ErrTripNotScheduled):
			writeError(w, http.StatusConflict, err.Error())

		case errors.Is(err, repository.ErrDriverGarage):
			writeError(w, http.StatusUnprocessableEntity, err.Error())

		case errors.Is(err, repository.ErrVehicleGarage):
			writeError(w, http.StatusUnprocessableEntity, err.Error())

		case errors.Is(err, repository.ErrAllocationConflict):
			writeError(w, http.StatusConflict, err.Error())

		case errors.Is(err, service.ErrInvalidAllocationRequest):
			writeError(w, http.StatusBadRequest, err.Error())

		default:
			writeError(
				w,
				http.StatusInternalServerError,
				"internal server error",
			)
		}

		return
	}

	// 5. Retorna sucesso.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(response)
}
