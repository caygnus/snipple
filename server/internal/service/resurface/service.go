package resurface

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/notifications"
	"github.com/omkar273/snipple/server/pkg/notifications/fcm"
)

const (
	day       = 24 * time.Hour
	sourceApp = "app"
)

type ResurfaceService interface {
	CreateReminder(ctx context.Context, req dto.CreateReminderRequest) (*domain.Reminder, error)
	ListReminders(ctx context.Context) ([]domain.Reminder, error)
	DeleteReminder(ctx context.Context, id string) error
	RegisterDevice(ctx context.Context, req dto.RegisterDeviceRequest) error
	UnregisterDevice(ctx context.Context, token string) error
	GetLatestDigest(ctx context.Context) (*domain.Digest, error)
	MarkDigestOpened(ctx context.Context, id string) error
}

type resurfaceService struct {
	pool      *pgxpool.Pool
	repo      domain.Repository
	queue     ports.JobQueue
	analytics *analytics.Client
	logger    *zap.Logger
}

func NewResurfaceService(p service.Params, repo domain.Repository, queue ports.JobQueue) ResurfaceService {
	return &resurfaceService{pool: p.Pool, repo: repo, queue: queue, analytics: p.Analytics, logger: p.Logger}
}

func (s *resurfaceService) CreateReminder(ctx context.Context, req dto.CreateReminderRequest) (*domain.Reminder, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	now, itemID := time.Now(), string(req.ItemID)
	due := lo.FromPtrOr(req.DueAt, now.Add(time.Duration(lo.FromPtr(req.Days))*day))

	var r *domain.Reminder

	err := db.WithGroupTx(ctx, s.pool, func(ctx context.Context) (err error) {
		r, err = s.repo.CreateReminder(ctx, types.GenerateUIDWithPrefix(types.PrefixReminder), itemID, due)
		if err != nil {
			return err
		}

		return s.queue.Insert(ctx, jobs.SendReminder{UserID: types.UserID(ctx), ReminderID: r.ID}, &river.InsertOpts{ScheduledAt: due})
	})
	if err != nil {
		return nil, err
	}

	s.logger.Info("reminder_created", zap.String("reminder_id", r.ID), zap.String("item_id", itemID),
		zap.Int("days_ahead", int(due.Sub(now)/day)))
	s.analytics.Track(ctx, "reminder_set", map[string]any{"source": sourceApp})

	return r, nil
}

func (s *resurfaceService) ListReminders(ctx context.Context) ([]domain.Reminder, error) {
	return s.repo.ListReminders(ctx)
}

func (s *resurfaceService) DeleteReminder(ctx context.Context, id string) error {
	if err := s.repo.ArchiveReminder(ctx, id); err != nil {
		return err
	}

	s.logger.Info("reminder_deleted", zap.String("reminder_id", id))

	return nil
}

func (s *resurfaceService) RegisterDevice(ctx context.Context, req dto.RegisterDeviceRequest) error {
	return s.repo.ClaimDevice(ctx, req.FCMToken)
}

func (s *resurfaceService) UnregisterDevice(ctx context.Context, token string) error {
	return s.repo.ArchiveDevice(ctx, token)
}

func (s *resurfaceService) GetLatestDigest(ctx context.Context) (*domain.Digest, error) {
	return s.repo.LatestDigest(ctx)
}

func (s *resurfaceService) MarkDigestOpened(ctx context.Context, id string) error {
	first, sentAt, err := s.repo.MarkDigestOpened(ctx, id)
	if err != nil || !first {
		return err
	}

	s.logger.Info("digest_opened", zap.String("digest_id", id), zap.Int("hours_after_send", int(time.Since(sentAt)/time.Hour)))
	s.analytics.Track(ctx, "digest_opened", map[string]any{})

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
	repo      domain.Repository
	analytics *analytics.Client
	logger    *zap.Logger
}

func newNotifier(p service.Params, repo domain.Repository, push *fcm.Sender, telegram ports.TelegramService) *notifier {
	n := &notifier{telegram: telegram, repo: repo, analytics: p.Analytics, logger: p.Logger}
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

func (n *notifier) pushAll(ctx context.Context, m notifications.Message) (int, error) {
	if n.push == nil {
		return 0, nil
	}

	devices, err := n.repo.ListActiveDevices(ctx)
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
			errs = append(errs, n.archiveDevice(ctx, d.ID))
		}
	}

	return delivered, errors.Join(errs...)
}

func (n *notifier) archiveDevice(ctx context.Context, deviceID uuid.UUID) error {
	if err := n.repo.ArchiveDeviceByID(ctx, deviceID); err != nil {
		return fmt.Errorf("archive device: %w", err)
	}

	n.logger.Info("device_gone", zap.String("device_id", deviceID.String()))

	return nil
}

const untitled = "A saved post"

type SendReminderWorker struct {
	river.WorkerDefaults[jobs.SendReminder]
	notifier *notifier
	repo     domain.Repository
	logger   *zap.Logger
}

func NewReminderWorker(p service.Params, repo domain.Repository, push *fcm.Sender, telegram ports.TelegramService) *SendReminderWorker {
	return &SendReminderWorker{notifier: newNotifier(p, repo, push, telegram), repo: repo, logger: p.Logger}
}

func RegisterReminder(w *SendReminderWorker) func(*river.Workers) {
	return func(ws *river.Workers) { river.AddWorker(ws, w) }
}

func (w *SendReminderWorker) Work(ctx context.Context, job *river.Job[jobs.SendReminder]) error {
	userID, id := job.Args.UserID, job.Args.ReminderID
	ctx = types.WithUserID(ctx, userID)

	due, err := w.repo.UnsentReminder(ctx, id)
	if ierr.Is(err, ierr.CodeNotFound) {
		w.logger.Info("reminder_skipped", zap.String("reminder_id", id))

		return nil
	}

	if err != nil {
		return fmt.Errorf("load reminder: %w", err)
	}

	title := cmp.Or(due.Title, untitled)

	delivered, pushErr := w.notifier.pushAll(ctx, pushMessage(kindReminder, id, "Reminder", title, "snipple://item/"+due.ItemID))
	telegram, tgErr := w.notifier.telegram.SendToUser(ctx, "Reminder: "+title+"\n"+due.URL)

	if sendErr := errors.Join(pushErr, tgErr); sendErr != nil {
		if job.Attempt < job.MaxAttempts {
			return fmt.Errorf("send reminder: %w", sendErr)
		}

		w.logger.Error("reminder_send_failed", zap.String("reminder_id", id), zap.Error(sendErr))
	}

	if err := w.repo.MarkReminderSent(ctx, id); err != nil {
		return fmt.Errorf("mark reminder sent: %w", err)
	}

	if delivered > 0 {
		w.notifier.analytics.Track(ctx, "reminder_sent", map[string]any{"channel": "push"})
	}

	if telegram {
		w.notifier.analytics.Track(ctx, "reminder_sent", map[string]any{"channel": "telegram"})
	}

	w.logger.Info("reminder_sent", zap.String("reminder_id", id), zap.Int("push_delivered", delivered), zap.Bool("telegram", telegram))

	return nil
}
