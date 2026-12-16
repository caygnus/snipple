package api

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/api/dto"
	v1 "github.com/omkar273/snipple/server/internal/api/v1"
	"github.com/omkar273/snipple/server/internal/auth"
	"github.com/omkar273/snipple/server/internal/config"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/internal/rest/middleware"
	"github.com/omkar273/snipple/server/pkg/mcpgw"
)

type Handlers struct {
	Account     *v1.AccountHandler
	Ask         *v1.AskHandler
	Billing     *v1.BillingHandler
	Collections *v1.CollectionHandler
	Export      *v1.ExportHandler
	Imports     *v1.ImportHandler
	Items       *v1.ItemHandler
	Resurface   *v1.ResurfaceHandler
	Search      *v1.SearchHandler
	Telegram    *v1.TelegramHandler
	Waitlist    *v1.WaitlistHandler

	MCP            *mcpgw.Gateway
	AssetLinks     http.Handler
	PlatformIcons  http.Handler
	PublicPage     http.Handler
	RiverDashboard http.Handler
}

const RiverDashboardPath = "/admin/river"

func NewRouter(cfg *config.Configuration, logger *zap.Logger, analyticsClient *analytics.Client, verifier *auth.Verifier, handlers Handlers) http.Handler {
	mux := http.NewServeMux()

	api := NewAPI(mux, analyticsClient, logger)
	api.UseMiddleware(auth.HumaMiddleware(api, verifier))
	Register(api, handlers)
	v1.Health(api)

	mux.Handle("/mcp", handlers.MCP.Handler())
	mux.Handle("GET /.well-known/oauth-protected-resource", handlers.MCP.MetadataHandler())
	mux.Handle("GET /.well-known/oauth-protected-resource/mcp", handlers.MCP.MetadataHandler())
	mux.Handle("GET /.well-known/assetlinks.json", handlers.AssetLinks)
	mux.Handle("GET /c/{slug}", handlers.PublicPage)
	mux.Handle("GET /platform-icons/{slug}", handlers.PlatformIcons)
	mux.Handle(RiverDashboardPath+"/", handlers.RiverDashboard)
	mux.HandleFunc("/", notFound)

	return middleware.RequestLog(logger)(middleware.Recover(analyticsClient, logger)(middleware.CORS(webOrigin(cfg), mux)))
}

func Register(api huma.API, handlers Handlers) {
	dto.RegisterSavedPost(api)
	registerItems(api, handlers.Items)
	registerImports(api, handlers.Imports)
	registerSearch(api, handlers.Search)
	registerAsk(api, handlers.Ask)
	registerCollections(api, handlers.Collections)
	registerResurface(api, handlers.Resurface)
	registerTelegram(api, handlers.Telegram)
	registerBilling(api, handlers.Billing)
	registerAccount(api, handlers.Account)
	registerExport(api, handlers.Export)
	registerWaitlist(api, handlers.Waitlist)
}

func registerItems(api huma.API, handler *v1.ItemHandler) {
	huma.Register(api, op("createItem", http.MethodPost, "/v1/items", "items", "Save an item",
		status(http.StatusCreated),
		errs("400 `bad_url`, 404 `collection_not_found`, 422 `bad_platform`, 429 `rate_limited`",
			http.StatusBadRequest, http.StatusNotFound, http.StatusTooManyRequests)), handler.Create)
	huma.Register(api, op("uploadItem", http.MethodPost, "/v1/items/upload", "items", "Save an item with audio or frames",
		status(http.StatusCreated), maxBody(42*mib),
		errs("413 `audio_too_large`, `frame_too_large`, `too_many_frames`, 415 `unsupported_media_type`, 429 `rate_limited`",
			http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusTooManyRequests)), handler.Upload)
	huma.Register(api, op("listItems", http.MethodGet, "/v1/items", "items", "List items",
		errs("400 `bad_cursor`", http.StatusBadRequest)), handler.List)
	huma.Register(api, op("getItem", http.MethodGet, "/v1/items/{id}", "items", "Get an item", errs("404", http.StatusNotFound)), handler.Get)
	huma.Register(api, op("updateItem", http.MethodPatch, "/v1/items/{id}", "items", "Edit an item's note", errs("404", http.StatusNotFound)), handler.Update)
	huma.Register(api, op("deleteItem", http.MethodDelete, "/v1/items/{id}", "items", "Archive an item",
		status(http.StatusNoContent), errs("404", http.StatusNotFound)), handler.Delete)
	huma.Register(api, op("openItem", http.MethodPost, "/v1/items/{id}/open", "items", "Mark an item opened", errs("404", http.StatusNotFound)), handler.Open)
	huma.Register(api, op("transcribeItems", http.MethodPost, "/v1/items/transcribe", "items", "Transcribe items", status(http.StatusAccepted)), handler.Transcribe)
	huma.Register(api, op("bulkItems", http.MethodPost, "/v1/items/bulk", "items", "Archive, restore, remind or move items"), handler.Bulk)
}

func registerImports(api huma.API, handler *v1.ImportHandler) {
	huma.Register(api, op("listPlatforms", http.MethodGet, "/v1/platforms", "imports", "List the platforms Snipple knows", public), handler.ListPlatforms)
	huma.Register(api, op("createImport", http.MethodPost, "/v1/imports", "imports", "Upload an export",
		status(http.StatusAccepted), maxBody(100*mib),
		errs("413 `file_too_large`, 415 `unsupported_file`, 422 `unrecognised_export`, 429 `too_many_imports`",
			http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusTooManyRequests)), handler.Create)
	huma.Register(api, op("listImports", http.MethodGet, "/v1/imports", "imports", "List imports"), handler.List)
	huma.Register(api, op("getImport", http.MethodGet, "/v1/imports/{id}", "imports", "Get an import", errs("404", http.StatusNotFound)), handler.Get)
}

func registerSearch(api huma.API, handler *v1.SearchHandler) {
	huma.Register(api, op("search", http.MethodGet, "/v1/search", "find", "Search saved items"), handler.Search)
}

func registerAsk(api huma.API, handler *v1.AskHandler) {
	huma.Register(api, op("ask", http.MethodPost, "/v1/ask", "find", "Ask a question of saved items"), handler.Ask)
}

func registerCollections(api huma.API, handler *v1.CollectionHandler) {
	huma.Register(api, op("listCollections", http.MethodGet, "/v1/collections", "folders", "List folders"), handler.List)
	huma.Register(api, op("createCollection", http.MethodPost, "/v1/collections", "folders", "Create a folder",
		status(http.StatusCreated), errs("409 `name_taken`", http.StatusConflict)), handler.Create)
	huma.Register(api, op("updateCollection", http.MethodPatch, "/v1/collections/{id}", "folders", "Rename a folder",
		errs("404, 409 `name_taken`", http.StatusNotFound, http.StatusConflict)), handler.Update)
	huma.Register(api, op("deleteCollection", http.MethodDelete, "/v1/collections/{id}", "folders", "Archive a folder",
		status(http.StatusNoContent), errs("404", http.StatusNotFound)), handler.Delete)
	huma.Register(api, op("addCollectionItems", http.MethodPost, "/v1/collections/{id}/items", "folders", "Add items to a folder",
		status(http.StatusNoContent), errs("404", http.StatusNotFound)), handler.AddItems)
	huma.Register(api, op("removeCollectionItem", http.MethodDelete, "/v1/collections/{id}/items/{item_id}", "folders",
		"Remove an item from a folder", status(http.StatusNoContent), errs("404", http.StatusNotFound)), handler.RemoveItem)
	huma.Register(api, op("publishCollection", http.MethodPost, "/v1/collections/{id}/publish", "folders", "Publish a folder",
		errs("404", http.StatusNotFound)), handler.Publish)
	huma.Register(api, op("unpublishCollection", http.MethodDelete, "/v1/collections/{id}/publish", "folders", "Unpublish a folder",
		errs("404", http.StatusNotFound)), handler.Unpublish)
	huma.Register(api, op("getFolderOutcome", http.MethodGet, "/v1/collections/{id}/outcome", "folders",
		"Get a folder's shopping list or map", errs("402 `paid_feature`, 404", http.StatusPaymentRequired, http.StatusNotFound)), handler.Outcome)
}

func registerResurface(api huma.API, handler *v1.ResurfaceHandler) {
	huma.Register(api, op("createReminder", http.MethodPost, "/v1/reminders", "resurface", "Remind me about an item",
		status(http.StatusCreated), errs("404, 422 `days_or_due_at`, 422 `invalid_due_at`", http.StatusNotFound)), handler.CreateReminder)
	huma.Register(api, op("listReminders", http.MethodGet, "/v1/reminders", "resurface", "List unsent reminders"), handler.ListReminders)
	huma.Register(api, op("deleteReminder", http.MethodDelete, "/v1/reminders/{id}", "resurface", "Archive a reminder",
		status(http.StatusNoContent), errs("404", http.StatusNotFound)), handler.DeleteReminder)
	huma.Register(api, op("getLatestDigest", http.MethodGet, "/v1/digests/latest", "resurface", "Get the latest digest",
		errs("404", http.StatusNotFound)), handler.GetLatestDigest)
	huma.Register(api, op("markDigestOpened", http.MethodPost, "/v1/digests/{id}/opened", "resurface", "Mark a digest opened",
		status(http.StatusNoContent), errs("404", http.StatusNotFound)), handler.MarkDigestOpened)
	huma.Register(api, op("registerDevice", http.MethodPost, "/v1/devices", "resurface", "Register a push token",
		status(http.StatusNoContent)), handler.RegisterDevice)
	huma.Register(api, op("unregisterDevice", http.MethodDelete, "/v1/devices", "resurface", "Drop a push token",
		status(http.StatusNoContent)), handler.UnregisterDevice)
}

func registerTelegram(api huma.API, handler *v1.TelegramHandler) {
	huma.Register(api, op("createTelegramLinkCode", http.MethodPost, "/v1/telegram/link-code", "telegram", "Get a code to link Telegram",
		status(http.StatusCreated), errs("404 `telegram_disabled`", http.StatusNotFound)), handler.CreateLinkCode)
	huma.Register(api, op("unlinkTelegram", http.MethodDelete, "/v1/telegram/link", "telegram", "Unlink Telegram",
		status(http.StatusNoContent)), handler.Unlink)
}

func registerBilling(api huma.API, handler *v1.BillingHandler) {
	huma.Register(api, op("createCheckoutSession", http.MethodPost, "/v1/billing/checkout", "billing", "Start a Dodo checkout",
		errs("404 `billing_disabled`, 409 `upgrade_unavailable`", http.StatusNotFound, http.StatusConflict)), handler.Checkout)
	huma.Register(api, op("createPortalSession", http.MethodPost, "/v1/billing/portal", "billing", "Open the Dodo customer portal",
		errs("404 `billing_disabled`, 409 `no_customer`", http.StatusNotFound, http.StatusConflict)), handler.Portal)
	huma.Register(api, op("dodoWebhook", http.MethodPost, "/v1/payments/webhook", "billing", "Receive a Dodo webhook",
		public, maxBody(64*1024),
		errs("400 `invalid_signature`, 404 `not_found` when BILLING=off", http.StatusBadRequest, http.StatusNotFound)), handler.DodoWebhook)
}

func registerAccount(api huma.API, handler *v1.AccountHandler) {
	huma.Register(api, op("getConfig", http.MethodGet, "/v1/config", "account", "Get the server config", public), handler.GetConfig)
	huma.Register(api, op("getMe", http.MethodGet, "/v1/me", "account", "Get the signed-in user"), handler.GetMe)
	huma.Register(api, op("updateMe", http.MethodPatch, "/v1/me", "account", "Update settings", errs("422 `bad_timezone`")), handler.UpdateMe)
	huma.Register(api, op("deleteMe", http.MethodPost, "/v1/me/delete", "account", "Delete the account",
		status(http.StatusNoContent), errs("502 `upstream_failed` (safe to retry)", http.StatusBadGateway)), handler.DeleteMe)
}

func registerExport(api huma.API, handler *v1.ExportHandler) {
	operation := op("exportData", http.MethodGet, "/v1/export", "account", "Export everything as JSON or CSV")
	operation.Responses = map[string]*huma.Response{"200": {
		Description: "The file, as an attachment.",
		Content:     map[string]*huma.MediaType{"application/json": {}, "text/csv": {}},
	}}

	huma.Register(api, operation, handler.Export)
}

func registerWaitlist(api huma.API, handler *v1.WaitlistHandler) {
	huma.Register(api, op("joinWaitlist", http.MethodPost, "/v1/waitlist/ios", "waitlist", "Join the iPhone waitlist",
		public, status(http.StatusAccepted), maxBody(4*1024),
		errs("404 `waitlist_disabled`, 429 `rate_limited`, 502 `upstream_failed`",
			http.StatusNotFound, http.StatusTooManyRequests, http.StatusBadGateway)), handler.JoinIOS)
}

const contractVersion = "1.0.0"

//nolint:ireturn // the contract fixes this signature
func NewAPI(mux *http.ServeMux, an *analytics.Client, logger *zap.Logger) huma.API {
	cfg := huma.DefaultConfig("snipple", contractVersion)
	cfg.OpenAPIPath, cfg.DocsPath, cfg.SchemasPath = "", "", ""
	cfg.CreateHooks = nil
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		BearerScheme: {Type: "http", Scheme: "bearer", BearerFormat: "JWT"},
	}

	middleware.UseErrorShape(an, logger)

	return humago.New(mux, cfg)
}

func notFound(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(w).Encode(ierr.Respond(ierr.New(ierr.CodeNotFound, "not found")))
}

func webOrigin(cfg *config.Configuration) string {
	u, err := url.Parse(cfg.WebAppURL())
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}

	return u.Scheme + "://" + u.Host
}
