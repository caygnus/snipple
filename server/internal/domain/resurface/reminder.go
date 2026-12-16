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

type ReminderChanges struct {
	SentAt       *time.Time
	RecordStatus *types.RecordStatus
}

type ReminderRepository interface {
	types.Repository[Reminder, ReminderFilter, ReminderChanges]
	CreateMany(ctx context.Context, itemIDs []string, dueAt time.Time) (ids []string, err error)
}

type Device struct {
	ID    uuid.UUID
	Token string
}

type DeviceRepository interface {
	types.Reader[Device, types.BaseFilter]
	Claim(ctx context.Context, token string) error
	Delete(ctx context.Context, token string) error
}

type Digest struct {
	ID       string
	SentAt   time.Time
	ItemIDs  []string
	Channels []string
	Cards    []items.Card
}

type DigestCandidate struct {
	ID      string
	SavedAt time.Time
	Opened  bool
	Related float64
}

type DigestRepository interface {
	types.Reader[Digest, types.BaseFilter]
	Create(ctx context.Context, d Digest) (*Digest, error)
	Candidates(ctx context.Context, now time.Time) ([]DigestCandidate, error)
	AddChannel(ctx context.Context, id, channel string) error
	MarkOpened(ctx context.Context, id string) (first bool, sentAt time.Time, err error)

	DueAllUsers(ctx context.Context, now time.Time) ([]uuid.UUID, error)
}
