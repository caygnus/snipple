package billing

import (
	"context"

	"github.com/google/uuid"
)

type Account struct{}

func NewAccount() *Account { return &Account{} }

func (*Account) CancelSubscription(context.Context, uuid.UUID) error { return nil }
