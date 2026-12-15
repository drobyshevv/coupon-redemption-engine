package postgres

import (
	"context"
	"fmt"

	"github.com/drobyshevv/coupon-redemption-engine/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func New(ctx context.Context, cfg config.DataBase) (*pgxpool.Pool, error) {
	const op = "postgres.New"

	pool, err := pgxpool.New(ctx, config.BuildDSN(cfg))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return pool, nil
}
