package collections

import (
	"context"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/auth"
	domain "github.com/omkar273/snipple/server/internal/domain/collections"
	svc "github.com/omkar273/snipple/server/internal/service/collections"
)

func Handlers(s *svc.Service) api.Handlers {
	return api.Handlers{
		ListCollections: list(s), CreateCollection: create(s), UpdateCollection: update(s), DeleteCollection: remove(s),
		AddCollectionItems: addItems(s), RemoveCollectionItem: removeItem(s),
		PublishCollection: publish(s), UnpublishCollection: unpublish(s), GetFolderOutcome: outcome(s),
	}
}

func list(s *svc.Service) func(context.Context, *dto.ListCollectionsInput) (*dto.ListCollectionsOutput, error) {
	return func(ctx context.Context, _ *dto.ListCollectionsInput) (*dto.ListCollectionsOutput, error) {
		rows, err := s.List(ctx, auth.UserID(ctx))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.ListCollectionsOutput{Body: lo.Map(rows, func(c domain.Collection, _ int) dto.Collection { return collection(s, c) })}, nil
	}
}

func create(s *svc.Service) func(context.Context, *dto.CreateCollectionInput) (*dto.CreateCollectionOutput, error) {
	return func(ctx context.Context, in *dto.CreateCollectionInput) (*dto.CreateCollectionOutput, error) {
		c, err := s.Create(ctx, auth.UserID(ctx), in.Body.Name)
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.CreateCollectionOutput{Body: collection(s, c)}, nil
	}
}

func update(s *svc.Service) func(context.Context, *dto.UpdateCollectionInput) (*dto.UpdateCollectionOutput, error) {
	return func(ctx context.Context, in *dto.UpdateCollectionInput) (*dto.UpdateCollectionOutput, error) {
		c, err := s.Rename(ctx, auth.UserID(ctx), string(in.ID), in.Body.Name)
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.UpdateCollectionOutput{Body: collection(s, c)}, nil
	}
}

func remove(s *svc.Service) func(context.Context, *dto.DeleteCollectionInput) (*dto.DeleteCollectionOutput, error) {
	return func(ctx context.Context, in *dto.DeleteCollectionInput) (*dto.DeleteCollectionOutput, error) {
		return &dto.DeleteCollectionOutput{}, s.Delete(ctx, auth.UserID(ctx), string(in.ID)) //nolint:wrapcheck // service errors are already classified
	}
}

func addItems(s *svc.Service) func(context.Context, *dto.AddCollectionItemsInput) (*dto.AddCollectionItemsOutput, error) {
	return func(ctx context.Context, in *dto.AddCollectionItemsInput) (*dto.AddCollectionItemsOutput, error) {
		ids := lo.Map(in.Body.ItemIDs, func(id dto.ItemID, _ int) string { return string(id) })

		return &dto.AddCollectionItemsOutput{}, s.AddItems(ctx, auth.UserID(ctx), string(in.ID), ids) //nolint:wrapcheck // service errors are already classified
	}
}

func removeItem(s *svc.Service) func(context.Context, *dto.RemoveCollectionItemInput) (*dto.RemoveCollectionItemOutput, error) {
	return func(ctx context.Context, in *dto.RemoveCollectionItemInput) (*dto.RemoveCollectionItemOutput, error) {
		return &dto.RemoveCollectionItemOutput{}, s.RemoveItem(ctx, auth.UserID(ctx), string(in.ID), string(in.ItemID)) //nolint:wrapcheck // service errors are already classified
	}
}

func publish(s *svc.Service) func(context.Context, *dto.PublishCollectionInput) (*dto.PublishCollectionOutput, error) {
	return func(ctx context.Context, in *dto.PublishCollectionInput) (*dto.PublishCollectionOutput, error) {
		c, err := s.Publish(ctx, auth.UserID(ctx), string(in.ID))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.PublishCollectionOutput{Body: collection(s, c)}, nil
	}
}

func unpublish(s *svc.Service) func(context.Context, *dto.UnpublishCollectionInput) (*dto.UnpublishCollectionOutput, error) {
	return func(ctx context.Context, in *dto.UnpublishCollectionInput) (*dto.UnpublishCollectionOutput, error) {
		c, err := s.Unpublish(ctx, auth.UserID(ctx), string(in.ID))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.UnpublishCollectionOutput{Body: collection(s, c)}, nil
	}
}

func outcome(s *svc.Service) func(context.Context, *dto.GetFolderOutcomeInput) (*dto.GetFolderOutcomeOutput, error) {
	return func(ctx context.Context, in *dto.GetFolderOutcomeInput) (*dto.GetFolderOutcomeOutput, error) {
		o, err := s.Outcome(ctx, auth.UserID(ctx), string(in.ID), in.Kind)
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.GetFolderOutcomeOutput{Body: dto.FolderOutcome{
			Kind: o.Kind, MapsURLs: o.MapsURLs,
			Items: lo.Map(o.Items, func(i svc.OutcomeItem, _ int) dto.OutcomeItem {
				ids := lo.Map(i.ItemIDs, func(id string, _ int) dto.ItemID { return dto.ItemID(id) })
				if o.Kind == svc.KindMap {
					return dto.OutcomeItem{Name: i.Name, Address: i.Address, ItemID: ids[0]}
				}

				return dto.OutcomeItem{Name: i.Name, Quantities: i.Quantities, ItemIDs: ids}
			}),
		}}, nil
	}
}

func collection(s *svc.Service, c domain.Collection) dto.Collection {
	return dto.Collection{
		ID: dto.FolderID(c.ID), Name: c.Name, Origin: c.Origin, ItemCount: c.ItemCount, Outcomes: c.Outcomes,
		PublicSlug: c.PublicSlug, PublicURL: s.PublicURL(c.PublicSlug), CreatedAt: c.CreatedAt,
	}
}
