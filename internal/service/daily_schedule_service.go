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

var ErrInvalidScheduleDate = errors.New("invalid schedule date")

type DailyScheduleService struct {
	repository *repository.DailyScheduleRepository
}

func NewDailyScheduleService(
	repository *repository.DailyScheduleRepository,
) *DailyScheduleService {
	return &DailyScheduleService{
		repository: repository,
	}
}

func (s *DailyScheduleService) GetDailySchedule(
	ctx context.Context,
	garageCode string,
	date string,
) (*dto.DailyScheduleResponse, error) {

	garageCode = strings.TrimSpace(garageCode)
	date = strings.TrimSpace(date)

	if garageCode == "" {
		return nil, fmt.Errorf(
			"%w: garage code is required",
			ErrInvalidScheduleDate,
		)
	}

	parsedDate, err := time.Parse("2006-01-02", date)
	if err != nil || parsedDate.Format("2006-01-02") != date {
		return nil, fmt.Errorf(
			"%w: date must use YYYY-MM-DD",
			ErrInvalidScheduleDate,
		)
	}

	garage, err := s.repository.GetGarage(ctx, garageCode)
	if err != nil {
		return nil, err
	}

	trips, err := s.repository.ListTrips(
		ctx,
		garage.ID,
		date,
	)
	if err != nil {
		return nil, err
	}

	response := &dto.DailyScheduleResponse{
		GarageCode: garage.Code,
		GarageName: garage.Name,
		Date:       date,
		Trips:      make([]dto.DailyScheduleTrip, 0, len(trips)),
	}

	for _, trip := range trips {
		originLocation, err := time.LoadLocation(trip.OriginTimezone)
		if err != nil {
			return nil, fmt.Errorf(
				"load origin timezone %s: %w",
				trip.OriginTimezone,
				err,
			)
		}

		destinationLocation, err := time.LoadLocation(
			trip.DestinationTimezone,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"load destination timezone %s: %w",
				trip.DestinationTimezone,
				err,
			)
		}

		localDeparture := trip.DepartureAt.
			In(originLocation).
			Format(time.RFC3339)

		localArrival := trip.ExpectedArrivalAt.
			In(destinationLocation).
			Format(time.RFC3339)

		scheduleTrip := dto.DailyScheduleTrip{
			ID:         trip.ID,
			ExternalID: trip.ExternalID,
			LineCode:   trip.LineCode,

			Origin: dto.TerminalSchedule{
				Code:     trip.OriginCode,
				City:     trip.OriginCity,
				Timezone: trip.OriginTimezone,
			},

			Destination: dto.TerminalSchedule{
				Code:     trip.DestinationCode,
				City:     trip.DestinationCity,
				Timezone: trip.DestinationTimezone,
			},

			DepartureAt:       localDeparture,
			ExpectedArrivalAt: localArrival,
			Status:            trip.Status,
		}

		if trip.HasAllocation {
			scheduleTrip.Allocation = &dto.TripAllocation{
				DriverRegistration: trip.DriverRegistration,
				DriverName:         trip.DriverName,
				VehiclePrefix:      trip.VehiclePrefix,
			}
		}

		response.Trips = append(
			response.Trips,
			scheduleTrip,
		)
	}

	return response, nil
}
