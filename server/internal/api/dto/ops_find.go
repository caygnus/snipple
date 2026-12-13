package dto

// SearchInput is GET /v1/search; its filters are listItems', and it covers every status.
type SearchInput struct {
	ItemFilters

	Q     string `query:"q" minLength:"1" maxLength:"500"`
	Mode  string `query:"mode" enum:"keyword,embedding,hybrid,rerank" doc:"Defaults to DEFAULT_SEARCH_MODE."`
	Limit int    `query:"limit" default:"10" minimum:"1" maximum:"50"`
}

// SearchOutput is the hits.
type SearchOutput struct{ Body SearchResponse }

// AskInput is POST /v1/ask.
type AskInput struct {
	Body struct {
		Question string   `json:"question" minLength:"1" maxLength:"500"`
		Filters  *Filters `json:"filters,omitempty"`
	}
}

// AskOutput is the answer.
type AskOutput struct{ Body AskResponse }

// CollectionPath is the {id} path param.
type CollectionPath struct {
	ID FolderID `path:"id"`
}

// ListCollectionsInput is GET /v1/collections.
type ListCollectionsInput struct{}

// ListCollectionsOutput is the user's folders.
type ListCollectionsOutput struct{ Body []Collection }

// CollectionName is a folder's name.
type CollectionName struct {
	Name string `json:"name" minLength:"1" maxLength:"100"`
}

// CreateCollectionInput is POST /v1/collections.
type CreateCollectionInput struct{ Body CollectionName }

// CreateCollectionOutput is the new folder: 201.
type CreateCollectionOutput struct{ Body Collection }

// UpdateCollectionInput is PATCH /v1/collections/{id}.
type UpdateCollectionInput struct {
	CollectionPath

	Body CollectionName
}

// UpdateCollectionOutput is the renamed folder.
type UpdateCollectionOutput struct{ Body Collection }

// DeleteCollectionInput is DELETE /v1/collections/{id}.
type DeleteCollectionInput struct{ CollectionPath }

// DeleteCollectionOutput is empty: 204.
type DeleteCollectionOutput struct{}

// AddCollectionItemsInput is POST /v1/collections/{id}/items.
type AddCollectionItemsInput struct {
	CollectionPath

	Body struct {
		ItemIDs []ItemID `json:"item_ids" minItems:"1" maxItems:"200"`
	}
}

// AddCollectionItemsOutput is empty: 204.
type AddCollectionItemsOutput struct{}

// RemoveCollectionItemInput is DELETE /v1/collections/{id}/items/{item_id}.
type RemoveCollectionItemInput struct {
	CollectionPath

	ItemID ItemID `path:"item_id"`
}

// RemoveCollectionItemOutput is empty: 204.
type RemoveCollectionItemOutput struct{}

// PublishCollectionInput is POST /v1/collections/{id}/publish.
type PublishCollectionInput struct{ CollectionPath }

// PublishCollectionOutput is the folder with its slug set.
type PublishCollectionOutput struct{ Body Collection }

// UnpublishCollectionInput is DELETE /v1/collections/{id}/publish.
type UnpublishCollectionInput struct{ CollectionPath }

// UnpublishCollectionOutput is the folder, no longer public.
type UnpublishCollectionOutput struct{ Body Collection }

// GetFolderOutcomeInput is GET /v1/collections/{id}/outcome.
type GetFolderOutcomeInput struct {
	CollectionPath

	Kind string `query:"kind" enum:"shopping_list,map" required:"true"`
}

// GetFolderOutcomeOutput is the shopping list or map.
type GetFolderOutcomeOutput struct{ Body FolderOutcome }
