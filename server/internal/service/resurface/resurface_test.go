package resurface

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports/portstest"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/repository"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/testdb"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/notifications/fcm"
)

const (
	finalAttempt = 3
	itemTitle    = "Garlic noodles"
)

type pushed struct {
	Token string `json:"token"`
	Title string `json:"title"`
	Body  string `json:"body"`
	Chan  string `json:"channel_id"`
	Link  string `json:"link"`
}

type fcmServer struct {
	mu     sync.Mutex
	got    []pushed
	status map[string]int
	body   string
}

type fcmMessage struct {
	Token        string `json:"token"`
	Notification struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	} `json:"notification"`
	Android struct {
		Notification struct {
			ChannelID string `json:"channel_id"`
		} `json:"notification"`
	} `json:"android"`
	Data map[string]string `json:"data"`
}

func (f *fcmServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Message fcmMessage `json:"message"`
	}

	_ = json.NewDecoder(r.Body).Decode(&req)

	f.mu.Lock()
	defer f.mu.Unlock()

	m := req.Message
	f.got = append(f.got, pushed{Token: m.Token, Title: m.Notification.Title, Body: m.Notification.Body, Chan: m.Android.Notification.ChannelID, Link: m.Data["link"]})

	if code := f.status[m.Token]; code != 0 {
		w.WriteHeader(code)
		_, _ = w.Write([]byte(f.body))

		return
	}

	_, _ = w.Write([]byte(`{"name":"ok"}`))
}

func (f *fcmServer) sent() []pushed {
	f.mu.Lock()
	defer f.mu.Unlock()

	return append([]pushed{}, f.got...)
}

type rig struct {
	env      *testdb.Env
	svc      ResurfaceService
	n        *notifier
	push     *fcmServer
	tg       *portstest.FakeTelegram
	user     uuid.UUID
	reminder *SendReminderWorker
	digest   *WeeklyDigestWorker
}

func newRig(t *testing.T) rig {
	t.Helper()

	env := testdb.New(t)
	push := &fcmServer{status: map[string]int{}}
	srv := httptest.NewServer(push)
	t.Cleanup(srv.Close)

	sender, err := fcm.New(fcm.Config{ProjectID: "p", BaseURL: srv.URL, HTTPClient: srv.Client()})
	require.NoError(t, err)

	rc, err := river.NewClient(riverpgxv5.New(env.Pool), &river.Config{Schema: "river"})
	require.NoError(t, err)

	logger := zap.NewNop()
	tg := &portstest.FakeTelegram{}
	common := service.NewParams(&config.Configuration{}, logger, env.Pool, analytics.Nop())
	repos := repository.NewParams(env.Pool)
	reminders, devices := repository.NewReminderRepository(repos), repository.NewDeviceRepository(repos)
	digests, itemRepository := repository.NewDigestRepository(repos), repository.NewItemRepository(repos)
	reminder := NewReminderWorker(common, reminders, devices, sender, tg)

	return rig{
		env: env, svc: NewResurfaceService(common, reminders, devices, digests, itemRepository, repository.NewJobQueue(repos, rc)), n: reminder.notifier, push: push, tg: tg, user: env.NewUser(t).ID,
		reminder: reminder, digest: NewWeeklyDigestWorker(common, digests, devices, itemRepository, sender, tg),
	}
}

func (r rig) device(t *testing.T) string {
	t.Helper()

	token := "tok-" + uuid.NewString()
	require.NoError(t, r.svc.RegisterDevice(types.WithUserID(t.Context(), r.user), dto.RegisterDeviceRequest{FCMToken: token}))

	return token
}

func (r rig) remind(t *testing.T, itemID string) string {
	t.Helper()

	days := 1
	rem, err := r.svc.CreateReminder(types.WithUserID(t.Context(), r.user), dto.CreateReminderRequest{ItemID: dto.ItemID(itemID), Days: &days})
	require.NoError(t, err)

	return rem.ID
}

func (r rig) work(ctx context.Context, id string, attempt int) error {
	return r.reminder.Work(ctx, &river.Job[jobs.SendReminder]{
		Args: jobs.SendReminder{UserID: r.user, ReminderID: id}, JobRow: &rivertype.JobRow{Attempt: attempt, MaxAttempts: finalAttempt},
	})
}

func (r rig) sentAt(t *testing.T, id string) *time.Time {
	t.Helper()

	var at *time.Time
	require.NoError(t, r.env.Owner.QueryRow(t.Context(), `select sent_at from app.reminders where id = $1`, id).Scan(&at))

	return at
}

func (r rig) deviceStatus(t *testing.T, token string) string {
	t.Helper()

	var status string
	require.NoError(t, r.env.Owner.QueryRow(t.Context(), `select record_status from app.devices where fcm_token = $1`, token).Scan(&status))

	return status
}

func TestSendReminderDelivers(t *testing.T) {
	r := newRig(t)
	item := r.env.NewItem(t, r.user, testdb.Item{Title: itemTitle, URL: "https://example.test/noodles"})
	first, second := r.device(t), r.device(t)
	id := r.remind(t, item)

	var scheduled int
	require.NoError(t, r.env.Owner.QueryRow(t.Context(), `select count(*) from river.river_job where kind = $1 and args->>'reminder_id' = $2`, jobs.KindSendReminder, id).Scan(&scheduled))
	assert.Equal(t, 1, scheduled)

	require.NoError(t, r.work(t.Context(), id, 1))

	got := r.push.sent()
	assert.ElementsMatch(t, []string{first, second}, lo.Map(got, func(p pushed, _ int) string { return p.Token }))

	for _, p := range got {
		assert.Equal(t, "Reminder", p.Title)
		assert.Equal(t, itemTitle, p.Body)
		assert.Equal(t, "reminders", p.Chan)
		assert.Equal(t, "snipple://item/"+item, p.Link)
	}

	require.Len(t, r.tg.Calls, 1)
	assert.Equal(t, r.user, r.tg.Calls[0].UserID)
	assert.Equal(t, "Reminder: "+itemTitle+"\nhttps://example.test/noodles", r.tg.Calls[0].Text)
	assert.NotNil(t, r.sentAt(t, id))
}

func TestSendReminderNoopWhenSentOrDeleted(t *testing.T) {
	r := newRig(t)
	r.device(t)
	item := r.env.NewItem(t, r.user, testdb.Item{Title: itemTitle})

	sent, deleted := r.remind(t, item), r.remind(t, item)
	require.NoError(t, r.work(t.Context(), sent, 1))
	require.NoError(t, r.svc.DeleteReminder(types.WithUserID(t.Context(), r.user), deleted))

	before, calls := len(r.push.sent()), len(r.tg.Calls)

	require.NoError(t, r.work(t.Context(), sent, 1))
	require.NoError(t, r.work(t.Context(), deleted, 1))
	require.NoError(t, r.work(t.Context(), "rem_"+uuid.NewString(), 1))

	assert.Len(t, r.push.sent(), before)
	assert.Len(t, r.tg.Calls, calls)
	assert.Nil(t, r.sentAt(t, deleted))
}

func TestSendReminderGoneDeviceIsArchivedOthersDeliver(t *testing.T) {
	r := newRig(t)
	dead, live := r.device(t), r.device(t)
	r.push.status[dead] = http.StatusNotFound
	r.push.body = `{"error":{"status":"NOT_FOUND","details":[{"errorCode":"UNREGISTERED"}]}}`
	id := r.remind(t, r.env.NewItem(t, r.user, testdb.Item{Title: itemTitle}))

	require.NoError(t, r.work(t.Context(), id, 1))

	assert.Equal(t, "archived", r.deviceStatus(t, dead))
	assert.Equal(t, "active", r.deviceStatus(t, live))
	assert.NotNil(t, r.sentAt(t, id))
}

func TestInvalidMessageKeepsDeviceAndRetries(t *testing.T) {
	r := newRig(t)
	token := r.device(t)
	r.push.status[token] = http.StatusBadRequest
	r.push.body = `{"error":{"status":"INVALID_ARGUMENT","message":"Android channel id is too long"}}`
	id := r.remind(t, r.env.NewItem(t, r.user, testdb.Item{Title: itemTitle}))

	require.Error(t, r.work(t.Context(), id, 1))

	assert.Equal(t, "active", r.deviceStatus(t, token))
	assert.Nil(t, r.sentAt(t, id))

	require.NoError(t, r.work(t.Context(), id, finalAttempt))
	assert.NotNil(t, r.sentAt(t, id))
}

func TestCreateReminderIsolation(t *testing.T) {
	r := newRig(t)
	other := r.env.NewUser(t).ID
	theirs := r.env.NewItem(t, other, testdb.Item{Title: "not yours"})
	days := 1

	_, err := r.svc.CreateReminder(types.WithUserID(t.Context(), r.user), dto.CreateReminderRequest{ItemID: dto.ItemID(theirs), Days: &days})

	require.Error(t, err)
	assert.True(t, ierr.Is(err, ierr.CodeNotFound))

	var count int
	require.NoError(t, r.env.Owner.QueryRow(t.Context(), `select count(*) from app.reminders where item_id = $1`, theirs).Scan(&count))
	assert.Zero(t, count)

	mine := r.remind(t, r.env.NewItem(t, r.user, testdb.Item{Title: itemTitle}))
	list, err := r.svc.ListReminders(types.WithUserID(t.Context(), other))
	require.NoError(t, err)
	assert.NotContains(t, lo.Map(list, func(x domain.Reminder, _ int) string { return x.ID }), mine)
	assert.True(t, ierr.Is(r.svc.DeleteReminder(types.WithUserID(t.Context(), other), mine), ierr.CodeNotFound))
}

func TestArchivedRemindersAndDevicesAreSkipped(t *testing.T) {
	r := newRig(t)
	gone := r.device(t)
	live := r.device(t)
	require.NoError(t, r.svc.UnregisterDevice(types.WithUserID(t.Context(), r.user), gone))

	kept := r.remind(t, r.env.NewItem(t, r.user, testdb.Item{Title: itemTitle}))
	deleted := r.remind(t, r.env.NewItem(t, r.user, testdb.Item{Title: "deleted"}))
	hiddenItem := r.env.NewItem(t, r.user, testdb.Item{Title: "archived item"})
	onHidden := r.remind(t, hiddenItem)
	require.NoError(t, r.svc.DeleteReminder(types.WithUserID(t.Context(), r.user), deleted))
	_, err := r.env.Owner.Exec(t.Context(), `update app.items set record_status = 'archived' where id = $1`, hiddenItem)
	require.NoError(t, err)

	list, err := r.svc.ListReminders(types.WithUserID(t.Context(), r.user))
	require.NoError(t, err)
	assert.Equal(t, []string{kept}, lo.Map(list, func(x domain.Reminder, _ int) string { return x.ID }))

	require.NoError(t, r.work(t.Context(), kept, 1))
	require.NoError(t, r.work(t.Context(), onHidden, 1))

	assert.Equal(t, []string{live}, lo.Map(r.push.sent(), func(p pushed, _ int) string { return p.Token }))
	assert.Nil(t, r.sentAt(t, onHidden))
}

func TestRegisterDeviceMovesToNewOwner(t *testing.T) {
	r := newRig(t)
	token := r.device(t)
	other := r.env.NewUser(t).ID

	require.NoError(t, r.svc.RegisterDevice(types.WithUserID(t.Context(), other), dto.RegisterDeviceRequest{FCMToken: token}))

	_, err := r.n.pushAll(types.WithUserID(t.Context(), r.user), pushMessage(kindReminder, "x", "t", "b", "l"))
	require.NoError(t, err)
	assert.Empty(t, r.push.sent())

	delivered, err := r.n.pushAll(types.WithUserID(t.Context(), other), pushMessage(kindReminder, "x", "t", "b", "l"))
	require.NoError(t, err)
	assert.Equal(t, 1, delivered)
}

func sundayMorning() time.Time {
	now := time.Now().UTC()
	day := now.AddDate(0, 0, -int(now.Weekday()))

	return time.Date(day.Year(), day.Month(), day.Day(), 10, 0, 0, 0, time.UTC)
}

func (r rig) dueUsers(t *testing.T, now time.Time) []uuid.UUID {
	t.Helper()

	ids, err := r.digest.digests.DueAllUsers(t.Context(), now)
	require.NoError(t, err)

	return ids
}

func (r rig) digestJob(now time.Time) (*WeeklyDigestWorker, *river.Job[jobs.WeeklyDigest]) {
	r.digest.now = func() time.Time { return now }

	return r.digest, &river.Job[jobs.WeeklyDigest]{Args: jobs.WeeklyDigest{UserID: r.user}, JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: finalAttempt}}
}

func (r rig) seedDigestUser(t *testing.T, now time.Time) []string {
	t.Helper()

	return lo.Times(4, func(i int) string {
		return r.env.NewItem(t, r.user, testdb.Item{Title: itemTitle + " " + strconv.Itoa(i), SavedAt: now.AddDate(0, 0, -10-i), Processed: true})
	})
}

func TestDigestFiresEndToEnd(t *testing.T) {
	r := newRig(t)
	now := sundayMorning()
	saved := r.seedDigestUser(t, now)
	token := r.device(t)

	assert.Contains(t, r.dueUsers(t, now), r.user)
	assert.NotContains(t, r.dueUsers(t, now.Add(-2*day)), r.user)

	w, job := r.digestJob(now)
	require.NoError(t, w.Work(t.Context(), job))

	got := r.push.sent()
	require.Len(t, got, 1)
	assert.Equal(t, token, got[0].Token)
	assert.Equal(t, "4 things you saved and forgot", got[0].Title)
	assert.Equal(t, "digest", got[0].Chan)

	latest, err := r.svc.GetLatestDigest(types.WithUserID(t.Context(), r.user))
	require.NoError(t, err)
	assert.Equal(t, "snipple://digest/"+latest.ID, got[0].Link)
	assert.ElementsMatch(t, saved, latest.ItemIDs)
	assert.Len(t, latest.Cards, len(saved))

	require.Len(t, r.tg.Calls, 1)
	assert.Contains(t, r.tg.Calls[0].Text, "4 things you saved and forgot")

	var channels []string
	require.NoError(t, r.env.Owner.QueryRow(t.Context(), `select channels from app.digest_events where id = $1`, latest.ID).Scan(&channels))
	assert.ElementsMatch(t, []string{"push", "telegram"}, channels)

	assert.NotContains(t, r.dueUsers(t, now), r.user)

	require.NoError(t, r.svc.MarkDigestOpened(types.WithUserID(t.Context(), r.user), latest.ID))
	require.NoError(t, r.svc.MarkDigestOpened(types.WithUserID(t.Context(), r.user), latest.ID))
}

func TestWeeklyDigestRetryNoSecondSend(t *testing.T) {
	r := newRig(t)
	now := sundayMorning()
	r.seedDigestUser(t, now)
	r.device(t)

	w, job := r.digestJob(now)
	require.NoError(t, w.Work(t.Context(), job))
	require.NoError(t, w.Work(t.Context(), job))

	assert.Len(t, r.push.sent(), 1)
	assert.Len(t, r.tg.Calls, 1)

	var digests int
	require.NoError(t, r.env.Owner.QueryRow(t.Context(), `select count(*) from app.digest_events where user_id = $1`, r.user).Scan(&digests))
	assert.Equal(t, 1, digests)
}

func TestWeeklyDigestSkipsWhenNothingToShow(t *testing.T) {
	r := newRig(t)
	now := sundayMorning()
	r.env.NewItem(t, r.user, testdb.Item{Title: "too fresh", SavedAt: now.AddDate(0, 0, -1), Processed: true})
	r.device(t)

	w, job := r.digestJob(now)
	require.NoError(t, w.Work(t.Context(), job))

	assert.Empty(t, r.push.sent())
	assert.Empty(t, r.tg.Calls)
}

func TestDigestIgnoresArchivedItemsAndOtherUsers(t *testing.T) {
	r := newRig(t)
	now := sundayMorning()
	other := r.env.NewUser(t).ID
	r.env.NewItem(t, other, testdb.Item{Title: "OTHER-USER-ITEM", SavedAt: now.AddDate(0, 0, -10), Processed: true})
	r.env.NewItem(t, r.user, testdb.Item{Title: "archived", SavedAt: now.AddDate(0, 0, -10), Processed: true, Archived: true})
	live := r.env.NewItem(t, r.user, testdb.Item{Title: "live", SavedAt: now.AddDate(0, 0, -10), Processed: true})

	w, job := r.digestJob(now)
	require.NoError(t, w.Work(t.Context(), job))

	require.Len(t, r.tg.Calls, 1)
	assert.Contains(t, r.tg.Calls[0].Text, "1 thing you saved and forgot")
	assert.NotContains(t, r.tg.Calls[0].Text, "OTHER-USER-ITEM")
	assert.NotContains(t, r.tg.Calls[0].Text, "archived")

	latest, err := r.svc.GetLatestDigest(types.WithUserID(t.Context(), r.user))
	require.NoError(t, err)
	assert.Equal(t, []string{live}, latest.ItemIDs)

	_, err = r.svc.GetLatestDigest(types.WithUserID(t.Context(), other))
	assert.True(t, ierr.Is(err, ierr.CodeNotFound))
	assert.True(t, ierr.Is(r.svc.MarkDigestOpened(types.WithUserID(t.Context(), other), latest.ID), ierr.CodeNotFound))
}

func TestUsersDueSkipsBadTimezone(t *testing.T) {
	r := newRig(t)
	now := sundayMorning()
	r.seedDigestUser(t, now)

	_, err := r.env.Owner.Exec(t.Context(), `update app.users set timezone = 'Not/AZone' where id = $1`, r.user)
	require.NoError(t, err)

	assert.Contains(t, r.dueUsers(t, now), r.user)
}
