---
id: L4B-03
title: "Runtime: config, Supabase and API clients"
lane: lane-4b-web
size_h: 1.5
waits_for: [L4B-02]
blocks: [L4B-04, L4B-05a, L4B-07, L4B-13, L4B-15]
features: []
---

# L4B-03: Runtime: config, Supabase and API clients

## Why

Every screen needs the server's config, a signed-in Supabase client and a typed API client. This ticket builds them once, from the server the page was loaded from, so a self-hosted copy works with no build-time settings. It also adds the small safety helpers every screen uses for links and errors.

## What it must do

- `getRuntime()` fetches `GET /v1/config` once (memoised), with `serverUrl = location.origin`, then builds the PKCE Supabase client from it. Config is fetched with a throwaway `createApiClient(location.origin, async () => null)` (no Supabase client exists yet). A rejected promise clears the memo, so the next call (Try again, or the next navigation) retries.
- `loadRuntime()` is what route `load` functions call: `getRuntime()`, and on failure it throws SvelteKit's `error(503, errorMessage(e))`, so the root `+error.svelte` (L4B-04) shows the message and "Try again".
- The API client gets its token from `supabase.auth.getSession()` (which refreshes an expired token).
- `unwrap` takes the request promise (`unwrap(api.GET(...))`), because openapi-fetch throws a `TypeError` on a network failure before any response exists. It resolves to `data`, throws `ApiError(status, code, message)` from the server's error body, and turns a thrown fetch into `ApiError(0, "network", "Network request failed")`.
- `errorMessage` copy, exactly:
  - status 0: "Can't reach the server. Check your connection."
  - 429: "Too many requests. Wait a minute and try again."
  - 501: "This isn't ready on this server yet."
  - other 5xx: "Something went wrong on the server. Try again."
  - other 4xx: the body's `message`, shown as text;
  - anything that is not an `ApiError`: "Something went wrong. Try again."
- `safeHref` keeps only `http` and `https` URLs; `javascript:`, `data:`, `vbscript:`, `//host`, empty and null give `undefined`.
- `platformInfo` resolves `icon_url` against the server URL and drops it if `safeHref` refuses it; an unknown slug shows the slug as its name with no icon.
- `authorLabel` gives "Name (@handle)", "Name", "@handle", or `undefined`.
- Dev only: when `SNIPPLE_DEV_CONFIG=1`, `vite.config.ts` answers `GET /v1/config` itself with every `ServerConfig` field the web app reads, including `web_app_url`, `upgrade_enabled` and `play_url` (values in the plan; marked as a shortcut, deleted in L4B-13). Supabase values come from `eval "$(supabase status -o env)"`, which exports `API_URL` and `ANON_KEY`; `telegram_bot_username` comes from the optional `SNIPPLE_DEV_TELEGRAM_BOT` and is omitted when unset (so the Telegram card stays hidden in dev unless you set it).

## Gives

- `runtime.ts`: `ServerConfig`, `ApiClient`, `Runtime`, `getRuntime()`, `loadRuntime()`, `resetRuntime()` (tests only).
- `api-error.ts`: `ApiError`, `unwrap`, `errorMessage`.
- `safe-href.ts`: `safeHref`.
- `platforms.ts`: `PLATFORM_SLUG`, `platformsQuery`, `platformInfo`, `authorLabel`.

## Uses

- `createApiClient`, `components["schemas"]` (`ServerConfig`, `PlatformInfo`, `Author`) from A-03.
- `getConfig` from L7-10 (was L1-11) and `listPlatforms` from L2-10 (501 stubs until they land).
- The app skeleton and `vite.config.ts` from L4B-02.

## Out of scope

- Sign-in, session guard and sign-out: L4B-04. Starting PostHog from the config: L4B-14.
- Removing the dev config middleware: L4B-13.

## Done when

`bun run --cwd apps/web test -- runtime api-error platforms safe-href` passes.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "API server (`server/`, mode `api`)" (`GET /v1/config`, error bodies), "Auth", "Platform-neutral data layer"; decisions 34, 38.
- [docs/plans/README.md](../../plans/README.md): P6, D21.
