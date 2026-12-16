package search

import (
	"context"

	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/pkg/hybridsearch"
)

type Query struct {
	items.Filter

	Mode   hybridsearch.Mode
	Text   string
	Vector []float32
	Limit  int
}

type Result struct {
	Items  []items.Card
	Scores []float64
}

type Repository interface {
	Search(ctx context.Context, q Query) (*Result, error)
	Related(ctx context.Context, itemID string, limit int) ([]items.Card, error)
}
