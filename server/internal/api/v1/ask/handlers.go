package ask

import (
	"context"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	v1 "github.com/omkar273/snipple/server/internal/api/v1"
	"github.com/omkar273/snipple/server/internal/auth"
	domain "github.com/omkar273/snipple/server/internal/domain/ask"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	asksvc "github.com/omkar273/snipple/server/internal/service/ask"
)

func Handlers(s *asksvc.Service) api.Handlers {
	return api.Handlers{Ask: ask(s)}
}

func ask(s *asksvc.Service) func(context.Context, *dto.AskInput) (*dto.AskOutput, error) {
	return func(ctx context.Context, in *dto.AskInput) (*dto.AskOutput, error) {
		f := lo.FromPtr(in.Body.Filters)

		res, err := s.Ask(ctx, auth.UserID(ctx), in.Body.Question, ports.SearchParams{
			Platforms: f.Platforms, Author: f.Author, Tag: f.Tag, From: f.From, To: f.To,
			CollectionID: lo.Ternary(f.CollectionID == "", nil, new(string(f.CollectionID))),
		})
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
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
