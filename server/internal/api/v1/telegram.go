package v1

import (
	"context"

	"github.com/omkar273/snipple/server/internal/api/dto"
	svc "github.com/omkar273/snipple/server/internal/service/telegram"
)

type TelegramHandler struct{ service svc.TelegramService }

func NewTelegramHandler(service svc.TelegramService) *TelegramHandler {
	return &TelegramHandler{service: service}
}

func (h *TelegramHandler) CreateLinkCode(ctx context.Context, _ *dto.CreateTelegramLinkCodeInput) (*dto.CreateTelegramLinkCodeOutput, error) {
	c, err := h.service.CreateLinkCode(ctx)
	if err != nil {
		return nil, err
	}

	return &dto.CreateTelegramLinkCodeOutput{Body: dto.TelegramLinkCode{Code: c.Code, DeepLink: c.DeepLink, ExpiresAt: c.ExpiresAt}}, nil
}

func (h *TelegramHandler) Unlink(ctx context.Context, _ *dto.UnlinkTelegramInput) (*dto.UnlinkTelegramOutput, error) {
	return &dto.UnlinkTelegramOutput{}, h.service.Unlink(ctx)
}
