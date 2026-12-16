package ask

import (
	"context"
	"time"

	"github.com/omkar273/snipple/server/internal/domain/items"
)

type Item struct {
	ID           string
	Title        string
	AuthorName   string
	AuthorHandle string
	Platform     string
	SavedAt      time.Time
	Summary      string
	KeyPoints    []string
	Note         string
	Caption      string
	Transcript   string
	OCRText      string
	PageText     string
}

type Citation struct {
	N    int
	Card items.Card
}

type Answer struct {
	Text      string
	Citations []Citation
	Fallback  []items.Card
	FellBack  bool
	OverQuota bool
}

type Repository interface {
	Items(ctx context.Context, ids []string) ([]Item, error)
}
