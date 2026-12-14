package telegram

import (
	"context"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/auth"
	svc "github.com/omkar273/snipple/server/internal/service/telegram"
)

func Handlers(l *svc.Linker) api.Handlers {
	return api.Handlers{CreateTelegramLinkCode: createLinkCode(l), UnlinkTelegram: unlink(l)}
}

func createLinkCode(l *svc.Linker) func(context.Context, *dto.CreateTelegramLinkCodeInput) (*dto.CreateTelegramLinkCodeOutput, error) {
	return func(ctx context.Context, _ *dto.CreateTelegramLinkCodeInput) (*dto.CreateTelegramLinkCodeOutput, error) {
		c, err := l.CreateLinkCode(ctx, auth.UserID(ctx))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.CreateTelegramLinkCodeOutput{Body: dto.TelegramLinkCode{Code: c.Code, DeepLink: c.DeepLink, ExpiresAt: c.ExpiresAt}}, nil
	}
}

func unlink(l *svc.Linker) func(context.Context, *dto.UnlinkTelegramInput) (*dto.UnlinkTelegramOutput, error) {
	return func(ctx context.Context, _ *dto.UnlinkTelegramInput) (*dto.UnlinkTelegramOutput, error) {
		return &dto.UnlinkTelegramOutput{}, l.Unlink(ctx, auth.UserID(ctx)) //nolint:wrapcheck // service errors are already classified
	}
}
