package telegram

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/repository/postgres/telegram/dbgen"
)

const (
	relatedLimit = 3
	errorRunes   = 200

	statusReady      = "ready"
	statusBlocked    = "blocked"
	statusFailed     = "failed"
	statusOverQuota  = "over_quota"
	statusNeedsRetry = "needs_retry"

	blockedSuffix = "\n\nCouldn't download the post itself, so it's searchable by its link and caption. Reply with a note to add context."
)

type readyWorker struct {
	river.WorkerDefaults[jobs.TelegramItemReady]
	pool     *pgxpool.Pool
	sender   *Sender
	searcher ports.Searcher
	logger   *zap.Logger
}

func RegisterReady(pool *pgxpool.Pool, sender *Sender, searcher ports.Searcher, logger *zap.Logger) func(*river.Workers) {
	w := &readyWorker{pool: pool, sender: sender, searcher: searcher, logger: logger}

	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *readyWorker) Work(ctx context.Context, job *river.Job[jobs.TelegramItemReady]) error {
	uid, itemID := job.Args.UserID, job.Args.ItemID

	var it dbgen.ItemForReplyRow

	err := db.WithUser(ctx, w.pool, uid, func(tx pgx.Tx) (err error) { //nolint:nonamedreturns // the closure assigns the outer result
		it, err = dbgen.New(tx).ItemForReply(ctx, itemID)

		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("telegram: item for reply: %w", err)
	}

	var related []items.Card

	if it.Status == statusReady {
		related, err = w.searcher.Related(ctx, uid, itemID, relatedLimit)
		if err != nil {
			w.logger.Warn("telegram_related_failed", zap.String("user_id", uid.String()), zap.String("item_id", itemID), zap.Error(err))

			related = nil
		}
	}

	text := readyText(it, related)
	if text == "" {
		return nil
	}

	if _, err := w.sender.SendToUser(ctx, uid, text); err != nil {
		return fmt.Errorf("telegram: send ready reply: %w", err)
	}

	return nil
}

func readyText(it dbgen.ItemForReplyRow, related []items.Card) string {
	switch it.Status {
	case statusReady:
		body := readyBody(it)
		if len(related) == 0 {
			return body
		}

		return body + "\n\nRelated:\n" + strings.Join(lo.Map(related, func(c items.Card, i int) string {
			return fmt.Sprintf("%d. %s\n%s", i+1, cardLabel(c), c.URL)
		}), "\n")
	case statusBlocked:
		if it.Title == "" {
			return it.Url + blockedSuffix
		}

		return readyBody(it) + blockedSuffix
	case statusFailed:
		if !it.Processed {
			return fmt.Sprintf("Couldn't fetch %s: %s. The post may be deleted, private or unsupported. The link is kept; reply with a note to add context.", it.Url, clip(it.Error))
		}

		return fmt.Sprintf("Saved %s, but could not read it: %s. To add context, reply with a note.", it.Url, clip(it.Error))
	case statusOverQuota:
		return fmt.Sprintf("Saved %s, but you've used this month's processing allowance, so it isn't summarised yet. It will be when your allowance resets or you upgrade.", it.Url) //nolint:misspell // the spec fixes this user-facing copy
	case statusNeedsRetry:
		return fmt.Sprintf("Saved %s, but couldn't summarise it yet. It's searchable by its caption; send it again to retry.", it.Url) //nolint:misspell // the spec fixes this user-facing copy
	default:
		return ""
	}
}

func readyBody(it dbgen.ItemForReplyRow) string {
	tags := strings.Join(lo.Map(it.Tags, func(t string, _ int) string {
		return "#" + strings.ReplaceAll(t, " ", "_")
	}), " ")

	return strings.Join(lo.Compact([]string{lo.CoalesceOrEmpty(it.Title, it.Url), it.Summary, tags}), "\n")
}

func cardLabel(c items.Card) string {
	return lo.CoalesceOrEmpty(c.Title, c.URL)
}

func clip(s string) string {
	r := []rune(s)

	return string(r[:min(errorRunes, len(r))])
}
