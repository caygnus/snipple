package billing

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/repository/postgres/billing/dbgen"
)

func (s *Service) IsPaid(ctx context.Context, userID uuid.UUID) (bool, error) {
	if !s.cfg.BillingEnabled() {
		return true, nil
	}

	var u dbgen.GetBillingUserRow

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error

		u, err = dbgen.New(tx).GetBillingUser(ctx)

		return err //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return false, fmt.Errorf("read billing user: %w", err)
	}

	return u.Plan == planPaid && (!u.PaidUntil.Valid || s.now().Before(u.PaidUntil.Time)), nil
}
