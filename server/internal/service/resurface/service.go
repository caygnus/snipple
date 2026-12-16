package resurface

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	itemsrepo "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/resurface"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
)

const (
	day       = 24 * time.Hour
	maxDueIn  = 366 * day
	sourceApp = "app"
)

type Service struct {
	pool        *pgxpool.Pool
	riverClient *river.Client[pgx.Tx]
	analytics   *analytics.Client
	logger      *zap.Logger
}

func New(p service.Params, riverClient *river.Client[pgx.Tx]) *Service {
	return &Service{pool: p.Pool, riverClient: riverClient, analytics: p.Analytics, logger: p.Logger}
}

func (s *Service) CreateReminder(ctx context.Context, userID uuid.UUID, itemID string, days *int, dueAt *time.Time) (domain.Reminder, error) {
	now := time.Now()

	due, err := dueTime(now, days, dueAt)
	if err != nil {
		return domain.Reminder{}, err
	}

	r := domain.Reminder{ID: types.GenerateUIDWithPrefix(types.PrefixReminder), ItemID: itemID, DueAt: due}

	err = db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		cards, err := itemsrepo.Cards(ctx, tx, []string{itemID})
		if err != nil {
			return err //nolint:wrapcheck // service errors are already classified
		}

		card, ok := lo.First(cards)
		if !ok {
			return ierr.New(ierr.CodeNotFound, "item not found")
		}

		r.Card = card

		if err := repo.InsertReminder(ctx, tx, r.ID, itemID, due); err != nil {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		_, err = s.riverClient.InsertTx(ctx, tx, jobs.SendReminder{UserID: userID, ReminderID: r.ID}, &river.InsertOpts{ScheduledAt: due})

		return err //nolint:wrapcheck // an unclassified queue error is a generic 500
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

func (s *Service) ListReminders(ctx context.Context, userID uuid.UUID) ([]domain.Reminder, error) {
	var out []domain.Reminder

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		rows, err := repo.ListReminders(ctx, tx)
		if err != nil {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		cards, err := itemsrepo.Cards(ctx, tx, lo.Map(rows, func(r domain.Reminder, _ int) string { return r.ItemID }))
		if err != nil {
			return err //nolint:wrapcheck // service errors are already classified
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

func (s *Service) DeleteReminder(ctx context.Context, userID uuid.UUID, id string) error {
	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		archived, err := repo.ArchiveReminder(ctx, tx, id)
		if err == nil && !archived {
			err = ierr.New(ierr.CodeNotFound, "reminder not found")
		}

		return err //nolint:wrapcheck // repository errors are already classified
	})
	if err != nil {
		return err
	}

	s.logger.Info("reminder_deleted", zap.String("reminder_id", id))

	return nil
}

func (s *Service) RegisterDevice(ctx context.Context, userID uuid.UUID, token string) error {
	return db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error { //nolint:wrapcheck // repository errors are already classified
		return repo.ClaimDevice(ctx, tx, token)
	})
}

func (s *Service) UnregisterDevice(ctx context.Context, userID uuid.UUID, token string) error {
	return db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error { //nolint:wrapcheck // repository errors are already classified
		return repo.ArchiveDevice(ctx, tx, token)
	})
}

func (s *Service) GetLatestDigest(ctx context.Context, userID uuid.UUID) (domain.Digest, error) {
	var d domain.Digest

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error

		if d, err = repo.LatestDigest(ctx, tx); err != nil {
			return err //nolint:wrapcheck // repository errors are already classified
		}

		d.Cards, err = itemsrepo.Cards(ctx, tx, d.ItemIDs)

		return err //nolint:wrapcheck // service errors are already classified
	})

	return d, err
}

func (s *Service) MarkDigestOpened(ctx context.Context, userID uuid.UUID, id string) error {
	var (
		first  bool
		sentAt time.Time
	)

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error

		first, sentAt, err = repo.MarkDigestOpened(ctx, tx, id)

		return err //nolint:wrapcheck // repository errors are already classified
	})
	if err != nil || !first {
		return err
	}

	s.logger.Info("digest_opened", zap.String("digest_id", id), zap.Int("hours_after_send", int(time.Since(sentAt)/time.Hour)))
	s.analytics.Track(ctx, userID, "digest_opened", map[string]any{})

	return nil
}
