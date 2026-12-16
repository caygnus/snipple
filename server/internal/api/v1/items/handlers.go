package items

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	v1 "github.com/omkar273/snipple/server/internal/api/v1"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	itemsvc "github.com/omkar273/snipple/server/internal/service/items"
)

func Handlers(svc itemsvc.ItemService) api.Handlers {
	return api.Handlers{
		CreateItem: createItem(svc), UploadItem: uploadItem(svc), ListItems: listItems(svc), GetItem: getItem(svc), UpdateItem: updateItem(svc),
		DeleteItem: deleteItem(svc), OpenItem: openItem(svc), TranscribeItems: transcribeItems(svc),
		BulkItems: bulkItems(svc),
	}
}

func createItem(svc itemsvc.ItemService) func(context.Context, *dto.CreateItemInput) (*dto.CreateItemOutput, error) {
	return func(ctx context.Context, in *dto.CreateItemInput) (*dto.CreateItemOutput, error) {
		card, res, err := svc.Create(ctx, in.Body)
		if err != nil {
			return nil, err
		}

		return created(*card, *res), nil
	}
}

func uploadItem(svc itemsvc.ItemService) func(context.Context, *dto.UploadItemInput) (*dto.UploadItemOutput, error) {
	return func(ctx context.Context, in *dto.UploadItemInput) (*dto.UploadItemOutput, error) {
		form := in.RawBody.Data()

		defer closeParts(form)

		card, res, err := svc.Upload(ctx, form)
		if err != nil {
			return nil, err
		}

		return created(*card, *res), nil
	}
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
			Item: v1.ItemCard(card), Duplicate: res.Duplicate, Requeued: res.Requeued, Restored: res.Restored,
		},
	}
}

func listItems(svc itemsvc.ItemService) func(context.Context, *dto.ListItemsInput) (*dto.ListItemsOutput, error) {
	return func(ctx context.Context, in *dto.ListItemsInput) (*dto.ListItemsOutput, error) {
		var openState items.OpenState
		if in.Opened.IsSet {
			openState = lo.Ternary(in.Opened.Value, items.Opened, items.Unopened)
		}

		page, err := svc.List(ctx, items.ListFilter{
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
}

func getItem(svc itemsvc.ItemService) func(context.Context, *dto.GetItemInput) (*dto.GetItemOutput, error) {
	return func(ctx context.Context, in *dto.GetItemInput) (*dto.GetItemOutput, error) {
		d, err := svc.Get(ctx, string(in.ID))
		if err != nil {
			return nil, err
		}

		item, err := v1.Item(*d)
		if err != nil {
			return nil, err
		}

		return &dto.GetItemOutput{Body: dto.ItemDetail{
			Item:    item,
			Related: cards(d.Related),
		}}, nil
	}
}

func updateItem(svc itemsvc.ItemService) func(context.Context, *dto.UpdateItemInput) (*dto.UpdateItemOutput, error) {
	return func(ctx context.Context, in *dto.UpdateItemInput) (*dto.UpdateItemOutput, error) {
		req := in.Body
		req.ID = in.ID

		card, err := svc.Update(ctx, req)
		if err != nil {
			return nil, err
		}

		return &dto.UpdateItemOutput{Body: v1.ItemCard(*card)}, nil
	}
}

func deleteItem(svc itemsvc.ItemService) func(context.Context, *dto.DeleteItemInput) (*dto.DeleteItemOutput, error) {
	return func(ctx context.Context, in *dto.DeleteItemInput) (*dto.DeleteItemOutput, error) {
		return &dto.DeleteItemOutput{}, svc.Delete(ctx, string(in.ID))
	}
}

func openItem(svc itemsvc.ItemService) func(context.Context, *dto.OpenItemInput) (*dto.OpenItemOutput, error) {
	return func(ctx context.Context, in *dto.OpenItemInput) (*dto.OpenItemOutput, error) {
		card, deepening, err := svc.Open(ctx, string(in.ID))
		if err != nil {
			return nil, err
		}

		out := &dto.OpenItemOutput{}
		out.Body.Item, out.Body.Deepening = v1.ItemCard(*card), deepening

		return out, nil
	}
}

func transcribeItems(svc itemsvc.ItemService) func(context.Context, *dto.TranscribeItemsInput) (*dto.TranscribeItemsOutput, error) {
	return func(ctx context.Context, in *dto.TranscribeItemsInput) (*dto.TranscribeItemsOutput, error) {
		queued, skipped, err := svc.Transcribe(ctx, in.Body)
		if err != nil {
			return nil, err
		}

		out := &dto.TranscribeItemsOutput{}
		out.Body.Queued, out.Body.Skipped = queued, skipped

		return out, nil
	}
}

func bulkItems(svc itemsvc.ItemService) func(context.Context, *dto.BulkItemsInput) (*dto.BulkItemsOutput, error) {
	return func(ctx context.Context, in *dto.BulkItemsInput) (*dto.BulkItemsOutput, error) {
		res, err := svc.Bulk(ctx, in.Body)
		if err != nil {
			return nil, err
		}

		out := &dto.BulkItemsOutput{}
		out.Body.Done = res.Done
		out.Body.ReminderIDs = lo.Map(res.ReminderIDs, func(id string, _ int) dto.ReminderID { return dto.ReminderID(id) })

		return out, nil
	}
}

func cards(cs []items.Card) []dto.ItemCard {
	return lo.Map(cs, func(c items.Card, _ int) dto.ItemCard { return v1.ItemCard(c) })
}
