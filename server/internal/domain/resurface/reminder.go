package resurface

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/types"
)

type Reminder struct {
	ID     string
	ItemID string
	DueAt  time.Time
	SentAt *time.Time
	Card   items.Card
}

type ReminderState string

const (
	ReminderSent   ReminderState = "sent"
	ReminderUnsent ReminderState = "unsent"
)

type ReminderFilter struct {
	types.BaseFilter

	State ReminderState
}

type ReminderRepository interface {
	List(ctx context.Context, f ReminderFilter) (*types.Page[Reminder], error)
	Count(ctx context.Context, f ReminderFilter) (int, error)
	Create(ctx context.Context, id, itemID string, dueAt time.Time) (*Reminder, error)
	Archive(ctx context.Context, id string) error
	MarkSent(ctx context.Context, id string) error
}

type Device struct {
	ID    uuid.UUID
	Token string
}

type DeviceRepository interface {
	List(ctx context.Context, f types.BaseFilter) (*types.Page[Device], error)
	Count(ctx context.Context, f types.BaseFilter) (int, error)
	Claim(ctx context.Context, token string) error
	Archive(ctx context.Context, token string) error
}

type Digest struct {
	ID       string
	SentAt   time.Time
	ItemIDs  []string
	Channels []string
	Cards    []items.Card
}

type DigestFilter struct {
	types.BaseFilter

	SentAfter *time.Time
}

type DigestCandidate struct {
	ID      string
	SavedAt time.Time
	Opened  bool
	Related float64
}

type DigestRepository interface {
	List(ctx context.Context, f DigestFilter) (*types.Page[Digest], error)
	Count(ctx context.Context, f DigestFilter) (int, error)
	UsersDue(ctx context.Context, now time.Time) ([]uuid.UUID, error)
	Candidates(ctx context.Context, now time.Time) ([]DigestCandidate, error)
	Insert(ctx context.Context, id string, itemIDs []string) (*Digest, error)
	AddChannel(ctx context.Context, id, channel string) error
	MarkOpened(ctx context.Context, id string) (first bool, sentAt time.Time, err error)
}
