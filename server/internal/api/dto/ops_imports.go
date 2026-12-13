package dto

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

// ListPlatformsInput is GET /v1/platforms.
type ListPlatformsInput struct{}

// ListPlatformsOutput is every registered adapter; clients show a generic icon for unknown slugs.
type ListPlatformsOutput struct{ Body []PlatformInfo }

// CreateImportForm is the multipart body: the server sniffs the file's bytes, so there is no content-type restriction.
type CreateImportForm struct {
	File     huma.FormFile `form:"file" required:"true" doc:"At most 100 MB: .zip, .json, .ndjson or .csv."`
	Platform string        `form:"platform" pattern:"^[a-z0-9][a-z0-9-]{0,39}$" doc:"A slug; detected when absent."`
}

// CreateImportInput is POST /v1/imports.
type CreateImportInput struct {
	RawBody huma.MultipartFormFiles[CreateImportForm]
}

// CreateImportOutput is the new import: 202.
type CreateImportOutput struct{ Body Import }

// ListImportsInput is GET /v1/imports.
type ListImportsInput struct{}

// ListImportsOutput is the user's imports.
type ListImportsOutput struct{ Body []Import }

// GetImportInput is GET /v1/imports/{id}; clients poll every 2 s while it is uploaded, parsing or running.
type GetImportInput struct {
	ID uuid.UUID `path:"id" format:"uuid"`
}

// GetImportOutput is one import.
type GetImportOutput struct{ Body Import }
