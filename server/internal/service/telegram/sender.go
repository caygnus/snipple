package telegram

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/repository/postgres/telegram/dbgen"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/pkg/notifications"
	tgnotify "github.com/omkar273/snipple/server/pkg/notifications/telegram"
)

var (
	errChatGone    = errors.New("telegram: chat is gone")
	errSendNotMade = errors.New("telegram: send failed")
)

type notifier interface {
	Send(ctx context.Context, to notifications.Recipient, m notifications.Message) (notifications.Outcome, error)
	Enabled() bool
}

type Sender struct {
	cfg      *config.Configuration
	pool     *pgxpool.Pool
	notifier notifier
	logger   *zap.Logger
}

func NewSender(p service.Params, client *tgnotify.Sender) *Sender {
	return newSender(p.Config, p.Pool, client, p.Logger)
}

func newSender(cfg *config.Configuration, pool *pgxpool.Pool, n notifier, logger *zap.Logger) *Sender {
	return &Sender{cfg: cfg, pool: pool, notifier: n, logger: logger}
}

func (s *Sender) SendToUser(ctx context.Context, userID uuid.UUID, text string) (bool, error) {
	if !s.notifier.Enabled() {
		return false, nil
	}

	var chat pgtype.Int8

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) (err error) { //nolint:nonamedreturns // the closure assigns the outer result
		chat, err = dbgen.New(tx).ChatForUser(ctx, userID)

		return err
	})
	if err != nil {
		return false, fmt.Errorf("telegram: chat for user: %w", err)
	}

	if !chat.Valid {
		return false, nil
	}

	outcome, err := s.notifier.Send(ctx, recipient(chat.Int64), notifications.Message{Body: text})

	switch outcome {
	case notifications.OutcomeDelivered:
		return true, nil
	case notifications.OutcomeGone:
		return false, s.clearChat(ctx, userID)
	case notifications.OutcomeFailed:
	}

	if err == nil {
		err = errSendNotMade
	}

	return false, err
}

func (s *Sender) SendToChat(ctx context.Context, chatID int64, text string) error {
	outcome, err := s.notifier.Send(ctx, recipient(chatID), notifications.Message{Body: text})

	switch outcome {
	case notifications.OutcomeDelivered:
		return nil
	case notifications.OutcomeGone:
		return errChatGone
	case notifications.OutcomeFailed:
	}

	if err == nil {
		err = errSendNotMade
	}

	return err
}

func (s *Sender) clearChat(ctx context.Context, userID uuid.UUID) error {
	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		return dbgen.New(tx).ClearChat(ctx, userID)
	})
	if err != nil {
		return fmt.Errorf("telegram: clear chat: %w", err)
	}

	s.logger.Info("telegram_chat_cleared", zap.String("user_id", userID.String()))

	return nil
}

func recipient(chatID int64) notifications.Recipient {
	return notifications.Recipient{Channel: "telegram", Address: strconv.FormatInt(chatID, 10)}
}
