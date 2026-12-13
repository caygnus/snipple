// Package search is the search lane's module; Phase A ships a stub of its port.
package search

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/fx"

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

// Module provides the search lane's parts; the lane adds its handlers, routes, workers and jobs here.
func Module() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("search", fx.Provide(fx.Annotate(NewSearcher, fx.As(new(ports.Searcher)))))
}
