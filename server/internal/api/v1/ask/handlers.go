package ask

import (
	"context"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	v1 "github.com/omkar273/snipple/server/internal/api/v1"
	domain "github.com/omkar273/snipple/server/internal/domain/ask"
	"github.com/omkar273/snipple/server/internal/domain/items"
	asksvc "github.com/omkar273/snipple/server/internal/service/ask"
)

func Handlers(s asksvc.AskService) api.Handlers {
	return api.Handlers{Ask: ask(s)}
}

func ask(s asksvc.AskService) func(context.Context, *dto.AskInput) (*dto.AskOutput, error) {
	return func(ctx context.Context, in *dto.AskInput) (*dto.AskOutput, error) {
		res, err := s.Ask(ctx, in.Body)
		if err != nil {
			return nil, err
		}

		return &dto.AskOutput{Body: dto.AskResponse{
			Answer: res.Text, FellBack: res.FellBack, OverQuota: res.OverQuota,
			Citations: lo.Map(res.Citations, func(c domain.Citation, _ int) dto.Citation {
				return dto.Citation{N: c.N, Item: v1.ItemCard(c.Card)}
			}),
			FallbackResults: lo.Map(res.Fallback, func(c items.Card, _ int) dto.ItemCard { return v1.ItemCard(c) }),
		}}, nil
	}
}
