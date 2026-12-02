package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RanimyLeite/trip-scheduler/internal/repository"
)

func TestAllocation_Success(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	repo := repository.NewAllocationRepository(db)
	ctx := context.Background()

	tripID := createTestTrip(
		t,
		db,
		"TRIP00000010",
		time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 13, 0, 0, 0, time.UTC),
		"scheduled",
	)

	allocation, err := repo.Allocate(
		ctx,
		tripID,
		"12345678",
		"BUS001",
		8*time.Hour,
	)
	if err != nil {
		t.Fatalf("allocate trip: %v", err)
	}

	if allocation.DriverRegistration != "12345678" || allocation.VehiclePrefix != "BUS001" {
		t.Fatalf("unexpected allocation: %+v", allocation)
	}
}

func TestAllocation_DriverRestConflict(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	repo := repository.NewAllocationRepository(db)
	ctx := context.Background()

	firstTrip := createTestTrip(
		t,
		db,
		"TRIP00000011",
		time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 13, 0, 0, 0, time.UTC),
		"scheduled",
	)

	secondTrip := createTestTrip(
		t,
		db,
		"TRIP00000012",
		time.Date(2026, 12, 10, 17, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 19, 0, 0, 0, time.UTC),
		"scheduled",
	)

	_, err := repo.Allocate(
		ctx,
		firstTrip,
		"12345678",
		"BUS001",
		8*time.Hour,
	)
	if err != nil {
		t.Fatalf("first allocation: %v", err)
	}

	_, err = repo.Allocate(
		ctx,
		secondTrip,
		"12345678",
		"BUS002",
		8*time.Hour,
	)

	if !errors.Is(err, repository.ErrAllocationConflict) {
		t.Fatalf("expected allocation conflict, got %v", err)
	}
}

func TestAllocation_VehicleConflict(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	repo := repository.NewAllocationRepository(db)
	ctx := context.Background()

	firstTrip := createTestTrip(
		t,
		db,
		"TRIP00000013",
		time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 13, 0, 0, 0, time.UTC),
		"scheduled",
	)

	secondTrip := createTestTrip(
		t,
		db,
		"TRIP00000014",
		time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 14, 0, 0, 0, time.UTC),
		"scheduled",
	)

	_, err := repo.Allocate(
		ctx,
		firstTrip,
		"12345678",
		"BUS001",
		8*time.Hour,
	)
	if err != nil {
		t.Fatalf("first allocation: %v", err)
	}

	_, err = repo.Allocate(
		ctx,
		secondTrip,
		"87654321",
		"BUS001",
		8*time.Hour,
	)

	if !errors.Is(err, repository.ErrAllocationConflict) {
		t.Fatalf("expected vehicle conflict, got %v", err)
	}
}

func TestAllocation_ReplacesPreviousAllocation(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	repo := repository.NewAllocationRepository(db)
	ctx := context.Background()

	tripID := createTestTrip(
		t,
		db,
		"TRIP00000015",
		time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 13, 0, 0, 0, time.UTC),
		"scheduled",
	)

	_, err := repo.Allocate(
		ctx,
		tripID,
		"12345678",
		"BUS001",
		8*time.Hour,
	)
	if err != nil {
		t.Fatalf("first allocation: %v", err)
	}

	_, err = repo.Allocate(
		ctx,
		tripID,
		"87654321",
		"BUS002",
		8*time.Hour,
	)
	if err != nil {
		t.Fatalf("replacement allocation: %v", err)
	}

	assertAllocation(t, db, tripID, "87654321", "BUS002")
}

func TestAllocation_ConflictKeepsPreviousAllocation(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	repo := repository.NewAllocationRepository(db)
	ctx := context.Background()

	firstTrip := createTestTrip(
		t,
		db,
		"TRIP00000016",
		time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 13, 0, 0, 0, time.UTC),
		"scheduled",
	)

	secondTrip := createTestTrip(
		t,
		db,
		"TRIP00000017",
		time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 14, 0, 0, 0, time.UTC),
		"scheduled",
	)

	_, err := repo.Allocate(
		ctx,
		firstTrip,
		"12345678",
		"BUS001",
		8*time.Hour,
	)
	if err != nil {
		t.Fatalf("allocate first trip: %v", err)
	}

	_, err = repo.Allocate(
		ctx,
		secondTrip,
		"87654321",
		"BUS002",
		8*time.Hour,
	)
	if err != nil {
		t.Fatalf("allocate second trip: %v", err)
	}

	_, err = repo.Allocate(
		ctx,
		firstTrip,
		"87654321",
		"BUS001",
		8*time.Hour,
	)
	if !errors.Is(err, repository.ErrAllocationConflict) {
		t.Fatalf("expected allocation conflict, got %v", err)
	}

	assertAllocation(t, db, firstTrip, "12345678", "BUS001")
}

func TestAllocation_CancelledTrip(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	repo := repository.NewAllocationRepository(db)

	tripID := createTestTrip(
		t,
		db,
		"TRIP00000018",
		time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 13, 0, 0, 0, time.UTC),
		"cancelled",
	)

	_, err := repo.Allocate(
		context.Background(),
		tripID,
		"12345678",
		"BUS001",
		8*time.Hour,
	)

	if !errors.Is(err, repository.ErrTripNotScheduled) {
		t.Fatalf("expected trip not scheduled, got %v", err)
	}
}

func assertAllocation(
	t *testing.T,
	db *pgxpool.Pool,
	tripID int64,
	registration string,
	prefix string,
) {
	t.Helper()

	ctx := context.Background()

	var count int

	err := db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM allocations
		WHERE trip_id = $1
	`, tripID).Scan(&count)
	if err != nil {
		t.Fatalf("count allocations: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected one allocation, got %d", count)
	}

	var storedRegistration, storedPrefix string

	err = db.QueryRow(ctx, `
		SELECT d.registration, v.prefix
		FROM allocations a
		INNER JOIN drivers d ON d.id = a.driver_id
		INNER JOIN vehicles v ON v.id = a.vehicle_id
		WHERE a.trip_id = $1
	`, tripID).Scan(&storedRegistration, &storedPrefix)
	if err != nil {
		t.Fatalf("query allocation: %v", err)
	}

	if storedRegistration != registration || storedPrefix != prefix {
		t.Fatalf(
			"unexpected allocation: driver=%s vehicle=%s",
			storedRegistration,
			storedPrefix,
		)
	}
}
