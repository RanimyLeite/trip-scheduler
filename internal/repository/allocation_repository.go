package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrTripNotFound       = errors.New("trip not found")
	ErrTripNotScheduled   = errors.New("trip is not scheduled")
	ErrDriverNotFound     = errors.New("driver not found")
	ErrVehicleNotFound    = errors.New("vehicle not found")
	ErrDriverGarage       = errors.New("driver does not belong to trip garage")
	ErrVehicleGarage      = errors.New("vehicle does not belong to trip garage")
	ErrAllocationConflict = errors.New("driver or vehicle has a scheduling conflict")
)

type AllocationRepository struct {
	db *pgxpool.Pool
}

func NewAllocationRepository(db *pgxpool.Pool) *AllocationRepository {
	return &AllocationRepository{
		db: db,
	}
}

type AllocationData struct {
	TripID             int64
	DriverRegistration string
	VehiclePrefix      string
	Status             string
}

func (r *AllocationRepository) Allocate(
	ctx context.Context,
	tripID int64,
	driverRegistration string,
	vehiclePrefix string,
	minimumRest time.Duration,
) (*AllocationData, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Busca e bloqueia a viagem.
	var (
		garageID   int64
		departure  time.Time
		arrival    time.Time
		tripStatus string
	)

	err = tx.QueryRow(
		ctx,
		`
			SELECT
				garage_id,
				departure_at,
				expected_arrival_at,
				status
			FROM trips
			WHERE id = $1
			FOR UPDATE
		`,
		tripID,
	).Scan(
		&garageID,
		&departure,
		&arrival,
		&tripStatus,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTripNotFound
		}

		return nil, fmt.Errorf("failed to get trip: %w", err)
	}

	// 2. Somente viagens agendadas podem ser alocadas.
	if tripStatus != "scheduled" {
		return nil, ErrTripNotScheduled
	}

	// 3. Busca e bloqueia o motorista.
	var (
		driverID       int64
		driverGarageID int64
	)

	err = tx.QueryRow(
		ctx,
		`
			SELECT id, garage_id
			FROM drivers
			WHERE registration = $1
			FOR UPDATE
		`,
		driverRegistration,
	).Scan(&driverID, &driverGarageID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDriverNotFound
		}

		return nil, fmt.Errorf("failed to get driver: %w", err)
	}

	if driverGarageID != garageID {
		return nil, ErrDriverGarage
	}

	// 4. Busca e bloqueia o veículo.
	var (
		vehicleID       int64
		vehicleGarageID int64
	)

	err = tx.QueryRow(
		ctx,
		`
			SELECT id, garage_id
			FROM vehicles
			WHERE prefix = $1
			FOR UPDATE
		`,
		vehiclePrefix,
	).Scan(&vehicleID, &vehicleGarageID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVehicleNotFound
		}

		return nil, fmt.Errorf("failed to get vehicle: %w", err)
	}

	if vehicleGarageID != garageID {
		return nil, ErrVehicleGarage
	}

	// 5. Calcula os períodos de ocupação.
	driverPeriodEnd := arrival.Add(minimumRest)

	// 6. Remove eventual alocação anterior da mesma viagem.
	// A exclusão ocorre dentro da transação.
	_, err = tx.Exec(
		ctx,
		`
			DELETE FROM allocations
			WHERE trip_id = $1
		`,
		tripID,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to remove previous allocation: %w", err)
	}

	// 7. Cria a nova alocação.
	// As constraints GiST protegem contra conflitos,
	// inclusive entre requisições concorrentes.
	_, err = tx.Exec(
		ctx,
		`
			INSERT INTO allocations (
				trip_id,
				garage_id,
				driver_id,
				vehicle_id,
				driver_period,
				vehicle_period
			)
			VALUES (
				$1,
				$2,
				$3,
				$4,
				tstzrange($5, $6, '[)'),
				tstzrange($5, $7, '[)')
			)
		`,
		tripID,
		garageID,
		driverID,
		vehicleID,
		departure,
		driverPeriodEnd,
		arrival,
	)

	if err != nil {
		if isAllocationConflict(err) {
			return nil, ErrAllocationConflict
		}

		return nil, fmt.Errorf("failed to create allocation: %w", err)
	}

	// 8. Confirma a transação.
	if err := tx.Commit(ctx); err != nil {
		if isAllocationConflict(err) {
			return nil, ErrAllocationConflict
		}

		return nil, fmt.Errorf("failed to commit allocation: %w", err)
	}

	return &AllocationData{
		TripID:             tripID,
		DriverRegistration: driverRegistration,
		VehiclePrefix:      vehiclePrefix,
		Status:             "allocated",
	}, nil
}

func isAllocationConflict(err error) bool {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return false
	}

	// 23P01 = exclusion_violation
	// 23505 = unique_violation
	return pgErr.Code == "23P01" || pgErr.Code == "23505"
}
