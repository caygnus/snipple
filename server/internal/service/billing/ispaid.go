package billing

import (
	"context"

	"github.com/google/uuid"
)

func (s *Service) IsPaid(ctx context.Context, userID uuid.UUID) (bool, error) {
	if !s.cfg.BillingEnabled() {
		return true, nil
	}

	u, err := s.billingUser(ctx, userID)
	if err != nil {
		return false, err
	}

	return u.Plan == planPaid && (!u.PaidUntil.Valid || s.now().Before(u.PaidUntil.Time)), nil
}
