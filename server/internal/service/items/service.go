// Package items holds the items lane's service; Phase A ships a stub of its port.
package items

import (
	"context"

	"github.com/google/uuid"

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
