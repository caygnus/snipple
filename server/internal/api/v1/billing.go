package v1

import (
	"context"

	"github.com/omkar273/snipple/server/internal/api/dto"
	svc "github.com/omkar273/snipple/server/internal/service/billing"
)

type BillingHandler struct{ service svc.BillingService }

func NewBillingHandler(service svc.BillingService) *BillingHandler {
	return &BillingHandler{service: service}
}

func (h *BillingHandler) DodoWebhook(ctx context.Context, in *dto.DodoWebhookInput) (*dto.DodoWebhookOutput, error) {
	err := h.service.Webhook(ctx, in)
	if err != nil {
		return nil, err
	}

	return &dto.DodoWebhookOutput{}, nil
}

func (h *BillingHandler) Checkout(ctx context.Context, _ *dto.CreateCheckoutSessionInput) (*dto.CreateCheckoutSessionOutput, error) {
	url, err := h.service.Checkout(ctx)
	if err != nil {
		return nil, err
	}

	return &dto.CreateCheckoutSessionOutput{Body: dto.UrlResponse{URL: url}}, nil
}

func (h *BillingHandler) Portal(ctx context.Context, _ *dto.CreatePortalSessionInput) (*dto.CreatePortalSessionOutput, error) {
	url, err := h.service.Portal(ctx)
	if err != nil {
		return nil, err
	}

	return &dto.CreatePortalSessionOutput{Body: dto.UrlResponse{URL: url}}, nil
}
