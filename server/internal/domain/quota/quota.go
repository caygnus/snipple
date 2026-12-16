package quota

import (
	"context"
	"time"

	"github.com/omkar273/snipple/server/internal/domain/ports"
)

type Use struct {
	Kind ports.QuotaKind
	N    int64
	At   time.Time
}

type Limits struct{ Month, Day int64 }

type Repository interface {
	Reserve(ctx context.Context, u Use, l Limits) (ok bool, err error)
	Record(ctx context.Context, u Use) error
}
