package v1

import (
	"context"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/domain/items"
	domain "github.com/omkar273/snipple/server/internal/domain/resurface"
	svc "github.com/omkar273/snipple/server/internal/service/resurface"
)

type ResurfaceHandler struct{ service svc.ResurfaceService }

func NewResurfaceHandler(service svc.ResurfaceService) *ResurfaceHandler {
	return &ResurfaceHandler{service: service}
}

func (h *ResurfaceHandler) CreateReminder(ctx context.Context, in *dto.CreateReminderInput) (*dto.CreateReminderOutput, error) {
	r, err := h.service.CreateReminder(ctx, in.Body)
	if err != nil {
		return nil, err
	}

	return &dto.CreateReminderOutput{Body: reminder(*r)}, nil
}

func (h *ResurfaceHandler) ListReminders(ctx context.Context, _ *dto.ListRemindersInput) (*dto.ListRemindersOutput, error) {
	rows, err := h.service.ListReminders(ctx)
	if err != nil {
		return nil, err
	}

	return &dto.ListRemindersOutput{Body: lo.Map(rows, func(r domain.Reminder, _ int) dto.Reminder { return reminder(r) })}, nil
}

func (h *ResurfaceHandler) DeleteReminder(ctx context.Context, in *dto.DeleteReminderInput) (*dto.DeleteReminderOutput, error) {
	return &dto.DeleteReminderOutput{}, h.service.DeleteReminder(ctx, string(in.ID))
}

func (h *ResurfaceHandler) RegisterDevice(ctx context.Context, in *dto.RegisterDeviceInput) (*dto.RegisterDeviceOutput, error) {
	return &dto.RegisterDeviceOutput{}, h.service.RegisterDevice(ctx, in.Body)
}

func (h *ResurfaceHandler) UnregisterDevice(ctx context.Context, in *dto.UnregisterDeviceInput) (*dto.UnregisterDeviceOutput, error) {
	return &dto.UnregisterDeviceOutput{}, h.service.UnregisterDevice(ctx, in.FCMToken)
}

func (h *ResurfaceHandler) GetLatestDigest(ctx context.Context, _ *dto.GetLatestDigestInput) (*dto.GetLatestDigestOutput, error) {
	d, err := h.service.GetLatestDigest(ctx)
	if err != nil {
		return nil, err
	}

	return &dto.GetLatestDigestOutput{Body: dto.Digest{
		ID: dto.DigestID(d.ID), SentAt: d.SentAt, Items: lo.Map(d.Cards, func(c items.Card, _ int) dto.ItemCard { return ItemCard(c) }),
	}}, nil
}

func (h *ResurfaceHandler) MarkDigestOpened(ctx context.Context, in *dto.MarkDigestOpenedInput) (*dto.MarkDigestOpenedOutput, error) {
	return &dto.MarkDigestOpenedOutput{}, h.service.MarkDigestOpened(ctx, string(in.ID))
}

func reminder(r domain.Reminder) dto.Reminder {
	return dto.Reminder{ID: dto.ReminderID(r.ID), Item: ItemCard(r.Card), DueAt: r.DueAt, SentAt: r.SentAt}
}
