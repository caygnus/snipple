package ops

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/repository/postgres/ops/dbgen"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/pkg/notifications"
)

const (
	queueDepthThreshold = 500
	failureFloor        = 20
	dedupeWindow        = time.Hour
	checkInterval       = 5 * time.Minute
	microsPerUSD        = 1_000_000

	kindQueueDepth  = "queue_depth"
	kindFailureRate = "failure_rate"
	kindSpend80     = "spend_80"
	kindSpend100    = "spend_100"
)

type metrics struct {
	Available   int64
	Finished    int64
	Discarded   int64
	SpendMicros int64
}

type alert struct{ Kind, Text string }

type notifier interface {
	Send(ctx context.Context, to notifications.Recipient, m notifications.Message) (notifications.Outcome, error)
	Enabled() bool
}

type tracker interface {
	CaptureError(ctx context.Context, err error, tags map[string]string)
}

func readMetrics(ctx context.Context, pool *pgxpool.Pool) (metrics, error) {
	var m metrics

	err := db.WithSystem(ctx, pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `select
			count(*) filter (where state = 'available'),
			count(*) filter (where state in ('completed','discarded') and finalized_at > now() - interval '1 hour'),
			count(*) filter (where state = 'discarded' and finalized_at > now() - interval '1 hour')
			from river.river_job`).Scan(&m.Available, &m.Finished, &m.Discarded)
		if err != nil {
			return fmt.Errorf("count river jobs: %w", err)
		}

		m.SpendMicros, err = dbgen.New(tx).SpendToday(ctx)
		if err != nil {
			return fmt.Errorf("spend today: %w", err)
		}

		return nil
	})

	return m, err
}

func percent(part, whole decimal.Decimal) string {
	return decimal.NewFromInt(100).Mul(part).Div(whole).StringFixed(0) + "%"
}

func evaluate(m metrics, budgetUSD decimal.Decimal) []alert {
	var out []alert

	if m.Available > queueDepthThreshold {
		out = append(out, alert{kindQueueDepth, fmt.Sprintf("snipple alert: %d jobs waiting (threshold %d)", m.Available, queueDepthThreshold)})
	}

	if m.Finished >= failureFloor && m.Discarded*10 > m.Finished {
		out = append(out, alert{kindFailureRate, fmt.Sprintf("snipple alert: %d of %d jobs failed in the last hour (%s)",
			m.Discarded, m.Finished, percent(decimal.NewFromInt(m.Discarded), decimal.NewFromInt(m.Finished)))})
	}

	budget := budgetUSD.Mul(decimal.NewFromInt(microsPerUSD))
	if !budget.IsPositive() {
		return out
	}

	spend := decimal.NewFromInt(m.SpendMicros)
	spendUSD := spend.Div(decimal.NewFromInt(microsPerUSD)).StringFixed(2)

	switch {
	case spend.GreaterThanOrEqual(budget):
		out = append(out, alert{kindSpend100, fmt.Sprintf("snipple alert: AI spend today $%s reached the $%s budget; AI jobs wait until 00:00 UTC", spendUSD, budgetUSD.StringFixed(2))})
	case spend.Mul(decimal.NewFromInt(10)).GreaterThanOrEqual(budget.Mul(decimal.NewFromInt(8))):
		out = append(out, alert{kindSpend80, fmt.Sprintf("snipple alert: AI spend today $%s of $%s (%s)", spendUSD, budgetUSD.StringFixed(2), percent(spend, budget))})
	}

	return out
}

type alerter struct {
	notifier notifier
	chatID   int64
	tracker  tracker
	logger   *zap.Logger
	mu       sync.Mutex
	last     map[string]time.Time
	now      func() time.Time
}

func newAlerter(n notifier, chatID int64, an *analytics.Client, logger *zap.Logger) *alerter {
	return &alerter{notifier: n, chatID: chatID, tracker: an, logger: logger, last: map[string]time.Time{}, now: time.Now}
}

func (a *alerter) due(kind string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	at, ok := a.last[kind]

	return !ok || a.now().Sub(at) >= dedupeWindow
}

func (a *alerter) record(kind string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.last[kind] = a.now()
}

func (a *alerter) fail(ctx context.Context, err error) {
	a.logger.Error("ops_alerts", zap.Error(err))
	a.tracker.CaptureError(ctx, err, map[string]string{"component": "ops_alerts"})
}

func (a *alerter) fire(ctx context.Context, m metrics, alerts []alert) {
	for _, al := range alerts {
		if !a.due(al.Kind) {
			continue
		}

		a.logger.Warn("ops_alert", zap.String("kind", al.Kind), zap.String("text", al.Text),
			zap.Int64("available", m.Available), zap.Int64("finished", m.Finished),
			zap.Int64("discarded", m.Discarded), zap.Int64("spend_micros", m.SpendMicros))
		a.tracker.CaptureError(ctx, fmt.Errorf("ops alert %s", al.Kind), map[string]string{"kind": al.Kind}) //nolint:err113 // the kind is the signal

		if a.chatID != 0 && a.notifier.Enabled() {
			outcome, err := a.notifier.Send(ctx, notifications.Recipient{Channel: "telegram", Address: strconv.FormatInt(a.chatID, 10)}, notifications.Message{Body: al.Text})
			if err != nil {
				a.fail(ctx, fmt.Errorf("send %s: %w", al.Kind, err))

				continue
			}

			if outcome != notifications.OutcomeDelivered {
				a.fail(ctx, fmt.Errorf("send %s: outcome %s", al.Kind, outcome)) //nolint:err113 // the outcome is the detail

				continue
			}
		}

		a.record(al.Kind)
	}
}

type opsWorker struct {
	river.WorkerDefaults[jobs.OpsAlerts]

	alerter *alerter
	pool    *pgxpool.Pool
	cfg     *config.Configuration
}

func (w *opsWorker) Work(ctx context.Context, _ *river.Job[jobs.OpsAlerts]) error {
	m, err := readMetrics(ctx, w.pool)
	if err != nil {
		w.alerter.fail(ctx, err)

		return nil
	}

	w.alerter.fire(ctx, m, evaluate(m, w.cfg.AI.DailyBudgetUSD))

	return nil
}

func Register(p service.Params, n notifier) func(*river.Workers) {
	w := &opsWorker{alerter: newAlerter(n, p.Config.Telegram.OperatorChatID, p.Analytics, p.Logger), pool: p.Pool, cfg: p.Config}

	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func PeriodicJob() *river.PeriodicJob {
	return river.NewPeriodicJob(
		river.PeriodicInterval(checkInterval),
		func() (river.JobArgs, *river.InsertOpts) { return jobs.OpsAlerts{}, nil },
		&river.PeriodicJobOpts{RunOnStart: true},
	)
}
