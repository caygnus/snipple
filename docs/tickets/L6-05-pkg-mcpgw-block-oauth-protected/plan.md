# L6-05: `pkg/mcpgw` block (OAuth-protected MCP server) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `pkg/mcpgw` block (OAuth-protected MCP server)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Global Constraints" apply to this ticket).

---

### L6-05: `pkg/mcpgw` block (OAuth-protected MCP server)
Depends on: A-GATE · Blocks: L6-06 · Parallel with: L6-01 … L6-04, L6-07 · Size: 2 h · Features: F12

This is a generic block (decision 33). It imports only the stdlib, go-sdk and `pkg/authjwt`, the one pkg→pkg import depguard allows. It never imports `internal/*` or Snipple types, and it doesn't log: it returns errors and HTTP statuses, and the caller logs.

**Files:** create `server/pkg/mcpgw/{mcpgw.go,metadata.go,mcpgw_test.go,README.md}`; fill in the Phase A skeleton `server/pkg/mcpgw/module.go`.

**Interfaces:**
```go
type Config struct {
    ResourceURL          string   // e.g. https://host/mcp; the protected resource
    AuthorizationServers []string // issuer URLs, e.g. <SUPABASE_URL>/auth/v1
    ResourceName         string
    ServerName, ServerVersion string
    Audience string                       // optional: when set, Claims.Audience must contain it
    Accept   func(authjwt.Claims) error   // optional extra check run after Verify (nil = accept)
    ExtraTokens TokenChecker              // optional; tried first (L6-10 API tokens), nil = OAuth only
}
type TokenChecker interface { Check(ctx context.Context, bearer string) (c authjwt.Claims, ok bool, err error) }
// Tools adds this caller's tools to a fresh per-request server.
type Tools interface { Register(s *mcp.Server, caller authjwt.Claims) }
func New(cfg Config, v *authjwt.Verifier, tools Tools) *Gateway
func (g *Gateway) Handler() http.Handler          // mount at the resource path (all methods)
func (g *Gateway) MetadataHandler() http.Handler  // mount at /.well-known/oauth-protected-resource and …/<resource path>
func Module() fx.Option { return fx.Module("mcpgw", fx.Provide(New)) } // the caller supplies Config, Tools and authjwt.Config (for authjwt.Module()'s *Verifier); L6-06 does
```
- **`Handler` steps, in order:**
  1. Read `Authorization: Bearer <t>`. If it is missing → 401.
  2. If `ExtraTokens` is set, call `Check(ctx, t)`: `ok` → skip to step 4 with those claims (the `ClientID`, `Audience` and `Accept` checks of step 3 are skipped: the checker vouches for its own tokens); `err != nil` → 401 `invalid_token` and stop (never falls through to OAuth); `ok = false, err = nil` → step 3.
  3. Otherwise run `v.Verify(ctx, t)`. Reject (401) when it fails, when `ClientID == ""` (only OAuth-client tokens: app session tokens never reach tools), when `Audience` is set and missing from `Claims.Audience`, or when `Accept` returns an error.
  4. Build `sdk.NewServer(&sdk.Implementation{Name, Version}, nil)` and call `tools.Register(server, claims)`.
  5. Serve it with `sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return server }, &sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true})`, where `sdk` is `github.com/modelcontextprotocol/go-sdk/mcp`.
- **Why stateless:** each request gets a server bound to the identity its own token proved, so a session id can never carry one caller into another caller's request. The SDK answers GET with 405 in this mode, which the MCP spec allows.
- **Every 401** carries `WWW-Authenticate: Bearer resource_metadata="<origin of ResourceURL>/.well-known/oauth-protected-resource"`, and the body is `{"error":"invalid_token"}`. The body never includes the reason.
- **Metadata (RFC 9728):** `{"resource", "authorization_servers", "bearer_methods_supported": ["header"], "resource_name"}`, sent with `Content-Type: application/json`, `Access-Control-Allow-Origin: *` and `Cache-Control: public, max-age=3600`.
- **README:** what the block does, `Config`, the `Tools` contract, a 20-line example mounting one `echo` tool, and the security notes (stateless sessions, `client_id` required).
- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) in `mcpgw_test.go`. Tests sign with an ES256 key generated in the test, serve a JWKS from `httptest`, and use a go-sdk client with `&sdk.StreamableClientTransport{Endpoint: srv.URL + "/mcp", HTTPClient: <adds bearer>}`. No Snipple database.
  - `TestGatewayCallsToolAsCaller`: an `echo` tool registered by a test `Tools` that captures `caller.Subject` → a token with `sub = "u1"` and `client_id = "c1"` → the tool result is `"u1"`.
  - `TestGatewayRejects`: each of these → 401 with a `WWW-Authenticate` header containing `resource_metadata=`: no header; a token without `client_id`; an expired token; a wrong issuer; a token signed by another key; `Audience: "mcp"` set and the token lacks it; `Accept` returning an error.
  - `TestGatewayNoSessionCarryOver`: two requests with different subjects in sequence → each tool call sees its own subject.
  - `TestGatewayExtraTokens`: a `TokenChecker` that accepts `"k1"` → 200 and the tool sees its subject. With `"k2"` (`ok = false`, nil error), the request falls through to JWT verification → 401. A checker that returns an error for every bearer, sent a valid OAuth token (`sub = "u1"`, `client_id = "c1"`) that would pass step 3 → 401 with `{"error":"invalid_token"}` and the tool is not called (proves an error never falls through).
  - `TestMetadata`: both mounts → 200 with `authorization_servers` equal to `Config.AuthorizationServers`, and `resource == ResourceURL`.
- [ ] **Step 2:** `cd server && go test ./pkg/mcpgw/ -count=1` → FAIL. **Step 3:** Implement. **Step 4:** PASS; `golangci-lint run ./pkg/mcpgw/...` reports no depguard violation.

**Done when:** `cd server && go test ./pkg/mcpgw/ -count=1 && golangci-lint run ./pkg/mcpgw/...` → `ok` and no issues.
