package v1

import (
	"context"
	"runtime/debug"

	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/config"
	domain "github.com/omkar273/snipple/server/internal/domain/account"
	svc "github.com/omkar273/snipple/server/internal/service/account"
)

type AccountHandler struct {
	service svc.AccountService
	config  dto.ServerConfig
}

func NewAccountHandler(service svc.AccountService, cfg *config.Configuration) *AccountHandler {
	return &AccountHandler{service: service, config: serverConfig(cfg)}
}

func serverConfig(cfg *config.Configuration) dto.ServerConfig {
	version := ""
	if info, ok := debug.ReadBuildInfo(); ok {
		version = info.Main.Version
	}

	body := dto.ServerConfig{
		SupabaseURL:         cfg.Supabase.URL,
		SupabaseAnonKey:     cfg.Supabase.AnonKey,
		WebAppURL:           cfg.WebAppURL(),
		BillingEnabled:      cfg.BillingEnabled(),
		UpgradeEnabled:      cfg.BillingEnabled() && cfg.Billing.UpgradeEnabled,
		PushEnabled:         cfg.PushEnabled(),
		TelegramBotUsername: cfg.Telegram.BotUsername,
		MCPURL:              cfg.Server.PublicURL + "/mcp",
		Version:             version,
		PlayURL:             cfg.Android.PlayURL,
	}
	if cfg.PostHog.Key != "" {
		body.PostHogKey, body.PostHogHost = cfg.PostHog.Key, cfg.PostHog.Host
	}

	return body
}

func (h *AccountHandler) GetConfig(context.Context, *dto.GetConfigInput) (*dto.GetConfigOutput, error) {
	return &dto.GetConfigOutput{Body: h.config}, nil
}

func (h *AccountHandler) GetMe(ctx context.Context, _ *dto.GetMeInput) (*dto.GetMeOutput, error) {
	a, err := h.service.Me(ctx)
	if err != nil {
		return nil, err
	}

	return &dto.GetMeOutput{Body: me(*a)}, nil
}

func (h *AccountHandler) UpdateMe(ctx context.Context, in *dto.UpdateMeInput) (*dto.UpdateMeOutput, error) {
	a, err := h.service.UpdateMe(ctx, in.Body)
	if err != nil {
		return nil, err
	}

	return &dto.UpdateMeOutput{Body: me(*a)}, nil
}

func (h *AccountHandler) DeleteMe(ctx context.Context, _ *dto.DeleteMeInput) (*dto.DeleteMeOutput, error) {
	if err := h.service.Delete(ctx); err != nil {
		return nil, err
	}

	return &dto.DeleteMeOutput{}, nil
}

func me(a domain.Account) dto.Me {
	return dto.Me{
		ID: a.ID, Email: a.Email, Timezone: a.Timezone, Plan: a.Plan,
		Digest: dto.DigestSettings{Enabled: a.DigestEnabled, Day: a.DigestDay, Hour: a.DigestHour},
		Usage: dto.Usage{
			Month: a.Month, Saves: a.Usage.Saves, AudioSeconds: a.Usage.AudioSeconds, Asks: a.Usage.Asks,
			AITokens: int(a.Usage.AITokens),
			Limits:   dto.UsageLimits{Saves: int(a.Limits.Saves), AudioSeconds: int(a.Limits.AudioSeconds), Asks: int(a.Limits.Asks)},
		},
		TelegramLinked: a.TelegramLinked, ShareUsageData: a.ShareUsageData, AutoFile: a.AutoFile,
	}
}
