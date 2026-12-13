package dto

import (
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

// ItemFilters are the filter params of listItems and search.
type ItemFilters struct {
	Platform     []string  `query:"platform" pattern:"^[a-z0-9][a-z0-9-]{0,39}$"`
	Author       string    `query:"author" doc:"Matches an author's name or handle."`
	CollectionID string    `query:"collection_id" format:"uuid"`
	Tag          string    `query:"tag"`
	From         time.Time `query:"from"`
	To           time.Time `query:"to"`
}

// ItemID is the {id} path param.
type ItemID struct {
	ID uuid.UUID `path:"id" format:"uuid"`
}

// CreateItemInput is POST /v1/items.
type CreateItemInput struct{ Body CreateItemRequest }

// CreateItemOutput answers 201 for a new item and 200 for a duplicate (set Status).
type CreateItemOutput struct {
	Status int
	Body   CreateItemResponse
}

// UploadItemForm is the multipart body: meta is the CreateItemRequest JSON, a text field and not a file.
type UploadItemForm struct {
	Meta   string          `form:"meta" required:"true" doc:"CreateItemRequest as JSON."`
	Audio  huma.FormFile   `form:"audio" contentType:"audio/*,video/mp4" doc:"At most 25 MB."`
	Frames []huma.FormFile `form:"frames" contentType:"image/jpeg,image/png,image/webp" doc:"At most 3 parts of 5 MB each."`
}

// UploadItemInput is POST /v1/items/upload.
type UploadItemInput struct {
	RawBody huma.MultipartFormFiles[UploadItemForm]
}

// UploadItemOutput answers 201 for a new item and 200 for a duplicate (set Status).
type UploadItemOutput = CreateItemOutput

// ListItemsInput is GET /v1/items.
type ListItemsInput struct {
	ItemFilters
	Page

	Status []string       `query:"status" enum:"queued,fetching,processing,ready,failed,needs_retry,over_quota,blocked"`
	Opened Optional[bool] `query:"opened" doc:"false: only items never opened (opened_at is null). true: only opened. Absent: all."`
	Sort   string         `query:"sort" enum:"newest,oldest" default:"newest" doc:"By saved_at, ties by id."`
}

// ListItemsOutput is a page of items.
type ListItemsOutput struct {
	Body struct {
		Items      []ItemCard `json:"items"`
		NextCursor string     `json:"next_cursor,omitempty"`
	}
}

// GetItemInput is GET /v1/items/{id}.
type GetItemInput struct{ ItemID }

// GetItemOutput is the item with its related saves.
type GetItemOutput struct{ Body ItemDetail }

// UpdateItemInput is PATCH /v1/items/{id}.
type UpdateItemInput struct {
	ItemID

	Body struct {
		Note string `json:"note" maxLength:"5000"`
	}
}

// UpdateItemOutput is the updated card.
type UpdateItemOutput struct{ Body ItemCard }

// DeleteItemInput is DELETE /v1/items/{id}.
type DeleteItemInput struct{ ItemID }

// DeleteItemOutput is empty: 204.
type DeleteItemOutput struct{}

// OpenItemInput is POST /v1/items/{id}/open.
type OpenItemInput struct{ ItemID }

// OpenItemOutput says whether opening started a deepen job.
type OpenItemOutput struct {
	Body struct {
		Item      ItemCard `json:"item"`
		Deepening bool     `json:"deepening"`
	}
}

// TranscribeItemsInput is POST /v1/items/transcribe.
type TranscribeItemsInput struct {
	Body struct {
		ItemIDs []uuid.UUID `json:"item_ids" format:"uuid" minItems:"1" maxItems:"100"`
	}
}

// TranscribeItemsOutput counts what was queued and skipped.
type TranscribeItemsOutput struct {
	Body struct {
		Queued  int `json:"queued"`
		Skipped int `json:"skipped"`
	}
}

// BulkItemsInput is POST /v1/items/bulk.
type BulkItemsInput struct {
	Body struct {
		ItemIDs      []uuid.UUID `json:"item_ids" format:"uuid" minItems:"1" maxItems:"200"`
		Action       string      `json:"action" enum:"archive,restore,remind,move"`
		Days         *int        `json:"days,omitempty" minimum:"1" maximum:"365" doc:"For remind."`
		CollectionID *uuid.UUID  `json:"collection_id,omitempty" format:"uuid" doc:"For move."`
	}
}

// BulkItemsOutput counts what was done; reminder_ids are the reminders remind created, in item_ids order.
type BulkItemsOutput struct {
	Body struct {
		Done        int         `json:"done"`
		ReminderIDs []uuid.UUID `json:"reminder_ids" format:"uuid"`
	}
}
