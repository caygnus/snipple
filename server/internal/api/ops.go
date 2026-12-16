package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	ierr "github.com/omkar273/snipple/server/internal/errors"
)

const (
	BearerScheme = "bearer"

	defaultBodyBytes = 1 << 20
	mib              = 1 << 20
)

func op(id, method, path, tag, summary string, opts ...func(*huma.Operation)) huma.Operation {
	o := huma.Operation{
		OperationID:  id,
		Method:       method,
		Path:         path,
		Tags:         []string{tag},
		Summary:      summary,
		Security:     []map[string][]string{{BearerScheme: {}}},
		MaxBodyBytes: defaultBodyBytes,
	}

	for _, opt := range opts {
		opt(&o)
	}

	return o
}

func public(o *huma.Operation) { o.Security = nil }

func status(code int) func(*huma.Operation) {
	return func(o *huma.Operation) { o.DefaultStatus = code }
}

func maxBody(n int64) func(*huma.Operation) {
	return func(o *huma.Operation) { o.MaxBodyBytes = n }
}

func errs(codes string, statuses ...int) func(*huma.Operation) {
	return func(o *huma.Operation) {
		o.Errors = statuses
		o.Description = "Errors: " + codes + "."
	}
}

func reg[I, O any](api huma.API, o huma.Operation, fn func(context.Context, *I) (*O, error)) {
	if fn == nil {
		fn = func(context.Context, *I) (*O, error) {
			return nil, ierr.New(ierr.CodeNotImplemented, "not implemented")
		}
	}

	huma.Register(api, o, fn)
}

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

func SearchOp() huma.Operation {
	return op("search", http.MethodGet, "/v1/search", "find", "Search saved items")
}

func AskOp() huma.Operation {
	return op("ask", http.MethodPost, "/v1/ask", "find", "Ask a question of saved items")
}

func ListCollectionsOp() huma.Operation {
	return op("listCollections", http.MethodGet, "/v1/collections", "folders", "List folders")
}

func CreateCollectionOp() huma.Operation {
	return op("createCollection", http.MethodPost, "/v1/collections", "folders", "Create a folder",
		status(http.StatusCreated), errs("409 `name_taken`", http.StatusConflict))
}

func UpdateCollectionOp() huma.Operation {
	return op("updateCollection", http.MethodPatch, "/v1/collections/{id}", "folders", "Rename a folder",
		errs("404, 409 `name_taken`", http.StatusNotFound, http.StatusConflict))
}

func DeleteCollectionOp() huma.Operation {
	return op("deleteCollection", http.MethodDelete, "/v1/collections/{id}", "folders", "Archive a folder",
		status(http.StatusNoContent), errs("404", http.StatusNotFound))
}

func AddCollectionItemsOp() huma.Operation {
	return op("addCollectionItems", http.MethodPost, "/v1/collections/{id}/items", "folders", "Add items to a folder",
		status(http.StatusNoContent), errs("404", http.StatusNotFound))
}

func RemoveCollectionItemOp() huma.Operation {
	return op("removeCollectionItem", http.MethodDelete, "/v1/collections/{id}/items/{item_id}", "folders",
		"Remove an item from a folder", status(http.StatusNoContent), errs("404", http.StatusNotFound))
}

func PublishCollectionOp() huma.Operation {
	return op("publishCollection", http.MethodPost, "/v1/collections/{id}/publish", "folders", "Publish a folder",
		errs("404", http.StatusNotFound))
}

func UnpublishCollectionOp() huma.Operation {
	return op("unpublishCollection", http.MethodDelete, "/v1/collections/{id}/publish", "folders", "Unpublish a folder",
		errs("404", http.StatusNotFound))
}

func GetFolderOutcomeOp() huma.Operation {
	return op("getFolderOutcome", http.MethodGet, "/v1/collections/{id}/outcome", "folders",
		"Get a folder's shopping list or map", errs("402 `paid_feature`, 404", http.StatusPaymentRequired, http.StatusNotFound))
}

func registerFind(api huma.API, h Handlers) {
	reg(api, SearchOp(), h.Search)
	reg(api, AskOp(), h.Ask)
	reg(api, ListCollectionsOp(), h.ListCollections)
	reg(api, CreateCollectionOp(), h.CreateCollection)
	reg(api, UpdateCollectionOp(), h.UpdateCollection)
	reg(api, DeleteCollectionOp(), h.DeleteCollection)
	reg(api, AddCollectionItemsOp(), h.AddCollectionItems)
	reg(api, RemoveCollectionItemOp(), h.RemoveCollectionItem)
	reg(api, PublishCollectionOp(), h.PublishCollection)
	reg(api, UnpublishCollectionOp(), h.UnpublishCollection)
	reg(api, GetFolderOutcomeOp(), h.GetFolderOutcome)
}

func CreateReminderOp() huma.Operation {
	return op("createReminder", http.MethodPost, "/v1/reminders", "resurface", "Remind me about an item",
		status(http.StatusCreated), errs("404, 422 `days_or_due_at`, 422 `invalid_due_at`", http.StatusNotFound))
}

func ListRemindersOp() huma.Operation {
	return op("listReminders", http.MethodGet, "/v1/reminders", "resurface", "List unsent reminders")
}

func DeleteReminderOp() huma.Operation {
	return op("deleteReminder", http.MethodDelete, "/v1/reminders/{id}", "resurface", "Archive a reminder",
		status(http.StatusNoContent), errs("404", http.StatusNotFound))
}

func GetLatestDigestOp() huma.Operation {
	return op("getLatestDigest", http.MethodGet, "/v1/digests/latest", "resurface", "Get the latest digest",
		errs("404", http.StatusNotFound))
}

func MarkDigestOpenedOp() huma.Operation {
	return op("markDigestOpened", http.MethodPost, "/v1/digests/{id}/opened", "resurface", "Mark a digest opened",
		status(http.StatusNoContent), errs("404", http.StatusNotFound))
}

func RegisterDeviceOp() huma.Operation {
	return op("registerDevice", http.MethodPost, "/v1/devices", "resurface", "Register a push token",
		status(http.StatusNoContent))
}

func UnregisterDeviceOp() huma.Operation {
	return op("unregisterDevice", http.MethodDelete, "/v1/devices", "resurface", "Drop a push token",
		status(http.StatusNoContent))
}

func registerResurface(api huma.API, h Handlers) {
	reg(api, CreateReminderOp(), h.CreateReminder)
	reg(api, ListRemindersOp(), h.ListReminders)
	reg(api, DeleteReminderOp(), h.DeleteReminder)
	reg(api, GetLatestDigestOp(), h.GetLatestDigest)
	reg(api, MarkDigestOpenedOp(), h.MarkDigestOpened)
	reg(api, RegisterDeviceOp(), h.RegisterDevice)
	reg(api, UnregisterDeviceOp(), h.UnregisterDevice)
}

func GetConfigOp() huma.Operation {
	return op("getConfig", http.MethodGet, "/v1/config", "account", "Get the server config", public)
}

func GetMeOp() huma.Operation {
	return op("getMe", http.MethodGet, "/v1/me", "account", "Get the signed-in user")
}

func UpdateMeOp() huma.Operation {
	return op("updateMe", http.MethodPatch, "/v1/me", "account", "Update settings", errs("422 `bad_timezone`"))
}

func DeleteMeOp() huma.Operation {
	return op("deleteMe", http.MethodPost, "/v1/me/delete", "account", "Delete the account",
		status(http.StatusNoContent), errs("502 `upstream_failed` (safe to retry)", http.StatusBadGateway))
}

func ExportDataOp() huma.Operation {
	o := op("exportData", http.MethodGet, "/v1/export", "account", "Export everything as JSON or CSV")
	o.Responses = map[string]*huma.Response{"200": {
		Description: "The file, as an attachment.",
		Content:     map[string]*huma.MediaType{"application/json": {}, "text/csv": {}},
	}}

	return o
}

func registerAccount(api huma.API, h Handlers) {
	reg(api, GetConfigOp(), h.GetConfig)
	reg(api, GetMeOp(), h.GetMe)
	reg(api, UpdateMeOp(), h.UpdateMe)
	reg(api, DeleteMeOp(), h.DeleteMe)
	reg(api, ExportDataOp(), h.ExportData)
}

func ListPlatformsOp() huma.Operation {
	return op("listPlatforms", http.MethodGet, "/v1/platforms", "imports", "List the platforms Snipple knows", public)
}

func CreateImportOp() huma.Operation {
	return op("createImport", http.MethodPost, "/v1/imports", "imports", "Upload an export",
		status(http.StatusAccepted), maxBody(100*mib),
		errs("413 `file_too_large`, 415 `unsupported_file`, 422 `unrecognised_export`, 429 `too_many_imports`", //nolint:misspell // the contract spells the code so
			http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusTooManyRequests))
}

func ListImportsOp() huma.Operation {
	return op("listImports", http.MethodGet, "/v1/imports", "imports", "List imports")
}

func GetImportOp() huma.Operation {
	return op("getImport", http.MethodGet, "/v1/imports/{id}", "imports", "Get an import", errs("404", http.StatusNotFound))
}

func registerImports(api huma.API, h Handlers) {
	reg(api, ListPlatformsOp(), h.ListPlatforms)
	reg(api, CreateImportOp(), h.CreateImport)
	reg(api, ListImportsOp(), h.ListImports)
	reg(api, GetImportOp(), h.GetImport)
}

func CreateCheckoutSessionOp() huma.Operation {
	return op("createCheckoutSession", http.MethodPost, "/v1/billing/checkout", "billing", "Start a Dodo checkout",
		errs("404 `billing_disabled`, 409 `upgrade_unavailable`", http.StatusNotFound, http.StatusConflict))
}

func CreatePortalSessionOp() huma.Operation {
	return op("createPortalSession", http.MethodPost, "/v1/billing/portal", "billing", "Open the Dodo customer portal",
		errs("404 `billing_disabled`, 409 `no_customer`", http.StatusNotFound, http.StatusConflict))
}

func DodoWebhookOp() huma.Operation {
	return op("dodoWebhook", http.MethodPost, "/v1/payments/webhook", "billing", "Receive a Dodo webhook",
		public, maxBody(64*1024),
		errs("400 `invalid_signature`, 404 `not_found` when BILLING=off", http.StatusBadRequest, http.StatusNotFound))
}

func registerBilling(api huma.API, h Handlers) {
	reg(api, CreateCheckoutSessionOp(), h.CreateCheckoutSession)
	reg(api, CreatePortalSessionOp(), h.CreatePortalSession)
	reg(api, DodoWebhookOp(), h.DodoWebhook)
}

func CreateTelegramLinkCodeOp() huma.Operation {
	return op("createTelegramLinkCode", http.MethodPost, "/v1/telegram/link-code", "telegram", "Get a code to link Telegram",
		status(http.StatusCreated), errs("404 `telegram_disabled`", http.StatusNotFound))
}

func UnlinkTelegramOp() huma.Operation {
	return op("unlinkTelegram", http.MethodDelete, "/v1/telegram/link", "telegram", "Unlink Telegram",
		status(http.StatusNoContent))
}

func registerTelegram(api huma.API, h Handlers) {
	reg(api, CreateTelegramLinkCodeOp(), h.CreateTelegramLinkCode)
	reg(api, UnlinkTelegramOp(), h.UnlinkTelegram)
}

func JoinWaitlistOp() huma.Operation {
	return op("joinWaitlist", http.MethodPost, "/v1/waitlist/ios", "waitlist", "Join the iPhone waitlist",
		public, status(http.StatusAccepted), maxBody(4*1024),
		errs("404 `waitlist_disabled`, 429 `rate_limited`, 502 `upstream_failed`",
			http.StatusNotFound, http.StatusTooManyRequests, http.StatusBadGateway))
}

func registerWaitlist(api huma.API, h Handlers) {
	reg(api, JoinWaitlistOp(), h.JoinWaitlist)
}
