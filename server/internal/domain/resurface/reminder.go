package resurface

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/omkar273/snipple/server/internal/domain/items"
)

type Reminder struct {
	ID     string
	ItemID string
	DueAt  time.Time
	SentAt *time.Time
	Card   items.Card
}

type DueReminder struct {
	ItemID string
	Title  string
	URL    string
}

type Device struct {
	ID    uuid.UUID
	Token string
}

type DigestCandidate struct {
	ID      string
	SavedAt time.Time
	Opened  bool
	Related float64
}

type Digest struct {
	ID      string
	SentAt  time.Time
	ItemIDs []string
	Cards   []items.Card
}

type DigestRecord struct {
	ID       string
	ItemIDs  []string
	Channels []string
}

type DigestItem struct {
	ID    string
	Title string
	URL   string
}

type Repository interface {
	CreateReminder(ctx context.Context, id, itemID string, dueAt time.Time) (*Reminder, error)
	ListReminders(ctx context.Context) ([]Reminder, error)
	ArchiveReminder(ctx context.Context, id string) error
	UnsentReminder(ctx context.Context, id string) (*DueReminder, error)
	MarkReminderSent(ctx context.Context, id string) error

	ClaimDevice(ctx context.Context, token string) error
	ListActiveDevices(ctx context.Context) ([]Device, error)
	ArchiveDevice(ctx context.Context, token string) error
	ArchiveDeviceByID(ctx context.Context, id uuid.UUID) error

	UsersDueForDigest(ctx context.Context, now time.Time) ([]uuid.UUID, error)
	DigestCandidates(ctx context.Context, now time.Time) ([]DigestCandidate, error)
	InsertDigest(ctx context.Context, id string, itemIDs []string) (*DigestRecord, error)
	RecentDigest(ctx context.Context, now time.Time) (recent *DigestRecord, found bool, err error)
	DigestItems(ctx context.Context, ids []string) ([]DigestItem, error)
	AddDigestChannel(ctx context.Context, id, channel string) error
	LatestDigest(ctx context.Context) (*Digest, error)
	MarkDigestOpened(ctx context.Context, id string) (first bool, sentAt time.Time, err error)
}
