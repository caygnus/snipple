package quota

import (
	"context"

	"github.com/google/uuid"

	"github.com/omkar273/snipple/server/internal/domain/ports"
)

type Quota struct{}

func New() *Quota { return &Quota{} }

func (*Quota) Reserve(context.Context, uuid.UUID, ports.QuotaKind, int64) (bool, error) {
	return true, nil
}

func (*Quota) Record(context.Context, uuid.UUID, ports.QuotaKind, int64) error { return nil }
