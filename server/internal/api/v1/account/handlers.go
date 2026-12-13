package account

import (
	"context"
	"runtime/debug"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/auth"
	"github.com/omkar273/snipple/server/internal/config"
	domain "github.com/omkar273/snipple/server/internal/domain/account"
	svc "github.com/omkar273/snipple/server/internal/service/account"
)

func Handlers(s *svc.Service, cfg *config.Configuration) api.Handlers {
	return api.Handlers{GetConfig: getConfig(cfg), GetMe: getMe(s), UpdateMe: updateMe(s), DeleteMe: deleteMe(s)}
}

func getConfig(cfg *config.Configuration) func(context.Context, *dto.GetConfigInput) (*dto.GetConfigOutput, error) {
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

	return func(context.Context, *dto.GetConfigInput) (*dto.GetConfigOutput, error) {
		return &dto.GetConfigOutput{Body: body}, nil
	}
}

func getMe(s *svc.Service) func(context.Context, *dto.GetMeInput) (*dto.GetMeOutput, error) {
	return func(ctx context.Context, _ *dto.GetMeInput) (*dto.GetMeOutput, error) {
		a, err := s.Me(ctx, auth.UserID(ctx))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.GetMeOutput{Body: me(a)}, nil
	}
}

func updateMe(s *svc.Service) func(context.Context, *dto.UpdateMeInput) (*dto.UpdateMeOutput, error) {
	return func(ctx context.Context, in *dto.UpdateMeInput) (*dto.UpdateMeOutput, error) {
		set := domain.Settings{
			Timezone: in.Body.Timezone, ShareUsageData: in.Body.ShareUsageData, AutoFile: in.Body.AutoFile,
		}
		if d := in.Body.Digest; d != nil {
			set.DigestEnabled, set.DigestDay, set.DigestHour = d.Enabled, d.Day, d.Hour
		}

		a, err := s.UpdateMe(ctx, auth.UserID(ctx), set)
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.UpdateMeOutput{Body: me(a)}, nil
	}
}

func deleteMe(s *svc.Service) func(context.Context, *dto.DeleteMeInput) (*dto.DeleteMeOutput, error) {
	return func(ctx context.Context, _ *dto.DeleteMeInput) (*dto.DeleteMeOutput, error) {
		if err := s.Delete(ctx, auth.UserID(ctx)); err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.DeleteMeOutput{}, nil
	}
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
