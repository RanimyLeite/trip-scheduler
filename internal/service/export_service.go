package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/RanimyLeite/trip-scheduler/internal/repository"
)

var ErrInvalidExportRequest = errors.New("invalid export request")

type ExportService struct {
	repository *repository.DailyScheduleRepository
	exporter   *TXTExporter
}

func NewExportService(
	repository *repository.DailyScheduleRepository,
	exporter *TXTExporter,
) *ExportService {
	return &ExportService{
		repository: repository,
		exporter:   exporter,
	}
}

func (s *ExportService) Export(
	ctx context.Context,
	garageCode string,
	date string,
) ([]byte, string, error) {

	garageCode = strings.TrimSpace(garageCode)
	date = strings.TrimSpace(date)

	if garageCode == "" {
		return nil, "", fmt.Errorf(
			"%w: garage code is required",
			ErrInvalidExportRequest,
		)
	}

	parsedDate, err := time.Parse("2006-01-02", date)
	if err != nil || parsedDate.Format("2006-01-02") != date {
		return nil, "", fmt.Errorf(
			"%w: date must use YYYY-MM-DD",
			ErrInvalidExportRequest,
		)
	}

	garage, err := s.repository.GetGarage(ctx, garageCode)
	if err != nil {
		return nil, "", err
	}

	trips, err := s.repository.ListTrips(
		ctx,
		garage.ID,
		date,
	)
	if err != nil {
		return nil, "", fmt.Errorf("list trips for export: %w", err)
	}

	content, _, err := s.exporter.Export(
		garage.Code,
		date,
		trips,
		time.Now().UTC(),
	)
	if err != nil {
		return nil, "", fmt.Errorf("generate TXT file: %w", err)
	}

	filename := fmt.Sprintf(
		"%s_%s.txt",
		garage.Code,
		parsedDate.Format("20060102"),
	)

	return content, filename, nil
}
