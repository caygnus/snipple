package imports

import "time"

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
