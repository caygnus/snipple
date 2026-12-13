// Package quota holds the quota lane's service; Phase A ships a stub of its port.
package quota

import (
	"context"

	"github.com/google/uuid"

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
