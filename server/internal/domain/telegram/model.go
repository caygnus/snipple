package telegram

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrCodeTaken = errors.New("telegram: link code already exists")

type LastItem struct {
	ID, Title string
}

type ReplyItem struct {
	ID, URL, Title, Summary string
	Tags                    []string
	Status, Error           string
	Processed               bool
}

type Repository interface {
	UserForChat(ctx context.Context, chatID int64) (uuid.UUID, error)
	RedeemLinkCode(ctx context.Context, code string, chatID int64) (uuid.UUID, error)
	ReplaceLinkCode(ctx context.Context, code string, expiresAt time.Time) error
	Chat(ctx context.Context) (chatID int64, linked bool, err error)
	ClearChat(ctx context.Context) error
	Timezone(ctx context.Context) (string, error)

	LastItem(ctx context.Context) (*LastItem, error)
	AppendNote(ctx context.Context, itemID, note string) error
	ItemForReply(ctx context.Context, itemID string) (*ReplyItem, error)
}
