// Package billing holds the billing lane's service; Phase A ships a stub of its port.
package billing

import (
	"context"

	"github.com/google/uuid"
)

// Account is the Phase A stub of ports.BillingAccount; its lane replaces the bodies.
type Account struct{}

// NewAccount builds the stub.
func NewAccount() *Account { return &Account{} }

// CancelSubscription does nothing until Lane 7 fills billing.
func (*Account) CancelSubscription(context.Context, uuid.UUID) error { return nil }
