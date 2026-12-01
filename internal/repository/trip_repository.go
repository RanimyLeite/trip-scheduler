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
) (string, error) {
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
			status = EXCLUDED.status,
			updated_at = EXCLUDED.updated_at
		WHERE EXCLUDED.updated_at > trips.updated_at
		RETURNING
			CASE
				WHEN xmax = 0 THEN 'created'
				ELSE 'updated'
			END
	`

	var result string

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
	).Scan(&result)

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
				WHERE trip_id = (
					SELECT id
					FROM trips
					WHERE external_id = $1
				)
			`,
			trip.ExternalID,
		)

		if err != nil {
			return "", fmt.Errorf("failed to release trip allocation: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("failed to commit transaction: %w", err)
	}

	return result, nil
}
