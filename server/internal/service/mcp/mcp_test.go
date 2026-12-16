package mcp_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	"github.com/omkar273/snipple/server/internal/domain/ports/portstest"
	"github.com/omkar273/snipple/server/internal/repository"
	"github.com/omkar273/snipple/server/internal/service"
	"github.com/omkar273/snipple/server/internal/service/mcp"
	"github.com/omkar273/snipple/server/internal/testdb"
	"github.com/omkar273/snipple/server/pkg/authjwt/authjwttest"
	"github.com/omkar273/snipple/server/pkg/mcpgw"
	"github.com/omkar273/snipple/server/pkg/sources"
)

const (
	publicURL = "https://api.snipple.test"
	authURL   = "https://auth.snipple.test"
	audience  = "authenticated"
	youtube   = "youtube"
	queryArg  = "query"
)

var httpClient = &http.Client{Timeout: 10 * time.Second}

type rig struct {
	env      *testdb.Env
	srv      *httptest.Server
	gw       *mcpgw.Gateway
	signer   authjwttest.Signer
	searcher *portstest.FakeSearcher
	user     uuid.UUID
}

func newRig(t *testing.T) rig {
	t.Helper()

	cfg := &config.Configuration{}
	cfg.Server.PublicURL, cfg.Supabase.URL, cfg.Search.DefaultMode = publicURL, authURL, "hybrid"

	env := testdb.New(t)
	signer := authjwttest.NewSigner(t, authURL+"/auth/v1")
	searcher := &portstest.FakeSearcher{}
	gw := mcpgw.New(mcp.GatewayConfig(cfg), signer.Verifier(t, audience), mcp.NewTools(service.NewParams(cfg, zap.NewNop(), env.Pool, analytics.Nop()), repository.NewItemRepository(repository.NewParams(env.Pool)), searcher))

	srv := httptest.NewServer(gw.Handler())
	t.Cleanup(srv.Close)

	return rig{env: env, srv: srv, gw: gw, signer: signer, searcher: searcher, user: env.NewUser(t).ID}
}

func (r rig) token(t *testing.T, sub, role, client string) string {
	t.Helper()

	claims := map[string]string{"sub": sub, "aud": audience, "role": role}
	if client != "" {
		claims["client_id"] = client
	}

	return r.signer.Sign(t, claims, time.Now().Add(time.Hour))
}

func (r rig) userToken(t *testing.T) string {
	t.Helper()

	return r.token(t, r.user.String(), "authenticated", "claude")
}

type bearer struct{ token string }

func (b bearer) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+b.token)

	return http.DefaultTransport.RoundTrip(req)
}

func (r rig) connect(t *testing.T, token string) *sdk.ClientSession {
	t.Helper()

	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &sdk.StreamableClientTransport{
		Endpoint: r.srv.URL, HTTPClient: &http.Client{Transport: bearer{token}, Timeout: 10 * time.Second}, MaxRetries: -1, DisableStandaloneSSE: true,
	}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })

	return session
}

func (r rig) call(t *testing.T, tool string, args map[string]any) *sdk.CallToolResult {
	t.Helper()

	res, err := r.connect(t, r.userToken(t)).CallTool(t.Context(), &sdk.CallToolParams{Name: tool, Arguments: args})
	require.NoError(t, err)

	return res
}

func decode[T any](t *testing.T, res *sdk.CallToolResult) T {
	t.Helper()

	require.False(t, res.IsError, "tool error: %v", res.Content)

	raw, err := json.Marshal(res.StructuredContent)
	require.NoError(t, err)

	var out T
	require.NoError(t, json.Unmarshal(raw, &out))

	return out
}

func errorText(t *testing.T, res *sdk.CallToolResult) string {
	t.Helper()

	require.True(t, res.IsError)

	return strings.Join(lo.FilterMap(res.Content, func(c sdk.Content, _ int) (string, bool) {
		text, ok := c.(*sdk.TextContent)

		return lo.Ternary(ok, text.Text, ""), ok
	}), " ")
}

func TestMCPSearchSaves(t *testing.T) {
	r := newRig(t)
	savedAt := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	r.searcher.Results = []ports.SearchResult{{Items: []items.Card{{
		ID: "itm_1", Title: "Garlic noodles", URL: "https://example.test/p/1", Platform: youtube, SavedAt: savedAt,
		Summary: "a noodle recipe", Note: "for friday", Tags: []string{"food"}, Author: &sources.Author{Name: "Chef", Handle: "@chef", URL: "https://example.test/chef"},
	}}}}

	res := r.call(t, "search_saves", map[string]any{queryArg: "  that garlic noodle video  ", "limit": 50, "platform": youtube, "from": "2026-01-01", "to": "2026-12-31T00:00:00Z"})
	out := decode[mcp.SearchSavesOut](t, res)

	require.Len(t, out.Results, 1)
	assert.Equal(t, "Garlic noodles", out.Results[0].Title)
	assert.Equal(t, "https://example.test/p/1", out.Results[0].URL)
	assert.Equal(t, "@chef", out.Results[0].Author.Handle)
	assert.Equal(t, []string{"food"}, out.Results[0].Tags)
	assert.True(t, out.Results[0].SavedAt.Equal(savedAt))

	text, ok := res.Content[0].(*sdk.TextContent)
	require.True(t, ok)
	assert.Contains(t, text.Text, "Untrusted content")

	require.Len(t, r.searcher.Calls, 1)
	call := r.searcher.Calls[0]
	assert.Equal(t, r.user, call.UserID)
	assert.Equal(t, "that garlic noodle video", call.Params.Query)
	assert.Equal(t, "hybrid", call.Params.Mode)
	assert.Equal(t, 10, call.Params.Limit)
	assert.Equal(t, []string{youtube}, call.Params.Platforms)
	require.NotNil(t, call.Params.From)
	require.NotNil(t, call.Params.To)
	assert.Equal(t, 2026, call.Params.From.Year())
}

func TestMCPSearchSavesCapsLongFields(t *testing.T) {
	r := newRig(t)
	r.searcher.Results = []ports.SearchResult{{Items: []items.Card{{ID: "itm_1", Summary: strings.Repeat("s", 900), Note: strings.Repeat("n", 900)}}}}

	out := decode[mcp.SearchSavesOut](t, r.call(t, "search_saves", map[string]any{queryArg: "x"}))

	require.Len(t, out.Results, 1)
	assert.Len(t, []rune(out.Results[0].Summary), 501)
	assert.Len(t, []rune(out.Results[0].Note), 301)
}

func TestMCPGetSave(t *testing.T) {
	r := newRig(t)
	id := r.env.NewItem(t, r.user, testdb.Item{Title: "Garlic noodles", Summary: "recipe", Note: "mine", Caption: "boil water"})
	_, err := r.env.Owner.Exec(t.Context(), `
		update app.items set key_points = '["boil","toss"]', transcript = $2, structured = '{"url":"https://drop.test","recipe":{"url":"https://drop.test/2","name":"noodles"}}' where id = $1`,
		id, strings.Repeat("t", 5000))
	require.NoError(t, err)

	out := decode[mcp.GetSaveOut](t, r.call(t, "get_save", map[string]any{"id": id}))

	assert.Equal(t, id, out.ID)
	assert.Equal(t, []string{"boil", "toss"}, out.KeyPoints)
	assert.Equal(t, "boil water", out.Caption)
	assert.True(t, out.Truncated)
	assert.Len(t, []rune(out.Transcript), 4001)

	raw, err := json.Marshal(out.Structured)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "drop.test")
	assert.Contains(t, string(raw), "noodles")
}

func TestMCPGetSaveIsolation(t *testing.T) {
	r := newRig(t)
	theirs := r.env.NewItem(t, r.env.NewUser(t).ID, testdb.Item{Title: "not yours", Caption: "OTHER-USERS-CAPTION"})

	assert.Contains(t, errorText(t, r.call(t, "get_save", map[string]any{"id": theirs})), "no save with that id")
}

func TestMCPGetSaveArchived(t *testing.T) {
	r := newRig(t)
	archived := r.env.NewItem(t, r.user, testdb.Item{Title: "gone", Archived: true})

	assert.Contains(t, errorText(t, r.call(t, "get_save", map[string]any{"id": archived})), "no save with that id")
}

func TestMCPBadInput(t *testing.T) {
	r := newRig(t)

	for name, query := range map[string]string{"nul only": "\x00\x00", "blank": "   "} {
		out := decode[mcp.SearchSavesOut](t, r.call(t, "search_saves", map[string]any{queryArg: query}))

		assert.NotNil(t, out.Results, name)
		assert.Empty(t, out.Results, name)
	}

	assert.Empty(t, r.searcher.Calls)

	rejected := map[string]map[string]any{
		"too long":     {queryArg: strings.Repeat("a", 501)},
		"bad platform": {queryArg: "x", "platform": "You Tube!"},
		"bad from":     {queryArg: "x", "from": "yesterday"},
		"bad to":       {queryArg: "x", "to": "13/13/2026"},
	}

	for name, args := range rejected {
		res := r.call(t, "search_saves", args)

		assert.True(t, res.IsError, name)
	}

	assert.Contains(t, errorText(t, r.call(t, "get_save", map[string]any{"id": "../../etc/passwd"})), "no save with that id")
	assert.Empty(t, r.searcher.Calls)

	decode[mcp.SearchSavesOut](t, r.call(t, "search_saves", map[string]any{queryArg: "x", "limit": -3}))
	require.Len(t, r.searcher.Calls, 1)
	assert.Equal(t, 1, r.searcher.Calls[0].Params.Limit)
}

func post(t *testing.T, url, token string) (int, http.Header) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, strings.NewReader(`{}`))
	require.NoError(t, err)

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := httpClient.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	_, _ = io.Copy(io.Discard, resp.Body)

	return resp.StatusCode, resp.Header
}

func TestMCPRejectsNonUserToken(t *testing.T) {
	r := newRig(t)

	rejected := map[string]string{
		"no token":               "",
		"service role":           r.token(t, r.user.String(), "service_role", "claude"),
		"subject not a uuid":     r.token(t, "svc-account", "authenticated", "claude"),
		"web session, no client": r.token(t, r.user.String(), "authenticated", ""),
	}

	for name, token := range rejected {
		code, header := post(t, r.srv.URL, token)

		assert.Equal(t, http.StatusUnauthorized, code, name)
		assert.Equal(t, `Bearer resource_metadata="`+publicURL+`/.well-known/oauth-protected-resource"`, header.Get("WWW-Authenticate"), name)
	}

	tools, err := r.connect(t, r.userToken(t)).ListTools(t.Context(), nil)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"search_saves", "get_save"}, lo.Map(tools.Tools, func(tool *sdk.Tool, _ int) string { return tool.Name }))
}

func TestProtectedResourceMetadata(t *testing.T) {
	r := newRig(t)
	meta := httptest.NewServer(r.gw.MetadataHandler())
	t.Cleanup(meta.Close)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, meta.URL+"/.well-known/oauth-protected-resource/mcp", http.NoBody)
	require.NoError(t, err)

	resp, err := httpClient.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	var doc struct {
		Resource             string   `json:"resource"`
		AuthorizationServers []string `json:"authorization_servers"`
		BearerMethods        []string `json:"bearer_methods_supported"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&doc))

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, publicURL+"/mcp", doc.Resource)
	assert.Equal(t, []string{authURL + "/auth/v1"}, doc.AuthorizationServers)
	assert.Equal(t, []string{"header"}, doc.BearerMethods)
	assert.Equal(t, "*", resp.Header.Get("Access-Control-Allow-Origin"))
}
