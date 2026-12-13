package dto

import (
	"time"

	"github.com/danielgtaylor/huma/v2"
)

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

// UploadItemForm is the multipart body: meta is the CreateItemRequest JSON, a text field and not a file.
type UploadItemForm struct {
	Meta   string          `form:"meta" required:"true" doc:"CreateItemRequest as JSON."`
	Audio  huma.FormFile   `form:"audio" contentType:"audio/*,video/mp4" doc:"At most 25 MB."`
	Frames []huma.FormFile `form:"frames" contentType:"image/jpeg,image/png,image/webp" doc:"At most 3 parts of 5 MB each."`
}

type UploadItemInput struct {
	RawBody huma.MultipartFormFiles[UploadItemForm]
}

type UploadItemOutput = CreateItemOutput

type ListItemsInput struct {
	ItemFilters
	Page

	Status []string       `query:"status" enum:"queued,fetching,processing,ready,failed,needs_retry,over_quota,blocked"`
	Opened Optional[bool] `query:"opened" doc:"false: only items never opened (opened_at is null). true: only opened. Absent: all."`
	Sort   string         `query:"sort" enum:"newest,oldest" default:"newest" doc:"By saved_at, ties by id."`
}

type ListItemsOutput struct {
	Body struct {
		Items      []ItemCard `json:"items"`
		NextCursor string     `json:"next_cursor,omitempty"`
	}
}

type GetItemInput struct{ ItemPath }

type GetItemOutput struct{ Body ItemDetail }

type UpdateItemInput struct {
	ItemPath

	Body struct {
		Note string `json:"note" maxLength:"5000"`
	}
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

type TranscribeItemsInput struct {
	Body struct {
		ItemIDs []ItemID `json:"item_ids" minItems:"1" maxItems:"100"`
	}
}

type TranscribeItemsOutput struct {
	Body struct {
		Queued  int `json:"queued"`
		Skipped int `json:"skipped"`
	}
}

type BulkItemsInput struct {
	Body struct {
		ItemIDs      []ItemID `json:"item_ids" minItems:"1" maxItems:"200"`
		Action       string   `json:"action" enum:"archive,restore,remind,move"`
		Days         *int     `json:"days,omitempty" minimum:"1" maximum:"365" doc:"For remind."`
		CollectionID FolderID `json:"collection_id,omitempty" doc:"For move."`
	}
}

type BulkItemsOutput struct {
	Body struct {
		Done        int          `json:"done"`
		ReminderIDs []ReminderID `json:"reminder_ids"`
	}
}
