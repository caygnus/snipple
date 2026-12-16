package quota

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/omkar273/snipple/server/internal/domain/ports"
)

type Use struct {
	Kind ports.QuotaKind
	N    int64
	At   time.Time
}

type Repository interface {
	Reserve(ctx context.Context, u Use, limit int64) (ok bool, err error)
	Record(ctx context.Context, u Use) error
	OverQuotaAllUsers(ctx context.Context) ([]uuid.UUID, error)
}
