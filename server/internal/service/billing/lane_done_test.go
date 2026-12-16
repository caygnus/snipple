package billing_test

import (
	"bytes"
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/api"                       //nolint:depguard // the lane check drives the HTTP contract through humatest
	apibilling "github.com/omkar273/snipple/server/internal/api/v1/billing" //nolint:depguard // the lane check drives the real webhook handler
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/repository"
	"github.com/omkar273/snipple/server/internal/service"
	svc "github.com/omkar273/snipple/server/internal/service/billing"
	"github.com/omkar273/snipple/server/internal/testdb"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/payments"
	"github.com/omkar273/snipple/server/pkg/payments/dodotest"
)

const (
	riverSchema = "river"
	laneSub     = "sub_lane_done"
	laneItems   = 2
)

type laneStack struct {
	env      *testdb.Env
	user     testdb.User
	s        svc.BillingService
	fake     *dodotest.Server
	rc       *river.Client[pgx.Tx]
	ta       humatest.TestAPI
	customer string
}

func newLaneStack(t *testing.T) *laneStack {
	t.Helper()

	env := testdb.New(t)
	user := env.NewUser(t)

	t.Cleanup(func() {
		clean := context.WithoutCancel(t.Context())
		_, _ = env.Owner.Exec(clean, "delete from river.river_job where args->>'user_id' = $1", user.ID.String())
		_, _ = env.Owner.Exec(clean, "delete from app.users where id = $1", user.ID)
	})

	fake := dodotest.NewServer(t)

	pay, err := payments.NewDodo(payments.Config{APIKey: "unused", WebhookKey: dodotest.WebhookKey, Environment: "test_mode", BaseURL: fake.URL})
	require.NoError(t, err)

	cfg := &config.Configuration{}
	cfg.Billing.Mode = "on"
	cfg.Billing.UpgradeEnabled = true
	cfg.Billing.Dodo.ProductID = "pdt_lane_done"
	cfg.Server.PublicURL = "https://app.example.test"

	rc, err := river.NewClient(riverpgxv5.New(env.Pool), &river.Config{Schema: riverSchema})
	require.NoError(t, err)

	repos := repository.NewParams(env.Pool)
	s := svc.NewBillingService(
		service.NewParams(cfg, zap.NewNop(), env.Pool, analytics.Nop()),
		repository.NewBillingRepository(repos), repository.NewItemRepository(repos), repository.NewJobQueue(repos, rc), pay,
	)

	a := api.NewAPI(http.NewServeMux(), analytics.Nop(), zap.NewNop())
	api.Register(a, apibilling.Handlers(s))

	return &laneStack{env: env, user: user, s: s, fake: fake, rc: rc, ta: humatest.Wrap(t, a)}
}

func (l *laneStack) plan(t *testing.T) string {
	t.Helper()

	var p string
	require.NoError(t, l.env.Owner.QueryRow(t.Context(), "select plan from app.users where id = $1", l.user.ID).Scan(&p))

	return p
}

func (l *laneStack) items(t *testing.T, status string) int {
	t.Helper()

	return count(t, l.env.Owner, "select count(*) from app.items where user_id = $1::uuid and status = $2", l.user.ID.String(), status)
}

func count(t *testing.T, pool *pgxpool.Pool, query, a, b string) int {
	t.Helper()

	var n int
	require.NoError(t, pool.QueryRow(t.Context(), query, a, b).Scan(&n))

	return n
}

func (l *laneStack) deliver(t *testing.T, typ string) {
	t.Helper()

	body := dodotest.Event(typ, laneSub, l.customer, map[string]string{"user_id": l.user.ID.String()})
	h := dodotest.Sign(dodotest.WebhookKey, typ+"_"+uuid.NewString(), time.Now(), body)

	resp := l.ta.Post("/v1/payments/webhook", "Content-Type: application/json",
		"Webhook-Id: "+h.Get("Webhook-Id"), "Webhook-Timestamp: "+h.Get("Webhook-Timestamp"), "Webhook-Signature: "+h.Get("Webhook-Signature"),
		bytes.NewReader(body))
	require.Equal(t, http.StatusNoContent, resp.Code, resp.Body.String())
}

func (l *laneStack) checkout(t *testing.T) {
	t.Helper()

	url, err := l.s.Checkout(types.WithUserID(t.Context(), l.user.ID))
	require.NoError(t, err)
	require.NotEmpty(t, url)
	require.NoError(t, l.env.Owner.QueryRow(t.Context(), "select dodo_customer_id from app.users where id = $1", l.user.ID).Scan(&l.customer))
	require.NotEmpty(t, l.customer, "checkout must create and store the Dodo customer")
}

func (l *laneStack) insertOverQuota(t *testing.T) {
	t.Helper()

	for range laneItems {
		id := types.GenerateUIDWithPrefix(types.PrefixItem)
		_, err := l.env.Owner.Exec(t.Context(), `insert into app.items (id, user_id, url, canonical_url, platform, source, status, caption) values ($1, $2, 'https://x.test/a', $1, 'web', 'app', 'over_quota', 'a caption')`, id, l.user.ID)
		require.NoError(t, err)
	}
}

func (l *laneStack) runRequeue(t *testing.T) {
	t.Helper()

	ctx := t.Context()
	driver := riverpgxv5.New(l.env.Pool)
	queued := rivertest.RequireInserted(ctx, t, driver, jobs.RequeueOverQuota{UserID: l.user.ID}, &rivertest.RequireInsertedOpts{Schema: riverSchema})

	tx, err := l.env.Pool.Begin(ctx)
	require.NoError(t, err)

	worker := rivertest.NewWorker(t, driver, &river.Config{Schema: riverSchema}, svc.NewRequeueWorker(l.s))
	_, err = worker.WorkJob(ctx, t, tx, queued.JobRow)
	require.NoError(t, err)
	require.NoError(t, tx.Commit(ctx))
}

func TestLaneDoneOverQuotaUpgradeRequeues(t *testing.T) {
	l := newLaneStack(t)
	require.Equal(t, "free", l.plan(t))

	l.checkout(t)
	l.insertOverQuota(t)
	l.fake.SetSubscription(laneSub,
		payments.Subscription{ID: laneSub, CustomerID: l.customer, Status: payments.StatusActive, PeriodEnd: time.Now().Add(30 * 24 * time.Hour)},
		payments.Subscription{ID: laneSub, CustomerID: l.customer, Status: payments.StatusExpired, PeriodEnd: time.Now().Add(-24 * time.Hour)},
	)

	l.deliver(t, "subscription.active")
	require.Equal(t, "paid", l.plan(t))
	require.Equal(t, laneItems, l.items(t, "over_quota"), "items wait until the requeue job runs")

	l.runRequeue(t)
	assert.Equal(t, laneItems, l.items(t, "queued"))
	assert.Zero(t, l.items(t, "over_quota"))
	assert.Equal(t, laneItems, count(t, l.env.Owner, "select count(*) from river.river_job where kind = $1 and args->>'user_id' = $2", jobs.KindProcessItem, l.user.ID.String()))

	_, err := l.env.Owner.Exec(t.Context(), "update app.users set paid_until = now() - interval '1 day' where id = $1", l.user.ID)
	require.NoError(t, err)

	l.deliver(t, "subscription.expired")
	assert.Equal(t, "free", l.plan(t))
}
