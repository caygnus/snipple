package items

import (
	"context"
	"net/http"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	v1 "github.com/omkar273/snipple/server/internal/api/v1"
	"github.com/omkar273/snipple/server/internal/auth"
	itemsvc "github.com/omkar273/snipple/server/internal/service/items"
)

func Handlers(s *itemsvc.Saver) api.Handlers {
	return api.Handlers{CreateItem: createItem(s)}
}

func createItem(s *itemsvc.Saver) func(context.Context, *dto.CreateItemInput) (*dto.CreateItemOutput, error) {
	return func(ctx context.Context, in *dto.CreateItemInput) (*dto.CreateItemOutput, error) {
		card, res, err := s.Create(ctx, auth.UserID(ctx), itemsvc.CreateInput{
			SavedPost: in.Body.SavedPost, Source: in.Body.Source, ThumbnailURL: in.Body.ThumbnailURL,
			CollectionID: string(in.Body.CollectionID),
		})
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.CreateItemOutput{
			Status: lo.Ternary(res.Duplicate, http.StatusOK, http.StatusCreated),
			Body: dto.CreateItemResponse{
				Item: v1.ItemCard(card), Duplicate: res.Duplicate, Requeued: res.Requeued, Restored: res.Restored,
			},
		}, nil
	}
}
