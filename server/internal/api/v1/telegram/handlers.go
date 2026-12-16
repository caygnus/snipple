package telegram

import (
	"context"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/auth"
	svc "github.com/omkar273/snipple/server/internal/service/telegram"
)

func Handlers(s svc.TelegramService) api.Handlers {
	return api.Handlers{CreateTelegramLinkCode: createLinkCode(s), UnlinkTelegram: unlink(s)}
}

func createLinkCode(s svc.TelegramService) func(context.Context, *dto.CreateTelegramLinkCodeInput) (*dto.CreateTelegramLinkCodeOutput, error) {
	return func(ctx context.Context, _ *dto.CreateTelegramLinkCodeInput) (*dto.CreateTelegramLinkCodeOutput, error) {
		c, err := s.CreateLinkCode(ctx, auth.UserID(ctx))
		if err != nil {
			return nil, err
		}

		return &dto.CreateTelegramLinkCodeOutput{Body: dto.TelegramLinkCode{Code: c.Code, DeepLink: c.DeepLink, ExpiresAt: c.ExpiresAt}}, nil
	}
}

func unlink(s svc.TelegramService) func(context.Context, *dto.UnlinkTelegramInput) (*dto.UnlinkTelegramOutput, error) {
	return func(ctx context.Context, _ *dto.UnlinkTelegramInput) (*dto.UnlinkTelegramOutput, error) {
		return &dto.UnlinkTelegramOutput{}, s.Unlink(ctx, auth.UserID(ctx))
	}
}
