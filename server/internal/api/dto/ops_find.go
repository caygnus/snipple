package dto

import (
	"strings"

	ierr "github.com/omkar273/snipple/server/internal/errors"
)

type SearchInput struct {
	ItemFilters

	Q     string `query:"q" minLength:"1" maxLength:"500"`
	Mode  string `query:"mode" enum:"keyword,embedding,hybrid,rerank" doc:"Defaults to DEFAULT_SEARCH_MODE."`
	Limit int    `query:"limit" default:"10" minimum:"1" maximum:"50"`
}

type SearchOutput struct{ Body SearchResponse }

type AskRequest struct {
	Question string   `json:"question" minLength:"1" maxLength:"500"`
	Filters  *Filters `json:"filters,omitempty"`
}

type AskInput struct{ Body AskRequest }

type AskOutput struct{ Body AskResponse }

type CollectionPath struct {
	ID FolderID `path:"id"`
}

type ListCollectionsInput struct{}

type ListCollectionsOutput struct{ Body []Collection }

type CollectionName struct {
	Name string `json:"name" minLength:"1" maxLength:"100"`
}

func (r *CollectionName) Validate() error {
	if r.Name = strings.TrimSpace(r.Name); r.Name == "" {
		return ierr.New(ierr.CodeUnprocessable, "a folder needs a name")
	}

	return nil
}

type CreateCollectionInput struct{ Body CollectionName }

type CreateCollectionOutput struct{ Body Collection }

type UpdateCollectionRequest struct {
	CollectionName

	ID FolderID
}

type UpdateCollectionInput struct {
	CollectionPath

	Body CollectionName
}

type UpdateCollectionOutput struct{ Body Collection }

type DeleteCollectionInput struct{ CollectionPath }

type DeleteCollectionOutput struct{}

type AddCollectionItemsRequest struct {
	ID      FolderID `json:"-"`
	ItemIDs []ItemID `json:"item_ids" minItems:"1" maxItems:"200"`
}

type AddCollectionItemsInput struct {
	CollectionPath

	Body AddCollectionItemsRequest
}

type AddCollectionItemsOutput struct{}

type RemoveCollectionItemInput struct {
	CollectionPath

	ItemID ItemID `path:"item_id"`
}

type RemoveCollectionItemOutput struct{}

type PublishCollectionInput struct{ CollectionPath }

type PublishCollectionOutput struct{ Body Collection }

type UnpublishCollectionInput struct{ CollectionPath }

type UnpublishCollectionOutput struct{ Body Collection }

type GetFolderOutcomeInput struct {
	CollectionPath

	Kind string `query:"kind" enum:"shopping_list,map" required:"true"`
}

type GetFolderOutcomeOutput struct{ Body FolderOutcome }
