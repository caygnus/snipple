---
id: A-06
title: "Auth"
lane: phase-a-foundation
size_h: 0.75
waits_for: [A-03, A-05]
blocks: [A-07b, A-14]
features: []
---

# A-06: Auth

## Why

Every request must prove who the user is. App session tokens work only on the REST API and MCP OAuth tokens only on `/mcp`, so a token given to an AI client can't drive the app API, and the reverse.

## What it must do

- `pkg/authjwt` is a generic block that knows nothing about Snipple. It checks signature, `exp`, `iss` and audience against a JWKS (jwx `jwk.Cache`).
- Block tests sign with a key made in the test and serve the JWKS from `httptest`, with no Supabase.
- `internal/auth` uses the block with issuer `<SUPABASE_URL>/auth/v1`, JWKS `<SUPABASE_URL>/auth/v1/.well-known/jwks.json`, audience `authenticated` and a 15 min refresh.
- A token must have `role == authenticated` and a UUID `sub`.
- `KindApp` rejects tokens with a `client_id` claim. `KindMCP` requires one.
- On first success per user per process, insert `app.users (id, email)` with `on conflict do nothing`, inside `WithUser`.
- Operations whose `Security` names `bearer` go through the Huma middleware. Failure is `401` with code `unauthorized`. On success it also writes the user id into A-02's `reqctx.Info`, so the request log line carries `user_id`.
- Raw routes answer `401` with the same JSON body as Huma routes: `{"status":401,"code":"unauthorized","message":"unauthorized"}`.
- A `401` on an MCP raw route carries `WWW-Authenticate: Bearer resource_metadata="<PUBLIC_URL>/.well-known/oauth-protected-resource"`.
- A deleted user's still-valid token gets `401` `account_deleted`. `verifier.Forget` drops the user from the per-process cache.
- No-auth operations (for example `GET /v1/config`) are reached without a token.

## Gives

- `authjwt.Config`, `authjwt.New(ctx, cfg) (*authjwt.Verifier, error)`, `(*Verifier).Verify(ctx, token) (authjwt.Claims, error)`, `authjwt.Claims`, `authjwt.Module`.
- `auth.NewVerifier(lc fx.Lifecycle, cfg *config.Configuration, pool *pgxpool.Pool, logger *zap.Logger) (*auth.Verifier, error)`.
- `auth.JWTConfig(cfg *config.Configuration) authjwt.Config` (A-07b's `app.CoreModule` provides it, so `authjwt.Module` resolves in api mode).
- `auth.Kind` (`auth.KindApp`, `auth.KindMCP`), `auth.ClientIDClaim = "client_id"`.
- `(*auth.Verifier).Verify(ctx, bearer string, kind Kind) (uuid.UUID, error)`.
- `auth.HumaMiddleware(api huma.API, v *Verifier) func(huma.Context, func(huma.Context))`, `(*Verifier).HTTPMiddleware(kind Kind, next http.Handler) http.Handler`.
- `(*auth.Verifier).Forget(userID uuid.UUID)`, `auth.UserID(ctx)`, `auth.ClientID(ctx)`, `auth.WithUserID(ctx, id)`.

## Uses

- `api.NewAPI` and the `bearer` security scheme from A-03.
- `db.WithUser` and `testdb.NewUser` from A-05.
- `SUPABASE_URL` and `PUBLIC_URL` config from A-02.
- The local ES256 key in `supabase/signing_keys.json` from A-01.
- The client-id claim name, confirmed or corrected by A-12b; A-14 edits `auth.ClientIDClaim` if S1 names another claim.
- `reqctx` from A-02.

## Out of scope

- Wiring the middleware into the api mode: A-07.
- The `/mcp` endpoint and protected-resource metadata: L6-05, L6-06.
- `deleteMe`, which calls `verifier.Forget`: L7-10.

## Done when

`supabase start` is running and `go test ./pkg/authjwt/ ./internal/auth/` passes (the `internal/auth` tests skip without local Supabase, so a run that prints `SKIP` doesn't count; CI runs them with `CI=true`, where they fail instead).

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) (Review Focus 3)
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "Auth", "Blocks and layers", "API server (`server/`, mode `api`)" (MCP endpoint), "Account deletion"; decisions 3, 13, 30, 33.
