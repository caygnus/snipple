package imports

import (
	"time"

	"github.com/google/uuid"
)

type Import struct {
	ID         string
	Platform   string
	Format     string
	Filename   string
	Status     string
	Error      string
	CreatedAt  time.Time
	FinishedAt *time.Time
	Total      int
	Searchable int
	Failed     int
}

func (i Import) Waiting() int { return i.Total - i.Searchable - i.Failed }

type Work struct {
	Platform   string
	Format     string
	Filename   string
	Status     string
	UploadPath string
}

type Placed struct {
	ID           string
	CanonicalURL string
	Restored     bool
}

type Picked struct {
	ItemID   string
	UserID   uuid.UUID
	Platform string
}

type Finished struct {
	ImportID string
	UserID   uuid.UUID
	Platform string
	Count    int
	Failed   int
}
