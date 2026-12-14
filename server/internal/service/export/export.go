package export

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	domain "github.com/omkar273/snipple/server/internal/domain/export"
	"github.com/omkar273/snipple/server/internal/domain/items"
)

const PageSize = 500

type Service struct {
	repo   domain.Repository
	logger *zap.Logger
}

func New(repo domain.Repository, logger *zap.Logger) *Service {
	return &Service{repo: repo, logger: logger}
}

func (s *Service) Export(ctx context.Context, userID uuid.UUID, sink domain.Sink) error {
	err := s.stream(ctx, userID, sink)
	if err != nil {
		s.logger.Error("export_failed", zap.String("user_id", userID.String()), zap.Error(err))
	}

	return err
}

func (s *Service) stream(ctx context.Context, userID uuid.UUID, sink domain.Sink) error {
	u, err := s.repo.User(ctx, userID)
	if err != nil {
		return err //nolint:wrapcheck // repository errors are logged by Export
	}

	if err := sink.Start(u); err != nil {
		return err //nolint:wrapcheck // see above
	}

	var after *items.Cursor

	for {
		page, err := s.repo.Items(ctx, userID, after, PageSize)
		if err != nil {
			return err //nolint:wrapcheck // see above
		}

		if err := sink.Page(page); err != nil {
			return err //nolint:wrapcheck // see above
		}

		if len(page) < PageSize {
			break
		}

		last := page[len(page)-1]
		after = &items.Cursor{SavedAt: last.SavedAt, ID: last.ID}
	}

	collections, err := s.repo.Collections(ctx, userID)
	if err != nil {
		return err //nolint:wrapcheck // see above
	}

	reminders, err := s.repo.Reminders(ctx, userID)
	if err != nil {
		return err //nolint:wrapcheck // see above
	}

	return sink.Finish(collections, reminders) //nolint:wrapcheck // see above
}
