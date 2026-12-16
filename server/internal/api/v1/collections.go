package v1

import (
	"context"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api/dto"
	domain "github.com/omkar273/snipple/server/internal/domain/collections"
	svc "github.com/omkar273/snipple/server/internal/service/collections"
)

type CollectionHandler struct{ service svc.CollectionService }

func NewCollectionHandler(service svc.CollectionService) *CollectionHandler {
	return &CollectionHandler{service: service}
}

func (h *CollectionHandler) List(ctx context.Context, _ *dto.ListCollectionsInput) (*dto.ListCollectionsOutput, error) {
	rows, err := h.service.List(ctx)
	if err != nil {
		return nil, err
	}

	return &dto.ListCollectionsOutput{Body: lo.Map(rows, func(c domain.Collection, _ int) dto.Collection { return h.collection(c) })}, nil
}

func (h *CollectionHandler) Create(ctx context.Context, in *dto.CreateCollectionInput) (*dto.CreateCollectionOutput, error) {
	c, err := h.service.Create(ctx, in.Body)
	if err != nil {
		return nil, err
	}

	return &dto.CreateCollectionOutput{Body: h.collection(*c)}, nil
}

func (h *CollectionHandler) Update(ctx context.Context, in *dto.UpdateCollectionInput) (*dto.UpdateCollectionOutput, error) {
	c, err := h.service.Rename(ctx, dto.UpdateCollectionRequest{ID: in.ID, CollectionName: in.Body})
	if err != nil {
		return nil, err
	}

	return &dto.UpdateCollectionOutput{Body: h.collection(*c)}, nil
}

func (h *CollectionHandler) Delete(ctx context.Context, in *dto.DeleteCollectionInput) (*dto.DeleteCollectionOutput, error) {
	return &dto.DeleteCollectionOutput{}, h.service.Delete(ctx, string(in.ID))
}

func (h *CollectionHandler) AddItems(ctx context.Context, in *dto.AddCollectionItemsInput) (*dto.AddCollectionItemsOutput, error) {
	req := in.Body
	req.ID = in.ID

	return &dto.AddCollectionItemsOutput{}, h.service.AddItems(ctx, req)
}

func (h *CollectionHandler) RemoveItem(ctx context.Context, in *dto.RemoveCollectionItemInput) (*dto.RemoveCollectionItemOutput, error) {
	return &dto.RemoveCollectionItemOutput{}, h.service.RemoveItem(ctx, *in)
}

func (h *CollectionHandler) Publish(ctx context.Context, in *dto.PublishCollectionInput) (*dto.PublishCollectionOutput, error) {
	c, err := h.service.Publish(ctx, string(in.ID))
	if err != nil {
		return nil, err
	}

	return &dto.PublishCollectionOutput{Body: h.collection(*c)}, nil
}

func (h *CollectionHandler) Unpublish(ctx context.Context, in *dto.UnpublishCollectionInput) (*dto.UnpublishCollectionOutput, error) {
	c, err := h.service.Unpublish(ctx, string(in.ID))
	if err != nil {
		return nil, err
	}

	return &dto.UnpublishCollectionOutput{Body: h.collection(*c)}, nil
}

func (h *CollectionHandler) Outcome(ctx context.Context, in *dto.GetFolderOutcomeInput) (*dto.GetFolderOutcomeOutput, error) {
	o, err := h.service.Outcome(ctx, *in)
	if err != nil {
		return nil, err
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

func (h *CollectionHandler) collection(c domain.Collection) dto.Collection {
	return dto.Collection{
		ID: dto.FolderID(c.ID), Name: c.Name, Origin: c.Origin, ItemCount: c.ItemCount, Outcomes: c.Outcomes,
		PublicSlug: c.PublicSlug, PublicURL: h.service.PublicURL(c.PublicSlug), CreatedAt: c.CreatedAt,
	}
}
