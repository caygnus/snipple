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
