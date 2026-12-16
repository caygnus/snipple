package mcpgw

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/fx"

	"github.com/omkar273/snipple/server/pkg/authjwt"
)

type TokenChecker interface {
	Check(ctx context.Context, bearer string) (c authjwt.Claims, ok bool, err error)
}

type Tools interface {
	Register(s *sdk.Server, caller authjwt.Claims)
}

type Config struct {
	ResourceURL          string
	AuthorizationServers []string
	ResourceName         string
	ServerName           string
	ServerVersion        string
	Audience             string
	Accept               func(authjwt.Claims) error
	ExtraTokens          TokenChecker
}

type Gateway struct {
	cfg      Config
	verifier *authjwt.Verifier
	tools    Tools
	metadata string
}

func New(cfg Config, v *authjwt.Verifier, tools Tools) *Gateway {
	return &Gateway{cfg: cfg, verifier: v, tools: tools, metadata: metadataURL(cfg.ResourceURL)}
}

func metadataURL(resource string) string {
	u, err := url.Parse(resource)
	if err != nil {
		return "/.well-known/oauth-protected-resource"
	}

	return u.Scheme + "://" + u.Host + "/.well-known/oauth-protected-resource"
}

func (g *Gateway) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := g.authenticate(r)
		if !ok {
			g.unauthorized(w)

			return
		}

		server := sdk.NewServer(&sdk.Implementation{Name: g.cfg.ServerName, Version: g.cfg.ServerVersion}, nil)
		g.tools.Register(server, claims)

		sdk.NewStreamableHTTPHandler(
			func(*http.Request) *sdk.Server { return server },
			&sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
		).ServeHTTP(w, r)
	})
}

func (g *Gateway) authenticate(r *http.Request) (authjwt.Claims, bool) {
	token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !found || token == "" {
		return authjwt.Claims{}, false
	}

	if g.cfg.ExtraTokens != nil {
		claims, ok, err := g.cfg.ExtraTokens.Check(r.Context(), token)
		if err != nil {
			return authjwt.Claims{}, false
		}

		if ok {
			return claims, true
		}
	}

	claims, err := g.verifier.Verify(r.Context(), token)
	if err != nil || !g.allowed(claims) {
		return authjwt.Claims{}, false
	}

	return claims, true
}

func (g *Gateway) allowed(claims authjwt.Claims) bool {
	if claims.ClientID == "" {
		return false
	}

	if g.cfg.Audience != "" && !slices.Contains(claims.Audience, g.cfg.Audience) {
		return false
	}

	return g.cfg.Accept == nil || g.cfg.Accept(claims) == nil
}

func (g *Gateway) unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="`+g.metadata+`"`)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
}

type protectedResource struct {
	Resource             string   `json:"resource"`
	AuthorizationServers []string `json:"authorization_servers"`
	BearerMethods        []string `json:"bearer_methods_supported"`
	ResourceName         string   `json:"resource_name"`
}

func (g *Gateway) MetadataHandler() http.Handler {
	doc := protectedResource{
		Resource:             g.cfg.ResourceURL,
		AuthorizationServers: g.cfg.AuthorizationServers,
		BearerMethods:        []string{"header"},
		ResourceName:         g.cfg.ResourceName,
	}

	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		body, err := json.Marshal(doc)
		if err != nil {
			http.Error(w, "metadata unavailable", http.StatusInternalServerError)

			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(body)
	})
}

func Module() fx.Option { return fx.Module("mcpgw", fx.Provide(New)) } //nolint:ireturn // fx modules are only available as fx.Option
