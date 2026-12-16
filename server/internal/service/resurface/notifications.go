package resurface

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/resurface"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/pkg/notifications"
	"github.com/omkar273/snipple/server/pkg/notifications/fcm"
)

const (
	kindReminder    = "reminder"
	channelFCM      = "fcm"
	channelReminder = "reminders"
	channelDigest   = "digest"
)

func Providers() fx.Option { //nolint:ireturn // fx modules are only available as fx.Option
	return fx.Provide(fcmConfig, newNotifier, newReminderWorker, newDigestTickWorker, newWeeklyDigestWorker)
}

func fcmConfig(cfg *config.Configuration) fcm.Config {
	if !cfg.PushEnabled() || cfg.Push.ServiceAccountJSON == "" {
		return fcm.Config{}
	}

	return fcm.Config{ProjectID: cfg.Push.FirebaseProjectID, ServiceAccountJSON: []byte(cfg.Push.ServiceAccountJSON)}
}

type notifier struct {
	push      notifications.Sender
	telegram  ports.TelegramSender
	pool      *pgxpool.Pool
	analytics *analytics.Client
	logger    *zap.Logger
}

func newNotifier(p service.Params, push *fcm.Sender, telegram ports.TelegramSender) *notifier {
	n := &notifier{telegram: telegram, pool: p.Pool, analytics: p.Analytics, logger: p.Logger}
	if push != nil {
		n.push = push
	}

	return n
}

func pushMessage(kind, id, title, body, link string) notifications.Message {
	notificationID := kind + ":" + id

	channel := channelDigest
	if kind == kindReminder {
		channel = channelReminder
	}

	return notifications.Message{
		Title:          title,
		Body:           body,
		AndroidChannel: channel,
		ID:             notificationID,
		Data:           map[string]string{"link": link, "notification_id": notificationID, "kind": kind},
	}
}

func (n *notifier) pushAll(ctx context.Context, userID uuid.UUID, m notifications.Message) (int, error) {
	if n.push == nil {
		return 0, nil
	}

	var devices []domain.Device

	err := db.WithUser(ctx, n.pool, userID, func(tx pgx.Tx) (err error) { //nolint:nonamedreturns // the closure assigns the outer result
		devices, err = repo.ListActiveDevices(ctx, tx)

		return err //nolint:wrapcheck // repository errors are already classified
	})
	if err != nil {
		return 0, fmt.Errorf("list devices: %w", err)
	}

	var (
		delivered int
		errs      []error
	)

	for _, d := range devices {
		outcome, err := n.push.Send(ctx, notifications.Recipient{Channel: channelFCM, Address: d.Token}, m)

		switch {
		case err != nil:
			errs = append(errs, err)
		case outcome == notifications.OutcomeDelivered:
			delivered++
		case outcome == notifications.OutcomeGone:
			errs = append(errs, n.archiveDevice(ctx, userID, d.ID))
		}
	}

	return delivered, errors.Join(errs...)
}

func (n *notifier) archiveDevice(ctx context.Context, userID, deviceID uuid.UUID) error {
	err := db.WithUser(ctx, n.pool, userID, func(tx pgx.Tx) error {
		return repo.ArchiveDeviceByID(ctx, tx, deviceID) //nolint:wrapcheck // repository errors are already classified
	})
	if err != nil {
		return fmt.Errorf("archive device: %w", err)
	}

	n.logger.Info("device_gone", zap.String("device_id", deviceID.String()))

	return nil
}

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
