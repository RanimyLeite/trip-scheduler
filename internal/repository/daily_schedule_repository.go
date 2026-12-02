package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrGarageNotFound = errors.New("garage not found")

type DailyScheduleRepository struct {
	db *pgxpool.Pool
}

func NewDailyScheduleRepository(
	db *pgxpool.Pool,
) *DailyScheduleRepository {
	return &DailyScheduleRepository{
		db: db,
	}
}

type GarageScheduleData struct {
	ID   int64
	Code string
	Name string
}

type DailyScheduleTripData struct {
	ID         int64
	ExternalID string
	LineCode   string

	OriginCode     string
	OriginCity     string
	OriginTimezone string

	DestinationCode     string
	DestinationCity     string
	DestinationTimezone string

	DepartureAt       time.Time
	ExpectedArrivalAt time.Time

	Status string

	HasAllocation      bool
	DriverRegistration string
	DriverName         string
	VehiclePrefix      string
}

func (r *DailyScheduleRepository) GetGarage(
	ctx context.Context,
	code string,
) (*GarageScheduleData, error) {

	var garage GarageScheduleData

	err := r.db.QueryRow(ctx, `
        SELECT id, code, name
        FROM garages
        WHERE code = $1
    `, code).Scan(
		&garage.ID,
		&garage.Code,
		&garage.Name,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrGarageNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find garage: %w", err)
	}

	return &garage, nil
}

func (r *DailyScheduleRepository) ListTrips(
	ctx context.Context,
	garageID int64,
	date string,
) ([]DailyScheduleTripData, error) {

	rows, err := r.db.Query(ctx, `
        SELECT
            t.id,
            t.external_id,
            t.line_code,

            origin.code,
            origin.city,
            origin.timezone,

            destination.code,
            destination.city,
            destination.timezone,

            t.departure_at,
            t.expected_arrival_at,

            t.status,

            (a.trip_id IS NOT NULL) AS has_allocation,
            COALESCE(d.registration, '') AS driver_registration,
            COALESCE(d.name, '') AS driver_name,
            COALESCE(v.prefix, '') AS vehicle_prefix

        FROM trips t

        INNER JOIN terminals origin
            ON origin.code = t.origin_terminal_code

        INNER JOIN terminals destination
            ON destination.code = t.destination_terminal_code

        LEFT JOIN allocations a
            ON a.trip_id = t.id

        LEFT JOIN drivers d
            ON d.id = a.driver_id

        LEFT JOIN vehicles v
            ON v.id = a.vehicle_id

        WHERE
            t.garage_id = $1
            AND (t.departure_at AT TIME ZONE origin.timezone)::date = $2::date

        ORDER BY
            t.departure_at AT TIME ZONE origin.timezone ASC,
            t.departure_at ASC
    `, garageID, date)

	if err != nil {
		return nil, fmt.Errorf("list daily trips: %w", err)
	}

	defer rows.Close()

	trips := make([]DailyScheduleTripData, 0)

	for rows.Next() {
		var trip DailyScheduleTripData

		err := rows.Scan(
			&trip.ID,
			&trip.ExternalID,
			&trip.LineCode,

			&trip.OriginCode,
			&trip.OriginCity,
			&trip.OriginTimezone,

			&trip.DestinationCode,
			&trip.DestinationCity,
			&trip.DestinationTimezone,

			&trip.DepartureAt,
			&trip.ExpectedArrivalAt,

			&trip.Status,

			&trip.HasAllocation,
			&trip.DriverRegistration,
			&trip.DriverName,
			&trip.VehiclePrefix,
		)

		if err != nil {
			return nil, fmt.Errorf("scan daily trip: %w", err)
		}

		trips = append(trips, trip)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate daily trips: %w", err)
	}

	return trips, nil
}
