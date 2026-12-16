package collections

import (
	"context"
	"time"

	"github.com/google/uuid"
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

type Repository interface {
	List(ctx context.Context, userID uuid.UUID) ([]Collection, error)
	Create(ctx context.Context, userID uuid.UUID, id, name string) (*Collection, error)
	Rename(ctx context.Context, userID uuid.UUID, id, name string) (*Collection, error)
	Archive(ctx context.Context, userID uuid.UUID, id string) error
	AddItems(ctx context.Context, userID uuid.UUID, id string, itemIDs []string) error
	RemoveItem(ctx context.Context, userID uuid.UUID, id, itemID string) error
	Publish(ctx context.Context, userID uuid.UUID, id, slug string) (*Collection, error)
	Unpublish(ctx context.Context, userID uuid.UUID, id string) (*Collection, error)
	OutcomeRows(ctx context.Context, userID uuid.UUID, id string) ([]OutcomeRow, error)
}
