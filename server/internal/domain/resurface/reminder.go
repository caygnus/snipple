package resurface

import (
	"time"

	"github.com/omkar273/snipple/server/internal/domain/items"
)

type Reminder struct {
	ID     string
	ItemID string
	DueAt  time.Time
	SentAt *time.Time
	Card   items.Card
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
