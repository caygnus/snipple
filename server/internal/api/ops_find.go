package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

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
