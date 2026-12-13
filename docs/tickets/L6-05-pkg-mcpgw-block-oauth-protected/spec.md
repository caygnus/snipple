---
id: L6-05
title: "`pkg/mcpgw` block (OAuth-protected MCP server)"
lane: lane-6-find-resurface
size_h: 2.0
waits_for: [A-GATE]
blocks: [L6-06]
features: [F12]
---

# L6-05: `pkg/mcpgw` block (OAuth-protected MCP server)

## Why

Claude and ChatGPT reach a user's saves through MCP, and only with an OAuth token that user approved. This ticket builds the generic gateway (decision 33): it checks the bearer token, then serves a fresh MCP server bound to that caller. It knows nothing about Snipple, so it can later stand alone as an open-source tool.

## What it must do

- Imports only the stdlib, go-sdk and `pkg/authjwt`. No `internal/*`, no Snipple types, no logging (depguard).
- `Handler` steps, in order:
  1. Missing `Authorization: Bearer` → 401.
  2. If `ExtraTokens` is set: `ok` → use those claims (no `ClientID`, `Audience` or `Accept` check: the checker vouches for them); an error → 401 `invalid_token`, never falls through; `ok = false` with no error → step 3.
  3. Otherwise `v.Verify`. 401 when it fails, when `ClientID == ""`, when `Audience` is set and missing, or when `Accept` errors.
  4. Build a new `sdk.Server` and call `tools.Register(server, claims)`.
  5. Serve it statelessly: `StreamableHTTPOptions{Stateless: true, JSONResponse: true}`. GET answers 405.
- Every 401 has `WWW-Authenticate: Bearer resource_metadata="<origin of ResourceURL>/.well-known/oauth-protected-resource"` and body `{"error":"invalid_token"}`, never the reason.
- Metadata (RFC 9728): `{resource, authorization_servers, bearer_methods_supported: ["header"], resource_name}` with `Content-Type: application/json`, `Access-Control-Allow-Origin: *`, `Cache-Control: public, max-age=3600`.
- README: what it does, `Config`, the `Tools` contract, a 20-line `echo` example, security notes (stateless sessions, `client_id` required).
- Tests (no database): `TestGatewayCallsToolAsCaller`, `TestGatewayRejects`, `TestGatewayNoSessionCarryOver`, `TestGatewayExtraTokens`, `TestMetadata`.
- `New` needs `Config`, `Tools` and `*authjwt.Verifier` in the graph; the caller supplies them (L6-06 provides `Config`, `Tools` and the `authjwt.Config` that `authjwt.Module()` turns into the verifier).

## Gives

- `mcpgw.Config{ResourceURL, AuthorizationServers, ResourceName, ServerName, ServerVersion, Audience, Accept, ExtraTokens}`; `type TokenChecker interface { Check(ctx context.Context, bearer string) (c authjwt.Claims, ok bool, err error) }`
- `type Tools interface { Register(s *mcp.Server, caller authjwt.Claims) }`
- `func New(cfg Config, v *authjwt.Verifier, tools Tools) *Gateway`, `(*Gateway).Handler()`, `(*Gateway).MetadataHandler()`
- `func Module() fx.Option { return fx.Module("mcpgw", fx.Provide(New)) }` and `server/pkg/mcpgw/README.md`

## Uses

- `pkg/authjwt` (`Verifier.Verify` → `Claims` with `ClientID`, `Role`, `Subject`, `Audience`) from A-06.
- The `mcpgw` skeleton module listed in api mode from A-07; the depguard rule from A-01.
- `github.com/modelcontextprotocol/go-sdk` v1.9.1.
- The client-id claim name from S1 (A-12, `docs/research/s1-results.md`); tests sign tokens with `client_id` until then.

## Out of scope

- Snipple's tools, config and route mounting: L6-06.
- API tokens (`sb_…`) as an `ExtraTokens` checker: L6-10, only on S1 no-go.
- The OAuth consent page: L4B-11.

## Done when

`cd server && go test ./pkg/mcpgw/ -count=1 && golangci-lint run ./pkg/mcpgw/...` → `ok` and no issues.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Blocks and layers", "API server (`server/`, mode `api`)" (MCP endpoint), "Tenant isolation (applies to every component)" (token kinds), "Auth"; decisions 13, 33.
- [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md): "Block and package ownership", "A-06: Auth".
