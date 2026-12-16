package v1

import (
	"context"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/ports"
)

type SearchHandler struct{ service ports.SearchService }

func NewSearchHandler(service ports.SearchService) *SearchHandler {
	return &SearchHandler{service: service}
}

func (h *SearchHandler) Search(ctx context.Context, in *dto.SearchInput) (*dto.SearchOutput, error) {
	res, err := h.service.Search(ctx, ports.SearchParams{
		Query: in.Q, Mode: in.Mode, Limit: in.Limit,
		Platforms: in.Platform, Author: in.Author, Tag: in.Tag, CollectionID: string(in.CollectionID),
		From: lo.Ternary(in.From.IsZero(), nil, &in.From),
		To:   lo.Ternary(in.To.IsZero(), nil, &in.To),
	})
	if err != nil {
		return nil, err
	}

	out := &dto.SearchOutput{}
	out.Body = dto.SearchResponse{
		ModeUsed: res.ModeUsed, FellBackToKeyword: res.FellBackToKeyword,
		Results: lo.Map(res.Items, func(c items.Card, i int) dto.SearchResult {
			return dto.SearchResult{Item: ItemCard(c), Score: res.Scores[i]}
		}),
	}

	return out, nil
}
