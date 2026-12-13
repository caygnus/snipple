// Package quota is the quota lane's module; Phase A ships a stub of its port.
package quota

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/fx"

	"github.com/caygnus/snipple/server/internal/domain/ports"
)

// Quota is the Phase A stub of ports.Quota; its lane replaces the bodies.
type Quota struct{}

// New builds the stub.
func New() *Quota { return &Quota{} }

// Reserve always allows until Lane 1 fills the quota.
func (*Quota) Reserve(context.Context, uuid.UUID, ports.QuotaKind, int64) (bool, error) {
	return true, nil
}

// Record does nothing until Lane 1 fills the quota.
func (*Quota) Record(context.Context, uuid.UUID, ports.QuotaKind, int64) error { return nil }

// Module provides the quota lane's parts; the lane adds its handlers, routes, workers and jobs here.
func Module() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("quota", fx.Provide(fx.Annotate(New, fx.As(new(ports.Quota)))))
}
