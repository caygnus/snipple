package export

import (
	"context"
	"time"

	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/types"
)

type User struct {
	Timezone      string
	DigestEnabled bool
	DigestDay     int
	DigestHour    int
	Plan          string
}

type Collection struct {
	ID, Name   string
	PublicSlug *string
	CreatedAt  time.Time
	ItemIDs    []string
}

type Reminder struct {
	ID, ItemID string
	DueAt      time.Time
	SentAt     *time.Time
}

type Repository interface {
	User(ctx context.Context) (*User, error)
	Items(ctx context.Context, f types.BaseFilter) (*types.Page[items.Detail], error)
	Collections(ctx context.Context) ([]Collection, error)
	Reminders(ctx context.Context) ([]Reminder, error)
}

type Sink interface {
	Start(u User) error
	Page(page []items.Detail) error
	Finish(collections []Collection, reminders []Reminder) error
}
