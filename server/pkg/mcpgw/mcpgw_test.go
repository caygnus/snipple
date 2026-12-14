package mcpgw_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omkar273/snipple/server/pkg/authjwt"
	"github.com/omkar273/snipple/server/pkg/authjwt/authjwttest"
	"github.com/omkar273/snipple/server/pkg/mcpgw"
)

const (
	issuer   = "https://auth.example.test/auth/v1"
	audience = "authenticated"
)

var errRejected = errors.New("rejected")

type whoami struct {
	Subject string `json:"subject"`
}

type fakeTools struct{}

func (fakeTools) Register(s *sdk.Server, caller authjwt.Claims) {
	sdk.AddTool(s, &sdk.Tool{Name: "whoami"}, func(context.Context, *sdk.CallToolRequest, struct{}) (*sdk.CallToolResult, whoami, error) {
		return nil, whoami{Subject: caller.Subject}, nil
	})
}

type checker struct {
	claims authjwt.Claims
	err    error
}

func (c checker) Check(_ context.Context, bearer string) (authjwt.Claims, bool, error) {
	return c.claims, bearer == "opaque", c.err
}

func goodClaims() map[string]string {
	return map[string]string{"sub": "user-1", "aud": audience, "role": "authenticated", "client_id": "client-1"}
}

func claimsWith(name, value string) map[string]string {
	c := goodClaims()
	c[name] = value

	if value == "" {
		delete(c, name)
	}

	return c
}

func gateway(t *testing.T, key authjwttest.Signer, cfg mcpgw.Config) *httptest.Server {
	t.Helper()

	cfg.ResourceURL = "https://api.example.test/mcp"
	cfg.Audience = audience
	srv := httptest.NewServer(mcpgw.New(cfg, key.Verifier(t, audience, "other"), fakeTools{}).Handler())
	t.Cleanup(srv.Close)

	return srv
}

type bearer struct{ token string }

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)

	return http.DefaultTransport.RoundTrip(r)
}

func callWhoami(t *testing.T, url, token string) string {
	t.Helper()

	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &sdk.StreamableClientTransport{
		Endpoint: url, HTTPClient: &http.Client{Transport: bearer{token}, Timeout: 5 * time.Second}, MaxRetries: -1, DisableStandaloneSSE: true,
	}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })

	tools, err := session.ListTools(t.Context(), nil)
	require.NoError(t, err)
	require.Len(t, tools.Tools, 1)
	assert.Equal(t, "whoami", tools.Tools[0].Name)

	res, err := session.CallTool(t.Context(), &sdk.CallToolParams{Name: "whoami"})
	require.NoError(t, err)
	require.False(t, res.IsError)

	var out whoami
	encoded, err := json.Marshal(res.StructuredContent)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(encoded, &out))

	return out.Subject
}

type answer struct {
	code      int
	challenge string
}

func status(t *testing.T, srv *httptest.Server, token string) answer {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL, strings.NewReader(`{}`))
	require.NoError(t, err)

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := srv.Client().Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	return answer{code: resp.StatusCode, challenge: resp.Header.Get("WWW-Authenticate")}
}

func TestAuthenticatedClientCallsTools(t *testing.T) {
	key := authjwttest.NewSigner(t, issuer)
	srv := gateway(t, key, mcpgw.Config{})

	assert.Equal(t, "user-1", callWhoami(t, srv.URL, key.Sign(t, goodClaims(), time.Now().Add(time.Hour))))
}

func TestRejectsBadTokens(t *testing.T) {
	key := authjwttest.NewSigner(t, issuer)
	later := time.Now().Add(time.Hour)

	cases := map[string]string{
		"no token":         "",
		"session token":    key.Sign(t, claimsWith("client_id", ""), later),
		"gateway audience": key.Sign(t, claimsWith("aud", "other"), later),
		"unknown audience": key.Sign(t, claimsWith("aud", "stranger"), later),
		"expired":          key.Sign(t, goodClaims(), time.Now().Add(-time.Hour)),
		"bad signature":    authjwttest.NewSigner(t, issuer).Sign(t, goodClaims(), later),
		"not a jwt":        "garbage",
	}

	srv := gateway(t, key, mcpgw.Config{})
	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			got := status(t, srv, token)
			assert.Equal(t, http.StatusUnauthorized, got.code)
			assert.Equal(t, `Bearer resource_metadata="https://api.example.test/.well-known/oauth-protected-resource"`, got.challenge)
		})
	}
}

func TestAcceptErrorRejects(t *testing.T) {
	key := authjwttest.NewSigner(t, issuer)
	srv := gateway(t, key, mcpgw.Config{Accept: func(authjwt.Claims) error { return errRejected }})

	assert.Equal(t, http.StatusUnauthorized, status(t, srv, key.Sign(t, goodClaims(), time.Now().Add(time.Hour))).code)
}

func TestExtraTokensAccepted(t *testing.T) {
	key := authjwttest.NewSigner(t, issuer)
	srv := gateway(t, key, mcpgw.Config{ExtraTokens: checker{claims: authjwt.Claims{Subject: "linked-user"}}})

	assert.Equal(t, "linked-user", callWhoami(t, srv.URL, "opaque"))
}

func TestExtraTokensErrorRejects(t *testing.T) {
	key := authjwttest.NewSigner(t, issuer)
	srv := gateway(t, key, mcpgw.Config{ExtraTokens: checker{err: errRejected}})

	assert.Equal(t, http.StatusUnauthorized, status(t, srv, key.Sign(t, goodClaims(), time.Now().Add(time.Hour))).code)
}

func TestMetadataHandler(t *testing.T) {
	gw := mcpgw.New(mcpgw.Config{
		ResourceURL: "https://api.example.test/mcp", AuthorizationServers: []string{issuer}, ResourceName: "snipple",
	}, nil, fakeTools{})

	rec := httptest.NewRecorder()
	gw.MetadataHandler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/.well-known/oauth-protected-resource", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))
	assert.JSONEq(t, `{"resource":"https://api.example.test/mcp","authorization_servers":["`+issuer+`"],"bearer_methods_supported":["header"],"resource_name":"snipple"}`, rec.Body.String())
}
