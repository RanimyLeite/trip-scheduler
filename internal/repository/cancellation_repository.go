package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrCancellationTripNotFound = errors.New("trip not found")

type CancellationRepository struct {
	db *pgxpool.Pool
}

func NewCancellationRepository(db *pgxpool.Pool) *CancellationRepository {
	return &CancellationRepository{
		db: db,
	}
}

type CancellationData struct {
	TripID          int64
	Status          string
	AlreadyCanceled bool
}

func (r *CancellationRepository) Cancel(
	ctx context.Context,
	tripID int64,
) (*CancellationData, error) {

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin cancellation transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	// 1. Busca e bloqueia a viagem.
	var status string

	err = tx.QueryRow(ctx, `
        SELECT status
        FROM trips
        WHERE id = $1
        FOR UPDATE
    `, tripID).Scan(&status)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrCancellationTripNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find trip: %w", err)
	}

	alreadyCanceled := status == "cancelled"

	// 2. Atualiza o status, caso ainda não esteja cancelada.
	if !alreadyCanceled {
		_, err = tx.Exec(ctx, `
            UPDATE trips
            SET status = 'cancelled'
            WHERE id = $1
        `, tripID)

		if err != nil {
			return nil, fmt.Errorf("update trip status: %w", err)
		}
	}

	// 3. Remove a alocação, liberando motorista e veículo.
	_, err = tx.Exec(ctx, `
        DELETE FROM allocations
        WHERE trip_id = $1
    `, tripID)

	if err != nil {
		return nil, fmt.Errorf("remove trip allocation: %w", err)
	}

	// 4. Confirma as operações.
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit cancellation transaction: %w", err)
	}

	return &CancellationData{
		TripID:          tripID,
		Status:          "cancelled",
		AlreadyCanceled: alreadyCanceled,
	}, nil
}
