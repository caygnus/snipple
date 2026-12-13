package search

import (
	"context"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	v1 "github.com/omkar273/snipple/server/internal/api/v1"
	"github.com/omkar273/snipple/server/internal/auth"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/ports"
)

func Handlers(s ports.Searcher) api.Handlers {
	return api.Handlers{Search: search(s)}
}

func search(s ports.Searcher) func(context.Context, *dto.SearchInput) (*dto.SearchOutput, error) {
	return func(ctx context.Context, in *dto.SearchInput) (*dto.SearchOutput, error) {
		res, err := s.Search(ctx, auth.UserID(ctx), ports.SearchParams{
			Query: in.Q, Mode: in.Mode, Limit: in.Limit, Platforms: in.Platform, Author: in.Author, Tag: in.Tag,
			CollectionID: lo.Ternary(in.CollectionID == "", nil, new(string(in.CollectionID))),
			From:         lo.Ternary(in.From.IsZero(), nil, &in.From),
			To:           lo.Ternary(in.To.IsZero(), nil, &in.To),
		})
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		out := &dto.SearchOutput{}
		out.Body = dto.SearchResponse{
			ModeUsed: res.ModeUsed, FellBackToKeyword: res.FellBackToKeyword,
			Results: lo.Map(res.Items, func(c items.Card, i int) dto.SearchResult {
				return dto.SearchResult{Item: v1.ItemCard(c), Score: res.Scores[i]}
			}),
		}

		return out, nil
	}
}
