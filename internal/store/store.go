package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, postgresUrl string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, postgresUrl)
	if err != nil {
		return nil, fmt.Errorf("creating postgres pool: %w", err)
	}
	return pool, nil
}

func Call(
	ctx context.Context,
	pool *pgxpool.Pool,
	query func(*pgxpool.Conn) error,
) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquiring postgres connection: %w", err)
	}
	defer conn.Release()

	if err := query(conn); err != nil {
		return fmt.Errorf("querying postgres: %w", err)
	}
	return nil
}

func CallAndReturn[T any](
	ctx context.Context,
	pool *pgxpool.Pool,
	query func(*pgxpool.Conn) (T, error),
) (T, error) {
	conn, err := pool.Acquire(ctx)
	var nilVal T
	if err != nil {
		return nilVal, fmt.Errorf("acquiring postgres connection: %w", err)
	}
	defer conn.Release()

	res, err := query(conn)
	if err != nil {
		return nilVal, fmt.Errorf("querying postgres: %w", err)
	}
	return res, nil
}
