package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func CreateItemOp() huma.Operation {
	return op("createItem", http.MethodPost, "/v1/items", "items", "Save an item",
		status(http.StatusCreated),
		errs("400 `bad_url`, 404 `collection_not_found`, 422 `bad_platform`, 429 `rate_limited`",
			http.StatusBadRequest, http.StatusNotFound, http.StatusTooManyRequests))
}

func UploadItemOp() huma.Operation {
	return op("uploadItem", http.MethodPost, "/v1/items/upload", "items", "Save an item with audio or frames",
		status(http.StatusCreated), maxBody(42*mib),
		errs("413 `audio_too_large`, `frame_too_large`, `too_many_frames`, 415 `unsupported_media_type`, 429 `rate_limited`",
			http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusTooManyRequests))
}

func ListItemsOp() huma.Operation {
	return op("listItems", http.MethodGet, "/v1/items", "items", "List items",
		errs("400 `bad_cursor`", http.StatusBadRequest))
}

func GetItemOp() huma.Operation {
	return op("getItem", http.MethodGet, "/v1/items/{id}", "items", "Get an item", errs("404", http.StatusNotFound))
}

func UpdateItemOp() huma.Operation {
	return op("updateItem", http.MethodPatch, "/v1/items/{id}", "items", "Edit an item's note", errs("404", http.StatusNotFound))
}

func DeleteItemOp() huma.Operation {
	return op("deleteItem", http.MethodDelete, "/v1/items/{id}", "items", "Archive an item",
		status(http.StatusNoContent), errs("404", http.StatusNotFound))
}

func OpenItemOp() huma.Operation {
	return op("openItem", http.MethodPost, "/v1/items/{id}/open", "items", "Mark an item opened", errs("404", http.StatusNotFound))
}

func TranscribeItemsOp() huma.Operation {
	return op("transcribeItems", http.MethodPost, "/v1/items/transcribe", "items", "Transcribe items", status(http.StatusAccepted))
}

func BulkItemsOp() huma.Operation {
	return op("bulkItems", http.MethodPost, "/v1/items/bulk", "items", "Archive, restore, remind or move items")
}

func registerItems(api huma.API, h Handlers) {
	reg(api, CreateItemOp(), h.CreateItem)
	reg(api, UploadItemOp(), h.UploadItem)
	reg(api, ListItemsOp(), h.ListItems)
	reg(api, GetItemOp(), h.GetItem)
	reg(api, UpdateItemOp(), h.UpdateItem)
	reg(api, DeleteItemOp(), h.DeleteItem)
	reg(api, OpenItemOp(), h.OpenItem)
	reg(api, TranscribeItemsOp(), h.TranscribeItems)
	reg(api, BulkItemsOp(), h.BulkItems)
}
