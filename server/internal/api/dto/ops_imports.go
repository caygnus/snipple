package dto

import (
	"github.com/danielgtaylor/huma/v2"
)

type ListPlatformsInput struct{}

type ListPlatformsOutput struct{ Body []PlatformInfo }

// CreateImportForm is the multipart body: the server sniffs the file's bytes, so there is no content-type restriction.
type CreateImportForm struct {
	File     huma.FormFile `form:"file" required:"true" doc:"At most 100 MB: .zip, .json, .ndjson or .csv."`
	Platform string        `form:"platform" pattern:"^[a-z0-9][a-z0-9-]{0,39}$" doc:"A slug; detected when absent."`
}

type CreateImportInput struct {
	RawBody huma.MultipartFormFiles[CreateImportForm]
}

type CreateImportOutput struct{ Body Import }

type ListImportsInput struct{}

type ListImportsOutput struct{ Body []Import }

type GetImportInput struct {
	ID ImportID `path:"id"`
}

type GetImportOutput struct{ Body Import }
