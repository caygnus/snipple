package telegram

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/go-telegram/bot"
	"go.uber.org/fx"

	"github.com/omkar273/snipple/server/pkg/notifications"
)

const (
	channel = "telegram"
	MaxText = 4000
)

var (
	ErrDisabled = errors.New("telegram: no bot token")
	errChannel  = errors.New("telegram: unsupported channel")
	errChat     = errors.New("telegram: address is not a chat id")
)

type Config struct{ Token, ServerURL string }

type Sender struct {
	bot   *bot.Bot
	token string
}

var _ notifications.Sender = (*Sender)(nil)

func New(c Config) (*Sender, error) {
	if c.Token == "" {
		return &Sender{}, nil
	}

	opts := []bot.Option{bot.WithSkipGetMe()}
	if c.ServerURL != "" {
		opts = append(opts, bot.WithServerURL(c.ServerURL))
	}

	b, err := bot.New(c.Token, opts...)
	if err != nil {
		return nil, fmt.Errorf("telegram: new bot: %s", strings.ReplaceAll(err.Error(), c.Token, "<token>")) //nolint:err113 // the library error can carry the token
	}

	return &Sender{bot: b, token: c.Token}, nil
}

func (s *Sender) Enabled() bool { return s.bot != nil }

func (s *Sender) Send(ctx context.Context, to notifications.Recipient, m notifications.Message) (notifications.Outcome, error) {
	if !s.Enabled() {
		return notifications.OutcomeFailed, ErrDisabled
	}

	if to.Channel != channel {
		return notifications.OutcomeFailed, fmt.Errorf("%w %q", errChannel, to.Channel)
	}

	chat, err := strconv.ParseInt(to.Address, 10, 64)
	if err != nil {
		return notifications.OutcomeFailed, errChat
	}

	text := m.Body
	if m.Title != "" {
		text = m.Title + "\n\n" + m.Body
	}

	_, err = s.bot.SendMessage(ctx, &bot.SendMessageParams{ChatID: chat, Text: CapText(text)})

	switch {
	case err == nil:
		return notifications.OutcomeDelivered, nil
	case errors.Is(err, bot.ErrorForbidden):
		return notifications.OutcomeGone, nil
	}

	return notifications.OutcomeFailed, fmt.Errorf("telegram: send: %s", strings.ReplaceAll(err.Error(), s.token, "<token>")) //nolint:err113 // the library masks the token only inside *url.Error
}

func CapText(s string) string {
	n := 0

	for i, r := range s {
		n += utf16.RuneLen(r)
		if n > MaxText {
			return s[:i]
		}
	}

	return s
}

func Module() fx.Option { return fx.Module("notify-telegram", fx.Provide(New)) } //nolint:ireturn // fx modules are only available as fx.Option
