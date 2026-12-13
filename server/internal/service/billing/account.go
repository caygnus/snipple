package billing

import (
	"context"

	"github.com/google/uuid"
)

func (*Service) CancelSubscription(context.Context, uuid.UUID) error { return nil }
