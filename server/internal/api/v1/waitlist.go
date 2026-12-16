package v1

import (
	"context"

	"github.com/omkar273/snipple/server/internal/api/dto"
	svc "github.com/omkar273/snipple/server/internal/service/waitlist"
)

type WaitlistHandler struct{ service svc.WaitlistService }

func NewWaitlistHandler(service svc.WaitlistService) *WaitlistHandler {
	return &WaitlistHandler{service: service}
}

func (h *WaitlistHandler) JoinIOS(ctx context.Context, in *dto.JoinWaitlistInput) (*dto.JoinWaitlistOutput, error) {
	if err := h.service.JoinIOS(ctx, in.Body); err != nil {
		return nil, err
	}

	return &dto.JoinWaitlistOutput{}, nil
}
