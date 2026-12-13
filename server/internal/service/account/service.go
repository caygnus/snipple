package account

import (
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/auth"
	"github.com/omkar273/snipple/server/internal/config"
	domain "github.com/omkar273/snipple/server/internal/domain/account"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/pkg/media"
)

const adminTimeout = 10 * time.Second

type Service struct {
	repo     domain.Repository
	billing  ports.BillingAccount
	store    *media.Store
	verifier *auth.Verifier
	cfg      *config.Configuration
	logger   *zap.Logger
	client   *http.Client
}

func New(
	repo domain.Repository, billing ports.BillingAccount, store *media.Store, verifier *auth.Verifier,
	cfg *config.Configuration, logger *zap.Logger,
) *Service {
	return &Service{
		repo: repo, billing: billing, store: store, verifier: verifier, cfg: cfg, logger: logger,
		client: &http.Client{Timeout: adminTimeout},
	}
}
