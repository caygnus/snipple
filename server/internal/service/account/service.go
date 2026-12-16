package account

import (
	"net/http"
	"time"

	"go.uber.org/zap"

	"go.uber.org/fx"

	"github.com/omkar273/snipple/server/internal/auth"
	"github.com/omkar273/snipple/server/internal/config"
	domain "github.com/omkar273/snipple/server/internal/domain/account"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/service"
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

type Params struct {
	fx.In
	service.Params

	Repository domain.Repository
	Billing    ports.BillingAccount
	MediaStore *media.Store
	Verifier   *auth.Verifier
}

func New(p Params) *Service {
	return &Service{
		repo: p.Repository, billing: p.Billing, store: p.MediaStore, verifier: p.Verifier, cfg: p.Config, logger: p.Logger,
		client: &http.Client{Timeout: adminTimeout},
	}
}
