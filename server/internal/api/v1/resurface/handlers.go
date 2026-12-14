package resurface

import (
	"context"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	v1 "github.com/omkar273/snipple/server/internal/api/v1"
	"github.com/omkar273/snipple/server/internal/auth"
	"github.com/omkar273/snipple/server/internal/domain/items"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	svc "github.com/omkar273/snipple/server/internal/service/resurface"
)

func Handlers(s *svc.Service) api.Handlers {
	return api.Handlers{
		CreateReminder: createReminder(s), ListReminders: listReminders(s), DeleteReminder: deleteReminder(s),
		RegisterDevice: registerDevice(s), UnregisterDevice: unregisterDevice(s),
		GetLatestDigest: getLatestDigest(s), MarkDigestOpened: markDigestOpened(s),
	}
}

func createReminder(s *svc.Service) func(context.Context, *dto.CreateReminderInput) (*dto.CreateReminderOutput, error) {
	return func(ctx context.Context, in *dto.CreateReminderInput) (*dto.CreateReminderOutput, error) {
		r, err := s.CreateReminder(ctx, auth.UserID(ctx), string(in.Body.ItemID), in.Body.Days, in.Body.DueAt)
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.CreateReminderOutput{Body: reminder(r)}, nil
	}
}

func listReminders(s *svc.Service) func(context.Context, *dto.ListRemindersInput) (*dto.ListRemindersOutput, error) {
	return func(ctx context.Context, _ *dto.ListRemindersInput) (*dto.ListRemindersOutput, error) {
		rows, err := s.ListReminders(ctx, auth.UserID(ctx))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.ListRemindersOutput{Body: lo.Map(rows, func(r domain.Reminder, _ int) dto.Reminder { return reminder(r) })}, nil
	}
}

func deleteReminder(s *svc.Service) func(context.Context, *dto.DeleteReminderInput) (*dto.DeleteReminderOutput, error) {
	return func(ctx context.Context, in *dto.DeleteReminderInput) (*dto.DeleteReminderOutput, error) {
		return &dto.DeleteReminderOutput{}, s.DeleteReminder(ctx, auth.UserID(ctx), string(in.ID)) //nolint:wrapcheck // service errors are already classified
	}
}

func registerDevice(s *svc.Service) func(context.Context, *dto.RegisterDeviceInput) (*dto.RegisterDeviceOutput, error) {
	return func(ctx context.Context, in *dto.RegisterDeviceInput) (*dto.RegisterDeviceOutput, error) {
		return &dto.RegisterDeviceOutput{}, s.RegisterDevice(ctx, auth.UserID(ctx), in.Body.FCMToken) //nolint:wrapcheck // service errors are already classified
	}
}

func unregisterDevice(s *svc.Service) func(context.Context, *dto.UnregisterDeviceInput) (*dto.UnregisterDeviceOutput, error) {
	return func(ctx context.Context, in *dto.UnregisterDeviceInput) (*dto.UnregisterDeviceOutput, error) {
		return &dto.UnregisterDeviceOutput{}, s.UnregisterDevice(ctx, auth.UserID(ctx), in.FCMToken) //nolint:wrapcheck // service errors are already classified
	}
}

func getLatestDigest(s *svc.Service) func(context.Context, *dto.GetLatestDigestInput) (*dto.GetLatestDigestOutput, error) {
	return func(ctx context.Context, _ *dto.GetLatestDigestInput) (*dto.GetLatestDigestOutput, error) {
		d, err := s.GetLatestDigest(ctx, auth.UserID(ctx))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.GetLatestDigestOutput{Body: dto.Digest{
			ID: dto.DigestID(d.ID), SentAt: d.SentAt, Items: lo.Map(d.Cards, func(c items.Card, _ int) dto.ItemCard { return v1.ItemCard(c) }),
		}}, nil
	}
}

func markDigestOpened(s *svc.Service) func(context.Context, *dto.MarkDigestOpenedInput) (*dto.MarkDigestOpenedOutput, error) {
	return func(ctx context.Context, in *dto.MarkDigestOpenedInput) (*dto.MarkDigestOpenedOutput, error) {
		return &dto.MarkDigestOpenedOutput{}, s.MarkDigestOpened(ctx, auth.UserID(ctx), string(in.ID)) //nolint:wrapcheck // service errors are already classified
	}
}

func reminder(r domain.Reminder) dto.Reminder {
	return dto.Reminder{ID: dto.ReminderID(r.ID), Item: v1.ItemCard(r.Card), DueAt: r.DueAt, SentAt: r.SentAt}
}
