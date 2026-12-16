package dto

import (
	"encoding/json"
	"errors"
	"reflect"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/domain/items"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/types"
)

func ItemIDStrings(ids []ItemID) []string {
	return lo.Map(ids, func(id ItemID, _ int) string { return string(id) })
}

type ItemFilters struct {
	Platform     []string  `query:"platform" pattern:"^[a-z0-9][a-z0-9-]{0,39}$"`
	Author       string    `query:"author" doc:"Matches an author's name or handle."`
	CollectionID FolderID  `query:"collection_id"`
	Tag          string    `query:"tag"`
	From         time.Time `query:"from"`
	To           time.Time `query:"to"`
}

type ItemPath struct {
	ID ItemID `path:"id"`
}

type CreateItemInput struct{ Body CreateItemRequest }

type CreateItemOutput struct {
	Status int
	Body   CreateItemResponse
}

type UploadItemForm struct {
	Meta   string          `form:"meta" required:"true" doc:"CreateItemRequest as JSON."`
	Audio  huma.FormFile   `form:"audio" required:"false" contentType:"audio/*,video/mp4" doc:"At most 25 MB."`
	Frames []huma.FormFile `form:"frames" required:"false" contentType:"image/jpeg,image/png,image/webp" doc:"At most 3 parts of 5 MB each."`
}

const (
	MaxAudioBytes = 25 << 20
	MaxFrameBytes = 5 << 20
	maxFrames     = 3
)

func (f *UploadItemForm) Item() (*CreateItemRequest, error) {
	var raw any

	if err := json.Unmarshal([]byte(f.Meta), &raw); err != nil {
		return nil, ierr.Wrap(err, ierr.CodeUnprocessable, "meta must be a JSON object")
	}

	if errs := huma.NewModelValidator().Validate(reflect.TypeFor[CreateItemRequest](), raw); len(errs) > 0 {
		return nil, ierr.Wrap(errors.Join(errs...), ierr.CodeUnprocessable, "meta does not match the createItem body")
	}

	var req CreateItemRequest
	if err := json.Unmarshal([]byte(f.Meta), &req); err != nil {
		return nil, ierr.Wrap(err, ierr.CodeUnprocessable, "meta must be a JSON object")
	}

	return &req, nil
}

func (f *UploadItemForm) Validate() error {
	f.Frames = lo.Filter(f.Frames, func(frame huma.FormFile, _ int) bool { return frame.IsSet })

	switch {
	case len(f.Frames) > maxFrames:
		return ierr.New(ierr.CodeTooManyFrames, "at most 3 frames per upload")
	case f.Audio.Size > MaxAudioBytes:
		return ierr.New(ierr.CodeAudioTooLarge, "audio is over 25 MB")
	case lo.ContainsBy(f.Frames, func(frame huma.FormFile) bool { return frame.Size > MaxFrameBytes }):
		return ierr.New(ierr.CodeFrameTooLarge, "a frame is over 5 MB")
	}

	return nil
}

type UploadItemInput struct {
	RawBody huma.MultipartFormFiles[UploadItemForm]
}

type UploadItemOutput = CreateItemOutput

type ListItemsInput struct {
	ItemFilters
	Page

	Status []string        `query:"status" enum:"queued,fetching,processing,ready,failed,needs_retry,over_quota,blocked"`
	Opened Optional[bool]  `query:"opened" doc:"false: only items never opened (opened_at is null). true: only opened. Absent: all."`
	Sort   types.SortOrder `query:"sort" enum:"newest,oldest" default:"newest" doc:"By saved_at, ties by id."`
}

type ListItemsOutput struct {
	Body struct {
		Items      []ItemCard `json:"items"`
		NextCursor string     `json:"next_cursor,omitempty"`
	}
}

type GetItemInput struct{ ItemPath }

type GetItemOutput struct{ Body ItemDetail }

type UpdateItemRequest struct {
	ID   ItemID `json:"-"`
	Note string `json:"note" maxLength:"5000"`
}

type UpdateItemInput struct {
	ItemPath

	Body UpdateItemRequest
}

type UpdateItemOutput struct{ Body ItemCard }

type DeleteItemInput struct{ ItemPath }

type DeleteItemOutput struct{}

type OpenItemInput struct{ ItemPath }

type OpenItemOutput struct {
	Body struct {
		Item      ItemCard `json:"item"`
		Deepening bool     `json:"deepening"`
	}
}

type TranscribeItemsRequest struct {
	ItemIDs []ItemID `json:"item_ids" minItems:"1" maxItems:"100"`
}

type TranscribeItemsInput struct{ Body TranscribeItemsRequest }

type TranscribeItemsOutput struct {
	Body struct {
		Queued  int `json:"queued"`
		Skipped int `json:"skipped"`
	}
}

type BulkItemsRequest struct {
	ItemIDs      []ItemID         `json:"item_ids" minItems:"1" maxItems:"200"`
	Action       items.BulkAction `json:"action" enum:"archive,restore,remind,move"`
	Days         *int             `json:"days,omitempty" minimum:"1" maximum:"365" doc:"For remind."`
	CollectionID FolderID         `json:"collection_id,omitempty" doc:"For move."`
}

func (r *BulkItemsRequest) Validate() error {
	if (r.Action == items.BulkRemind && lo.FromPtr(r.Days) < 1) || (r.Action == items.BulkMove && r.CollectionID == "") {
		return ierr.New(ierr.CodeUnprocessable, "remind needs days and move needs collection_id")
	}

	return nil
}

type BulkItemsInput struct{ Body BulkItemsRequest }

type BulkItemsOutput struct {
	Body struct {
		Done        int          `json:"done"`
		ReminderIDs []ReminderID `json:"reminder_ids"`
	}
}
