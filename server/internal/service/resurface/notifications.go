package resurface

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/db"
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
