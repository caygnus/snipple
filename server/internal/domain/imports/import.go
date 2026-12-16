package imports

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/types"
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

type NewImport struct {
	ID, Platform, Format, Filename, UploadPath string
}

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

type FolderLink struct {
	Folder, CanonicalURL string
}

type PickParams struct {
	PerUser, Total   int
	Include, Exclude []string
	WithCaption      bool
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

type Changes struct {
	Status, Error, UploadPath *string
	Total                     *int
}

type Repository interface {
	types.Reader[Import, types.BaseFilter]
	Create(ctx context.Context, n NewImport) (*Import, error)
	Update(ctx context.Context, id string, c Changes) (*Import, error)

	Lock(ctx context.Context, id string) (*Work, error)
	AddItems(ctx context.Context, importID string, batch []items.NewItem) ([]Placed, error)
	LinkItems(ctx context.Context, links []FolderLink) error
	PausedKeys(ctx context.Context) ([]string, error)

	PickItemsAllUsers(ctx context.Context, p PickParams) ([]Picked, error)
	FinishAllUsers(ctx context.Context) ([]Finished, error)
}
