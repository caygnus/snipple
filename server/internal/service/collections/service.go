package collections

import (
	"context"
	"crypto/rand"
	"strings"

	"github.com/google/uuid"

	"github.com/omkar273/snipple/server/internal/config"
	domain "github.com/omkar273/snipple/server/internal/domain/collections"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/types"
)

type Service struct {
	repo      domain.Repository
	billing   ports.BillingAccount
	publicURL string
}

func New(repo domain.Repository, billing ports.BillingAccount, cfg *config.Configuration) *Service {
	return &Service{repo: repo, billing: billing, publicURL: cfg.Server.PublicURL}
}

func (s *Service) PublicURL(slug string) string {
	if slug == "" {
		return ""
	}

	return s.publicURL + "/c/" + slug
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]domain.Collection, error) {
	return s.repo.List(ctx, userID) //nolint:wrapcheck // repository errors are already classified
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, name string) (domain.Collection, error) {
	name, err := cleanName(name)
	if err != nil {
		return domain.Collection{}, err
	}

	return s.repo.Create(ctx, userID, types.GenerateUIDWithPrefix(types.PrefixFolder), name) //nolint:wrapcheck // repository errors are already classified
}

func (s *Service) Rename(ctx context.Context, userID uuid.UUID, id, name string) (domain.Collection, error) {
	name, err := cleanName(name)
	if err != nil {
		return domain.Collection{}, err
	}

	return s.repo.Rename(ctx, userID, id, name) //nolint:wrapcheck // repository errors are already classified
}

func (s *Service) Delete(ctx context.Context, userID uuid.UUID, id string) error {
	return s.repo.Archive(ctx, userID, id) //nolint:wrapcheck // repository errors are already classified
}

func (s *Service) AddItems(ctx context.Context, userID uuid.UUID, id string, itemIDs []string) error {
	return s.repo.AddItems(ctx, userID, id, itemIDs) //nolint:wrapcheck // repository errors are already classified
}

func (s *Service) RemoveItem(ctx context.Context, userID uuid.UUID, id, itemID string) error {
	return s.repo.RemoveItem(ctx, userID, id, itemID) //nolint:wrapcheck // repository errors are already classified
}

func (s *Service) Publish(ctx context.Context, userID uuid.UUID, id string) (domain.Collection, error) {
	return s.repo.Publish(ctx, userID, id, strings.ToLower(rand.Text())) //nolint:wrapcheck // repository errors are already classified
}

func (s *Service) Unpublish(ctx context.Context, userID uuid.UUID, id string) (domain.Collection, error) {
	return s.repo.Unpublish(ctx, userID, id) //nolint:wrapcheck // repository errors are already classified
}

func cleanName(name string) (string, error) {
	if name = strings.TrimSpace(name); name == "" {
		return "", ierr.New(ierr.CodeUnprocessable, "a folder needs a name")
	}

	return name, nil
}
