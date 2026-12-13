package account

import (
	"context"
	"time"

	_ "time/tzdata"

	"github.com/google/uuid"

	domain "github.com/omkar273/snipple/server/internal/domain/account"
	ierr "github.com/omkar273/snipple/server/internal/errors"
)

func (s *Service) Me(ctx context.Context, userID uuid.UUID) (domain.Account, error) {
	now := time.Now().UTC()

	a, err := s.repo.Get(ctx, userID, time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		return domain.Account{}, err //nolint:wrapcheck // the repository classifies its errors
	}

	a.Limits.Saves, a.Limits.AudioSeconds, a.Limits.Asks = s.cfg.PlanLimits(a.Plan)

	return a, nil
}

func (s *Service) UpdateMe(ctx context.Context, userID uuid.UUID, in domain.Settings) (domain.Account, error) {
	if in.Timezone != nil {
		if _, err := time.LoadLocation(*in.Timezone); err != nil || *in.Timezone == "" || *in.Timezone == "Local" {
			return domain.Account{}, ierr.New(ierr.CodeBadTimezone, "timezone must be an IANA zone such as Asia/Kolkata")
		}
	}

	if err := s.repo.Update(ctx, userID, in); err != nil {
		return domain.Account{}, err //nolint:wrapcheck // the repository classifies its errors
	}

	return s.Me(ctx, userID)
}
