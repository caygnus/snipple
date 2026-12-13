package account

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/samber/lo"
	"go.uber.org/zap"

	ierr "github.com/omkar273/snipple/server/internal/errors"
)

func (s *Service) Delete(ctx context.Context, userID uuid.UUID) error {
	owners, err := s.repo.MediaOwners(ctx, userID)
	if err != nil {
		return err //nolint:wrapcheck // the repository classifies its errors
	}

	if err := s.billing.CancelSubscription(ctx, userID); err != nil {
		return ierr.Wrap(err, ierr.CodeUpstreamFailed, "could not cancel the subscription, try again")
	}

	if err := s.deleteAuthUser(ctx, userID); err != nil {
		return ierr.Wrap(err, ierr.CodeUpstreamFailed, "could not delete the sign-in account, try again")
	}

	s.verifier.Forget(userID)

	prefixes := append(
		lo.Map(owners.ItemIDs, func(id string, _ int) string { return "items/" + id + "/" }),
		lo.Map(owners.ImportIDs, func(id string, _ int) string { return "imports/" + id + "/" })...,
	)
	for _, prefix := range prefixes {
		if err := s.store.Delete(prefix); err != nil {
			s.logger.Warn("account_media_delete_failed", zap.String("prefix", prefix), zap.Error(err))
		}
	}

	s.logger.Info("account_deleted", zap.String("user_id", userID.String()), zap.Int("items", len(owners.ItemIDs)))

	return nil
}

func (s *Service) deleteAuthUser(ctx context.Context, userID uuid.UUID) error {
	url := strings.TrimRight(s.cfg.Supabase.URL, "/") + "/auth/v1/admin/users/" + userID.String()

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, http.NoBody)
	if err != nil {
		return fmt.Errorf("build admin request: %w", err)
	}

	req.Header.Set("Apikey", s.cfg.Supabase.SecretKey)
	req.Header.Set("Authorization", "Bearer "+s.cfg.Supabase.SecretKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("supabase admin: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if !lo.Contains([]int{http.StatusOK, http.StatusNoContent, http.StatusNotFound}, resp.StatusCode) {
		return fmt.Errorf("supabase admin: status %d", resp.StatusCode) //nolint:err113 // the status is the whole error
	}

	return nil
}
