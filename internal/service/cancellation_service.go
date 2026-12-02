package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/RanimyLeite/trip-scheduler/internal/dto"
	"github.com/RanimyLeite/trip-scheduler/internal/repository"
)

var ErrInvalidCancellationRequest = errors.New("invalid cancellation request")

type CancellationService struct {
	cancellationRepository *repository.CancellationRepository
}

func NewCancellationService(
	cancellationRepository *repository.CancellationRepository,
) *CancellationService {
	return &CancellationService{
		cancellationRepository: cancellationRepository,
	}
}

func (s *CancellationService) Cancel(
	ctx context.Context,
	tripID int64,
) (*dto.CancelTripResponse, error) {

	if tripID <= 0 {
		return nil, fmt.Errorf(
			"%w: trip id must be positive",
			ErrInvalidCancellationRequest,
		)
	}

	result, err := s.cancellationRepository.Cancel(ctx, tripID)
	if err != nil {
		return nil, err
	}

	message := "Trip successfully canceled"

	if result.AlreadyCanceled {
		message = "Trip was already canceled"
	}

	return &dto.CancelTripResponse{
		TripID:          result.TripID,
		Status:          result.Status,
		Message:         message,
		AlreadyCanceled: result.AlreadyCanceled,
	}, nil
}
