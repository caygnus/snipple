package api

import (
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"go.uber.org/zap"

	"github.com/caygnus/snipple/server/internal/analytics"
	"github.com/caygnus/snipple/server/internal/api/dto"
	"github.com/caygnus/snipple/server/internal/rest/middleware"
)

const contractVersion = "1.0.0"

//nolint:ireturn // the contract fixes this signature
func NewAPI(mux *http.ServeMux, an *analytics.Client, logger *zap.Logger) huma.API {
	cfg := huma.DefaultConfig("snipple", contractVersion)
	cfg.OpenAPIPath, cfg.DocsPath, cfg.SchemasPath = "", "", ""
	cfg.CreateHooks = nil
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		BearerScheme: {Type: "http", Scheme: "bearer", BearerFormat: "JWT"},
	}

	middleware.UseErrorShape(an, logger)

	return humago.New(mux, cfg)
}

type SpecFiles struct {
	OpenAPI   []byte // api/openapi.yaml
	SavedPost []byte // api/schemas/saved-post.v1.json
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
