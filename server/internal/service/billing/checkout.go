package billing

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/billing/dbgen"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/payments"
)

const statusActive = "active"

func (s *Service) returnURL() string { return s.cfg.WebAppURL() + "/settings?billing=return" }

func (s *Service) billingUser(ctx context.Context, userID uuid.UUID) (dbgen.GetBillingUserRow, error) {
	var u dbgen.GetBillingUserRow

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error

		u, err = dbgen.New(tx).GetBillingUser(ctx)

		return err //nolint:wrapcheck // wrapped below
	})
	if err != nil {
		return u, fmt.Errorf("read billing user: %w", err)
	}

	return u, nil
}

func (s *Service) providerFailed(op string, err error) error {
	s.logger.Error("billing_provider_failed", zap.String("op", op), zap.Error(err))

	return fmt.Errorf("billing provider %s: %w", op, err)
}

func (s *Service) Checkout(ctx context.Context, userID uuid.UUID) (string, error) {
	if !s.cfg.BillingEnabled() {
		return "", ierr.New(ierr.CodeBillingDisabled, "billing is off")
	}

	if !s.cfg.Billing.UpgradeEnabled {
		return "", ierr.New(ierr.CodeUpgradeUnavailable, "upgrading is not open yet")
	}

	u, err := s.billingUser(ctx, userID)
	if err != nil {
		return "", err
	}

	if types.Plan(u.Plan) == types.PlanPaid && u.SubscriptionStatus.String == statusActive {
		return s.portal(ctx, u)
	}

	customerID, err := s.ensureCustomer(ctx, userID, u)
	if err != nil {
		return "", err
	}

	url, err := s.paymentProvider.Checkout(ctx, payments.CheckoutRequest{
		ProductID:  s.cfg.Billing.Dodo.ProductID,
		CustomerID: customerID,
		ReturnURL:  s.returnURL(),
		Metadata:   map[string]string{"user_id": userID.String()},
	})
	if err != nil {
		return "", s.providerFailed("checkout", err)
	}

	return url, nil
}

func (s *Service) Portal(ctx context.Context, userID uuid.UUID) (string, error) {
	if !s.cfg.BillingEnabled() {
		return "", ierr.New(ierr.CodeBillingDisabled, "billing is off")
	}

	u, err := s.billingUser(ctx, userID)
	if err != nil {
		return "", err
	}

	return s.portal(ctx, u)
}

func (s *Service) portal(ctx context.Context, u dbgen.GetBillingUserRow) (string, error) {
	if !u.DodoCustomerID.Valid {
		return "", ierr.New(ierr.CodeNoCustomer, "there is no billing account yet")
	}

	url, err := s.paymentProvider.Portal(ctx, u.DodoCustomerID.String, s.returnURL())
	if err != nil {
		return "", s.providerFailed("portal", err)
	}

	return url, nil
}

func (s *Service) ensureCustomer(ctx context.Context, userID uuid.UUID, u dbgen.GetBillingUserRow) (string, error) {
	if u.DodoCustomerID.Valid {
		return u.DodoCustomerID.String, nil
	}

	if !u.Email.Valid || u.Email.String == "" {
		return "", nil
	}

	name, _, _ := strings.Cut(u.Email.String, "@")

	created, err := s.paymentProvider.CreateCustomer(ctx, u.Email.String, name)
	if err != nil {
		return "", s.providerFailed("create_customer", err)
	}

	var stored string

	err = db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		id, err := dbgen.New(tx).SetCustomerIfNull(ctx, created)
		if err != nil {
			return err //nolint:wrapcheck // wrapped below
		}

		stored = id.String

		return nil
	})
	if err != nil {
		return "", fmt.Errorf("store customer: %w", err)
	}

	return stored, nil
}
