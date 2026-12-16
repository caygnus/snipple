package export

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	domain "github.com/omkar273/snipple/server/internal/domain/export"
	"github.com/omkar273/snipple/server/internal/domain/items"
)

const PageSize = 500

type ExportService interface {
	Export(ctx context.Context, userID uuid.UUID, sink domain.Sink) error
}

type exportService struct {
	repo   domain.Repository
	logger *zap.Logger
}

func NewExportService(repo domain.Repository, logger *zap.Logger) ExportService {
	return &exportService{repo: repo, logger: logger}
}

func (s *exportService) Export(ctx context.Context, userID uuid.UUID, sink domain.Sink) error {
	err := s.stream(ctx, userID, sink)
	if err != nil {
		s.logger.Error("export_failed", zap.String("user_id", userID.String()), zap.Error(err))
	}

	return err
}

func (s *exportService) stream(ctx context.Context, userID uuid.UUID, sink domain.Sink) error {
	u, err := s.repo.User(ctx, userID)
	if err != nil {
		return err
	}

	if err := sink.Start(*u); err != nil {
		return err
	}

	var after *items.Cursor

	for {
		page, err := s.repo.Items(ctx, userID, after, PageSize)
		if err != nil {
			return err
		}

		if err := sink.Page(page); err != nil {
			return err
		}

		if len(page) < PageSize {
			break
		}

		last := page[len(page)-1]
		after = &items.Cursor{SavedAt: last.SavedAt, ID: last.ID}
	}

	collections, err := s.repo.Collections(ctx, userID)
	if err != nil {
		return err
	}

	reminders, err := s.repo.Reminders(ctx, userID)
	if err != nil {
		return err
	}

	return sink.Finish(collections, reminders)
}
