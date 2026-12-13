// Package telegram holds the telegram lane's service; Phase A ships a stub of its port.
package telegram

import (
	"context"

	"github.com/google/uuid"
)

// Sender is the Phase A stub of ports.TelegramSender; its lane replaces the bodies.
type Sender struct{}

// NewSender builds the stub.
func NewSender() *Sender { return &Sender{} }

// SendToUser sends nothing until Lane 3 fills the sender.
func (*Sender) SendToUser(context.Context, uuid.UUID, string) (bool, error) { return false, nil }
