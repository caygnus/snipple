# A-06: Auth Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Auth

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-06: Auth

Depends on: A-03, A-05 · Blocks: A-07b, A-14 · Parallel with: A-07a, A-09 · Size: 45 min

**Files:** Create `server/pkg/authjwt/{authjwt.go,module.go,README.md,authjwt_test.go}` (the generic block) and `server/internal/auth/{auth.go,huma.go,auth_test.go}` (Snipple's use of it).

**Interfaces (block, `pkg/authjwt`, knows nothing about Snipple):**
- `authjwt.Config{Issuer, JWKSURL string; Audiences []string; Refresh time.Duration}`; `authjwt.New(ctx context.Context, cfg authjwt.Config) (*authjwt.Verifier, error)` (jwx `jwk.Cache`).
- `(*Verifier).Verify(ctx context.Context, token string) (authjwt.Claims, error)` with `Claims{Subject, Issuer string; Audience []string; ClientID, Role, Email string; Expiry time.Time; Raw map[string]any}`; checks signature, `exp`, `iss`, audience. Tests sign tokens with a key generated in the test and serve a JWKS from `httptest` (no Supabase needed).
- `authjwt.Module` (fx) provides `*Verifier` from an `authjwt.Config` supplied by the caller (in Snipple, `app.CoreModule` provides it from `auth.JWTConfig`, A-07b; Lane 6's `mcpgw` takes this `*Verifier`).

**Interfaces (domain, `internal/auth`):**
- `auth.JWTConfig(cfg *config.Configuration) authjwt.Config`: Issuer `<SUPABASE_URL>/auth/v1`, JWKSURL `<SUPABASE_URL>/auth/v1/.well-known/jwks.json`, Audiences `["authenticated"]`, Refresh 15 min.
- `auth.NewVerifier(lc fx.Lifecycle, cfg *config.Configuration, pool *pgxpool.Pool, logger *zap.Logger) (*auth.Verifier, error)`: wraps `authjwt.New(ctx, auth.JWTConfig(cfg))`.
- `type auth.Kind int`: `auth.KindApp` (app, extension, web sessions), `auth.KindMCP` (OAuth access tokens).
- `(*Verifier).Verify(ctx context.Context, bearer string, kind Kind) (uuid.UUID, error)`: `authjwt.Verify`, then `role == authenticated` and `sub` is a UUID. `KindApp` rejects tokens carrying a client-id claim; `KindMCP` requires it (constant `auth.ClientIDClaim = "client_id"`, confirmed or corrected by S1). On success calls `EnsureUser` once per user per process (`sync.Map`): `insert into app.users (id, email) values ($1, $2) on conflict (id) do nothing` inside `WithUser`.
- `auth.HumaMiddleware(api huma.API, v *Verifier) func(huma.Context, func(huma.Context))`: applies to operations whose `Security` names `bearer`; on success sets the user id on the context (`huma.WithValue`) and, when `reqctx.From(ctx.Context())` is non-nil, sets its `UserID` to the id's string (A-02's `RequestLog` logs it); on failure `huma.WriteErr(api, ctx, 401, …)` with code `unauthorized`.
- `(*Verifier).HTTPMiddleware(kind Kind, next http.Handler) http.Handler` for raw routes; a 401 has `Content-Type: application/json` and body `{"status":401,"code":"unauthorized","message":"unauthorized"}` (the `ierr.APIError` shape); for `KindMCP` it also carries `WWW-Authenticate: Bearer resource_metadata="<PUBLIC_URL>/.well-known/oauth-protected-resource"`. On success it sets the same context values and `reqctx` user id as the Huma middleware.
- Deleted accounts: a token stays valid until it expires, but its user is gone. `EnsureUser` maps a foreign-key violation (no `auth.users` row) to 401 `account_deleted`, and `(*auth.Verifier).Forget(userID uuid.UUID)` drops the user from the per-process cache (Lane 7's `deleteMe` (L7-10) calls it; there is one API instance, so that cache is the only one).
- `auth.UserID(ctx context.Context) uuid.UUID` (panics if absent: only behind the middleware), `auth.ClientID(ctx) string`, `auth.WithUserID(ctx, id) context.Context` (tests, workers).

Test setup: `pkg/authjwt` tests use an `httptest` JWKS and a key made in the test (no Supabase). `internal/auth` tests use `testdb` (skip when local Supabase is down, fail when `CI=true`) and a `Verifier` from `auth.NewVerifier` with `SUPABASE_URL = Env.SupabaseURL`, so it reads the local JWKS at `http://127.0.0.1:54321/auth/v1/.well-known/jwks.json`. Tokens the tests sign themselves (expired, `client_id`, wrong issuer) use the private key in `supabase/signing_keys.json` with its `kid`, which is the key that JWKS publishes, so only the claim under test differs from a real session token.

- [ ] **Step 1: Failing tests** (local Supabase, `testdb.NewUser`): `TestValidSessionToken` (Huma op behind `bearer` sees `UserID == user.ID`; `app.users` row exists); `TestExpiredToken` (signed with the private key in `supabase/signing_keys.json`, `exp` in the past → 401); `TestWrongIssuer` → 401; `TestAnonKeyRejected` (anon key, role `anon` → 401); `TestAppRejectsClientIDToken` (locally signed token with `client_id` → 401 on an app operation); `TestMCPRequiresClientID` (session token on `HTTPMiddleware(KindMCP)` → 401 with the `WWW-Authenticate` header and body `code = "unauthorized"`); `TestMiddlewareFillsRequestLogUser` (request through `reqctx.With` then the Huma middleware with a valid token → the holder's `UserID == user.ID.String()`); `TestNoAuthOperationOpen` (`GET /v1/config` without a token reaches the handler); `TestDeletedUserGets401` (delete the auth user via the admin API, call `verifier.Forget`, the old token → 401 `account_deleted`).
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `go test ./pkg/authjwt/ ./internal/auth/` passes.
