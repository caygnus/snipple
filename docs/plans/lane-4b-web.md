# Lane 4b: Web App Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The desktop home in `apps/web` (sign-in, import upload with progress, search and browse, settings, export, account deletion, billing, the MCP consent page, `/privacy`, `/delete-account`) plus the shared Svelte components in `packages/ui`, as a static bundle embedded in and served by the Go `api` (decision 39).

**Architecture:** A SvelteKit SPA (`adapter-static`, `ssr = false`, `(public)` pages prerendered) laid out like kip's `apps/web`: `src/routes` holds URLs only, `src/modules/<name>` holds each screen, `src/lib` holds what every module uses. At start the app reads the server's `GET /v1/config` (P6), builds a PKCE `@supabase/supabase-js` client from it, and calls every operation through `@snipple/api-client` with TanStack Query; the bearer token comes from the Supabase session. `packages/ui` follows kip's `packages/ui` (CVA variants and tokens) and adds the Svelte components (Button, Input, Card, Alert, Spinner) that Lane 5's popup also uses.

**Tech Stack:** `svelte` 5.60.2, `@sveltejs/kit` 3.5.2, `@sveltejs/adapter-static` 4.0.1, `@sveltejs/vite-plugin-svelte` 7.3.3, `vite` 8.4.2, `tailwindcss` + `@tailwindcss/vite` 4.3.5, `bits-ui` 2.24.1 + `class-variance-authority` (kip's pin), `@lucide/svelte` 1.91.0, `@tanstack/svelte-query` 6.4.10, `@snipple/api-client` (`openapi-typescript` 7.13.0 + `openapi-fetch` 0.17.0, generated from `api/openapi.yaml`), `@supabase/supabase-js` 2.120.0, `posthog-js` 1.458.9 (decision 35), `svelte-check` 4.8.0, `vitest` 5.1.2, TypeScript 6.0.3; bun workspaces + Turborepo, oxlint/oxfmt.

**Spec:** `docs/architecture.md` ("Web app", "Product analytics, errors and flags (PostHog)", "Import", "Account deletion", "Auth", "MCP endpoint" in "API server", "Tools and packages > Web app", decisions 3, 12, 13, 21, 39, 51); `docs/roadmap.md` Phase B row "4b Web app"; `api/openapi.yaml` (schemas, operations) and `packages/api-client` (`createApiClient`); `docs/plans/README.md` D2, P6. Reference code: `/Users/omkar/src-code/kip/apps/web`, `/Users/omkar/src-code/kip/packages/ui`.

## Global Constraints

- Colours by token name only, Marker by default (`docs/brand/colour.md`, architecture decision 53). A destructive action always carries a word and a confirm step, never colour alone.
- Packages only from architecture "Tools and packages > Web app" at the versions above. Not kip's `date-fns`, `idb-keyval`, query persister, `better-auth` or oRPC: dates use `Intl.DateTimeFormat`, the query cache is not persisted.
- `src/routes/+layout.ts`: `export const ssr = false;`. `src/routes/(public)/+layout.ts`: `export const prerender = true; export const ssr = true;` (kip).
- `adapter({ fallback: "index.html" })`; `/` is not prerendered, so the fallback name is free. Exactly one route owns `/` (`src/routes/+page.ts` and `+page.svelte`): it shows the landing page signed out and Find (the search page) signed in, with no redirect.
- Server URL is one build-time API URL (decision 60: the web app on `app.` calls the `api` on `api.`; `loadRuntime()` reads `PUBLIC_API_URL` and falls back to `location.origin`), so there is no server URL field (README D21). Everything else (Supabase URL, anon key, `billing_enabled`, `upgrade_enabled`, `telegram_bot_username`, `mcp_url`, `play_url`) comes from `getConfig` (P6). No other build-time env var holds a server URL or key.
- Supabase client: `createClient(config.supabase_url, config.supabase_anon_key, { auth: { flowType: "pkce", persistSession: true, autoRefreshToken: true, detectSessionInUrl: false } })`; the callback page exchanges the code itself.
- Every API call goes through `createApiClient(serverUrl, getAccessToken)` from `@snipple/api-client`, except the import upload (XHR, for upload progress) and the export download (blob); both still use the generated schema types.
- Poll `getImport` every 2000 ms while `status` is `uploaded`, `parsing` or `running`; stop on `done` or `failed`.
- `createImport`: `file` ≤ 100 MB (104857600 bytes), accept `.zip,.json,.ndjson,.csv` (an official export, or a `snipple.post.v1` JSON array / NDJSON file); `platform` optional (a slug; detected when absent).
- Platforms are free-text slugs (`^[a-z0-9][a-z0-9-]{0,39}$`, decision 34), never an enum in the client. Names and icons come from `listPlatforms` (`GET /v1/platforms`, no auth → `PlatformInfo{slug, name, icon_url}`; icons at `/platform-icons/{slug}.svg`); an unknown slug shows the slug as its name and a generic icon (`@lucide/svelte` `Link`).
- `ItemCard.author` is `Author{id?, name?, handle?, url?, avatar_url?}`; the `author` filter matches name or handle on the server. `author.avatar_url` and `LinkCard.image_url` are never loaded: they are third-party CDN URLs that expire and would leak the user's IP.
- `updateItem` note ≤ 5000 characters; `search` `q` 1..500 characters, `limit` 30; `listItems` `limit` 30 with `next_cursor`.
- `deleteMe` body is exactly `{ "confirm": "DELETE" }`.
- Billing UI renders only when `config.billing_enabled === true`; `push_enabled` is never read by the web app.
- Saved content (titles, summaries, `source_summary`, captions, link-card and quoted-post text, notes, authors, tags, `subtype`, `community`, `site_name`) and OAuth client names render as text only: no `{@html}` anywhere in `apps/web` or `packages/ui`. Links to original posts use `item.url`, and the `url` of an item's `card`, `quote` and `in_reply_to`, only after `safeHref` (http/https), with `target="_blank" rel="noopener noreferrer"`; images get `referrerpolicy="no-referrer"`.
- Post-sign-in redirects (`next`) are same-origin paths only (`safeNext`).
- PostHog (decision 35): `posthog.init(config.posthog_key, { api_host: config.posthog_host, persistence: "memory", autocapture: false, capture_pageview: false, capture_pageleave: false, disable_session_recording: true, capture_exceptions: true, person_profiles: "identified_only", before_send: scrubEvent })`; not initialised when `posthog_key` is absent. `identify(me.id)` only: no email, no person properties. Events: `$pageview` with the route id (`/items/[id]`, never the real path or query), `ui_tap` with a fixed `target`, and exceptions. No user content (search text, titles, notes, URLs, filenames, emails) in any property. `me.share_usage_data === false` → `opt_out_capturing()`. `scrubEvent` drops every event while sharing is off, and sharing starts off on a signed-in load until `getMe` answers, so an opted-out person sends nothing, not even `$identify`. Cookieless, so no cookie banner.
- Soft delete (decision 37) changes no web UI.
- Switches (digest, auto-file, "Share usage data") are a native `<input type="checkbox" role="switch">` with a label, styled with tokens; no `packages/ui` switch component.
- Route loads get the runtime through `loadRuntime()`; a failure renders the root `+error.svelte`: the `errorMessage` text and "Try again".
- Not in web v1 (Android has them): Ask, collections management, reminders, digest view (README D21).
- Build output `apps/web/build/`. The bundle is hosted separately on `app.` (architecture "Web app", decision 60) with the `{path}`, `{path}.html`, `index.html` fallback done by that host; the Go `api` does not embed or serve it. Caddy exists only on self-host, as the TLS proxy in front of the `api`.

## Review Focus

1. **Open redirect through `next`.** `/sign-in?next=//evil.com` or `/auth/callback?next=https://evil.com` would turn a magic link into a phishing hop. `safeNext` maps `//evil.com`, `/\evil.com`, `https://evil.com`, `javascript:alert(1)` and `/%2F%2Fevil.com` to `/`.
2. **Hostile text and URLs from saves.** A caption with `<img onerror>` or an imported `javascript:` URL in `item.url`, `thumbnail_url`, `author.url` or `deep_link` (any transformer can now write a `snipple.post.v1` file). `src/no-html.test.ts` fails on any `{@html` in `apps/web/src` and `packages/ui/src`; `safeHref` returns `undefined` for `javascript:`, `data:` and `vbscript:`.
3. **Consent phishing.** Dynamic client registration lets anyone register a client named "Claude". The consent page must show the redirect host next to the name and never approve without a click. `consentView` returns `redirectHost` `evil.example` for a client named `Claude` with `redirect_uri` `https://evil.example/cb`, and a missing `authorization_id` shows the expired message and calls nothing.
4. **Magic link opened in another browser.** The PKCE verifier lives in the first browser's storage, so the exchange fails. `callbackError` maps that failure to "Open the link in the same browser you asked for it in." instead of a blank page.
5. **Import progress that never ends or lies.** A poll that keeps running after `failed`, or a 413/415/422 shown as a generic error. `importPollInterval` covers every status, and `uploadImport` maps 413, 415, 422 and network errors to the exact copy.
6. **User content leaking into analytics.** posthog-js adds `$current_url`, `$pathname`, `$referrer` and exception messages by itself; `/?q=<vague memory>` or `/items/<id>?…` would send what a person searched for. `scrubEvent` (`src/lib/analytics.ts`) rewrites them to the route id and origin, drops any property outside `KEPT_PROPS`, rewrites stack-frame URLs that carry the page URL, and sends nothing while sharing is off.

## Feature coverage

| Feature | Open tickets |
|---|---|
| F02 Import (web upload UI) | none open |
| F09 Search by vague memory (web UI) | none open |
| F10 Filters (web UI) | none open |
| F12 MCP (consent page; API tokens page only if S1 is no-go) | L4B-12 |
| F13 Digest (settings: day, hour, timezone; Telegram link for delivery) | none open |
| F01 Telegram (link code UI) | none open |
| F16 Export | none open |
| Not a feature: account deletion | none open |
| Not a feature: billing | none open |
| Not a feature: sign-in, runtime config | none open |
| Not a feature: PostHog analytics, errors, "Share usage data" switch | none open |

## What this lane needs from others

Every operation the web app calls exists, and `Button`, `Input`, `Card`, `Alert` and `Spinner` come from `@snipple/ui` (D49); a component no screen here has yet is added to `packages/ui` by this lane. Dodo returns to `<WEB_APP_URL>/settings?billing=return`, the route agreed with Lane 7. For local dev, `vite.config.ts` still answers `GET /v1/config` itself when `SNIPPLE_DEV_CONFIG=1` (values from `supabase status -o env`); L4B-13 deletes it.

| Need | From | Until it lands |
|---|---|---|
| `listTokens`, `createToken`, `revokeToken` (only if S1 is no-go) | Lane 6 fallback ticket via contract change | L4B-12 is skipped while S1 is go. |
| Staging at C-01 with the hosted Supabase project; `http://localhost:5173/**` added to its Auth redirect URLs for day-2 testing | Phase C C-01 | Local Supabase (`supabase start`) and the local `snipple api`. |
| Web host deployment on `app.`, `/privacy` content | Phase C C-04a, C-08a–d | `/privacy` route renders a placeholder heading. |

## Ticket graph

```mermaid
graph LR
  L610[L6-10 API tokens fallback, Lane 6] --> W12[L4B-12 API tokens, only if S1 no-go]
  W12 --> W13[L4B-13 lane done check]
  C1[C-01 day-1 merge] --> W13
```

| Track | Tickets in order |
|---|---|
| B (session 2) | L4B-12 (if needed) → L4B-13 |

## Kip files each Snipple file follows

| Snipple | kip |
|---|---|
| `apps/web/package.json`, `tsconfig.json`, `vite.config.ts`, `src/app.html`, `src/styles/globals.css` | same paths in `kip/apps/web` (adapter-vercel → adapter-static; theme script dropped: no theme setting) |
| `apps/web/README.md` | `kip/apps/web/README.md` (structure list, "Use it", "Decisions") |
| `src/routes/+layout.ts`, `+layout.svelte` | same (`QueryClientProvider` instead of `PersistQueryClientProvider`) |
| `src/routes/(public)/+layout.ts`, `(public)/privacy/+page.svelte` | same |
| `src/routes/(app)/+layout.ts` | `kip/apps/web/src/routes/(app)/+layout.ts` (session check → `/sign-in`) |
| `src/routes/(app)/(shell)/+layout.svelte` | `kip/.../(app)/(shell)/+layout.svelte` (a top bar instead of the rail) |
| `src/routes/sign-in/+page.ts`, `+page.svelte`, `src/modules/auth/sign-in-page.svelte`, `components/google-icon.svelte` | same paths (Better Auth → supabase-js; magic-link form added) |
| `src/lib/query-client.ts` | same (no persister) |
| `src/lib/runtime.ts` | `kip/apps/web/src/config.ts` + `lib/auth-client.ts` + `lib/rpc.ts` merged (config is fetched at run time) |
| `src/lib/sign-out.ts` | same |
| `src/modules/legal/privacy-page.svelte`, `components/legal-article.svelte` | same |
| `src/modules/<name>/<name>-page.svelte`, `components/`, `lib/` | `kip/.claude/rules/svelte.md` "Structure" |
| `packages/ui/AGENTS.md`, `README.md`, `src/styles/{tokens,base,index}.css`, `src/components/{button,input}/*-variants.ts` | same paths in `kip/packages/ui` |
| `Spinner` | kip's inline `LoaderCircle` use in `modules/chat/chat-page.svelte` |

Rules carried over from `kip/.claude/rules/svelte.md`: imports flow `routes → modules → lib → @snipple/ui`; `#lib/*` and `#modules/*` subpath imports with file extensions; rune factories are `create<Name>` in `<name>.svelte.ts`; server data only through the query cache, never `$effect` fetches; a pending action keeps its label, sets `aria-busy`, is disabled and shows the spinner; filters and search live in the URL; taps ≥ 44 px.

## Tickets

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L4B-12](../tickets/L4B-12-api-tokens-page-only-if/spec.md) | API tokens page (only if S1 is no-go) | 1.0 h | L6-10 |
| [L4B-13](../tickets/L4B-13-lane-done-check/spec.md) | Lane done check | 1.75 h | C-01, L4B-12 |

## Contract changes requested

None open. The web fallback (`{path}`, `{path}.html`, `index.html`) is the web host's job (decision 60). The API's CORS covers extension origins and, hosted, the one web origin (decisions 58 and 63). The marketing site (`apps/site`) and the Edge Worker (D56) gate neither L4B-13 nor C-02.

## Decisions (README D21)

Answered by the user; recorded here so the implementer doesn't reopen them.

1. **No custom server URL on web.** The web app uses the one API URL it was built with (decision 60). Self-hosters build and host their own copy against their `api`. No server field; the `api` needs CORS for the web origin.
2. **No Ask, collections, reminders or digest view on web in v1.** Android has them.
3. **No bulk "transcribe these" on web.** Web deepens an item only when it is opened (`openItem`); bulk `transcribeItems` stays on Android.

- D34 (added after drafting): when `getConfig.upgrade_enabled` is false (and `billing_enabled` is true), the billing section in Settings shows a disabled "Paid plan coming soon" button instead of calling `createCheckoutSession`.

## Inconsistencies noticed in shared plans

- `docs/roadmap.md` lists `packages/api-client` in Lane 4b's scope; `docs/plans/contracts.md` makes it a generated shared file owned by the integration owner. This plan only consumes it.
- `createApiClient(baseUrl, getAccessToken)` takes no `fetch`, so tests must stub `globalThis.fetch` before creating a client.
- `docs/product.md` still says the web app is built "from the same Expo codebase"; decision 21 replaced that.
