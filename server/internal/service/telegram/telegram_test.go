package telegram

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-telegram/bot/models"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/domain/ports/portstest"
	"github.com/omkar273/snipple/server/internal/testdb"
	tgnotify "github.com/omkar273/snipple/server/pkg/notifications/telegram"
	"github.com/omkar273/snipple/server/pkg/notifications/telegram/telegramtest"
	"github.com/omkar273/snipple/server/pkg/sources"
	"github.com/omkar273/snipple/server/pkg/sources/builtin"
)

const (
	itemThing = "Thing"
	urlA1     = "https://a.com/1"
	urlBoom   = "https://a.com/boom"
)

var errBoom = errors.New("boom")

type recTracker struct {
	mu     sync.Mutex
	Errors []map[string]string
	Events []string
}

func (r *recTracker) Track(_ context.Context, _ uuid.UUID, event string, _ map[string]any) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.Events = append(r.Events, event)
}

func (r *recTracker) CaptureError(_ context.Context, _ error, tags map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.Errors = append(r.Errors, tags)
}

func (r *recTracker) errorTags() []map[string]string {
	r.mu.Lock()
	defer r.mu.Unlock()

	return append([]map[string]string(nil), r.Errors...)
}

type rig struct {
	env    *testdb.Env
	h      *Handler
	saver  *portstest.FakeSaver
	search *portstest.FakeSearcher
	tr     *recTracker
	logs   *observer.ObservedLogs
	user   uuid.UUID
	chat   int64
}

func newConfig() *config.Configuration {
	cfg := &config.Configuration{}
	cfg.Search.DefaultMode = "hybrid"
	cfg.Server.PublicURL = "https://snipple.example.test"
	cfg.Telegram.BotToken = "123:SECRET"

	return cfg
}

func newRig(t *testing.T) *rig {
	t.Helper()

	env := testdb.New(t)

	rc, err := river.NewClient(riverpgxv5.New(env.Pool), &river.Config{Schema: "river"})
	require.NoError(t, err)

	core, logs := observer.New(zap.DebugLevel)
	saver, search, tr := &portstest.FakeSaver{}, &portstest.FakeSearcher{}, &recTracker{}

	h := &Handler{
		cfg: newConfig(), pool: env.Pool, registry: builtin.New(sources.Config{}), saver: saver, searcher: search,
		riverClient: rc, tracker: tr, logger: zap.New(core), now: time.Now,
	}

	r := &rig{env: env, h: h, saver: saver, search: search, tr: tr, logs: logs, user: env.NewUser(t).ID, chat: rand.Int64N(1 << 40)} //nolint:gosec // a unique chat id, not security
	_, err = env.Owner.Exec(t.Context(), `update app.users set telegram_chat_id = $1 where id = $2`, r.chat, r.user)
	require.NoError(t, err)

	return r
}

func (r *rig) say(t *testing.T, text string) (reply string, progress int) {
	t.Helper()

	reply = r.h.Handle(t.Context(), Incoming{ChatID: r.chat, FromID: r.chat, Private: true, Text: text}, func() { progress++ })

	return reply, progress
}

func (r *rig) note(t *testing.T, item string) string {
	t.Helper()

	var note *string
	require.NoError(t, r.env.Owner.QueryRow(t.Context(), `select note from app.items where id = $1`, item).Scan(&note))

	return lo.FromPtr(note)
}

type stubSaver struct{ res ports.SaveResult }

func (s stubSaver) SaveURL(context.Context, uuid.UUID, ports.SaveRequest) (ports.SaveResult, error) {
	return s.res, nil
}

func cards(n int) []items.Card {
	return lo.Times(n, func(i int) items.Card {
		return items.Card{Title: fmt.Sprintf("Stripe pricing %d", i), URL: fmt.Sprintf("https://example.com/%d", i)}
	})
}

func TestStrangerGetsOnlyLinkText(t *testing.T) {
	r := newRig(t)
	h := *r.h

	reply := h.Handle(t.Context(), Incoming{ChatID: rand.Int64N(1 << 40), Private: true, Text: "https://x.com/a/status/1"}, func() { t.Fatal("progress called") }) //nolint:gosec // an unlinked chat id

	assert.True(t, strings.HasPrefix(reply, "This chat isn't linked"))
	assert.Empty(t, r.saver.Calls)
}

func TestGroupChatIgnored(t *testing.T) {
	r := newRig(t)
	item := r.env.NewItem(t, r.user, testdb.Item{Title: itemThing})

	for _, text := range []string{"/find x", urlA1, "a plain note", "/remind 1"} {
		reply := r.h.Handle(t.Context(), Incoming{ChatID: r.chat, Private: false, Text: text}, func() {})
		assert.Empty(t, reply, text)
	}

	assert.Empty(t, r.saver.Calls)
	assert.Empty(t, r.search.Calls)
	assert.Empty(t, r.note(t, item))
}

func TestStartWithCodeLinks(t *testing.T) {
	r := newRig(t)
	other := r.env.NewUser(t).ID
	code := strings.ToUpper(uuid.NewString()[:8])

	_, err := r.env.Owner.Exec(t.Context(), `insert into app.telegram_link_codes (code, user_id, expires_at) values ($1, $2, now() + interval '15 minutes')`, code, other)
	require.NoError(t, err)

	reply, _ := r.say(t, "/start "+code)
	assert.True(t, strings.HasPrefix(reply, "Linked to your Snipple account."))

	reply, _ = r.say(t, "/start "+code)
	assert.Equal(t, badCodeText, reply)
}

func TestFindReturnsTop3WithLinks(t *testing.T) {
	r := newRig(t)
	r.search.Results = []ports.SearchResult{{Items: cards(5)}}

	reply, _ := r.say(t, "/find stripe")

	lines := strings.Split(reply, "\n")
	require.Len(t, lines, 6)
	assert.True(t, strings.HasPrefix(lines[0], "1. Stripe pricing"))
	assert.True(t, strings.HasPrefix(lines[1], "https://example.com/"))
	require.Len(t, r.search.Calls, 1)
	assert.Equal(t, "hybrid", r.search.Calls[0].Params.Mode)
	assert.Equal(t, 3, r.search.Calls[0].Params.Limit)
	assert.Equal(t, r.user, r.search.Calls[0].UserID)
}

func TestFindNoResults(t *testing.T) {
	r := newRig(t)

	reply, _ := r.say(t, "/find nothing")
	assert.Equal(t, "Nothing found", reply)
}

func TestFindUsage(t *testing.T) {
	r := newRig(t)

	reply, _ := r.say(t, "/find")
	assert.Contains(t, reply, "/find")
	assert.Empty(t, r.search.Calls)
}

func TestHelp(t *testing.T) {
	r := newRig(t)

	reply, _ := r.say(t, "/start")
	assert.Equal(t, helpText, reply)
}

func TestUnknownCommandsAndBotname(t *testing.T) {
	r := newRig(t)
	r.search.Results = []ports.SearchResult{{Items: cards(1)}}
	item := r.env.NewItem(t, r.user, testdb.Item{Title: itemThing})

	reply, _ := r.say(t, "/find@snipple_bot stripe")
	assert.True(t, strings.HasPrefix(reply, "1. "))

	reply, _ = r.say(t, "/settings")
	assert.Equal(t, helpText, reply)
	assert.Empty(t, r.note(t, item))
}

func TestPlainTextBecomesNoteOnLastSave(t *testing.T) {
	r := newRig(t)
	item := r.env.NewItem(t, r.user, testdb.Item{Title: itemThing})

	reply, progress := r.say(t, "from the podcast")
	assert.Equal(t, "Note added to: Thing", reply)
	assert.Zero(t, progress)
	assert.Equal(t, "from the podcast", r.note(t, item))

	_, _ = r.say(t, "second")
	assert.Equal(t, "from the podcast\nsecond", r.note(t, item))

	var queued int
	require.NoError(t, r.env.Owner.QueryRow(t.Context(), `select count(*) from river.river_job where kind = $1 and args->>'user_id' = $2`, jobs.KindReembed, r.user.String()).Scan(&queued))
	assert.Equal(t, 1, queued)
}

func TestNoteWithoutSaves(t *testing.T) {
	r := newRig(t)

	reply, _ := r.say(t, "a lonely note")
	assert.Contains(t, reply, "No saves yet")
}

func TestIsolationNoteOnlyOwnItems(t *testing.T) {
	r := newRig(t)
	other := r.env.NewUser(t).ID
	mine := r.env.NewItem(t, r.user, testdb.Item{Title: "Mine", SavedAt: time.Now().Add(-time.Hour)})
	theirs := r.env.NewItem(t, other, testdb.Item{Title: "Theirs", SavedAt: time.Now()})

	reply, _ := r.say(t, "hello")
	assert.Equal(t, "Note added to: Mine", reply)
	assert.Equal(t, "hello", r.note(t, mine))
	assert.Empty(t, r.note(t, theirs))
}

func TestArchivedNewestItemSkippedForNote(t *testing.T) {
	r := newRig(t)
	old := r.env.NewItem(t, r.user, testdb.Item{Title: "Old", SavedAt: time.Now().Add(-time.Hour)})
	archived := r.env.NewItem(t, r.user, testdb.Item{Title: "New", SavedAt: time.Now(), Archived: true})

	reply, _ := r.say(t, "hello")
	assert.Equal(t, "Note added to: Old", reply)
	assert.Equal(t, "hello", r.note(t, old))
	assert.Empty(t, r.note(t, archived))

	_, err := r.env.Owner.Exec(t.Context(), `update app.items set record_status = 'archived' where id = $1`, old)
	require.NoError(t, err)

	reply, _ = r.say(t, "again")
	assert.Equal(t, noSavesText, reply)
}

func TestRemindCreatesReminderAndJob(t *testing.T) {
	r := newRig(t)
	item := r.env.NewItem(t, r.user, testdb.Item{Title: itemThing})

	reply, _ := r.say(t, "/remind 3")
	assert.True(t, strings.HasPrefix(reply, "I'll remind you about Thing on "))

	var reminders, jobsQueued int
	require.NoError(t, r.env.Owner.QueryRow(t.Context(), `select count(*) from app.reminders where item_id = $1`, item).Scan(&reminders))
	require.NoError(t, r.env.Owner.QueryRow(t.Context(), `select count(*) from river.river_job where kind = $1 and args->>'user_id' = $2`, jobs.KindSendReminder, r.user.String()).Scan(&jobsQueued))
	assert.Equal(t, 1, reminders)
	assert.Equal(t, 1, jobsQueued)
	assert.Equal(t, []string{"reminder_set"}, r.tr.Events)

	reply, _ = r.say(t, "/remind 0")
	assert.Equal(t, remindUsageText, reply)
}

func TestSavesEveryLinkInAMessage(t *testing.T) {
	r := newRig(t)

	reply, progress := r.say(t, "https://a.com/1 and https://b.com/2\nhttps://c.com/3")

	assert.Equal(t, "Saved: https://a.com/1\n\nSaved: https://b.com/2\n\nSaved: https://c.com/3", reply)
	assert.Equal(t, 1, progress)
	assert.Equal(t, []string{urlA1, "https://b.com/2", "https://c.com/3"}, lo.Map(r.saver.Calls, func(c portstest.SaveCall, _ int) string { return c.Req.Post.URL }))

	for _, c := range r.saver.Calls {
		assert.Equal(t, "telegram", c.Req.Source)
		assert.Equal(t, sources.SavedPost{URL: c.Req.Post.URL}, c.Req.Post)
		assert.Equal(t, r.user, c.UserID)
	}
}

func TestDuplicateReply(t *testing.T) {
	r := newRig(t)
	r.h.saver = stubSaver{res: ports.SaveResult{Duplicate: true, Title: itemThing}}

	reply, _ := r.say(t, urlA1)
	assert.Equal(t, "Already saved: Thing", reply)
}

func TestOneBadLinkDoesNotStopTheOthers(t *testing.T) {
	r := newRig(t)
	r.saver.ErrFor = map[string]error{"https://bad.com/x": errBoom}

	reply, _ := r.say(t, "https://bad.com/x https://good.com/y")

	assert.Equal(t, "Something went wrong saving https://bad.com/x, try again\n\nSaved: https://good.com/y", reply)
}

func TestUnsaveableLink(t *testing.T) {
	r := newRig(t)

	reply, _ := r.say(t, "http://localhost:8080/x")

	assert.Equal(t, "Can't save that link: http://localhost:8080/x", reply)
	assert.Empty(t, r.saver.Calls)
}

func TestPanicRepliesOnlyToLinked(t *testing.T) {
	r := newRig(t)
	r.saver.PanicOn = urlBoom

	reply, _ := r.say(t, urlBoom)
	assert.Equal(t, panicText, reply)
	assert.Equal(t, []map[string]string{{"component": "telegram_handler"}}, r.tr.errorTags())

	stranger := r.h.Handle(t.Context(), Incoming{ChatID: rand.Int64N(1 << 40), Private: true, Text: urlBoom}, func() {}) //nolint:gosec // an unlinked chat id
	assert.Equal(t, r.h.linkText(), stranger)
}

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

func TestMessageTextAppendsHiddenLinks(t *testing.T) {
	linked := &models.Message{
		Text: "see this",
		Entities: []models.MessageEntity{
			{Type: models.MessageEntityTypeBold},
			{Type: models.MessageEntityTypeTextLink, URL: "https://a.com/p"},
		},
	}
	assert.Equal(t, "see this https://a.com/p", messageText(linked))

	caption := &models.Message{
		Caption:         "pic",
		CaptionEntities: []models.MessageEntity{{Type: models.MessageEntityTypeTextLink, URL: "https://b.com"}},
	}
	assert.Equal(t, "pic https://b.com", messageText(caption))

	assert.Empty(t, messageText(&models.Message{}))
}

func TestExtractURLsStripsTrailingPunctuation(t *testing.T) {
	for _, text := range []string{"see https://a.com/p.", "(https://a.com/p)", "https://a.com/p, nice", "'https://a.com/p'"} {
		assert.Equal(t, []string{"https://a.com/p"}, extractURLs(text), text)
	}
}

func TestExtractURLsOrderedUnique(t *testing.T) {
	got := extractURLs("https://a.com/1\nhttps://b.com/2 and https://a.com/1 again, https://c.com/3.")
	assert.Equal(t, []string{urlA1, "https://b.com/2", "https://c.com/3"}, got)
}

func TestParseCommand(t *testing.T) {
	cases := []struct {
		text, cmd, arg string
		ok             bool
	}{
		{"/find@snipple_bot stripe", "/find", "stripe", true},
		{"/find\nstripe", "/find", "stripe", true},
		{"/settings", "/settings", "", true},
		{"hello", "", "", false},
	}

	for _, c := range cases {
		cmd, arg, ok := parseCommand(c.text)
		assert.Equal(t, c.cmd, cmd, c.text)
		assert.Equal(t, c.arg, arg, c.text)
		assert.Equal(t, c.ok, ok, c.text)
	}
}
