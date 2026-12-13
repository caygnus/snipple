# L6-10: (conditional, only if `s1-results.md` says OAuth no-go): per-user API tokens for MCP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** (conditional, only if `s1-results.md` says OAuth no-go): per-user API tokens for MCP

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-6-find-resurface.md](../../plans/lane-6-find-resurface.md) ("Global Constraints" apply to this ticket).

---

### L6-10 (conditional, only if `s1-results.md` says OAuth no-go): per-user API tokens for MCP
Depends on: L6-01, L6-06 · Blocks: L4B-12 (L6-11 waits for it only on no-go) · Parallel with: L6-09a, L6-09b, L6-09c · Size: 2.5 h (0.5 h for the contract, fixture and `bun run gen`) · Features: F12

On no-go, claude.ai and ChatGPT move to post-v1, and Claude Desktop and Claude Code connect with `Authorization: Bearer sb_…`.

**Files:**
- Create: `server/internal/db/migrations/00601_api_tokens.sql`, `server/internal/service/mcp/{tokens.go,tokens_test.go}`.
- Modify: `server/internal/repository/postgres/mcp/queries.sql`, `server/internal/app/services.go`, `server/internal/service/resurface/migration_test.go` (L6-01's).
- Modify, with the integration owner's review (shared files, `docs/plans/README.md`): `server/internal/api/{ops_find.go,handlers.go,contract_test.go}`, `server/internal/db/isolation_test.go` (A-09); regenerate `api/openapi.yaml` and `packages/api-client/src/schema.d.ts` with `bun run gen`.

**Interfaces:**
- Contract (in `ops_find.go`, A-03's conventions; the routes A-03 pre-named):
  - `listTokens` GET `/v1/tokens` → 200 `ApiToken[]`; `createToken` POST `/v1/tokens` `{name: string (minLength 1, maxLength 100)}` → 201 `CreatedApiToken`; `revokeToken` DELETE `/v1/tokens/{id}` (a `tok_` id) → 204; all `Security: bearer`.
  - `ApiToken {id: string (a `tok_` id, decision 55), name, created_at: date-time, last_used_at?: date-time}`; `CreatedApiToken {id: string (a `tok_` id), name, token}` (snake_case JSON).
  - `api.Handlers` gains `ListTokens`, `CreateToken`, `RevokeToken`; `api.OperationIDs()` gains `listTokens`, `createToken`, `revokeToken`; the contract then has 44 operations.
  - A-09 `isolation_test.go`: the fixture builder gains `"api_tokens"` (`$1` = `types.GenerateUIDWithPrefix(types.PrefixToken)`, `$2` = the user): `insert into app.api_tokens (id, user_id, name, token_hash) values ($1, $2, 'x', sha256(gen_random_uuid()::text::bytea))`.
- Table `app.api_tokens`: `id text primary key` (no default: Go supplies the `tok_` id) (decision 55), `user_id` (→ `app.users` on delete cascade), `name text not null check (length(name) between 1 and 100)`, `token_hash bytea not null unique`, `record_status text not null default 'active' check (record_status in ('active','archived'))` (revoking archives, per decision 37), `created_at timestamptz not null default now()`, `last_used_at timestamptz`, `metadata jsonb not null default '{}'` (decision 44). RLS plus the owner policy `api_tokens_owner`.
- Lookup function:
```sql
create function app.user_for_api_token(p_hash bytea) returns uuid
language sql security definer set search_path = app, pg_temp as $$
  update app.api_tokens set last_used_at = now()
  where token_hash = p_hash and record_status = 'active' returning user_id
$$;  -- + revoke/grant per the rule
```
- Token: `"sb_" + strings.ToLower(rand.Text())`, stored as `sha256` (a 128-bit random token needs no slow hash). It is shown once by `createToken`. (The prefix is an open owner decision; see the lane overview.)
- Handlers via `mcp.NewTokenHandlers(pool *pgxpool.Pool, logger *zap.Logger) api.Handlers`, returned from `provideHandlers` (`internal/app/services.go`):
  - `listTokens` → `{id, name, created_at, last_used_at?}[]`, `created_at desc`.
  - `createToken {name}`: `strings.TrimSpace(name)` empty or over 100 runes → 422; else 201 `{id, name, token}`. No per-user limit and duplicate names allowed in v1.
  - `revokeToken` archives the token → 204, or 404 for an unknown, foreign or already revoked id. `listTokens` shows active tokens only.
- `/mcp` auth: `type apiTokens struct{ pool *pgxpool.Pool }` implements `mcpgw.TokenChecker` and is set as `mcpgw.Config.ExtraTokens`. `Check` returns `ok = false` for a bearer not starting with `sb_`, which falls through to OAuth. Otherwise it hashes the bearer and calls `app.user_for_api_token` inside `db.WithSystem`. A hit → `ok` with `authjwt.Claims{Subject: userID, Role: "authenticated", ClientID: "api-token"}`; a miss (`pgx.ErrNoRows` or a null result) or a DB error → an error, which L6-05's gateway turns into 401 `invalid_token` without falling through to OAuth. Each hit updates `last_used_at` (one small write per MCP request, fine at v1 volume).
  - REST never accepts `sb_` tokens, because `internal/auth` is untouched.
- [ ] **Step 1: proposed tests (written only when asked, each justified in the PR):**
  - `TestAPITokenSearches`: create → the go-sdk client with that token calls `search_saves` successfully, and `last_used_at` is set.
  - `TestRevokedTokenRejected` → 401.
  - `TestAPITokenNotAcceptedOnREST`: `GET /v1/items` with an `sb_` token through the real api graph → 401.
  - `TestTokenIsolation`: B revoking A's token → 404.
  - `TestArchivedTokenRejected`: revoke → the row is archived, not deleted, and the token → 401.
  - `TestTokenStoredHashed`: as owner, no row contains the plaintext.
  - `TestCreateTokenValidation`: name `"   "` → 422; a 101-rune name → 422.
  - `TestAPITokensTable` (in `resurface/migration_test.go`): after `db.Migrate`, `app.api_tokens` exists with RLS on.
- [ ] **Step 2:** FAIL. **Step 3:** Implement the contract change first (`bun run gen`, 44 operations), then the migration and handlers. **Step 4:** PASS, and A-09's `go test ./internal/db/ -run 'RLS|SecurityDefiner|CrossUser'` passes with the new `api_tokens` fixture. Phase A's `TestMigrateIdempotent` checks only the names in `db.PhaseATables`, so it needs no change. Open the PR as a draft and ask the integration owner to review the contract and A-09 files.

**Done when:** `cd server && go test ./internal/service/mcp/ ./internal/service/resurface/ -run 'Token' -count=1 && go test ./internal/api/ -count=1 && go test ./internal/db/ -run 'RLS|SecurityDefiner|CrossUser' -count=1` → `ok` for each package.
