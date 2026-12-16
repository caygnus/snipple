package telegram

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/go-telegram/bot/models"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/testdb"
	tgnotify "github.com/omkar273/snipple/server/pkg/notifications/telegram"
	"github.com/omkar273/snipple/server/pkg/notifications/telegram/telegramtest"
)

const pollWait = 5 * time.Second

type loop struct {
	*rig
	api *telegramtest.API
	p   *Poller
}

func newLoop(t *testing.T) *loop {
	t.Helper()

	r := newRig(t)
	api := telegramtest.New(t, r.h.cfg.Telegram.BotToken)

	n, err := tgnotify.New(tgnotify.Config{Token: r.h.cfg.Telegram.BotToken, ServerURL: api.URL()})
	require.NoError(t, err)

	p := newPollerWithURL(r.h.cfg, r.h, newSender(r.h.cfg, r.env.Pool, n, zap.NewNop()), analytics.Nop(), r.h.logger, api.URL())
	p.tracker = r.tr

	return &loop{rig: r, api: api, p: p}
}

func (l *loop) run(t *testing.T) {
	t.Helper()

	require.NoError(t, l.p.Start(t.Context()))
	t.Cleanup(func() { _ = l.p.Stop(context.WithoutCancel(t.Context())) })
}

func (*loop) say(chat int64, id int, text string) models.Update {
	return models.Update{ID: int64(id), Message: &models.Message{ID: id, From: &models.User{ID: chat}, Chat: models.Chat{ID: chat, Type: models.ChatTypePrivate}, Text: text}}
}

func (l *loop) texts() []string {
	return lo.Map(l.api.Sent(), func(s telegramtest.Sent, _ int) string { return s.Text })
}

func (l *loop) waitSent(t *testing.T, n int) []string {
	t.Helper()

	require.Eventually(t, func() bool { return len(l.api.Sent()) >= n }, pollWait, 20*time.Millisecond)

	return l.texts()
}

func TestLoopSurvivesFailedProgressNote(t *testing.T) {
	l := newLoop(t)
	l.api.FailNext("sendMessage", 500, "nope", 0)
	l.api.QueueUpdates(l.say(l.chat, 1, "https://a.com/ok"))
	l.run(t)

	assert.Equal(t, []string{"Saved: https://a.com/ok"}, l.waitSent(t, 1))
	assert.Len(t, l.saver.Calls, 1)
}

func TestLoopReportsErrorsAndContinues(t *testing.T) {
	l := newLoop(t)
	l.saver.PanicOn = urlBoom
	l.api.QueueUpdates(l.say(l.chat, 1, urlBoom), l.say(l.chat, 2, "https://a.com/ok"))
	l.run(t)

	assert.Equal(t, []string{"Saving...", panicText, "Saving...", "Saved: https://a.com/ok"}, l.waitSent(t, 4))
}

func TestLoopNeverRepliesToStrangersEvenOnError(t *testing.T) {
	l := newLoop(t)
	l.saver.PanicOn = urlBoom
	l.api.QueueUpdates(l.say(l.chat+1, 1, urlBoom))
	l.run(t)

	assert.Equal(t, []string{l.h.linkText()}, l.waitSent(t, 1))
	assert.Empty(t, l.saver.Calls)
	assert.Empty(t, l.tr.errorTags())
}

func TestLoopIgnoresGroupChat(t *testing.T) {
	l := newLoop(t)
	u := l.say(l.chat, 1, "https://a.com/x")
	u.Message.Chat.Type = models.ChatTypeGroup
	l.api.QueueUpdates(u, l.say(l.chat, 2, "/find x"))
	l.run(t)

	assert.Equal(t, []string{"Nothing found"}, l.waitSent(t, 1))
	assert.Empty(t, l.saver.Calls)
}

func TestPollRecoversAfterErrors(t *testing.T) {
	l := newLoop(t)

	for range 3 {
		l.api.FailNext("getUpdates", 502, "bad gateway", 0)
	}

	l.api.QueueUpdates(l.say(l.chat, 1, "/find x"))
	l.run(t)

	assert.Equal(t, []string{"Nothing found"}, l.waitSent(t, 1))
	assert.Len(t, l.logs.FilterMessage(logPollFailed).All(), 3)
	assert.Equal(t, []map[string]string{{"component": componentPoll}}, l.tr.errorTags())
}

func TestErrorsHandlerRedactsToken(t *testing.T) {
	l := newLoop(t)
	tok := l.h.cfg.Telegram.BotToken

	l.p.onError(fmt.Errorf("x https://api.telegram.org/bot%s/getUpdates", tok)) //nolint:err113 // a throwaway error carrying the token

	entries := l.logs.FilterMessage(logPollFailed).All()
	require.Len(t, entries, 1)
	assert.Contains(t, entries[0].ContextMap()["error"], tokenRedaction)
	assert.NotContains(t, fmt.Sprint(entries[0].ContextMap()), tok)
	assert.NotContains(t, fmt.Sprint(l.tr.errorTags()), tok)
}

func TestNoMessageTextInLogs(t *testing.T) {
	l := newLoop(t)
	l.search.Results = nil
	l.env.NewItem(t, l.user, testdb.Item{Title: itemThing})
	l.api.QueueUpdates(l.say(l.chat, 1, "https://a.com/secret-link"), l.say(l.chat, 2, "my private note text"))
	l.run(t)
	l.waitSent(t, 3)

	assert.NotEmpty(t, l.logs.All())

	for _, e := range l.logs.All() {
		line := fmt.Sprint(e.Message, e.ContextMap())
		assert.NotContains(t, line, "a.com")
		assert.NotContains(t, line, "private note")
	}
}
