package resurface

import (
	"cmp"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/notifications/fcm"
)

type hourly struct{}

func (hourly) Next(t time.Time) time.Time { return t.Truncate(time.Hour).Add(time.Hour) }

func DigestPeriodicJob() *river.PeriodicJob {
	return river.NewPeriodicJob(hourly{}, func() (river.JobArgs, *river.InsertOpts) { return jobs.DigestTick{}, nil }, nil)
}

type DigestTickWorker struct {
	river.WorkerDefaults[jobs.DigestTick]
	pool    *pgxpool.Pool
	digests domain.DigestRepository
	queue   ports.JobQueue
	now     func() time.Time
	logger  *zap.Logger
}

func NewDigestTickWorker(p service.Params, digests domain.DigestRepository, queue ports.JobQueue) *DigestTickWorker {
	return &DigestTickWorker{pool: p.Pool, digests: digests, queue: queue, now: time.Now, logger: p.Logger}
}

func RegisterDigestTick(w *DigestTickWorker) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *DigestTickWorker) Work(ctx context.Context, _ *river.Job[jobs.DigestTick]) error {
	var due int

	err := db.WithGroupTx(ctx, w.pool, func(ctx context.Context) error {
		//lint:all-users the tick queues one digest job per user that is due
		ids, err := w.digests.DueAllUsers(ctx, w.now())
		if err != nil || len(ids) == 0 {
			return err
		}

		due = len(ids)
		opts := &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true, ByPeriod: time.Hour}}

		_, err = w.queue.InsertMany(ctx, lo.Map(ids, func(id uuid.UUID, _ int) river.InsertManyParams {
			return river.InsertManyParams{Args: jobs.WeeklyDigest{UserID: id}, InsertOpts: opts}
		}))

		return err
	})
	if err != nil {
		return fmt.Errorf("digest tick: %w", err)
	}

	w.logger.Info("digest_tick", zap.Int("due", due))

	return nil
}

type digestChannel string

const (
	digestSize                       = 5
	digestGap                        = 6 * day
	channelPush        digestChannel = "push"
	channelTG          digestChannel = "telegram"
	weightsFlagDefault               = "2,1,2"
)

type WeeklyDigestWorker struct {
	river.WorkerDefaults[jobs.WeeklyDigest]
	notifier *notifier
	pool     *pgxpool.Pool
	digests  domain.DigestRepository
	items    items.Repository
	now      func() time.Time
	logger   *zap.Logger
}

func NewWeeklyDigestWorker(p service.Params, digests domain.DigestRepository, devices domain.DeviceRepository, itemRepository items.Repository, push *fcm.Sender, telegram ports.TelegramService) *WeeklyDigestWorker {
	return &WeeklyDigestWorker{notifier: newNotifier(p, devices, push, telegram), pool: p.Pool, digests: digests, items: itemRepository, now: time.Now, logger: p.Logger}
}

func RegisterWeeklyDigest(w *WeeklyDigestWorker) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *WeeklyDigestWorker) Work(ctx context.Context, job *river.Job[jobs.WeeklyDigest]) error {
	userID := job.Args.UserID
	ctx = types.WithUserID(ctx, userID)

	rec, cards, err := w.prepare(ctx, w.now())
	if err != nil {
		return fmt.Errorf("prepare digest: %w", err)
	}

	if len(cards) == 0 {
		w.logger.Info("digest_skipped", zap.String("user_id", userID.String()))

		return nil
	}

	hadChannel := len(rec.Channels) > 0
	out := w.deliver(ctx, *rec, cards)

	if !hadChannel && len(out.channels) > 0 {
		w.notifier.analytics.Track(ctx, "digest_sent", map[string]any{"item_count": len(cards), "channels": out.channels})
	}

	if sendErr := out.err; sendErr != nil {
		if job.Attempt < job.MaxAttempts {
			return fmt.Errorf("send digest: %w", sendErr)
		}

		w.logger.Error("digest_send_failed", zap.String("digest_id", rec.ID), zap.Error(sendErr))

		return nil
	}

	w.logger.Info("digest_sent", zap.String("digest_id", rec.ID), zap.Int("items", len(cards)),
		zap.Int("push_delivered", out.delivered), zap.Bool("telegram", out.telegram))

	return nil
}

type digestOutcome struct {
	channels  []string
	delivered int
	telegram  bool
	err       error
}

func (w *WeeklyDigestWorker) deliver(ctx context.Context, rec domain.Digest, cards []items.Card) digestOutcome {
	head, body := digestHead(len(cards)), digestBody(cards)
	out := digestOutcome{channels: slices.Clone(rec.Channels)}

	var errs []error

	if !slices.Contains(out.channels, string(channelPush)) {
		var pushErr error

		out.delivered, pushErr = w.notifier.pushAll(ctx, pushMessage("digest", rec.ID, head, body, "snipple://digest/"+rec.ID))
		errs = append(errs, pushErr)

		if out.delivered > 0 {
			errs = append(errs, w.addChannel(ctx, rec.ID, channelPush))
			out.channels = append(out.channels, string(channelPush))
		}
	}

	if !slices.Contains(out.channels, string(channelTG)) {
		var tgErr error

		out.telegram, tgErr = w.notifier.telegram.SendToUser(ctx, telegramText(head, cards))
		errs = append(errs, tgErr)

		if out.telegram {
			errs = append(errs, w.addChannel(ctx, rec.ID, channelTG))
			out.channels = append(out.channels, string(channelTG))
		}
	}

	out.err = errors.Join(errs...)

	return out
}

func (w *WeeklyDigestWorker) prepare(ctx context.Context, now time.Time) (*domain.Digest, []items.Card, error) {
	var (
		digest *domain.Digest
		cards  []items.Card
	)

	err := db.WithGroupTx(ctx, w.pool, func(ctx context.Context) error {
		sentAfter := now.Add(-digestGap)

		recent, err := w.digests.List(ctx, types.BaseFilter{Limit: 1, From: &sentAfter})
		if err != nil {
			return err
		}

		if len(recent.Items) > 0 {
			digest = &recent.Items[0]
		} else if digest, err = w.create(ctx, now); err != nil || digest == nil {
			return err
		}

		page, err := w.items.List(ctx, items.ListFilter{IDs: digest.ItemIDs})
		if err != nil {
			return err
		}

		cards = page.Items

		return nil
	})

	return digest, cards, err
}

func (w *WeeklyDigestWorker) create(ctx context.Context, now time.Time) (*domain.Digest, error) {
	candidates, err := w.digests.Candidates(ctx, now)
	if err != nil {
		return nil, err
	}

	weights := parseWeights(w.notifier.analytics.FlagString(ctx, "digest_weights", weightsFlagDefault))

	picked := pick(candidates, now, weights, seedFor(now, types.UserID(ctx)), digestSize)
	if len(picked) == 0 {
		return nil, nil //nolint:nilnil // nothing to send is not an error
	}

	return w.digests.Create(ctx, domain.Digest{ID: types.GenerateUIDWithPrefix(types.PrefixDigest), ItemIDs: picked})
}

func (w *WeeklyDigestWorker) addChannel(ctx context.Context, digestID string, channel digestChannel) error {
	if err := w.digests.AddChannel(ctx, digestID, string(channel)); err != nil {
		return fmt.Errorf("add digest channel: %w", err)
	}

	return nil
}

func digestHead(n int) string {
	if n == 1 {
		return "1 thing you saved and forgot"
	}

	return strconv.Itoa(n) + " things you saved and forgot"
}

func digestBody(cards []items.Card) string {
	first := cmp.Or(cards[0].Title, untitled)
	if len(cards) == 1 {
		return first
	}

	return first + " and " + strconv.Itoa(len(cards)-1) + " more"
}

func telegramText(head string, cards []items.Card) string {
	lines := lo.Map(cards, func(i items.Card, idx int) string {
		return strconv.Itoa(idx+1) + ". " + cmp.Or(i.Title, untitled) + "\n" + i.URL
	})

	return head + ":\n\n" + strings.Join(lines, "\n\n")
}

const (
	ageCapDays     = 365
	maxCoefficient = 10
	relatedFloor   = 0.3
	relatedSpan    = 0.5
	weightParts    = 3
)

type candidate = domain.DigestCandidate

type weights struct{ Ka, Ko, Ks float64 }

var defaultWeights = weights{2, 1, 2}

func parseWeights(s string) weights {
	parts := strings.Split(s, ",")
	if len(parts) != weightParts {
		return defaultWeights
	}

	vals := make([]float64, 0, weightParts)

	for _, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil || math.IsNaN(v) || v < 0 || v > maxCoefficient {
			return defaultWeights
		}

		vals = append(vals, v)
	}

	return weights{Ka: vals[0], Ko: vals[1], Ks: vals[2]}
}

func weight(c candidate, now time.Time, w weights) float64 {
	age := min(now.Sub(c.SavedAt).Hours()/24, ageCapDays) / ageCapDays
	age = max(age, 0)
	opened := lo.Ternary(c.Opened, 0.0, 1.0)
	related := min(max((c.Related-relatedFloor)/relatedSpan, 0), 1)

	return 1 + w.Ka*age + w.Ko*opened + w.Ks*related
}

func pick(cands []candidate, now time.Time, w weights, r *rand.Rand, n int) []string {
	type keyed struct {
		id  string
		key float64
	}

	keys := lo.Map(cands, func(c candidate, _ int) keyed {
		return keyed{id: c.ID, key: math.Pow(1-r.Float64(), 1/weight(c, now, w))}
	})
	slices.SortStableFunc(keys, func(a, b keyed) int {
		switch {
		case a.key > b.key:
			return -1
		case a.key < b.key:
			return 1
		}

		return 0
	})

	return lo.Map(keys[:min(n, len(keys))], func(k keyed, _ int) string { return k.id })
}

func seedFor(now time.Time, userID uuid.UUID) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(now.UnixNano()), binary.BigEndian.Uint64(userID[8:]))) //nolint:gosec // seed, not a security value
}
