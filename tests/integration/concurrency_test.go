package integration

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/RanimyLeite/trip-scheduler/internal/repository"
)

func TestConcurrentAllocations_SameDriver(t *testing.T) {
	assertConcurrentConflict(
		t,
		"TRIP00000031",
		"TRIP00000032",
		"12345678",
		"BUS001",
		"12345678",
		"BUS002",
		`
			SELECT COUNT(*)
			FROM allocations
			WHERE driver_id = (
				SELECT id
				FROM drivers
				WHERE registration = '12345678'
			)
		`,
	)
}

func TestConcurrentAllocations_SameVehicle(t *testing.T) {
	assertConcurrentConflict(
		t,
		"TRIP00000033",
		"TRIP00000034",
		"12345678",
		"BUS001",
		"87654321",
		"BUS001",
		`
			SELECT COUNT(*)
			FROM allocations
			WHERE vehicle_id = (
				SELECT id
				FROM vehicles
				WHERE prefix = 'BUS001'
			)
		`,
	)
}

func assertConcurrentConflict(
	t *testing.T,
	firstExternalID string,
	secondExternalID string,
	firstDriver string,
	firstVehicle string,
	secondDriver string,
	secondVehicle string,
	countQuery string,
) {
	t.Helper()

	db := setupTestDB(t)
	resetDatabase(t, db)

	ctx := context.Background()

	firstTrip := createTestTrip(
		t,
		db,
		firstExternalID,
		time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 13, 0, 0, 0, time.UTC),
		"scheduled",
	)

	secondTrip := createTestTrip(
		t,
		db,
		secondExternalID,
		time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 14, 0, 0, 0, time.UTC),
		"scheduled",
	)

	repo := repository.NewAllocationRepository(db)

	start := make(chan struct{})
	var wg sync.WaitGroup

	type result struct {
		tripID int64
		err    error
	}

	results := make(chan result, 2)

	allocate := func(tripID int64, driver string, vehicle string) {
		defer wg.Done()

		<-start

		_, err := repo.Allocate(
			ctx,
			tripID,
			driver,
			vehicle,
			8*time.Hour,
		)

		results <- result{
			tripID: tripID,
			err:    err,
		}
	}

	wg.Add(2)

	go allocate(firstTrip, firstDriver, firstVehicle)
	go allocate(secondTrip, secondDriver, secondVehicle)

	close(start)

	wg.Wait()
	close(results)

	successCount := 0
	conflictCount := 0

	for result := range results {
		if result.err == nil {
			successCount++
			continue
		}

		if errors.Is(result.err, repository.ErrAllocationConflict) {
			conflictCount++
			continue
		}

		t.Fatalf(
			"unexpected allocation error for trip %d: %v",
			result.tripID,
			result.err,
		)
	}

	if successCount != 1 {
		t.Fatalf("expected one successful allocation, got %d", successCount)
	}

	if conflictCount != 1 {
		t.Fatalf("expected one conflict, got %d", conflictCount)
	}

	var allocationCount int

	err := db.QueryRow(ctx, countQuery).Scan(&allocationCount)
	if err != nil {
		t.Fatalf("count allocations: %v", err)
	}

	if allocationCount != 1 {
		t.Fatalf("expected one allocation, got %d", allocationCount)
	}
}
