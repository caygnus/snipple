package app

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caygnus/snipple/server/internal/analytics"
	"github.com/caygnus/snipple/server/internal/db"
)

// NewUsageOptOut reads a user's "Share usage data" switch; a user with no row has not opted out.
func NewUsageOptOut(pool *pgxpool.Pool) analytics.UsageOptOut {
	return func(ctx context.Context, userID uuid.UUID) (bool, error) {
		var optedOut bool

		err := db.WithUser(ctx, pool, userID, func(tx pgx.Tx) error {
			err := tx.QueryRow(ctx, "select not share_usage_data from app.users where id = $1", userID).Scan(&optedOut)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}

			return err //nolint:wrapcheck // the caller logs it
		})

		return optedOut, err //nolint:wrapcheck // the caller logs it
	}
}
