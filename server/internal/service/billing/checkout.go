package billing

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/auth"
	"github.com/omkar273/snipple/server/internal/db"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository/postgres/billing/dbgen"
	"github.com/omkar273/snipple/server/pkg/payments"
)

const statusActive = "active"

func Handlers(s *Service, rc *river.Client[pgx.Tx]) api.Handlers { return newHandlers(s, rc) }

func newHandlers(s *Service, _ *river.Client[pgx.Tx]) api.Handlers {
	return api.Handlers{CreateCheckoutSession: s.createCheckoutSession, CreatePortalSession: s.createPortalSession}
}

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
	s.log.Error("billing_provider_failed", zap.String("op", op), zap.Error(err))

	return fmt.Errorf("billing provider %s: %w", op, err)
}

func (s *Service) createCheckoutSession(ctx context.Context, _ *dto.CreateCheckoutSessionInput) (*dto.CreateCheckoutSessionOutput, error) {
	if !s.cfg.BillingEnabled() {
		return nil, ierr.New(ierr.CodeBillingDisabled, "billing is off")
	}

	if !s.cfg.Billing.UpgradeEnabled {
		return nil, ierr.New(ierr.CodeUpgradeUnavailable, "upgrading is not open yet")
	}

	userID := auth.UserID(ctx)

	u, err := s.billingUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	if u.Plan == planPaid && u.SubscriptionStatus.String == statusActive {
		url, err := s.portal(ctx, u)
		if err != nil {
			return nil, err
		}

		return &dto.CreateCheckoutSessionOutput{Body: dto.UrlResponse{URL: url}}, nil
	}

	customerID, err := s.ensureCustomer(ctx, userID, u)
	if err != nil {
		return nil, err
	}

	url, err := s.pay.Checkout(ctx, payments.CheckoutRequest{
		ProductID:  s.cfg.Billing.Dodo.ProductID,
		CustomerID: customerID,
		ReturnURL:  s.returnURL(),
		Metadata:   map[string]string{"user_id": userID.String()},
	})
	if err != nil {
		return nil, s.providerFailed("checkout", err)
	}

	return &dto.CreateCheckoutSessionOutput{Body: dto.UrlResponse{URL: url}}, nil
}

func (s *Service) createPortalSession(ctx context.Context, _ *dto.CreatePortalSessionInput) (*dto.CreatePortalSessionOutput, error) {
	if !s.cfg.BillingEnabled() {
		return nil, ierr.New(ierr.CodeBillingDisabled, "billing is off")
	}

	u, err := s.billingUser(ctx, auth.UserID(ctx))
	if err != nil {
		return nil, err
	}

	url, err := s.portal(ctx, u)
	if err != nil {
		return nil, err
	}

	return &dto.CreatePortalSessionOutput{Body: dto.UrlResponse{URL: url}}, nil
}

func (s *Service) portal(ctx context.Context, u dbgen.GetBillingUserRow) (string, error) {
	if !u.DodoCustomerID.Valid {
		return "", ierr.New(ierr.CodeNoCustomer, "there is no billing account yet")
	}

	url, err := s.pay.Portal(ctx, u.DodoCustomerID.String, s.returnURL())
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

	created, err := s.pay.CreateCustomer(ctx, u.Email.String, name)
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
