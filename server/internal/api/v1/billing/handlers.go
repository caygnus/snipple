package billing

import (
	"context"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	svc "github.com/omkar273/snipple/server/internal/service/billing"
)

func Handlers(s svc.BillingService) api.Handlers {
	return api.Handlers{CreateCheckoutSession: checkout(s), CreatePortalSession: portal(s), DodoWebhook: dodoWebhook(s)}
}

func dodoWebhook(s svc.BillingService) func(context.Context, *dto.DodoWebhookInput) (*dto.DodoWebhookOutput, error) {
	return func(ctx context.Context, in *dto.DodoWebhookInput) (*dto.DodoWebhookOutput, error) {
		err := s.Webhook(ctx, in)
		if err != nil {
			return nil, err
		}

		return &dto.DodoWebhookOutput{}, nil
	}
}

func checkout(s svc.BillingService) func(context.Context, *dto.CreateCheckoutSessionInput) (*dto.CreateCheckoutSessionOutput, error) {
	return func(ctx context.Context, _ *dto.CreateCheckoutSessionInput) (*dto.CreateCheckoutSessionOutput, error) {
		url, err := s.Checkout(ctx)
		if err != nil {
			return nil, err
		}

		return &dto.CreateCheckoutSessionOutput{Body: dto.UrlResponse{URL: url}}, nil
	}
}

func portal(s svc.BillingService) func(context.Context, *dto.CreatePortalSessionInput) (*dto.CreatePortalSessionOutput, error) {
	return func(ctx context.Context, _ *dto.CreatePortalSessionInput) (*dto.CreatePortalSessionOutput, error) {
		url, err := s.Portal(ctx)
		if err != nil {
			return nil, err
		}

		return &dto.CreatePortalSessionOutput{Body: dto.UrlResponse{URL: url}}, nil
	}
}
