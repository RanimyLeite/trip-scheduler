package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/RanimyLeite/trip-scheduler/internal/dto"
	"github.com/RanimyLeite/trip-scheduler/internal/repository"
)

var ErrInvalidAllocationRequest = errors.New(
	"invalid allocation request",
)

type AllocationService struct {
	allocationRepository *repository.AllocationRepository
	minimumRest          time.Duration
}

func NewAllocationService(
	allocationRepository *repository.AllocationRepository,
	minimumRest time.Duration,
) *AllocationService {
	return &AllocationService{
		allocationRepository: allocationRepository,
		minimumRest:          minimumRest,
	}
}

func (s *AllocationService) Allocate(
	ctx context.Context,
	tripID int64,
	request dto.AllocateTripRequest,
) (*dto.AllocateTripResponse, error) {
	request.DriverRegistration = strings.TrimSpace(
		request.DriverRegistration,
	)
	request.VehiclePrefix = strings.TrimSpace(
		request.VehiclePrefix,
	)

	if tripID <= 0 {
		return nil, fmt.Errorf("trip id must be greater than zero")
	}

	if err := validateAllocationRequest(request); err != nil {
		return nil, err
	}

	if s.minimumRest <= 0 {
		return nil, fmt.Errorf("minimum driver rest must be greater than zero")
	}

	allocation, err := s.allocationRepository.Allocate(
		ctx,
		tripID,
		request.DriverRegistration,
		request.VehiclePrefix,
		s.minimumRest,
	)
	if err != nil {
		return nil, err
	}

	return &dto.AllocateTripResponse{
		TripID:             allocation.TripID,
		DriverRegistration: allocation.DriverRegistration,
		VehiclePrefix:      allocation.VehiclePrefix,
		Status:             allocation.Status,
		Message:            "trip successfully allocated",
	}, nil
}

func validateAllocationRequest(request dto.AllocateTripRequest) error {
	if request.DriverRegistration == "" {
		return fmt.Errorf(
			"%w: driver_registration is required",
			ErrInvalidAllocationRequest,
		)
	}

	if len(request.DriverRegistration) > 8 {
		return fmt.Errorf(
			"%w: driver_registration must have at most 8 digits",
			ErrInvalidAllocationRequest,
		)
	}

	for _, char := range request.DriverRegistration {
		if char < '0' || char > '9' {
			return fmt.Errorf(
				"%w: driver_registration must contain only digits",
				ErrInvalidAllocationRequest,
			)
		}
	}

	if request.VehiclePrefix == "" {
		return fmt.Errorf(
			"%w: vehicle_prefix is required",
			ErrInvalidAllocationRequest,
		)
	}

	if len(request.VehiclePrefix) > 6 {
		return fmt.Errorf(
			"%w: vehicle_prefix must have at most 6 characters",
			ErrInvalidAllocationRequest,
		)
	}

	return nil
}
