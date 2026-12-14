package billing

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/auth"
	svc "github.com/omkar273/snipple/server/internal/service/billing"
)

func Handlers(s *svc.Service, _ *river.Client[pgx.Tx]) api.Handlers {
	return api.Handlers{CreateCheckoutSession: checkout(s), CreatePortalSession: portal(s)}
}

func checkout(s *svc.Service) func(context.Context, *dto.CreateCheckoutSessionInput) (*dto.CreateCheckoutSessionOutput, error) {
	return func(ctx context.Context, _ *dto.CreateCheckoutSessionInput) (*dto.CreateCheckoutSessionOutput, error) {
		url, err := s.Checkout(ctx, auth.UserID(ctx))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.CreateCheckoutSessionOutput{Body: dto.UrlResponse{URL: url}}, nil
	}
}

func portal(s *svc.Service) func(context.Context, *dto.CreatePortalSessionInput) (*dto.CreatePortalSessionOutput, error) {
	return func(ctx context.Context, _ *dto.CreatePortalSessionInput) (*dto.CreatePortalSessionOutput, error) {
		url, err := s.Portal(ctx, auth.UserID(ctx))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.CreatePortalSessionOutput{Body: dto.UrlResponse{URL: url}}, nil
	}
}
