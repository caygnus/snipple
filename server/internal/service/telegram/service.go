package telegram

import (
	"context"

	"github.com/google/uuid"
)

type Sender struct{}

func NewSender() *Sender { return &Sender{} }

func (*Sender) SendToUser(context.Context, uuid.UUID, string) (bool, error) { return false, nil }
