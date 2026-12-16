package resurface

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	itemsrepo "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/resurface"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/notifications"
	"github.com/omkar273/snipple/server/pkg/notifications/fcm"
)

const (
	day       = 24 * time.Hour
	maxDueIn  = 366 * day
	sourceApp = "app"
)

type ResurfaceService interface {
	CreateReminder(ctx context.Context, userID uuid.UUID, itemID string, days *int, dueAt *time.Time) (domain.Reminder, error)
	ListReminders(ctx context.Context, userID uuid.UUID) ([]domain.Reminder, error)
	DeleteReminder(ctx context.Context, userID uuid.UUID, id string) error
	RegisterDevice(ctx context.Context, userID uuid.UUID, token string) error
	UnregisterDevice(ctx context.Context, userID uuid.UUID, token string) error
	GetLatestDigest(ctx context.Context, userID uuid.UUID) (domain.Digest, error)
	MarkDigestOpened(ctx context.Context, userID uuid.UUID, id string) error
}

type resurfaceService struct {
	pool        *pgxpool.Pool
	riverClient *river.Client[pgx.Tx]
	analytics   *analytics.Client
	logger      *zap.Logger
}

func NewResurfaceService(p service.Params, riverClient *river.Client[pgx.Tx]) ResurfaceService {
	return &resurfaceService{pool: p.Pool, riverClient: riverClient, analytics: p.Analytics, logger: p.Logger}
}

func (s *resurfaceService) CreateReminder(ctx context.Context, userID uuid.UUID, itemID string, days *int, dueAt *time.Time) (domain.Reminder, error) {
	now := time.Now()

	due, err := dueTime(now, days, dueAt)
	if err != nil {
		return domain.Reminder{}, err
	}

	r := domain.Reminder{ID: types.GenerateUIDWithPrefix(types.PrefixReminder), ItemID: itemID, DueAt: due}

	err = db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		cards, err := itemsrepo.Cards(ctx, tx, []string{itemID})
		if err != nil {
			return err
		}

		card, ok := lo.First(cards)
		if !ok {
			return ierr.New(ierr.CodeNotFound, "item not found")
		}

		r.Card = card

		if err := repo.InsertReminder(ctx, tx, r.ID, itemID, due); err != nil {
			return err
		}

		_, err = s.riverClient.InsertTx(ctx, tx, jobs.SendReminder{UserID: userID, ReminderID: r.ID}, &river.InsertOpts{ScheduledAt: due})

		return err
	})
	if err != nil {
		return domain.Reminder{}, err
	}

	s.logger.Info("reminder_created", zap.String("reminder_id", r.ID), zap.String("item_id", itemID),
		zap.Int("days_ahead", int(due.Sub(now)/day)))
	s.analytics.Track(ctx, userID, "reminder_set", map[string]any{"source": sourceApp})

	return r, nil
}

func dueTime(now time.Time, days *int, dueAt *time.Time) (time.Time, error) {
	if (days == nil) == (dueAt == nil) {
		return time.Time{}, ierr.New(ierr.CodeDaysOrDueAt, "give exactly one of days or due_at")
	}

	if days != nil {
		return now.Add(time.Duration(*days) * day), nil
	}

	if !dueAt.After(now) || dueAt.After(now.Add(maxDueIn)) {
		return time.Time{}, ierr.New(ierr.CodeInvalidDueAt, "due_at must be in the future and within 366 days")
	}

	return *dueAt, nil
}

func (s *resurfaceService) ListReminders(ctx context.Context, userID uuid.UUID) ([]domain.Reminder, error) {
	var out []domain.Reminder

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		rows, err := repo.ListReminders(ctx, tx)
		if err != nil {
			return err
		}

		cards, err := itemsrepo.Cards(ctx, tx, lo.Map(rows, func(r domain.Reminder, _ int) string { return r.ItemID }))
		if err != nil {
			return err
		}

		byID := lo.KeyBy(cards, func(c items.Card) string { return c.ID })
		out = lo.FilterMap(rows, func(r domain.Reminder, _ int) (domain.Reminder, bool) {
			card, ok := byID[r.ItemID]
			r.Card = card

			return r, ok
		})

		return nil
	})

	return out, err
}

func (s *resurfaceService) DeleteReminder(ctx context.Context, userID uuid.UUID, id string) error {
	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		archived, err := repo.ArchiveReminder(ctx, tx, id)
		if err == nil && !archived {
			err = ierr.New(ierr.CodeNotFound, "reminder not found")
		}

		return err
	})
	if err != nil {
		return err
	}

	s.logger.Info("reminder_deleted", zap.String("reminder_id", id))

	return nil
}

func (s *resurfaceService) RegisterDevice(ctx context.Context, userID uuid.UUID, token string) error {
	return db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		return repo.ClaimDevice(ctx, tx, token)
	})
}

func (s *resurfaceService) UnregisterDevice(ctx context.Context, userID uuid.UUID, token string) error {
	return db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		return repo.ArchiveDevice(ctx, tx, token)
	})
}

func (s *resurfaceService) GetLatestDigest(ctx context.Context, userID uuid.UUID) (domain.Digest, error) {
	var d domain.Digest

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error

		if d, err = repo.LatestDigest(ctx, tx); err != nil {
			return err
		}

		d.Cards, err = itemsrepo.Cards(ctx, tx, d.ItemIDs)

		return err
	})

	return d, err
}

func (s *resurfaceService) MarkDigestOpened(ctx context.Context, userID uuid.UUID, id string) error {
	var (
		first  bool
		sentAt time.Time
	)

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error

		first, sentAt, err = repo.MarkDigestOpened(ctx, tx, id)

		return err
	})
	if err != nil || !first {
		return err
	}

	s.logger.Info("digest_opened", zap.String("digest_id", id), zap.Int("hours_after_send", int(time.Since(sentAt)/time.Hour)))
	s.analytics.Track(ctx, userID, "digest_opened", map[string]any{})

	return nil
}

const (
	kindReminder    = "reminder"
	channelFCM      = "fcm"
	channelReminder = "reminders"
	channelDigest   = "digest"
)

func FCMConfig(cfg *config.Configuration) fcm.Config {
	if !cfg.PushEnabled() || cfg.Push.ServiceAccountJSON == "" {
		return fcm.Config{}
	}

	return fcm.Config{ProjectID: cfg.Push.FirebaseProjectID, ServiceAccountJSON: []byte(cfg.Push.ServiceAccountJSON)}
}

type notifier struct {
	push      notifications.Sender
	telegram  ports.TelegramService
	pool      *pgxpool.Pool
	analytics *analytics.Client
	logger    *zap.Logger
}

func newNotifier(p service.Params, push *fcm.Sender, telegram ports.TelegramService) *notifier {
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

	err := db.WithUser(ctx, n.pool, userID, func(tx pgx.Tx) (err error) {
		devices, err = repo.ListActiveDevices(ctx, tx)

		return err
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
		return repo.ArchiveDeviceByID(ctx, tx, deviceID)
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

func NewReminderWorker(p service.Params, push *fcm.Sender, telegram ports.TelegramService) *SendReminderWorker {
	return &SendReminderWorker{notifier: newNotifier(p, push, telegram), pool: p.Pool, logger: p.Logger}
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

	err := db.WithUser(ctx, w.pool, userID, func(tx pgx.Tx) (err error) {
		due, found, err = repo.GetUnsentReminder(ctx, tx, id)

		return err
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
		return repo.MarkReminderSent(ctx, tx, id)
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
