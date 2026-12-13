// Package items holds the item entities. They carry no HTTP or database types.
package items

import (
	"time"

	"github.com/caygnus/snipple/server/pkg/sources"
)

// Card is an item as a list shows it; the API's ItemCard is built from it.
type Card struct {
	ID           string
	URL          string
	Platform     string
	Kind         string
	Author       *sources.Author
	SavedAt      time.Time
	OpenedAt     *time.Time
	Title        string
	Summary      string
	Tags         []string
	ThumbnailURL string
	Sensitive    bool
	Status       string
	Depth        string
	Note         string
	SourceGoneAt *time.Time
}
