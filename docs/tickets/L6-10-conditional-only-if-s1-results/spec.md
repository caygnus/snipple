---
id: L6-10
title: "(conditional, only if `s1-results.md` says OAuth no-go): per-user API tokens for MCP"
lane: lane-6-find-resurface
size_h: 2.5
waits_for: [L6-01, L6-06]
blocks: [L4B-12]
features: [F12]
---

# L6-10: (conditional, only if `s1-results.md` says OAuth no-go): per-user API tokens for MCP

## Why

Run this ticket only if spike S1 finds that Supabase's OAuth server can't serve MCP clients. Then claude.ai and ChatGPT move to after v1, and Claude Desktop and Claude Code connect with a personal API token (`Authorization: Bearer sb_…`) instead. This ticket adds those tokens and lets `/mcp` accept them.

## What it must do

- Migration `00601_api_tokens.sql`: table `app.api_tokens` (`id` default `app.uuid_v7()`, `user_id` cascade, `name` 1..100, `token_hash bytea unique`, `record_status`, `created_at`, `last_used_at`, `metadata jsonb not null default '{}'`), RLS and owner policy `api_tokens_owner`.
- Function `app.user_for_api_token(p_hash bytea) returns uuid`: sets `last_used_at` on the active row and returns its `user_id`; security definer with the usual revoke and grant.
- Token: `"sb_" + strings.ToLower(rand.Text())`, stored only as `sha256`, shown once by `createToken`.
- Contract (this ticket owns it, reviewed by the integration owner before merge, under the shared-files rule in `docs/plans/README.md`): add `listTokens` GET `/v1/tokens`, `createToken` POST `/v1/tokens`, `revokeToken` DELETE `/v1/tokens/{id}` (the routes A-03 pre-named) with schemas `ApiToken {id, name, created_at, last_used_at?}` and `CreatedApiToken {id, name, token}`, the three `contract.Handlers` fields and the three ids in `contract.OperationIDs()`; A-03's `TestEveryOperationRegistered` then expects 44 operations. Run `bun run gen`. Add the `api_tokens` fixture line to A-09's `CrossUser` test.
- `listTokens` → active tokens `{id, name, created_at, last_used_at?}[]`, newest first.
- `createToken {name}`: `name` trimmed, 1..100 runes, else 422 → 201 `{id, name, token}`. No per-user token limit and no name uniqueness in v1.
- `revokeToken` archives → 204; unknown, foreign or already revoked → 404.
- `/mcp`: `apiTokens` implements `mcpgw.TokenChecker` and is set as `Config.ExtraTokens`.
  - A bearer not starting with `sb_` → `ok = false`, falls through to OAuth.
  - Otherwise hash it and call `app.user_for_api_token` inside `db.WithSystem`. Hit → claims `{Subject: userID, Role: "authenticated", ClientID: "api-token"}`; miss or DB error → error, which L6-05's gateway turns into 401 `invalid_token` without falling through.
  - Each hit writes `last_used_at` (one small update per MCP request; fine at v1 volume).
- REST never accepts `sb_` tokens (`internal/auth` is untouched).
- Tests: `TestAPITokenSearches`, `TestRevokedTokenRejected`, `TestAPITokenNotAcceptedOnREST`, `TestTokenIsolation`, `TestArchivedTokenRejected`, `TestTokenStoredHashed`, `TestCreateTokenValidation`, and `TestAPITokensTable` in `migration_test.go`. A-09's `RLS|SecurityDefiner|CrossUser` tests and A-03's `TestEveryOperationRegistered` pass.

## Gives

- Table `app.api_tokens` and function `app.user_for_api_token(p_hash bytea) returns uuid`.
- The three token operations, `ApiToken` and `CreatedApiToken` in `internal/api`, `api/openapi.yaml` and `@snipple/api-client` (L4B-12 codes against them).
- `mcp.NewTokenHandlers(pool *pgxpool.Pool, logger *zap.Logger) contract.Handlers` (sets `ListTokens`, `CreateToken`, `RevokeToken`).
- `apiTokens` (`mcpgw.TokenChecker`) wired into `mcpgw.Config.ExtraTokens`.

## Uses

- `mcpgw.TokenChecker` and `Config.ExtraTokens` from L6-05; `internal/service/mcp` module and config from L6-06.
- `migration_test.go` from L6-01.
- `internal/api` (A-03: `OperationIDs()`, `TestEveryOperationRegistered`, `ops_find.go`, `handlers.go`) and A-09's `isolation_test.go` fixture builder, edited here with the integration owner's review.
- The go/no-go answer in `docs/research/s1-results.md` (A-12).

## Out of scope

- The tokens page on the web: L4B-12.
- Everything on S1 go: the OAuth path stays as L6-05 and L6-06 built it.

## Done when

`cd server && go test ./internal/service/mcp/ ./internal/service/resurface/ -run 'Token' -count=1 && go test ./internal/api/ -run TestEveryOperationRegistered -count=1 && go test ./internal/db/ -run 'RLS|SecurityDefiner|CrossUser' -count=1` → `ok` for each package.

## Read first

- Lane overview: [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Contract changes requested" 1)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Tenant isolation (applies to every component)" (token kinds, cross-user reads), "Auth", "Spikes (compressed into the first hours of the build; see roadmap)"; decisions 13, 37, 44.
- [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md): "A-12: S1 spike: AI Gateway and Supabase OAuth".
- [docs/plans/README.md](../../plans/README.md): D11.
