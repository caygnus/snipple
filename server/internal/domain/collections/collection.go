package collections

import (
	"context"
	"time"

	"github.com/omkar273/snipple/server/internal/types"
)

type Collection struct {
	ID         string
	Name       string
	Origin     string
	ItemCount  int
	PublicSlug string
	Outcomes   []string
	CreatedAt  time.Time
}

type Place struct {
	Name, Address, City, Country string
}

type OutcomeRow struct {
	ItemID      string
	Ingredients []string
	Places      []Place
}

type ListFilter struct {
	types.BaseFilter

	Names   []string
	Origins []string
}

type Changes struct {
	Name         *string
	PublicSlug   *string
	RecordStatus *types.RecordStatus
}

type AddedBy string

const (
	AddedByUser   AddedBy = "user"
	AddedByAuto   AddedBy = "auto"
	AddedByImport AddedBy = "import"
)

type Repository interface {
	types.Repository[Collection, ListFilter, Changes]
	CreateMissing(ctx context.Context, names []string, origin AddedBy) error

	AddItems(ctx context.Context, id string, itemIDs []string) (added int, err error)
	AddItemByName(ctx context.Context, itemID string, names []string, addedBy AddedBy) (added int, err error)
	RemoveItem(ctx context.Context, id, itemID string) error
	OutcomeRows(ctx context.Context, id string) ([]OutcomeRow, error)
}
