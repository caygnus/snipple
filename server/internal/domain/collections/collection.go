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

	Names     []string
	Origins   []string
	WithItems bool
}

type Repository interface {
	List(ctx context.Context, f ListFilter) (*types.Page[Collection], error)
	Count(ctx context.Context, f ListFilter) (int, error)
	Create(ctx context.Context, id, name string) (*Collection, error)
	Rename(ctx context.Context, id, name string) (*Collection, error)
	Archive(ctx context.Context, id string) error
	AddItems(ctx context.Context, id string, itemIDs []string) error
	RemoveItem(ctx context.Context, id, itemID string) error
	Publish(ctx context.Context, id, slug string) (*Collection, error)
	Unpublish(ctx context.Context, id string) (*Collection, error)
	OutcomeRows(ctx context.Context, id string) ([]OutcomeRow, error)
}
