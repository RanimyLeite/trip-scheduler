package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TripRepository struct {
	db *pgxpool.Pool
}

func NewTripRepository(db *pgxpool.Pool) *TripRepository {
	return &TripRepository{
		db: db,
	}
}

type TripReferences struct {
	GarageID            int64
	OriginTimezone      string
	DestinationTimezone string
}

type TripToPersist struct {
	ExternalID              string
	GarageID                int64
	LineCode                string
	OriginTerminalCode      string
	DestinationTerminalCode string
	DepartureAt             time.Time
	ExpectedArrivalAt       time.Time
	Status                  string
	UpdatedAt               time.Time
}

func (r *TripRepository) GetReferences(
	ctx context.Context,
	garageCode string,
	originCode string,
	destinationCode string,
) (*TripReferences, error) {
	var references TripReferences

	query := `
		SELECT
			g.id,
			origin.timezone,
			destination.timezone
		FROM garages g
		CROSS JOIN terminals origin
		CROSS JOIN terminals destination
		WHERE g.code = $1
		  AND origin.code = $2
		  AND destination.code = $3
	`

	err := r.db.QueryRow(
		ctx,
		query,
		garageCode,
		originCode,
		destinationCode,
	).Scan(
		&references.GarageID,
		&references.OriginTimezone,
		&references.DestinationTimezone,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf(
				"garage or terminal not found",
			)
		}

		return nil, fmt.Errorf("failed to get trip references: %w", err)
	}

	return &references, nil
}

func (r *TripRepository) Upsert(
	ctx context.Context,
	trip TripToPersist,
	minimumRest time.Duration,
) (string, error) {
	if minimumRest <= 0 {
		return "", fmt.Errorf("minimum driver rest must be greater than zero")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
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
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (external_id)
		DO UPDATE SET
			garage_id = EXCLUDED.garage_id,
			line_code = EXCLUDED.line_code,
			origin_terminal_code = EXCLUDED.origin_terminal_code,
			destination_terminal_code = EXCLUDED.destination_terminal_code,
			departure_at = EXCLUDED.departure_at,
			expected_arrival_at = EXCLUDED.expected_arrival_at,
			status = CASE
				WHEN trips.status = 'cancelled' THEN trips.status
				ELSE EXCLUDED.status
			END,
			updated_at = EXCLUDED.updated_at
		WHERE EXCLUDED.updated_at > trips.updated_at
		RETURNING
			id,
			CASE
				WHEN xmax = 0 THEN 'created'
				ELSE 'updated'
			END
	`

	var (
		tripID int64
		result string
	)

	err = tx.QueryRow(
		ctx,
		query,
		trip.ExternalID,
		trip.GarageID,
		trip.LineCode,
		trip.OriginTerminalCode,
		trip.DestinationTerminalCode,
		trip.DepartureAt,
		trip.ExpectedArrivalAt,
		trip.Status,
		trip.UpdatedAt,
	).Scan(&tripID, &result)

	if err != nil && err != pgx.ErrNoRows {
		return "", fmt.Errorf("failed to upsert trip: %w", err)
	}

	// Se não houve RETURNING, a versão recebida era antiga
	// ou tinha o mesmo updated_at.
	if err == pgx.ErrNoRows {
		if commitErr := tx.Commit(ctx); commitErr != nil {
			return "", fmt.Errorf("failed to commit transaction: %w", commitErr)
		}

		return "ignored", nil
	}

	// Uma viagem cancelada deve liberar sua alocação.
	if trip.Status == "cancelled" {
		_, err = tx.Exec(
			ctx,
			`
				DELETE FROM allocations
				WHERE trip_id = $1
			`,
			tripID,
		)

		if err != nil {
			return "", fmt.Errorf("failed to release trip allocation: %w", err)
		}
	} else if err = r.alignAllocationPeriods(ctx, tx, tripID, trip, minimumRest); err != nil {
		return "", err
	}

	if err := tx.Commit(ctx); err != nil {
		if isAllocationConflict(err) {
			return "", fmt.Errorf(
				"%w: updated trip schedule overlaps an existing allocation",
				ErrAllocationConflict,
			)
		}

		return "", fmt.Errorf("failed to commit transaction: %w", err)
	}

	return result, nil
}

// alignAllocationPeriods mantém a alocação existente aderente ao novo
// horário da viagem. A constraint GiST valida o conflito na escrita;
// se ela falhar, a transação desfaz também a atualização da viagem.
func (r *TripRepository) alignAllocationPeriods(
	ctx context.Context,
	tx pgx.Tx,
	tripID int64,
	trip TripToPersist,
	minimumRest time.Duration,
) error {
	driverPeriodEnd := trip.ExpectedArrivalAt.Add(minimumRest)

	_, err := tx.Exec(
		ctx,
		`
			UPDATE allocations
			SET
				driver_period = tstzrange($2, $3, '[)'),
				vehicle_period = tstzrange($2, $4, '[)')
			WHERE trip_id = $1
		`,
		tripID,
		trip.DepartureAt,
		driverPeriodEnd,
		trip.ExpectedArrivalAt,
	)

	if err != nil {
		if isAllocationConflict(err) {
			return fmt.Errorf(
				"%w: updated trip schedule overlaps an existing allocation",
				ErrAllocationConflict,
			)
		}

		return fmt.Errorf("failed to align allocation periods: %w", err)
	}

	return nil
}
