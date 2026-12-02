package integration

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RanimyLeite/trip-scheduler/internal/dto"
	"github.com/RanimyLeite/trip-scheduler/internal/repository"
	"github.com/RanimyLeite/trip-scheduler/internal/service"
)

func TestSync_Idempotency(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	repo := repository.NewTripRepository(db)
	ctx := context.Background()

	trip := testTrip(
		t,
		db,
		"TRIP00000001",
		time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC),
	)

	result, err := repo.Upsert(ctx, trip, 8*time.Hour)
	if err != nil {
		t.Fatalf("first upsert: %v", err)
	}

	if result != "created" {
		t.Fatalf("expected created, got %s", result)
	}

	result, err = repo.Upsert(ctx, trip, 8*time.Hour)
	if err != nil {
		t.Fatalf("second upsert: %v", err)
	}

	if result != "ignored" {
		t.Fatalf("expected ignored, got %s", result)
	}

	var count int

	err = db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM trips
		WHERE external_id = $1
	`, trip.ExternalID).Scan(&count)

	if err != nil {
		t.Fatalf("count trips: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected one trip, got %d", count)
	}
}

func TestSync_IgnoresOlderUpdate(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	repo := repository.NewTripRepository(db)
	ctx := context.Background()

	trip := testTrip(
		t,
		db,
		"TRIP00000002",
		time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC),
	)

	if _, err := repo.Upsert(ctx, trip, 8*time.Hour); err != nil {
		t.Fatalf("insert newer trip: %v", err)
	}

	trip.LineCode = "OLD001"
	trip.UpdatedAt = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	result, err := repo.Upsert(ctx, trip, 8*time.Hour)
	if err != nil {
		t.Fatalf("upsert older trip: %v", err)
	}

	if result != "ignored" {
		t.Fatalf("expected ignored, got %s", result)
	}

	var lineCode string

	err = db.QueryRow(ctx, `
		SELECT line_code
		FROM trips
		WHERE external_id = $1
	`, trip.ExternalID).Scan(&lineCode)

	if err != nil {
		t.Fatalf("query line code: %v", err)
	}

	if lineCode != "BSBFOR" {
		t.Fatalf("older update overwrote line code: %s", lineCode)
	}
}

func TestSync_PersistsLocalTimesAsUTC(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	ctx := context.Background()
	repo := repository.NewTripRepository(db)
	syncService := service.NewSyncService(repo, 8*time.Hour)

	response := syncService.SyncTrips(ctx, dto.SyncTripsRequest{
		Trips: []dto.SyncTripRequest{
			{
				ExternalID:              "TRIP00000003",
				GarageCode:              "GAR001",
				LineCode:                "BSBFOR",
				OriginTerminalCode:      "BSB",
				DestinationTerminalCode: "FOR",
				DepartureAt:             "2026-12-10T08:00:00",
				ExpectedArrivalAt:       "2026-12-10T15:00:00",
				Status:                  "scheduled",
				UpdatedAt:               "2026-12-01T12:00:00Z",
			},
		},
	})

	if response.Failed != 0 || response.Created != 1 {
		t.Fatalf("unexpected sync response: %+v", response)
	}

	var departure, arrival time.Time

	err := db.QueryRow(ctx, `
		SELECT departure_at, expected_arrival_at
		FROM trips
		WHERE external_id = 'TRIP00000003'
	`).Scan(&departure, &arrival)

	if err != nil {
		t.Fatalf("query persisted times: %v", err)
	}

	expectedDeparture := time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC)
	expectedArrival := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)

	if !departure.UTC().Equal(expectedDeparture) {
		t.Fatalf("departure UTC = %s, want %s", departure.UTC(), expectedDeparture)
	}

	if !arrival.UTC().Equal(expectedArrival) {
		t.Fatalf("arrival UTC = %s, want %s", arrival.UTC(), expectedArrival)
	}
}

func TestSync_DoesNotReactivateCancelledTrip(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	ctx := context.Background()
	repo := repository.NewTripRepository(db)

	trip := testTrip(
		t,
		db,
		"TRIP00000004",
		time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC),
	)

	if _, err := repo.Upsert(ctx, trip, 8*time.Hour); err != nil {
		t.Fatalf("create trip: %v", err)
	}

	var tripID int64

	err := db.QueryRow(ctx, `
		SELECT id FROM trips WHERE external_id = $1
	`, trip.ExternalID).Scan(&tripID)
	if err != nil {
		t.Fatalf("find trip: %v", err)
	}

	cancellationRepo := repository.NewCancellationRepository(db)
	if _, err := cancellationRepo.Cancel(ctx, tripID); err != nil {
		t.Fatalf("cancel trip: %v", err)
	}

	trip.Status = "scheduled"
	trip.LineCode = "NEW001"
	trip.UpdatedAt = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

	if _, err := repo.Upsert(ctx, trip, 8*time.Hour); err != nil {
		t.Fatalf("sync newer scheduled update: %v", err)
	}

	var status string

	err = db.QueryRow(ctx, `
		SELECT status FROM trips WHERE id = $1
	`, tripID).Scan(&status)
	if err != nil {
		t.Fatalf("query status: %v", err)
	}

	if status != "cancelled" {
		t.Fatalf("external update reactivated trip: %s", status)
	}
}

func TestSync_IsolatesInvalidItem(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	ctx := context.Background()
	syncService := service.NewSyncService(
		repository.NewTripRepository(db),
		8*time.Hour,
	)

	response := syncService.SyncTrips(ctx, dto.SyncTripsRequest{
		Trips: []dto.SyncTripRequest{
			{
				ExternalID:              "",
				GarageCode:              "GAR001",
				LineCode:                "BSBFOR",
				OriginTerminalCode:      "BSB",
				DestinationTerminalCode: "FOR",
				DepartureAt:             "2026-12-10T08:00:00",
				ExpectedArrivalAt:       "2026-12-10T15:00:00",
				Status:                  "scheduled",
				UpdatedAt:               "2026-12-01T12:00:00Z",
			},
			{
				ExternalID:              "TRIP00000005",
				GarageCode:              "GAR001",
				LineCode:                "BSBFOR",
				OriginTerminalCode:      "BSB",
				DestinationTerminalCode: "FOR",
				DepartureAt:             "2026-12-10T08:00:00",
				ExpectedArrivalAt:       "2026-12-10T15:00:00",
				Status:                  "scheduled",
				UpdatedAt:               "2026-12-01T12:00:00Z",
			},
		},
	})

	if response.Failed != 1 || response.Created != 1 {
		t.Fatalf("unexpected sync response: %+v", response)
	}

	var count int

	err := db.QueryRow(ctx, `SELECT COUNT(*) FROM trips`).Scan(&count)
	if err != nil {
		t.Fatalf("count trips: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected only the valid trip to be stored, got %d", count)
	}
}

func testTrip(
	t *testing.T,
	db *pgxpool.Pool,
	externalID string,
	updatedAt time.Time,
) repository.TripToPersist {
	t.Helper()

	return repository.TripToPersist{
		ExternalID:              externalID,
		GarageID:                garageID(t, db, "GAR001"),
		LineCode:                "BSBFOR",
		OriginTerminalCode:      "BSB",
		DestinationTerminalCode: "FOR",
		DepartureAt:             time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC),
		ExpectedArrivalAt:       time.Date(2026, 12, 10, 16, 0, 0, 0, time.UTC),
		Status:                  "scheduled",
		UpdatedAt:               updatedAt,
	}
}

func garageID(t *testing.T, db *pgxpool.Pool, code string) int64 {
	t.Helper()

	var id int64

	err := db.QueryRow(
		context.Background(),
		`SELECT id FROM garages WHERE code = $1`,
		code,
	).Scan(&id)
	if err != nil {
		t.Fatalf("find garage %s: %v", code, err)
	}

	return id
}
