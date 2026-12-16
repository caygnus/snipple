package resurface

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/resurface"
)

const untitled = "A saved post"

type SendReminderWorker struct {
	river.WorkerDefaults[jobs.SendReminder]
	notifier *notifier
	pool     *pgxpool.Pool
	logger   *zap.Logger
}

func newReminderWorker(n *notifier, pool *pgxpool.Pool, logger *zap.Logger) *SendReminderWorker {
	return &SendReminderWorker{notifier: n, pool: pool, logger: logger}
}

func RegisterReminder(w *SendReminderWorker) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *SendReminderWorker) Work(ctx context.Context, job *river.Job[jobs.SendReminder]) error {
	userID, id := job.Args.UserID, job.Args.ReminderID

	var (
		due   domain.DueReminder
		found bool
	)

	err := db.WithUser(ctx, w.pool, userID, func(tx pgx.Tx) (err error) { //nolint:nonamedreturns // the closure assigns the outer results
		due, found, err = repo.GetUnsentReminder(ctx, tx, id)

		return err //nolint:wrapcheck // repository errors are already classified
	})
	if err != nil {
		return fmt.Errorf("load reminder: %w", err)
	}

	if !found {
		w.logger.Info("reminder_skipped", zap.String("reminder_id", id))

		return nil
	}

	title := cmp.Or(due.Title, untitled)

	delivered, pushErr := w.notifier.pushAll(ctx, userID, pushMessage(kindReminder, id, "Reminder", title, "snipple://item/"+due.ItemID))
	telegram, tgErr := w.notifier.telegram.SendToUser(ctx, userID, "Reminder: "+title+"\n"+due.URL)

	if sendErr := errors.Join(pushErr, tgErr); sendErr != nil {
		if job.Attempt < job.MaxAttempts {
			return fmt.Errorf("send reminder: %w", sendErr)
		}

		w.logger.Error("reminder_send_failed", zap.String("reminder_id", id), zap.Error(sendErr))
	}

	err = db.WithUser(ctx, w.pool, userID, func(tx pgx.Tx) error {
		return repo.MarkReminderSent(ctx, tx, id) //nolint:wrapcheck // repository errors are already classified
	})
	if err != nil {
		return fmt.Errorf("mark reminder sent: %w", err)
	}

	if delivered > 0 {
		w.notifier.analytics.Track(ctx, userID, "reminder_sent", map[string]any{"channel": "push"})
	}

	if telegram {
		w.notifier.analytics.Track(ctx, userID, "reminder_sent", map[string]any{"channel": "telegram"})
	}

	w.logger.Info("reminder_sent", zap.String("reminder_id", id), zap.Int("push_delivered", delivered), zap.Bool("telegram", telegram))

	return nil
}
