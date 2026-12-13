package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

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
