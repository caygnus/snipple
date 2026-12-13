// Package items is the items lane's module; Phase A ships a stub of its port.
package items

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/fx"

	"github.com/caygnus/snipple/server/internal/domain/ports"
	ierr "github.com/caygnus/snipple/server/internal/errors"
)

// Saver is the Phase A stub of ports.ItemSaver; its lane replaces the bodies.
type Saver struct{}

// NewSaver builds the stub.
func NewSaver() *Saver { return &Saver{} }

var errNotImplemented = ierr.New(ierr.CodeNotImplemented, "not implemented")

// SaveURL fails until Lane 1 fills the saver.
func (*Saver) SaveURL(context.Context, uuid.UUID, ports.SaveRequest) (ports.SaveResult, error) {
	return ports.SaveResult{}, errNotImplemented
}

// Module provides the items lane's parts; the lane adds its handlers, routes, workers and jobs here.
func Module() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("items", fx.Provide(fx.Annotate(NewSaver, fx.As(new(ports.ItemSaver)))))
}
