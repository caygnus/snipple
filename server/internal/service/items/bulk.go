package items

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/db"
	"github.com/omkar273/snipple/server/internal/domain/jobs"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	repo "github.com/omkar273/snipple/server/internal/repository/postgres/items"
	"github.com/omkar273/snipple/server/internal/types"
)

const (
	BulkArchive = "archive"
	BulkRestore = "restore"
	BulkRemind  = "remind"
	BulkMove    = "move"

	itemActive   = "active"
	itemArchived = "archived"
	day          = 24 * time.Hour
)

type BulkInput struct {
	Action       string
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

	if (in.Action == BulkRemind && in.Days < 1) || (in.Action == BulkMove && in.CollectionID == "") {
		return res, ierr.New(ierr.CodeUnprocessable, "remind needs days and move needs collection_id")
	}

	err := db.WithUser(ctx, s.pool, userID, func(tx pgx.Tx) error {
		var err error

		switch in.Action {
		case BulkArchive:
			res.Done, err = repo.SetRecordStatus(ctx, tx, userID, ids, itemActive, itemArchived)
		case BulkRestore:
			res.Done, err = repo.SetRecordStatus(ctx, tx, userID, ids, itemArchived, itemActive)
		case BulkRemind:
			res.ReminderIDs, err = s.remind(ctx, tx, userID, ids, time.Now().Add(time.Duration(in.Days)*day))
			res.Done = len(res.ReminderIDs)
		case BulkMove:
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
