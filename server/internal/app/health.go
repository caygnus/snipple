// Package app holds the HTTP middleware and routes every mode shares.
package app

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// HealthOutput is the body of GET /healthz.
type HealthOutput struct {
	Body struct {
		OK bool `json:"ok"`
	}
}

// Health registers GET /healthz, which needs no auth and sits outside /v1.
func Health(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "healthz",
		Method:      http.MethodGet,
		Path:        "/healthz",
		Summary:     "Liveness check",
	}, func(context.Context, *struct{}) (*HealthOutput, error) {
		out := &HealthOutput{}
		out.Body.OK = true

		return out, nil
	})
}
