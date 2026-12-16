package items

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	domain "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	"github.com/omkar273/snipple/server/internal/types"
)

const day = 24 * time.Hour

type BulkInput struct {
	Action       domain.BulkAction
	IDs          []string
	Days         int
	CollectionID string
}

type BulkResult struct {
	Done        int
	ReminderIDs []string
}

func (s *Service) Bulk(ctx context.Context, userID uuid.UUID, in BulkInput) (BulkResult, error) {
	ids := lo.Uniq(in.IDs)
	res := BulkResult{ReminderIDs: []string{}}

	if (in.Action == domain.BulkRemind && in.Days < 1) || (in.Action == domain.BulkMove && in.CollectionID == "") {
		return res, ierr.New(ierr.CodeUnprocessable, "remind needs days and move needs collection_id")
	}

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error

		switch in.Action {
		case domain.BulkArchive:
			res.Done, err = repo.SetRecordStatus(ctx, tx, userID, ids, domain.RecordActive, domain.RecordArchived)
		case domain.BulkRestore:
			res.Done, err = repo.SetRecordStatus(ctx, tx, userID, ids, domain.RecordArchived, domain.RecordActive)
		case domain.BulkRemind:
			res.ReminderIDs, err = s.remind(ctx, tx, userID, ids, time.Now().Add(time.Duration(in.Days)*day))
			res.Done = len(res.ReminderIDs)
		case domain.BulkMove:
			res.Done, err = moveToFolder(ctx, tx, userID, in.CollectionID, ids)
		default:
			err = ierr.New(ierr.CodeUnprocessable, "unknown action")
		}

		return err
	})

	return res, err //nolint:wrapcheck // see above
}

func (s *Service) remind(ctx context.Context, tx pgx.Tx, userID uuid.UUID, ids []string, due time.Time) ([]string, error) {
	fresh := lo.Map(ids, func(_ string, _ int) string { return types.GenerateUIDWithPrefix(types.PrefixReminder) })

	byItem, err := repo.InsertReminders(ctx, tx, userID, ids, fresh, due)
	if err != nil {
		return nil, err //nolint:wrapcheck // repository errors are already classified
	}

	reminderIDs := lo.FilterMap(ids, func(id string, _ int) (string, bool) {
		rid, ok := byItem[id]

		return rid, ok
	})
	if len(reminderIDs) == 0 {
		return []string{}, nil
	}

	_, err = s.riverClient.InsertManyTx(ctx, tx, lo.Map(reminderIDs, func(rid string, _ int) river.InsertManyParams {
		return river.InsertManyParams{
			Args:       jobs.SendReminder{UserID: userID, ReminderID: rid},
			InsertOpts: &river.InsertOpts{ScheduledAt: due},
		}
	}))

	return reminderIDs, err //nolint:wrapcheck // an unclassified queue error is a generic 500
}

func moveToFolder(ctx context.Context, tx pgx.Tx, userID uuid.UUID, folderID string, ids []string) (int, error) {
	if err := requireOwned(ctx, tx, userID, []string{folderID}); err != nil {
		return 0, err
	}

	return repo.MoveToFolder(ctx, tx, userID, folderID, ids)
}
