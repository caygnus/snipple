---
id: L5-03a
title: "Server connection"
lane: lane-5-extension
size_h: 1.0
waits_for: [L5-01]
blocks: [L5-03b, L5-05b, L5-06, L5-10]
features: [F04]
split_from: L5-03
---

# L5-03a: Server connection

## Why

The extension must know which Snipple server to save to: the hosted one by default, or a self-hosted one. This part stores the server and its config; it holds no credentials, so the popup may import it.

## What it must do

- `normalizeServerUrl` keeps the origin only: `'snipple.example.com/'` → `'https://snipple.example.com'`; plain `http` only for `localhost` and `127.0.0.1`, else `insecure`; other schemes are `invalid`.
- `connectServer` calls `GET /v1/config` and stores `{baseUrl, config}` under `local:server`. HTML or JSON without `supabase_url` → `not_snipple`; a failed fetch → `unreachable`.
- `getServer` returns the stored settings, or `null` when nothing is stored.
- `ensureServer` is the one owner of the first-run connect: it returns the stored server, else connects `DEFAULT_SERVER_URL` (`WXT_DEFAULT_SERVER_URL`, falling back to `http://localhost:8080`). L5-03b's handlers and L5-05b's saves call it; the popup triggers it with `send({ type: 'connect-server' })` (no `url`) and waits for the reply.
- `popupApi(s)`: an API client whose token comes from `send({ type: 'get-token' })`, in its own file `popup-api.ts` so the popup never pulls in `auth.ts` or Supabase.
- No file in this ticket imports `@supabase/supabase-js` or `lib/auth`. Switching to a different server (which signs out first) is L5-03b's `switchServer`.

## Gives

- `server.ts`: `ServerSettings`, `DEFAULT_SERVER_URL`, `normalizeServerUrl`, `connectServer`, `getServer`, `ensureServer`, `ServerError` (`invalid` | `insecure` | `unreachable` | `not_snipple`).
- `popup-api.ts`: `popupApi(s)`.

## Uses

- `createApiClient(baseUrl, getAccessToken)` and `components['schemas']['ServerConfig']` from `@snipple/api-client` (A-03).
- `GET /v1/config` (P6) from Lane 7 (L7-10); tests stub `fetch`.
- `Msg`, `send` and the WXT project from L5-01.

## Out of scope

- Sign-in, sessions, `backgroundApi` and the background message handlers (L5-03b).
- The popup's server form (L5-06).

## Done when

`bun run --cwd apps/extension test -- server` passes.

## Read first

- Lane overview: [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md` "Tools and packages (final, 2026-12-13)" > "Browser extension (`apps/extension`)".
- `docs/plans/README.md` D27, P6, P9.
