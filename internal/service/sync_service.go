package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/RanimyLeite/trip-scheduler/internal/dto"
	"github.com/RanimyLeite/trip-scheduler/internal/repository"
)

type SyncService struct {
	tripRepository *repository.TripRepository
	minimumRest    time.Duration
}

func NewSyncService(
	tripRepository *repository.TripRepository,
	minimumRest time.Duration,
) *SyncService {
	return &SyncService{
		tripRepository: tripRepository,
		minimumRest:    minimumRest,
	}
}

func (s *SyncService) SyncTrips(
	ctx context.Context,
	request dto.SyncTripsRequest,
) dto.SyncTripsResponse {
	response := dto.SyncTripsResponse{
		Total:   len(request.Trips),
		Results: make([]dto.SyncTripResult, 0, len(request.Trips)),
	}

	for _, item := range request.Trips {
		result := s.processTrip(ctx, item)

		response.Results = append(response.Results, result)

		switch result.Status {
		case "created":
			response.Created++
			response.Processed++
		case "updated":
			response.Updated++
			response.Processed++
		case "ignored":
			response.Ignored++
			response.Processed++
		case "failed":
			response.Failed++
		}
	}

	return response
}

func (s *SyncService) processTrip(
	ctx context.Context,
	item dto.SyncTripRequest,
) dto.SyncTripResult {
	result := dto.SyncTripResult{
		ExternalID: strings.TrimSpace(item.ExternalID),
	}

	if err := validateTrip(item); err != nil {
		result.Status = "failed"
		result.Message = err.Error()
		return result
	}

	item.ExternalID = strings.TrimSpace(item.ExternalID)
	item.GarageCode = strings.TrimSpace(item.GarageCode)
	item.LineCode = strings.TrimSpace(item.LineCode)
	item.OriginTerminalCode = strings.TrimSpace(item.OriginTerminalCode)
	item.DestinationTerminalCode = strings.TrimSpace(item.DestinationTerminalCode)
	item.Status = strings.TrimSpace(item.Status)

	references, err := s.tripRepository.GetReferences(
		ctx,
		item.GarageCode,
		item.OriginTerminalCode,
		item.DestinationTerminalCode,
	)
	if err != nil {
		result.Status = "failed"
		result.Message = err.Error()
		return result
	}

	departure, err := parseLocalTime(
		item.DepartureAt,
		references.OriginTimezone,
	)
	if err != nil {
		result.Status = "failed"
		result.Message = fmt.Sprintf("invalid departure_at: %v", err)
		return result
	}

	arrival, err := parseLocalTime(
		item.ExpectedArrivalAt,
		references.DestinationTimezone,
	)
	if err != nil {
		result.Status = "failed"
		result.Message = fmt.Sprintf("invalid expected_arrival_at: %v", err)
		return result
	}

	if !arrival.After(departure) {
		result.Status = "failed"
		result.Message = "expected arrival must be after departure"
		return result
	}

	updatedAt, err := time.Parse(time.RFC3339, item.UpdatedAt)
	if err != nil {
		result.Status = "failed"
		result.Message = "updated_at must use RFC3339 format"
		return result
	}

	trip := repository.TripToPersist{
		ExternalID:              item.ExternalID,
		GarageID:                references.GarageID,
		LineCode:                item.LineCode,
		OriginTerminalCode:      item.OriginTerminalCode,
		DestinationTerminalCode: item.DestinationTerminalCode,
		DepartureAt:             departure.UTC(),
		ExpectedArrivalAt:       arrival.UTC(),
		Status:                  item.Status,
		UpdatedAt:               updatedAt.UTC(),
	}

	status, err := s.tripRepository.Upsert(ctx, trip, s.minimumRest)
	if err != nil {
		result.Status = "failed"
		result.Message = err.Error()
		return result
	}

	result.Status = status
	return result
}

func validateTrip(item dto.SyncTripRequest) error {
	requiredFields := map[string]string{
		"external_id":               item.ExternalID,
		"garage_code":               item.GarageCode,
		"line_code":                 item.LineCode,
		"origin_terminal_code":      item.OriginTerminalCode,
		"destination_terminal_code": item.DestinationTerminalCode,
		"departure_at":              item.DepartureAt,
		"expected_arrival_at":       item.ExpectedArrivalAt,
		"status":                    item.Status,
		"updated_at":                item.UpdatedAt,
	}

	for field, value := range requiredFields {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%s is required", field)
		}
	}

	if len(item.ExternalID) > 12 {
		return fmt.Errorf("external_id must have at most 12 characters")
	}

	if len(item.GarageCode) > 6 {
		return fmt.Errorf("garage_code must have at most 6 characters")
	}

	if len(item.LineCode) > 6 {
		return fmt.Errorf("line_code must have at most 6 characters")
	}

	if len(item.OriginTerminalCode) != 3 {
		return fmt.Errorf("origin_terminal_code must have 3 characters")
	}

	if len(item.DestinationTerminalCode) != 3 {
		return fmt.Errorf("destination_terminal_code must have 3 characters")
	}

	if item.OriginTerminalCode == item.DestinationTerminalCode {
		return fmt.Errorf("origin and destination terminals must be different")
	}

	if item.Status != "scheduled" && item.Status != "cancelled" {
		return fmt.Errorf("status must be scheduled or cancelled")
	}

	return nil
}

func parseLocalTime(value, timezone string) (time.Time, error) {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid timezone %q: %w", timezone, err)
	}

	parsed, err := time.ParseInLocation(
		"2006-01-02T15:04:05",
		value,
		location,
	)
	if err != nil {
		return time.Time{}, fmt.Errorf(
			"expected format YYYY-MM-DDTHH:MM:SS: %w",
			err,
		)
	}

	return parsed, nil
}
