package search

import (
	"context"

	"github.com/google/uuid"

	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/ports"
)

type Searcher struct{}

func NewSearcher() *Searcher { return &Searcher{} }

func (*Searcher) Search(context.Context, uuid.UUID, ports.SearchParams) (ports.SearchResult, error) {
	return ports.SearchResult{}, nil
}

func (*Searcher) Related(context.Context, uuid.UUID, string, int) ([]items.Card, error) {
	return nil, nil
}
