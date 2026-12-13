package items

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect" //nolint:depguard // Huma's validator takes a reflect.Type

	"github.com/danielgtaylor/huma/v2"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/api"
	"github.com/omkar273/snipple/server/internal/api/dto"
	v1 "github.com/omkar273/snipple/server/internal/api/v1"
	"github.com/omkar273/snipple/server/internal/auth"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	itemsvc "github.com/omkar273/snipple/server/internal/service/items"
)

func Handlers(s *itemsvc.Saver, svc *itemsvc.Service) api.Handlers {
	return api.Handlers{
		CreateItem: createItem(s), UploadItem: uploadItem(s), ListItems: listItems(svc), GetItem: getItem(svc), UpdateItem: updateItem(svc),
		DeleteItem: deleteItem(svc), OpenItem: openItem(svc), TranscribeItems: transcribeItems(svc),
	}
}

func createItem(s *itemsvc.Saver) func(context.Context, *dto.CreateItemInput) (*dto.CreateItemOutput, error) {
	return func(ctx context.Context, in *dto.CreateItemInput) (*dto.CreateItemOutput, error) {
		card, res, err := s.Create(ctx, auth.UserID(ctx), createInput(in.Body))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return created(card, res), nil
	}
}

func uploadItem(s *itemsvc.Saver) func(context.Context, *dto.UploadItemInput) (*dto.UploadItemOutput, error) {
	return func(ctx context.Context, in *dto.UploadItemInput) (*dto.UploadItemOutput, error) {
		form := in.RawBody.Data()

		defer closeParts(form)

		req, err := decodeMeta(form.Meta)
		if err != nil {
			return nil, err
		}

		up := itemsvc.UploadInput{
			CreateInput: createInput(req),
			Frames: lo.FilterMap(form.Frames, func(f huma.FormFile, _ int) (itemsvc.Part, bool) {
				return itemsvc.Part{Body: f, Size: f.Size}, f.IsSet
			}),
		}

		if form.Audio.IsSet {
			up.Audio = &itemsvc.Part{Body: form.Audio, Size: form.Audio.Size}
		}

		card, res, err := s.Upload(ctx, auth.UserID(ctx), up)
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return created(card, res), nil
	}
}

func closeParts(form *dto.UploadItemForm) {
	for _, f := range append([]huma.FormFile{form.Audio}, form.Frames...) {
		if f.IsSet {
			_ = f.Close()
		}
	}
}

func decodeMeta(meta string) (dto.CreateItemRequest, error) {
	var raw any

	if err := json.Unmarshal([]byte(meta), &raw); err != nil {
		return dto.CreateItemRequest{}, ierr.Wrap(err, ierr.CodeUnprocessable, "meta must be a JSON object")
	}

	if errs := huma.NewModelValidator().Validate(reflect.TypeFor[dto.CreateItemRequest](), raw); len(errs) > 0 {
		return dto.CreateItemRequest{}, ierr.Wrap(errors.Join(errs...), ierr.CodeUnprocessable, "meta does not match the createItem body")
	}

	var req dto.CreateItemRequest
	if err := json.Unmarshal([]byte(meta), &req); err != nil {
		return dto.CreateItemRequest{}, ierr.Wrap(err, ierr.CodeUnprocessable, "meta must be a JSON object")
	}

	return req, nil
}

func createInput(req dto.CreateItemRequest) itemsvc.CreateInput {
	return itemsvc.CreateInput{
		SavedPost: req.SavedPost, Source: req.Source, ThumbnailURL: req.ThumbnailURL, CollectionID: string(req.CollectionID),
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

func listItems(svc *itemsvc.Service) func(context.Context, *dto.ListItemsInput) (*dto.ListItemsOutput, error) {
	return func(ctx context.Context, in *dto.ListItemsInput) (*dto.ListItemsOutput, error) {
		page, err := svc.List(ctx, auth.UserID(ctx), items.ListFilter{
			Platforms: in.Platform, Statuses: in.Status, Author: in.Author, Tag: in.Tag, CollectionID: string(in.CollectionID),
			From:   lo.Ternary(in.From.IsZero(), nil, &in.From),
			To:     lo.Ternary(in.To.IsZero(), nil, &in.To),
			Opened: lo.Ternary(in.Opened.IsSet, &in.Opened.Value, nil),
			Oldest: in.Sort == "oldest", Limit: in.Limit,
		}, in.Cursor)
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		out := &dto.ListItemsOutput{}
		out.Body.Items, out.Body.NextCursor = cards(page.Items), page.NextCursor

		return out, nil
	}
}

func getItem(svc *itemsvc.Service) func(context.Context, *dto.GetItemInput) (*dto.GetItemOutput, error) {
	return func(ctx context.Context, in *dto.GetItemInput) (*dto.GetItemOutput, error) {
		d, err := svc.Get(ctx, auth.UserID(ctx), string(in.ID))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		var structured *dto.Structured
		if len(d.Structured) > 0 {
			if err := json.Unmarshal(d.Structured, &structured); err != nil {
				return nil, err //nolint:wrapcheck // a malformed stored column is a generic 500
			}
		}

		return &dto.GetItemOutput{Body: dto.ItemDetail{
			Item: dto.Item{
				ItemCard: v1.ItemCard(d.Card), CanonicalURL: d.CanonicalURL, Source: d.Source, ExternalID: d.ExternalID,
				PublishedAt: d.PublishedAt, Extra: d.Extra, SummaryOriginal: d.SummaryOriginal,
				KeyPoints: lo.Ternary(d.KeyPoints == nil, []string{}, d.KeyPoints), Language: d.Language,
				ContentType: d.ContentType, Structured: structured, Caption: d.Caption, PageText: d.PageText,
				Transcript: d.Transcript, OCRText: d.OCRText, Error: d.Error, CreatedAt: d.CreatedAt,
				Collections: lo.Map(d.Folders, func(f items.Folder, _ int) dto.FolderRef {
					return dto.FolderRef{ID: dto.FolderID(f.ID), Name: f.Name, Origin: f.Origin}
				}),
				Subtype: d.Subtype, SourceSummary: d.SourceSummary,
				SourceTags: lo.Ternary(d.SourceTags == nil, []string{}, d.SourceTags), Community: d.Community,
				SiteName: d.SiteName, EditedAt: d.EditedAt, TextPartial: d.TextPartial,
				Card: d.Relations.Card, Quote: d.Relations.Quote, InReplyTo: d.Relations.InReplyTo,
			},
			Related: cards(d.Related),
		}}, nil
	}
}

func updateItem(svc *itemsvc.Service) func(context.Context, *dto.UpdateItemInput) (*dto.UpdateItemOutput, error) {
	return func(ctx context.Context, in *dto.UpdateItemInput) (*dto.UpdateItemOutput, error) {
		card, err := svc.UpdateNote(ctx, auth.UserID(ctx), string(in.ID), in.Body.Note)
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		return &dto.UpdateItemOutput{Body: v1.ItemCard(card)}, nil
	}
}

func deleteItem(svc *itemsvc.Service) func(context.Context, *dto.DeleteItemInput) (*dto.DeleteItemOutput, error) {
	return func(ctx context.Context, in *dto.DeleteItemInput) (*dto.DeleteItemOutput, error) {
		return &dto.DeleteItemOutput{}, svc.Delete(ctx, auth.UserID(ctx), string(in.ID)) //nolint:wrapcheck // service errors are already classified
	}
}

func openItem(svc *itemsvc.Service) func(context.Context, *dto.OpenItemInput) (*dto.OpenItemOutput, error) {
	return func(ctx context.Context, in *dto.OpenItemInput) (*dto.OpenItemOutput, error) {
		card, deepening, err := svc.Open(ctx, auth.UserID(ctx), string(in.ID))
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		out := &dto.OpenItemOutput{}
		out.Body.Item, out.Body.Deepening = v1.ItemCard(card), deepening

		return out, nil
	}
}

func transcribeItems(svc *itemsvc.Service) func(context.Context, *dto.TranscribeItemsInput) (*dto.TranscribeItemsOutput, error) {
	return func(ctx context.Context, in *dto.TranscribeItemsInput) (*dto.TranscribeItemsOutput, error) {
		ids := lo.Map(in.Body.ItemIDs, func(id dto.ItemID, _ int) string { return string(id) })

		queued, skipped, err := svc.Transcribe(ctx, auth.UserID(ctx), ids)
		if err != nil {
			return nil, err //nolint:wrapcheck // service errors are already classified
		}

		out := &dto.TranscribeItemsOutput{}
		out.Body.Queued, out.Body.Skipped = queued, skipped

		return out, nil
	}
}

func cards(cs []items.Card) []dto.ItemCard {
	return lo.Map(cs, func(c items.Card, _ int) dto.ItemCard { return v1.ItemCard(c) })
}
