package api

import (
	"github.com/danielgtaylor/huma/v2"
)

const (
	BearerScheme = "bearer"

	defaultBodyBytes = 1 << 20
	mib              = 1 << 20
)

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

func public(o *huma.Operation) { o.Security = nil }

func status(code int) func(*huma.Operation) {
	return func(o *huma.Operation) { o.DefaultStatus = code }
}

func maxBody(n int64) func(*huma.Operation) {
	return func(o *huma.Operation) { o.MaxBodyBytes = n }
}

func errs(codes string, statuses ...int) func(*huma.Operation) {
	return func(o *huma.Operation) {
		o.Errors = statuses
		o.Description = "Errors: " + codes + "."
	}
}
