package resurface

import (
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
	Related float64 //nolint:forbidigo // a cosine similarity, not money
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
