package telegram_test

import (
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omkar273/snipple/server/pkg/notifications"
	"github.com/omkar273/snipple/server/pkg/notifications/telegram"
	"github.com/omkar273/snipple/server/pkg/notifications/telegram/telegramtest"
)

const token = "123:SECRET"

func units(s string) int { return len(utf16.Encode([]rune(s))) }

func newSender(t *testing.T) (*telegram.Sender, *telegramtest.API) {
	t.Helper()

	api := telegramtest.New(t, token)
	s, err := telegram.New(telegram.Config{Token: token, ServerURL: api.URL()})
	require.NoError(t, err)

	return s, api
}

func to(chat string) notifications.Recipient {
	return notifications.Recipient{Channel: "telegram", Address: chat}
}

func TestCapReplyUTF16(t *testing.T) {
	emoji := telegram.CapText(strings.Repeat("😀", 3000))
	assert.Len(t, []rune(emoji), 2000)
	assert.Equal(t, telegram.MaxText, units(emoji))

	assert.Equal(t, telegram.MaxText, units(telegram.CapText(strings.Repeat("a", 5000))))
	assert.Equal(t, "0123456789", telegram.CapText("0123456789"))
}

func TestSendCapsLength(t *testing.T) {
	s, api := newSender(t)

	out, err := s.Send(t.Context(), to("777"), notifications.Message{Body: strings.Repeat("a", 5000)})
	require.NoError(t, err)
	assert.Equal(t, notifications.OutcomeDelivered, out)

	sent := api.Sent()
	require.Len(t, sent, 1)
	assert.Equal(t, telegram.MaxText, units(sent[0].Text))
}

func TestSendIsPlainText(t *testing.T) {
	s, api := newSender(t)

	_, err := s.Send(t.Context(), to("777"), notifications.Message{Title: "Digest", Body: "*Buy* <b>now</b>"})
	require.NoError(t, err)

	sent := api.Sent()
	require.Len(t, sent, 1)
	assert.Equal(t, int64(777), sent[0].ChatID)
	assert.Equal(t, "Digest\n\n*Buy* <b>now</b>", sent[0].Text)
	assert.False(t, sent[0].HasParseMode)
}

func TestSendBlockedIsGone(t *testing.T) {
	s, api := newSender(t)
	api.FailNext("sendMessage", 403, "Forbidden: bot was blocked by the user", 0)

	out, err := s.Send(t.Context(), to("777"), notifications.Message{Body: "hi"})
	require.NoError(t, err)
	assert.Equal(t, notifications.OutcomeGone, out)
}

func TestSendErrorRedactsToken(t *testing.T) {
	api := telegramtest.New(t, token)
	url := api.URL()
	api.FailNext("sendMessage", 500, "boom "+token, 0)

	s, err := telegram.New(telegram.Config{Token: token, ServerURL: url})
	require.NoError(t, err)

	out, err := s.Send(t.Context(), to("777"), notifications.Message{Body: "hi"})
	require.Error(t, err)
	assert.Equal(t, notifications.OutcomeFailed, out)
	assert.NotContains(t, err.Error(), "SECRET")
}

func TestDisabledAndBadRecipientSendNothing(t *testing.T) {
	off, err := telegram.New(telegram.Config{})
	require.NoError(t, err)
	assert.False(t, off.Enabled())

	out, err := off.Send(t.Context(), to("777"), notifications.Message{Body: "hi"})
	require.ErrorIs(t, err, telegram.ErrDisabled)
	assert.Equal(t, notifications.OutcomeFailed, out)

	s, api := newSender(t)

	for _, r := range []notifications.Recipient{{Channel: "fcm", Address: "777"}, to("abc")} {
		out, err := s.Send(t.Context(), r, notifications.Message{Body: "hi"})
		require.Error(t, err)
		assert.Equal(t, notifications.OutcomeFailed, out)
	}

	assert.Zero(t, api.Calls("sendMessage"))
}
