package account

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/google/uuid"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/auth"
	"github.com/omkar273/snipple/server/internal/config"
	domain "github.com/omkar273/snipple/server/internal/domain/account"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/types"
	"github.com/omkar273/snipple/server/pkg/media"
)

const adminTimeout = 10 * time.Second

type AccountService interface {
	Me(ctx context.Context, userID uuid.UUID) (domain.Account, error)
	UpdateMe(ctx context.Context, userID uuid.UUID, in domain.Settings) (domain.Account, error)
	Delete(ctx context.Context, userID uuid.UUID) error
}

type accountService struct {
	repo     domain.Repository
	billing  ports.BillingService
	store    *media.Store
	verifier *auth.Verifier
	cfg      *config.Configuration
	logger   *zap.Logger
	client   *http.Client
}

func NewAccountService(p service.Params, repository domain.Repository, billing ports.BillingService, store *media.Store, verifier *auth.Verifier) AccountService {
	return &accountService{
		repo: repository, billing: billing, store: store, verifier: verifier, cfg: p.Config, logger: p.Logger,
		client: &http.Client{Timeout: adminTimeout},
	}
}

func (s *accountService) Me(ctx context.Context, userID uuid.UUID) (domain.Account, error) {
	now := time.Now().UTC()

	a, err := s.repo.Get(ctx, userID, time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		return domain.Account{}, err
	}

	a.Limits.Saves, a.Limits.AudioSeconds, a.Limits.Asks = s.cfg.PlanLimits(types.Plan(a.Plan))

	return a, nil
}

func (s *accountService) UpdateMe(ctx context.Context, userID uuid.UUID, in domain.Settings) (domain.Account, error) {
	if in.Timezone != nil {
		if _, err := time.LoadLocation(*in.Timezone); err != nil || *in.Timezone == "" || *in.Timezone == "Local" {
			return domain.Account{}, ierr.New(ierr.CodeBadTimezone, "timezone must be an IANA zone such as Asia/Kolkata")
		}
	}

	if err := s.repo.Update(ctx, userID, in); err != nil {
		return domain.Account{}, err
	}

	return s.Me(ctx, userID)
}

func (s *accountService) Delete(ctx context.Context, userID uuid.UUID) error {
	owners, err := s.repo.MediaOwners(ctx, userID)
	if err != nil {
		return err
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

func (s *accountService) deleteAuthUser(ctx context.Context, userID uuid.UUID) error {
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

type assetLink struct {
	Relation []string `json:"relation"`
	Target   struct {
		Namespace    string   `json:"namespace"`
		PackageName  string   `json:"package_name"`
		Fingerprints []string `json:"sha256_cert_fingerprints"`
	} `json:"target"`
}

func AssetLinks(cfg *config.Configuration) http.Handler {
	fingerprints := lo.FilterMap(strings.Split(cfg.Android.CertSHA256, ","), func(f string, _ int) (string, bool) {
		f = strings.ToUpper(strings.TrimSpace(f))

		return f, f != ""
	})

	link := assetLink{Relation: []string{"delegate_permission/common.handle_all_urls"}}
	link.Target.Namespace = "android_app"
	link.Target.PackageName = cfg.Android.PackageName
	link.Target.Fingerprints = fingerprints

	body, _ := json.Marshal([]assetLink{link}) //nolint:errchkjson // the body has plain fields

	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if len(fingerprints) == 0 {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(ierr.Respond(ierr.New(ierr.CodeNotFound, "not found"))) //nolint:errchkjson // the response has plain fields

			return
		}

		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(body)
	})
}
