// Package billing is the billing lane's module; Phase A ships a stub of its port.
package billing

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/fx"

	"github.com/caygnus/snipple/server/internal/domain/ports"
)

// Account is the Phase A stub of ports.BillingAccount; its lane replaces the bodies.
type Account struct{}

// NewAccount builds the stub.
func NewAccount() *Account { return &Account{} }

// CancelSubscription does nothing until Lane 7 fills billing.
func (*Account) CancelSubscription(context.Context, uuid.UUID) error { return nil }

// Module provides the billing lane's parts; the lane adds its handlers, routes, workers and jobs here.
func Module() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("billing", fx.Provide(fx.Annotate(NewAccount, fx.As(new(ports.BillingAccount)))))
}
