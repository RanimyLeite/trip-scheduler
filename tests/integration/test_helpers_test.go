package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")

	if databaseURL == "" {
		t.Fatal("TEST_DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}

	if err := db.Ping(ctx); err != nil {
		db.Close()
		t.Fatalf("ping test database: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return db
}

func resetDatabase(t *testing.T, db *pgxpool.Pool) {
	t.Helper()

	ctx := context.Background()

	_, err := db.Exec(ctx, `
		TRUNCATE TABLE
			allocations,
			trips,
			drivers,
			vehicles,
			terminals,
			garages
		RESTART IDENTITY CASCADE
	`)

	if err != nil {
		t.Fatalf("reset test database: %v", err)
	}

	seedTestData(t, db)
}

func seedTestData(t *testing.T, db *pgxpool.Pool) {
	t.Helper()

	ctx := context.Background()

	statements := []string{
		`
			INSERT INTO garages (code, name)
			VALUES
				('GAR001', 'Garage One'),
				('GAR002', 'Garage Two')
		`,
		`
			INSERT INTO terminals (code, city, timezone)
			VALUES
				('BSB', 'Brasilia', 'America/Sao_Paulo'),
				('GYN', 'Goiania', 'America/Sao_Paulo'),
				('FOR', 'Fortaleza', 'America/Fortaleza'),
				('CBA', 'Cuiaba', 'America/Cuiaba'),
				('PVH', 'Porto Velho', 'America/Porto_Velho'),
				('MAO', 'Manaus', 'America/Manaus')
		`,
		`
			INSERT INTO drivers (registration, name, garage_id)
			SELECT '12345678', 'Driver One', id
			FROM garages WHERE code = 'GAR001'
		`,
		`
			INSERT INTO drivers (registration, name, garage_id)
			SELECT '87654321', 'Driver Two', id
			FROM garages WHERE code = 'GAR001'
		`,
		`
			INSERT INTO vehicles (prefix, garage_id)
			SELECT 'BUS001', id
			FROM garages WHERE code = 'GAR001'
		`,
		`
			INSERT INTO vehicles (prefix, garage_id)
			SELECT 'BUS002', id
			FROM garages WHERE code = 'GAR001'
		`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatalf("seed test database: %v", err)
		}
	}
}

func createTestTrip(
	t *testing.T,
	db *pgxpool.Pool,
	externalID string,
	departure time.Time,
	arrival time.Time,
	status string,
) int64 {
	t.Helper()

	return createTestTripWithTerminals(
		t,
		db,
		externalID,
		"BSB",
		"FOR",
		departure,
		arrival,
		status,
	)
}

func createTestTripWithTerminals(
	t *testing.T,
	db *pgxpool.Pool,
	externalID string,
	originCode string,
	destinationCode string,
	departure time.Time,
	arrival time.Time,
	status string,
) int64 {
	t.Helper()

	ctx := context.Background()

	var tripID int64

	err := db.QueryRow(ctx, `
		INSERT INTO trips (
			external_id,
			garage_id,
			line_code,
			origin_terminal_code,
			destination_terminal_code,
			departure_at,
			expected_arrival_at,
			status,
			updated_at
		)
		SELECT
			$1,
			g.id,
			'FORBSB',
			origin.code,
			destination.code,
			$4,
			$5,
			$6,
			NOW()
		FROM garages g
		CROSS JOIN terminals origin
		CROSS JOIN terminals destination
		WHERE
			g.code = 'GAR001'
			AND origin.code = $2
			AND destination.code = $3
		RETURNING id
	`,
		externalID,
		originCode,
		destinationCode,
		departure,
		arrival,
		status,
	).Scan(&tripID)

	if err != nil {
		t.Fatalf("create test trip: %v", err)
	}

	return tripID
}
