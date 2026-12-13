package api

import (
	"context"
	"errors"
	"fmt"

	"github.com/danielgtaylor/huma/v2"

	"github.com/caygnus/snipple/server/internal/api/dto"
)

// Handlers has one function field per operation, named after its operationId. A lane
// fills its fields; a field left nil answers 501 not_implemented.
type Handlers struct {
	CreateItem             func(context.Context, *dto.CreateItemInput) (*dto.CreateItemOutput, error)
	UploadItem             func(context.Context, *dto.UploadItemInput) (*dto.UploadItemOutput, error)
	ListItems              func(context.Context, *dto.ListItemsInput) (*dto.ListItemsOutput, error)
	GetItem                func(context.Context, *dto.GetItemInput) (*dto.GetItemOutput, error)
	UpdateItem             func(context.Context, *dto.UpdateItemInput) (*dto.UpdateItemOutput, error)
	DeleteItem             func(context.Context, *dto.DeleteItemInput) (*dto.DeleteItemOutput, error)
	OpenItem               func(context.Context, *dto.OpenItemInput) (*dto.OpenItemOutput, error)
	TranscribeItems        func(context.Context, *dto.TranscribeItemsInput) (*dto.TranscribeItemsOutput, error)
	BulkItems              func(context.Context, *dto.BulkItemsInput) (*dto.BulkItemsOutput, error)
	ListPlatforms          func(context.Context, *dto.ListPlatformsInput) (*dto.ListPlatformsOutput, error)
	CreateImport           func(context.Context, *dto.CreateImportInput) (*dto.CreateImportOutput, error)
	ListImports            func(context.Context, *dto.ListImportsInput) (*dto.ListImportsOutput, error)
	GetImport              func(context.Context, *dto.GetImportInput) (*dto.GetImportOutput, error)
	Search                 func(context.Context, *dto.SearchInput) (*dto.SearchOutput, error)
	Ask                    func(context.Context, *dto.AskInput) (*dto.AskOutput, error)
	ListCollections        func(context.Context, *dto.ListCollectionsInput) (*dto.ListCollectionsOutput, error)
	CreateCollection       func(context.Context, *dto.CreateCollectionInput) (*dto.CreateCollectionOutput, error)
	UpdateCollection       func(context.Context, *dto.UpdateCollectionInput) (*dto.UpdateCollectionOutput, error)
	DeleteCollection       func(context.Context, *dto.DeleteCollectionInput) (*dto.DeleteCollectionOutput, error)
	AddCollectionItems     func(context.Context, *dto.AddCollectionItemsInput) (*dto.AddCollectionItemsOutput, error)
	RemoveCollectionItem   func(context.Context, *dto.RemoveCollectionItemInput) (*dto.RemoveCollectionItemOutput, error)
	PublishCollection      func(context.Context, *dto.PublishCollectionInput) (*dto.PublishCollectionOutput, error)
	UnpublishCollection    func(context.Context, *dto.UnpublishCollectionInput) (*dto.UnpublishCollectionOutput, error)
	GetFolderOutcome       func(context.Context, *dto.GetFolderOutcomeInput) (*dto.GetFolderOutcomeOutput, error)
	CreateReminder         func(context.Context, *dto.CreateReminderInput) (*dto.CreateReminderOutput, error)
	ListReminders          func(context.Context, *dto.ListRemindersInput) (*dto.ListRemindersOutput, error)
	DeleteReminder         func(context.Context, *dto.DeleteReminderInput) (*dto.DeleteReminderOutput, error)
	GetLatestDigest        func(context.Context, *dto.GetLatestDigestInput) (*dto.GetLatestDigestOutput, error)
	MarkDigestOpened       func(context.Context, *dto.MarkDigestOpenedInput) (*dto.MarkDigestOpenedOutput, error)
	RegisterDevice         func(context.Context, *dto.RegisterDeviceInput) (*dto.RegisterDeviceOutput, error)
	UnregisterDevice       func(context.Context, *dto.UnregisterDeviceInput) (*dto.UnregisterDeviceOutput, error)
	CreateTelegramLinkCode func(context.Context, *dto.CreateTelegramLinkCodeInput) (*dto.CreateTelegramLinkCodeOutput, error)
	UnlinkTelegram         func(context.Context, *dto.UnlinkTelegramInput) (*dto.UnlinkTelegramOutput, error)
	CreateCheckoutSession  func(context.Context, *dto.CreateCheckoutSessionInput) (*dto.CreateCheckoutSessionOutput, error)
	CreatePortalSession    func(context.Context, *dto.CreatePortalSessionInput) (*dto.CreatePortalSessionOutput, error)
	DodoWebhook            func(context.Context, *dto.DodoWebhookInput) (*dto.DodoWebhookOutput, error)
	GetConfig              func(context.Context, *dto.GetConfigInput) (*dto.GetConfigOutput, error)
	GetMe                  func(context.Context, *dto.GetMeInput) (*dto.GetMeOutput, error)
	UpdateMe               func(context.Context, *dto.UpdateMeInput) (*dto.UpdateMeOutput, error)
	DeleteMe               func(context.Context, *dto.DeleteMeInput) (*dto.DeleteMeOutput, error)
	ExportData             func(context.Context, *dto.ExportDataInput) (*huma.StreamResponse, error)
}

// OperationIDs lists every operation of the contract; Lane 6's token operations extend it here.
func OperationIDs() []string {
	return []string{
		"createItem",
		"uploadItem",
		"listItems",
		"getItem",
		"updateItem",
		"deleteItem",
		"openItem",
		"transcribeItems",
		"bulkItems",
		"listPlatforms",
		"createImport",
		"listImports",
		"getImport",
		"search",
		"ask",
		"listCollections",
		"createCollection",
		"updateCollection",
		"deleteCollection",
		"addCollectionItems",
		"removeCollectionItem",
		"publishCollection",
		"unpublishCollection",
		"getFolderOutcome",
		"createReminder",
		"listReminders",
		"deleteReminder",
		"getLatestDigest",
		"markDigestOpened",
		"registerDevice",
		"unregisterDevice",
		"createTelegramLinkCode",
		"unlinkTelegram",
		"createCheckoutSession",
		"createPortalSession",
		"dodoWebhook",
		"getConfig",
		"getMe",
		"updateMe",
		"deleteMe",
		"exportData",
	}
}

// Merge joins the lanes' handlers field by field; two parts setting one operation is an error naming it.
func Merge(parts []Handlers) (Handlers, error) {
	var (
		merged Handlers
		errs   []error
	)

	for i := range parts {
		errs = append(errs, merged.absorb(&parts[i])...)
	}

	return merged, errors.Join(errs...)
}

func (m *Handlers) absorb(p *Handlers) []error {
	return []error{
		pick(&m.CreateItem, p.CreateItem, "createItem"),
		pick(&m.UploadItem, p.UploadItem, "uploadItem"),
		pick(&m.ListItems, p.ListItems, "listItems"),
		pick(&m.GetItem, p.GetItem, "getItem"),
		pick(&m.UpdateItem, p.UpdateItem, "updateItem"),
		pick(&m.DeleteItem, p.DeleteItem, "deleteItem"),
		pick(&m.OpenItem, p.OpenItem, "openItem"),
		pick(&m.TranscribeItems, p.TranscribeItems, "transcribeItems"),
		pick(&m.BulkItems, p.BulkItems, "bulkItems"),
		pick(&m.ListPlatforms, p.ListPlatforms, "listPlatforms"),
		pick(&m.CreateImport, p.CreateImport, "createImport"),
		pick(&m.ListImports, p.ListImports, "listImports"),
		pick(&m.GetImport, p.GetImport, "getImport"),
		pick(&m.Search, p.Search, "search"),
		pick(&m.Ask, p.Ask, "ask"),
		pick(&m.ListCollections, p.ListCollections, "listCollections"),
		pick(&m.CreateCollection, p.CreateCollection, "createCollection"),
		pick(&m.UpdateCollection, p.UpdateCollection, "updateCollection"),
		pick(&m.DeleteCollection, p.DeleteCollection, "deleteCollection"),
		pick(&m.AddCollectionItems, p.AddCollectionItems, "addCollectionItems"),
		pick(&m.RemoveCollectionItem, p.RemoveCollectionItem, "removeCollectionItem"),
		pick(&m.PublishCollection, p.PublishCollection, "publishCollection"),
		pick(&m.UnpublishCollection, p.UnpublishCollection, "unpublishCollection"),
		pick(&m.GetFolderOutcome, p.GetFolderOutcome, "getFolderOutcome"),
		pick(&m.CreateReminder, p.CreateReminder, "createReminder"),
		pick(&m.ListReminders, p.ListReminders, "listReminders"),
		pick(&m.DeleteReminder, p.DeleteReminder, "deleteReminder"),
		pick(&m.GetLatestDigest, p.GetLatestDigest, "getLatestDigest"),
		pick(&m.MarkDigestOpened, p.MarkDigestOpened, "markDigestOpened"),
		pick(&m.RegisterDevice, p.RegisterDevice, "registerDevice"),
		pick(&m.UnregisterDevice, p.UnregisterDevice, "unregisterDevice"),
		pick(&m.CreateTelegramLinkCode, p.CreateTelegramLinkCode, "createTelegramLinkCode"),
		pick(&m.UnlinkTelegram, p.UnlinkTelegram, "unlinkTelegram"),
		pick(&m.CreateCheckoutSession, p.CreateCheckoutSession, "createCheckoutSession"),
		pick(&m.CreatePortalSession, p.CreatePortalSession, "createPortalSession"),
		pick(&m.DodoWebhook, p.DodoWebhook, "dodoWebhook"),
		pick(&m.GetConfig, p.GetConfig, "getConfig"),
		pick(&m.GetMe, p.GetMe, "getMe"),
		pick(&m.UpdateMe, p.UpdateMe, "updateMe"),
		pick(&m.DeleteMe, p.DeleteMe, "deleteMe"),
		pick(&m.ExportData, p.ExportData, "exportData"),
	}
}

var errTwoLanes = errors.New("operation set by two lanes")

// pick moves src into dst, refusing to overwrite another lane's handler.
func pick[I, O any](dst *func(context.Context, *I) (*O, error), src func(context.Context, *I) (*O, error), id string) error {
	if src == nil {
		return nil
	}

	if *dst != nil {
		return fmt.Errorf("%w: %s", errTwoLanes, id)
	}

	*dst = src

	return nil
}

// Register adds every operation to api, a stub for each handler still nil.
func Register(api huma.API, h Handlers) {
	dto.RegisterSavedPost(api)
	registerItems(api, h)
	registerImports(api, h)
	registerFind(api, h)
	registerResurface(api, h)
	registerTelegram(api, h)
	registerBilling(api, h)
	registerAccount(api, h)
}
