package resurface

import (
	"cmp"
	"context"
	"errors"
	"fmt"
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

const (
	digestSize         = 5
	channelPush        = "push"
	channelTG          = "telegram"
	weightsFlagDefault = "2,1,2"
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

	if !slices.Contains(out.channels, channelPush) {
		var pushErr error

		out.delivered, pushErr = w.notifier.pushAll(ctx, userID, pushMessage("digest", rec.ID, head, body, "snipple://digest/"+rec.ID))
		errs = append(errs, pushErr)

		if out.delivered > 0 {
			errs = append(errs, w.addChannel(ctx, userID, rec.ID, channelPush))
			out.channels = append(out.channels, channelPush)
		}
	}

	if !slices.Contains(out.channels, channelTG) {
		var tgErr error

		out.telegram, tgErr = w.notifier.telegram.SendToUser(ctx, userID, telegramText(head, items))
		errs = append(errs, tgErr)

		if out.telegram {
			errs = append(errs, w.addChannel(ctx, userID, rec.ID, channelTG))
			out.channels = append(out.channels, channelTG)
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

func (w *WeeklyDigestWorker) addChannel(ctx context.Context, userID uuid.UUID, digestID, channel string) error {
	err := db.WithUser(ctx, w.pool, userID, func(tx pgx.Tx) error {
		return repo.AddDigestChannel(ctx, tx, digestID, channel) //nolint:wrapcheck // repository errors are already classified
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
