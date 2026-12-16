package billing

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/omkar273/snipple/server/internal/types"
)

type Account struct {
	Plan                                                  types.Plan
	CustomerID, SubscriptionID, SubscriptionStatus, Email string
	PaidUntil                                             *time.Time
}

type Changes struct {
	Plan                                           *types.Plan
	CustomerID, SubscriptionID, SubscriptionStatus *string
	PaidUntil                                      *time.Time
}

type Repository interface {
	Get(ctx context.Context) (*Account, error)
	Lock(ctx context.Context) (*Account, error)
	Update(ctx context.Context, c Changes) (*Account, error)

	EventSeen(ctx context.Context, webhookID string) (bool, error)
	RecordEvent(ctx context.Context, webhookID, kind string) (recorded bool, err error)

	UserForCustomerAllUsers(ctx context.Context, customerID string) (uuid.UUID, error)
	DueSyncAllUsers(ctx context.Context) ([]uuid.UUID, error)
	OverQuotaAllUsers(ctx context.Context) ([]uuid.UUID, error)
}
