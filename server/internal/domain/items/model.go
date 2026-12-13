package items

import (
	"time"

	"github.com/omkar273/snipple/server/pkg/sources"
)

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
