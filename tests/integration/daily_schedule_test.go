package integration

import (
	"context"
	"testing"
	"time"

	"github.com/RanimyLeite/trip-scheduler/internal/repository"
)

func TestDailySchedule_TripAppearsOnlyOnDepartureDate(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	ctx := context.Background()

	// 10/12 às 23h30 em Fortaleza (UTC-3).
	departure := time.Date(
		2026, 12, 11, 2, 30, 0, 0, time.UTC,
	)

	// 11/12 às 03h30 em Brasília (UTC-3).
	arrival := time.Date(
		2026, 12, 11, 6, 30, 0, 0, time.UTC,
	)

	tripID := createTestTripWithTerminals(
		t,
		db,
		"TRIP00000041",
		"FOR",
		"BSB",
		departure,
		arrival,
		"scheduled",
	)

	repo := repository.NewDailyScheduleRepository(db)

	var garageID int64

	err := db.QueryRow(ctx, `
		SELECT id FROM garages WHERE code = 'GAR001'
	`).Scan(&garageID)
	if err != nil {
		t.Fatalf("find garage: %v", err)
	}

	trips, err := repo.ListTrips(ctx, garageID, "2026-12-10")
	if err != nil {
		t.Fatalf("list trips on departure date: %v", err)
	}

	if len(trips) != 1 {
		t.Fatalf("expected one trip on departure date, got %d", len(trips))
	}

	if trips[0].ID != tripID {
		t.Fatalf("unexpected trip id: %d", trips[0].ID)
	}

	trips, err = repo.ListTrips(ctx, garageID, "2026-12-11")
	if err != nil {
		t.Fatalf("list trips on arrival date: %v", err)
	}

	if len(trips) != 0 {
		t.Fatalf("expected no trips on arrival date, got %d", len(trips))
	}
}
