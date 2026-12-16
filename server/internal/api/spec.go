package api

import (
	"fmt"
	"net/http"

	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/api/dto"
)

type SpecFiles struct {
	OpenAPI   []byte
	SavedPost []byte
}

func Spec() (SpecFiles, error) {
	a := NewAPI(http.NewServeMux(), analytics.Nop(), zap.NewNop())
	Register(a, Handlers{})

	a.OpenAPI().Extensions = map[string]any{"x-raw-routes": rawRoutes()}

	spec, err := a.OpenAPI().YAML()
	if err != nil {
		return SpecFiles{}, fmt.Errorf("marshal openapi: %w", err)
	}

	schema, err := dto.SavedPostJSONSchema(a)
	if err != nil {
		return SpecFiles{}, err
	}

	return SpecFiles{OpenAPI: spec, SavedPost: schema}, nil
}

type rawRoute struct {
	Route string `json:"route"`
	Lane  string `json:"lane"`
	Auth  string `json:"auth"`
}

const (
	authNone = "none"
	authMCP  = "mcp token"
)

func rawRoutes() []rawRoute {
	return []rawRoute{
		{"GET /healthz", "A", authNone},
		{"GET /platform-icons/{slug}.svg", "2", authNone},
		{"GET /c/{slug}", "6", authNone},
		{"POST /mcp", "6", authMCP},
		{"GET /mcp", "6", authMCP},
		{"DELETE /mcp", "6", authMCP},
		{"GET /.well-known/oauth-protected-resource", "6", authNone},
		{"GET /.well-known/oauth-protected-resource/mcp", "6", authNone},
		{"GET /.well-known/assetlinks.json", "7", authNone},
		{"/admin/river/", "C", "basic"},
	}
}
