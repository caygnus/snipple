package items

import (
	"context"

	"github.com/google/uuid"

	"github.com/omkar273/snipple/server/internal/domain/ports"
	ierr "github.com/omkar273/snipple/server/internal/errors"
)

type Saver struct{}

func NewSaver() *Saver { return &Saver{} }

var errNotImplemented = ierr.New(ierr.CodeNotImplemented, "not implemented")

func (*Saver) SaveURL(context.Context, uuid.UUID, ports.SaveRequest) (ports.SaveResult, error) {
	return ports.SaveResult{}, errNotImplemented
}
