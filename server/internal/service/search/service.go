// Package search holds the search lane's service; Phase A ships a stub of its port.
package search

import (
	"context"

	"github.com/google/uuid"

	"github.com/caygnus/snipple/server/internal/domain/items"
	"github.com/caygnus/snipple/server/internal/domain/ports"
)

// Searcher is the Phase A stub of ports.Searcher; its lane replaces the bodies.
type Searcher struct{}

// NewSearcher builds the stub.
func NewSearcher() *Searcher { return &Searcher{} }

// Search finds nothing until Lane 1 fills the searcher.
func (*Searcher) Search(context.Context, uuid.UUID, ports.SearchParams) (ports.SearchResult, error) {
	return ports.SearchResult{}, nil
}

// Related finds nothing until Lane 1 fills the searcher.
func (*Searcher) Related(context.Context, uuid.UUID, string, int) ([]items.Card, error) {
	return nil, nil
}
