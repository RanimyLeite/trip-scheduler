package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/RanimyLeite/trip-scheduler/internal/repository"
)

func TestCancellation_RemovesAllocationAndPreservesTrip(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	ctx := context.Background()

	tripID := createTestTrip(
		t,
		db,
		"TRIP00000021",
		time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 13, 0, 0, 0, time.UTC),
		"scheduled",
	)

	allocationRepo := repository.NewAllocationRepository(db)

	_, err := allocationRepo.Allocate(
		ctx,
		tripID,
		"12345678",
		"BUS001",
		8*time.Hour,
	)
	if err != nil {
		t.Fatalf("allocate trip: %v", err)
	}

	cancellationRepo := repository.NewCancellationRepository(db)

	result, err := cancellationRepo.Cancel(ctx, tripID)
	if err != nil {
		t.Fatalf("cancel trip: %v", err)
	}

	if result.Status != "cancelled" {
		t.Fatalf("expected cancelled, got %s", result.Status)
	}

	var tripCount int

	err = db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM trips
		WHERE id = $1
	`, tripID).Scan(&tripCount)
	if err != nil {
		t.Fatalf("query trip: %v", err)
	}

	if tripCount != 1 {
		t.Fatalf("expected trip to remain in history, got %d", tripCount)
	}

	var status string

	err = db.QueryRow(ctx, `
		SELECT status
		FROM trips
		WHERE id = $1
	`, tripID).Scan(&status)
	if err != nil {
		t.Fatalf("query trip status: %v", err)
	}

	if status != "cancelled" {
		t.Fatalf("expected cancelled status, got %s", status)
	}

	var allocationCount int

	err = db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM allocations
		WHERE trip_id = $1
	`, tripID).Scan(&allocationCount)
	if err != nil {
		t.Fatalf("query allocation: %v", err)
	}

	if allocationCount != 0 {
		t.Fatalf("expected allocation to be removed, got %d", allocationCount)
	}
}

func TestCancellation_TripNotFound(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	repo := repository.NewCancellationRepository(db)

	_, err := repo.Cancel(context.Background(), 999999)

	if !errors.Is(err, repository.ErrCancellationTripNotFound) {
		t.Fatalf("expected trip not found, got %v", err)
	}
}

func TestCancellation_IsIdempotent(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	ctx := context.Background()

	tripID := createTestTrip(
		t,
		db,
		"TRIP00000022",
		time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 13, 0, 0, 0, time.UTC),
		"scheduled",
	)

	repo := repository.NewCancellationRepository(db)

	first, err := repo.Cancel(ctx, tripID)
	if err != nil {
		t.Fatalf("first cancellation: %v", err)
	}

	if first.AlreadyCanceled {
		t.Fatal("first cancellation should not be marked as already canceled")
	}

	second, err := repo.Cancel(ctx, tripID)
	if err != nil {
		t.Fatalf("second cancellation: %v", err)
	}

	if !second.AlreadyCanceled {
		t.Fatal("second cancellation should be marked as already canceled")
	}
}
