// Package telegram is the telegram lane's module; Phase A ships a stub of its port.
package telegram

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/fx"

	"github.com/caygnus/snipple/server/internal/domain/ports"
)

// Sender is the Phase A stub of ports.TelegramSender; its lane replaces the bodies.
type Sender struct{}

// NewSender builds the stub.
func NewSender() *Sender { return &Sender{} }

// SendToUser sends nothing until Lane 3 fills the sender.
func (*Sender) SendToUser(context.Context, uuid.UUID, string) (bool, error) { return false, nil }

// Module provides the telegram lane's parts; the lane adds its handlers, routes, workers and jobs here.
func Module() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Module("telegram", fx.Provide(fx.Annotate(NewSender, fx.As(new(ports.TelegramSender)))))
}
