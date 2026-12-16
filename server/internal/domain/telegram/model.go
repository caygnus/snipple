package telegram

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrCodeTaken = errors.New("telegram: link code already exists")

type Repository interface {
	UserForChatAllUsers(ctx context.Context, chatID int64) (uuid.UUID, error)
	RedeemLinkCodeAllUsers(ctx context.Context, code string, chatID int64) (uuid.UUID, error)
	ReplaceLinkCode(ctx context.Context, code string, expiresAt time.Time) error
	Chat(ctx context.Context) (chatID int64, linked bool, err error)
	ClearChat(ctx context.Context) error
	Timezone(ctx context.Context) (string, error)
	AppendNote(ctx context.Context, itemID, note string) error
}
