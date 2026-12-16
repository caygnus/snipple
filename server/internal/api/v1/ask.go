package v1

import (
	"context"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api/dto"
	domain "github.com/omkar273/snipple/server/internal/domain/ask"
	"github.com/omkar273/snipple/server/internal/domain/items"
	asksvc "github.com/omkar273/snipple/server/internal/service/ask"
)

type AskHandler struct{ service asksvc.AskService }

func NewAskHandler(service asksvc.AskService) *AskHandler { return &AskHandler{service: service} }

func (h *AskHandler) Ask(ctx context.Context, in *dto.AskInput) (*dto.AskOutput, error) {
	res, err := h.service.Ask(ctx, in.Body)
	if err != nil {
		return nil, err
	}

	return &dto.AskOutput{Body: dto.AskResponse{
		Answer: res.Text, FellBack: res.FellBack, OverQuota: res.OverQuota,
		Citations: lo.Map(res.Citations, func(c domain.Citation, _ int) dto.Citation {
			return dto.Citation{N: c.N, Item: ItemCard(c.Card)}
		}),
		FallbackResults: lo.Map(res.Fallback, func(c items.Card, _ int) dto.ItemCard { return ItemCard(c) }),
	}}, nil
}
