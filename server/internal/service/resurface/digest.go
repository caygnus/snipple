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
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/resurface"
	"github.com/omkar273/snipple/server/internal/types"
)

type hourly struct{}

func (hourly) Next(t time.Time) time.Time { return t.Truncate(time.Hour).Add(time.Hour) }

func DigestPeriodicJob() *river.PeriodicJob {
	return river.NewPeriodicJob(hourly{}, func() (river.JobArgs, *river.InsertOpts) { return jobs.DigestTick{}, nil }, nil)
}

type DigestTickWorker struct {
	river.WorkerDefaults[jobs.DigestTick]
	pool   *pgxpool.Pool
	now    func() time.Time
	logger *zap.Logger
}

func newDigestTickWorker(pool *pgxpool.Pool, logger *zap.Logger) *DigestTickWorker {
	return &DigestTickWorker{pool: pool, now: time.Now, logger: logger}
}

func RegisterDigestTick(w *DigestTickWorker) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *DigestTickWorker) Work(ctx context.Context, _ *river.Job[jobs.DigestTick]) error {
	var due int

	err := db.WithSystem(ctx, w.pool, func(tx pgx.Tx) error {
		ids, err := repo.UsersDueForDigest(ctx, tx, w.now())
		if err != nil || len(ids) == 0 {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		due = len(ids)
		opts := &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true, ByPeriod: time.Hour}}

		_, err = river.ClientFromContext[pgx.Tx](ctx).InsertManyTx(ctx, tx, lo.Map(ids, func(id uuid.UUID, _ int) river.InsertManyParams {
			return river.InsertManyParams{Args: jobs.WeeklyDigest{UserID: id}, InsertOpts: opts}
		}))

		return err //nolint:wrapcheck // an unclassified queue error is a generic 500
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
	channelPush        digestChannel = "push"
	channelTG          digestChannel = "telegram"
	weightsFlagDefault               = "2,1,2"
)

type WeeklyDigestWorker struct {
	river.WorkerDefaults[jobs.WeeklyDigest]
	notifier *notifier
	pool     *pgxpool.Pool
	now      func() time.Time
	logger   *zap.Logger
}

func newWeeklyDigestWorker(n *notifier, pool *pgxpool.Pool, logger *zap.Logger) *WeeklyDigestWorker {
	return &WeeklyDigestWorker{notifier: n, pool: pool, now: time.Now, logger: logger}
}

func RegisterWeeklyDigest(w *WeeklyDigestWorker) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *WeeklyDigestWorker) Work(ctx context.Context, job *river.Job[jobs.WeeklyDigest]) error {
	userID := job.Args.UserID

	rec, items, err := w.prepare(ctx, userID, w.now())
	if err != nil {
		return fmt.Errorf("prepare digest: %w", err)
	}

	if len(items) == 0 {
		w.logger.Info("digest_skipped", zap.String("user_id", userID.String()))

		return nil
	}

	hadChannel := len(rec.Channels) > 0
	out := w.deliver(ctx, userID, rec, items)

	if !hadChannel && len(out.channels) > 0 {
		w.notifier.analytics.Track(ctx, userID, "digest_sent", map[string]any{"item_count": len(items), "channels": out.channels})
	}

	if sendErr := out.err; sendErr != nil {
		if job.Attempt < job.MaxAttempts {
			return fmt.Errorf("send digest: %w", sendErr)
		}

		w.logger.Error("digest_send_failed", zap.String("digest_id", rec.ID), zap.Error(sendErr))

		return nil
	}

	w.logger.Info("digest_sent", zap.String("digest_id", rec.ID), zap.Int("items", len(items)),
		zap.Int("push_delivered", out.delivered), zap.Bool("telegram", out.telegram))

	return nil
}

type digestOutcome struct {
	channels  []string
	delivered int
	telegram  bool
	err       error
}

func (w *WeeklyDigestWorker) deliver(ctx context.Context, userID uuid.UUID, rec domain.DigestRecord, items []domain.DigestItem) digestOutcome {
	head, body := digestHead(len(items)), digestBody(items)
	out := digestOutcome{channels: slices.Clone(rec.Channels)}

	var errs []error

	if !slices.Contains(out.channels, string(channelPush)) {
		var pushErr error

		out.delivered, pushErr = w.notifier.pushAll(ctx, userID, pushMessage("digest", rec.ID, head, body, "snipple://digest/"+rec.ID))
		errs = append(errs, pushErr)

		if out.delivered > 0 {
			errs = append(errs, w.addChannel(ctx, userID, rec.ID, channelPush))
			out.channels = append(out.channels, string(channelPush))
		}
	}

	if !slices.Contains(out.channels, string(channelTG)) {
		var tgErr error

		out.telegram, tgErr = w.notifier.telegram.SendToUser(ctx, userID, telegramText(head, items))
		errs = append(errs, tgErr)

		if out.telegram {
			errs = append(errs, w.addChannel(ctx, userID, rec.ID, channelTG))
			out.channels = append(out.channels, string(channelTG))
		}
	}

	out.err = errors.Join(errs...)

	return out
}

func (w *WeeklyDigestWorker) prepare(ctx context.Context, userID uuid.UUID, now time.Time) (domain.DigestRecord, []domain.DigestItem, error) {
	var (
		rec   domain.DigestRecord
		items []domain.DigestItem
	)

	err := db.WithUser(ctx, w.pool, userID, func(tx pgx.Tx) error {
		var found bool

		var err error

		if rec, found, err = repo.RecentDigest(ctx, tx, now); err != nil {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		if !found {
			var cands []domain.DigestCandidate

			cands, err = repo.DigestCandidates(ctx, tx, now)
			if err != nil {
				return err //nolint:wrapcheck // repository errors are already classified
			}

			weights := parseWeights(w.notifier.analytics.FlagString(ctx, "digest_weights", userID, weightsFlagDefault))

			picked := pick(cands, now, weights, seedFor(now, userID), digestSize)
			if len(picked) == 0 {
				return nil
			}

			if rec, err = repo.InsertDigest(ctx, tx, types.GenerateUIDWithPrefix(types.PrefixDigest), picked); err != nil {
				return err //nolint:wrapcheck // repository errors are already classified
			}
		}

		var rows []domain.DigestItem

		rows, err = repo.DigestItems(ctx, tx, rec.ItemIDs)
		if err != nil {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		byID := lo.KeyBy(rows, func(i domain.DigestItem) string { return i.ID })
		items = lo.FilterMap(rec.ItemIDs, func(id string, _ int) (domain.DigestItem, bool) {
			i, ok := byID[id]

			return i, ok
		})

		return nil
	})

	return rec, items, err //nolint:wrapcheck // wrapped by the caller
}

func (w *WeeklyDigestWorker) addChannel(ctx context.Context, userID uuid.UUID, digestID string, channel digestChannel) error {
	err := db.WithUser(ctx, w.pool, userID, func(tx pgx.Tx) error {
		return repo.AddDigestChannel(ctx, tx, digestID, string(channel)) //nolint:wrapcheck // repository errors are already classified
	})
	if err != nil {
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

func digestBody(items []domain.DigestItem) string {
	first := cmp.Or(items[0].Title, untitled)
	if len(items) == 1 {
		return first
	}

	return first + " and " + strconv.Itoa(len(items)-1) + " more"
}

func telegramText(head string, items []domain.DigestItem) string {
	lines := lo.Map(items, func(i domain.DigestItem, idx int) string {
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

type weights struct{ Ka, Ko, Ks float64 } //nolint:forbidigo // sampling coefficients, not money

//nolint:gochecknoglobals // a read-only default
var defaultWeights = weights{2, 1, 2}

func parseWeights(s string) weights {
	parts := strings.Split(s, ",")
	if len(parts) != weightParts {
		return defaultWeights
	}

	vals := make([]float64, 0, weightParts) //nolint:forbidigo // sampling coefficients, not money

	for _, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64) //nolint:forbidigo // coefficients are tuning knobs, not money
		if err != nil || math.IsNaN(v) || v < 0 || v > maxCoefficient {
			return defaultWeights
		}

		vals = append(vals, v)
	}

	return weights{Ka: vals[0], Ko: vals[1], Ks: vals[2]}
}

//nolint:forbidigo // a sampling weight, not money
func weight(c candidate, now time.Time, w weights) float64 {
	age := min(now.Sub(c.SavedAt).Hours()/24, ageCapDays) / ageCapDays //nolint:mnd // hours per day
	age = max(age, 0)
	opened := lo.Ternary(c.Opened, 0.0, 1.0)
	related := min(max((c.Related-relatedFloor)/relatedSpan, 0), 1)

	return 1 + w.Ka*age + w.Ko*opened + w.Ks*related
}

func pick(cands []candidate, now time.Time, w weights, r *rand.Rand, n int) []string {
	type keyed struct {
		id  string
		key float64 //nolint:forbidigo // sampling key, not money
	}

	keys := lo.Map(cands, func(c candidate, _ int) keyed {
		return keyed{id: c.ID, key: math.Pow(1-r.Float64(), 1/weight(c, now, w))} //nolint:forbidigo // sampling key, not money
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
