package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/caygnus/snipple/server/internal/api/dto"
)

const (
	// BearerScheme names the security scheme every operation but three uses.
	BearerScheme = "bearer"

	defaultBodyBytes = 1 << 20
	mib              = 1 << 20
)

// op builds an operation with the defaults of the contract: bearer auth and a 1 MB body.
func op(id, method, path, tag, summary string, opts ...func(*huma.Operation)) huma.Operation {
	o := huma.Operation{
		OperationID:  id,
		Method:       method,
		Path:         path,
		Tags:         []string{tag},
		Summary:      summary,
		Security:     []map[string][]string{{BearerScheme: {}}},
		MaxBodyBytes: defaultBodyBytes,
	}

	for _, opt := range opts {
		opt(&o)
	}

	return o
}

// public drops the bearer requirement.
func public(o *huma.Operation) { o.Security = nil }

// status sets the success status.
func status(code int) func(*huma.Operation) {
	return func(o *huma.Operation) { o.DefaultStatus = code }
}

// maxBody sets the body cap in bytes.
func maxBody(n int64) func(*huma.Operation) {
	return func(o *huma.Operation) { o.MaxBodyBytes = n }
}

// errs documents the extra statuses and the exact codes a lane returns with Err.
func errs(codes string, statuses ...int) func(*huma.Operation) {
	return func(o *huma.Operation) {
		o.Errors = statuses
		o.Description = "Errors: " + codes + "."
	}
}

// reg registers fn, or a stub answering 501 not_implemented when no lane has set it.
func reg[I, O any](api huma.API, o huma.Operation, fn func(context.Context, *I) (*O, error)) {
	if fn == nil {
		fn = func(context.Context, *I) (*O, error) {
			return nil, dto.Err(http.StatusNotImplemented, "not_implemented", "not implemented")
		}
	}

	huma.Register(api, o, fn)
}
