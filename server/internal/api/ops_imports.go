package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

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
