package telegram

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/resurface"
	"github.com/omkar273/snipple/server/internal/repository/postgres/telegram/dbgen"
	"github.com/omkar273/snipple/server/internal/types"
)

const (
	remindUsageText = "Usage: /remind <days> (1-365)"
	maxRemindDays   = 365
	remindDateFmt   = "Mon 2 Jan"
)

func (h *Handler) remind(ctx context.Context, uid uuid.UUID, arg string) string {
	days, err := strconv.Atoi(arg)
	if err != nil || days < 1 || days > maxRemindDays {
		return remindUsageText
	}

	dueAt := h.now().Add(time.Duration(days) * 24 * time.Hour)
	reply, set := noSavesText, false

	err = db.WithUser(ctx, h.pool, uid, func(tx pgx.Tx) error {
		q := dbgen.New(tx)

		last, err := q.LastItem(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("last item: %w", err)
		}

		if err := h.scheduleReminder(ctx, tx, uid, last.ID, dueAt); err != nil {
			return err
		}

		set = true
		reply = fmt.Sprintf("I'll remind you about %s on %s.", last.Title, dueAt.In(userLocation(ctx, q)).Format(remindDateFmt))

		return nil
	})
	if err != nil {
		h.tracker.CaptureError(ctx, err, map[string]string{tagStep: "remind"})
		h.logger.Warn("telegram_remind_failed", zap.String("user_id", uid.String()), zap.Error(err))

		return failedText
	}

	if set {
		h.tracker.Track(ctx, uid, "reminder_set", map[string]any{"source": sourceTG})
	}

	return reply
}

func (h *Handler) scheduleReminder(ctx context.Context, tx pgx.Tx, uid uuid.UUID, itemID string, dueAt time.Time) error {
	id := types.GenerateUIDWithPrefix(types.PrefixReminder)
	if err := repo.InsertReminder(ctx, tx, id, itemID, dueAt); err != nil {
		return fmt.Errorf("insert reminder: %w", err)
	}

	if _, err := h.riverClient.InsertTx(ctx, tx, jobs.SendReminder{UserID: uid, ReminderID: id}, &river.InsertOpts{ScheduledAt: dueAt}); err != nil {
		return fmt.Errorf("insert send reminder: %w", err)
	}

	return nil
}

func userLocation(ctx context.Context, q *dbgen.Queries) *time.Location {
	tz, err := q.UserTimezone(ctx)
	if err != nil {
		return time.UTC
	}

	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.UTC
	}

	return loc
}
