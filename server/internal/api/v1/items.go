package v1

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api/dto"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	itemsvc "github.com/omkar273/snipple/server/internal/service/items"
)

type ItemHandler struct{ service itemsvc.ItemService }

func NewItemHandler(service itemsvc.ItemService) *ItemHandler { return &ItemHandler{service: service} }

func (h *ItemHandler) Create(ctx context.Context, in *dto.CreateItemInput) (*dto.CreateItemOutput, error) {
	card, res, err := h.service.Create(ctx, in.Body)
	if err != nil {
		return nil, err
	}

	return created(*card, *res), nil
}

func (h *ItemHandler) Upload(ctx context.Context, in *dto.UploadItemInput) (*dto.UploadItemOutput, error) {
	form := in.RawBody.Data()

	defer closeParts(form)

	card, res, err := h.service.Upload(ctx, form)
	if err != nil {
		return nil, err
	}

	return created(*card, *res), nil
}

func closeParts(form *dto.UploadItemForm) {
	for _, f := range append([]huma.FormFile{form.Audio}, form.Frames...) {
		if f.IsSet {
			_ = f.Close()
		}
	}
}

func created(card items.Card, res ports.SaveResult) *dto.CreateItemOutput {
	return &dto.CreateItemOutput{
		Status: lo.Ternary(res.Duplicate, http.StatusOK, http.StatusCreated),
		Body: dto.CreateItemResponse{
			Item: ItemCard(card), Duplicate: res.Duplicate, Requeued: res.Requeued, Restored: res.Restored,
		},
	}
}

func (h *ItemHandler) List(ctx context.Context, in *dto.ListItemsInput) (*dto.ListItemsOutput, error) {
	var openState items.OpenState
	if in.Opened.IsSet {
		openState = lo.Ternary(in.Opened.Value, items.Opened, items.Unopened)
	}

	page, err := h.service.List(ctx, items.ListFilter{
		Platforms: in.Platform, Author: in.Author, Tag: in.Tag, CollectionID: string(in.CollectionID),
		From:     lo.Ternary(in.From.IsZero(), nil, &in.From),
		To:       lo.Ternary(in.To.IsZero(), nil, &in.To),
		Statuses: in.Status, OpenState: openState,
		SortOrder: in.Sort, Limit: in.Limit, Cursor: in.Cursor,
	})
	if err != nil {
		return nil, err
	}

	out := &dto.ListItemsOutput{}
	out.Body.Items, out.Body.NextCursor = cards(page.Items), page.NextCursor

	return out, nil
}

func (h *ItemHandler) Get(ctx context.Context, in *dto.GetItemInput) (*dto.GetItemOutput, error) {
	d, err := h.service.Get(ctx, string(in.ID))
	if err != nil {
		return nil, err
	}

	item, err := Item(*d)
	if err != nil {
		return nil, err
	}

	return &dto.GetItemOutput{Body: dto.ItemDetail{
		Item:    item,
		Related: cards(d.Related),
	}}, nil
}

func (h *ItemHandler) Update(ctx context.Context, in *dto.UpdateItemInput) (*dto.UpdateItemOutput, error) {
	req := in.Body
	req.ID = in.ID

	card, err := h.service.Update(ctx, req)
	if err != nil {
		return nil, err
	}

	return &dto.UpdateItemOutput{Body: ItemCard(*card)}, nil
}

func (h *ItemHandler) Delete(ctx context.Context, in *dto.DeleteItemInput) (*dto.DeleteItemOutput, error) {
	return &dto.DeleteItemOutput{}, h.service.Delete(ctx, string(in.ID))
}

func (h *ItemHandler) Open(ctx context.Context, in *dto.OpenItemInput) (*dto.OpenItemOutput, error) {
	card, deepening, err := h.service.Open(ctx, string(in.ID))
	if err != nil {
		return nil, err
	}

	out := &dto.OpenItemOutput{}
	out.Body.Item, out.Body.Deepening = ItemCard(*card), deepening

	return out, nil
}

func (h *ItemHandler) Transcribe(ctx context.Context, in *dto.TranscribeItemsInput) (*dto.TranscribeItemsOutput, error) {
	queued, skipped, err := h.service.Transcribe(ctx, in.Body)
	if err != nil {
		return nil, err
	}

	out := &dto.TranscribeItemsOutput{}
	out.Body.Queued, out.Body.Skipped = queued, skipped

	return out, nil
}

func (h *ItemHandler) Bulk(ctx context.Context, in *dto.BulkItemsInput) (*dto.BulkItemsOutput, error) {
	res, err := h.service.Bulk(ctx, in.Body)
	if err != nil {
		return nil, err
	}

	out := &dto.BulkItemsOutput{}
	out.Body.Done = res.Done
	out.Body.ReminderIDs = lo.Map(res.ReminderIDs, func(id string, _ int) dto.ReminderID { return dto.ReminderID(id) })

	return out, nil
}

func cards(cs []items.Card) []dto.ItemCard {
	return lo.Map(cs, func(c items.Card, _ int) dto.ItemCard { return ItemCard(c) })
}
