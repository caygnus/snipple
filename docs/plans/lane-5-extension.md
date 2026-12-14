# Lane 5: Browser Extension Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Chrome and Firefox MV3 extension that saves the post or page in the current tab (and any link through the context menu) to Snipple as a `SavedPost` (decision 34) filled with what the browser already shows: title, caption or body text, author, date, media links, and the audio and a video frame where the page allows.

**Architecture:** One WXT source in `apps/extension` builds both browsers. The background script owns everything with state or credentials: the Supabase session (Google through `identity.launchWebAuthFlow`), page capture (`scripting.executeScript` under `activeTab`, so no content scripts and no platform host permissions), media fetching (run inside the page, so the site's own CORS rules apply), and the save itself (`createItem` or `uploadItem` from `@snipple/api-client`). The Svelte 5 popup is a view: it asks the background for a capture and a token, shows a preview, sends the save, then shows "Saved" and the last 3 saves (`listItems` with `limit: 3`, newest first; `docs/brand/journeys.md`) while it polls `getItem` for the result.

**Tech Stack:** `wxt` 0.21.5, `@wxt-dev/module-svelte` 2.0.5, `svelte` 5.60.2, TypeScript 6.0.3, `tailwindcss` + `@tailwindcss/vite` 4.3.5, `@snipple/ui` (Lane 4b), `@snipple/api-client` (openapi-fetch 0.17.0), `@supabase/supabase-js` 2.120.0, `vitest` 5.1.2, `svelte-check` 4.8.0, `happy-dom` (extractor tests only, D29); bun workspaces, Turborepo, oxlint/oxfmt.

**Spec:** `docs/architecture.md` ("Device-side capture", "Tools and packages > Browser extension", "Auth", "Logging", decisions 16 and 21), `docs/roadmap.md` (Lane 5 row), `docs/architecture.md` "Platform-neutral data layer" (decision 34), `docs/plans/contracts.md` ("Item lifecycle contract"), the contract in `api/openapi.yaml` (schemas `SavedPost`, `Author`, `MediaHint`, `PlatformInfo` and operations), `docs/plans/phase-c-integrate-ship.md` (C-01, C-04 step 3, C-08a–d), `docs/plans/README.md` (P6, P9, D26-D29).

## Global Constraints

- Colours by token name only, Marker by default (`docs/brand/colour.md`, architecture decision 53). A destructive action always carries a word and a confirm step, never colour alone.
- Directory: `apps/extension` only, plus `docs/research/s2-extension-capture.md` and `packages/ui` (D49; shared with Lane 4b, which may add components). No server code, no edits to other shared files.
- Package name `extension` (C-01 runs `turbo run check-types test --filter=extension`); scripts `dev`, `dev:firefox`, `build`, `zip`, `check-types`, `test`.
- `manifestVersion: 3` for both browsers (WXT defaults Firefox to MV2; this config overrides it).
- Install-time permissions, exactly: `activeTab`, `contextMenus`, `identity`, `scripting`, `storage`. No `content_scripts`, no `tabs`, no `<all_urls>`, and no `host_permissions` or `optional_host_permissions` in any build: the server sends CORS headers to extension origins (D27), Supabase Auth answers CORS for any origin, and media is fetched inside the page.
- Firefox: `browser_specific_settings.gecko.id = "snipple@snipple.extension"` (fixed forever: the Google redirect URL derives from it), `strict_min_version = "140.0"` (first version with `data_collection_permissions`).
- Chrome dev builds carry a committed public `key` so every developer gets the same extension ID and Google redirect URL; store builds (`SNIPPLE_STORE_BUILD=1`) omit it because the Chrome Web Store rejects it, and build into `.output/<browser>-mv3-store` so they never overwrite the dev build the tests read.
- `CreateItemRequest` = `SavedPost` + `{source, thumbnail_url, note, collection_id}`, always with `source = "extension"`. The extension sends `url`, `platform` (slug, only for the six platforms it recognises; else the server detects it), `external_id` (a string, in `pkg/sources`' form), `kind`, `title`, `text` (caption, or post or page body: there is no `page_text` field), `text_partial`, `summary`, `site_name`, `language` (the last four on `web` only), `author {name, handle, url}`, `published_at`, `media` hints; it never sends `saved_at`, `collections`, `extra` or the other D43 fields. Limits from the contract: `url` ≤ 2048, `platform` matches `^[a-z0-9][a-z0-9-]{0,39}$`, `title` ≤ 500, `text` ≤ 200000, `summary` ≤ 2000, `site_name` ≤ 200, `language` ≤ 35, `thumbnail_url` ≤ 2048, `note` ≤ 5000; `media`: the contract allows up to 20 hints (decision 45), and the extension caps itself at 5 (`LIMITS.mediaHints`); `uploadItem`: `audio` ≤ 25 MB (`audio/*` or `video/mp4`), `frames` ≤ 3 parts, each ≤ 5 MB (`image/jpeg|png|webp`).
- Default server URL comes from the build env `WXT_DEFAULT_SERVER_URL`. Store builds (`SNIPPLE_STORE_BUILD=1`, which the `zip` script sets) fail without it; every other build (dev, `test`, CI) falls back to `http://localhost:8080`. Everything else about a server comes from `GET /v1/config` (P6), including `web_app_url` for "Open Snipple".
- Sign-in is Google only in v1 (D26). No media-CDN permissions in v1: where the page fetch fails, the extension sends the text, URL and `media` hints and the server fetches the audio. The popup previews, then saves on **Save** (D28).
- Only the background script creates a Supabase client. The popup gets tokens and connects servers by message (`get-token`, `connect-server`), imports only `lib/server`, `lib/popup-api`, `lib/audio` and its own files, and never reaches `lib/auth` or `lib/api` through any import chain, so two contexts never race a refresh token.
- Platform names and icons in the popup come from `GET /v1/platforms` (`listPlatforms`, no auth), with a bundled generic icon and the slug as name for anything unknown; `ItemCard.author` is an `Author` object.
- Page and server text is shown as text: no `{@html}` anywhere in `src/`; links opened from the popup must be `http:` or `https:`.
- Post text and tokens are never written to `console.*` in non-dev builds.
- Error handling branches on the API error `code` and HTTP status (P9), never on message text. Errors never cross a message as thrown objects: handlers reply `ConnectReply` / `SignInReply`.
- `Capture` uses camelCase (`externalId`, `publishedAt`, …); only `planSave` (`lib/plan.ts`) maps it to the request's snake_case and applies every limit.

## Review Focus

1. **Stale data after in-site navigation.** Instagram, TikTok and YouTube are single-page apps: JSON embedded at first load describes the first post, not the one now on screen. Attaching it would save post B's text and audio under post A's URL. Test: `ignores embedded JSON whose id differs from the URL` (per platform with embedded data, `src/extract/*.test.ts`).
2. **A platform changes its markup, or injection is refused** (`chrome://`, the Web Store, the PDF viewer, `about:`). Saving must degrade to the URL, never fail. Tests: `returns the url only for the feed`; `a refused injection still saves the tab url`; `a non-http url ends as unsupported_page with no request`.
3. **Oversized or odd input fails the whole save with 422 or 413.** Tests: `caps media hints at five`, `throws when the url cannot fit`; `applies limits so one long field cannot fail the save`, `drops audio over the cap and frames over 5 MB`; `retries a 413 upload once as createItem`, `a url too long for 2048 is rejected without a request`.
4. **Session trouble mid-save.** A refresh-token race between popup and background revokes the session; a context-menu save while signed out must say so. Test: `a 401 ends as signed_out with the ! badge`. No test checks the popup's import chain yet.
5. **Permission creep and unsafe rendering get through store review or reach users.** Tests: `have exactly the five permissions`, `no build has host permissions` (`src/manifest.test.ts`); L5-09 `every manifest permission has a justification`. No test checks for `{@html}` or `openExternal` (`lib/links.ts`) yet.

## Feature coverage

| Feature | Where it lives |
|---|---|
| F04 Browser extension | `apps/extension`, `packages/ui`; the store package (L5-09) and the lane done check (L5-10) are open |

## What this lane builds on

| Need | From (owner) | Notes |
|---|---|---|
| `createApiClient(baseUrl, getAccessToken)` and `components["schemas"]` types in `@snipple/api-client` | Shared contract | — |
| `getConfig`; `createItem`, `uploadItem`, `getItem`, `listItems` handlers | Lanes 7 and 1 | Vitest tests stub `fetch` with schema-typed bodies; L5-10 makes real calls against the C-01 staging server |
| `listPlatforms` (`GET /v1/platforms`, no auth) → `PlatformInfo[]` `{slug, name, icon_url}` | Lane 2 | When it fails, the popup uses its fallback: slug as name, bundled generic icon |
| `listCollections` handler | Lane 6 | The popup hides the folder picker when the call fails |
| `uploadItem` `meta` part: a text form field holding the CreateItemRequest JSON | Shared contract | — |
| `packages/ui` components (Tailwind 4 styles, CVA, bits-ui) | Shared with Lane 4b (D49) | — |
| Staging Supabase project: Google provider on; redirect URLs `https://<dev-chrome-id>.chromiumapp.org/**` and `https://<firefox-hash>.extensions.allizom.org/**` | C-01 (staging), C-04 step 3 (production) | Lane 5 gives both URLs to the integration owner |
| CORS for `chrome-extension://` and `moz-extension://` origins on `/v1/*` | Server middleware (`internal/rest/middleware/cors.go`, D27) | The local server works with the dev build as is |

## Tickets

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L5-09](../tickets/L5-09-store-package/spec.md) | Store package | 1.75 h | nothing |
| [L5-10](../tickets/L5-10-lane-done-check/spec.md) | Lane done check | 2.0 h | L5-09, C-01 |

## Contract changes requested

None. The earlier requests are settled: the server sends CORS headers to extension origins (D27), `happy-dom` is approved (D29), and the contract pins `uploadItem` `meta` as a text form field holding JSON.

## Decisions (README)

The user answered this plan's open questions on 2026-12-13; README lists them.

| # | Decision | Effect on this plan |
|---|---|---|
| D26 | Google is the only sign-in in the extension for v1 | Email code sign-in dropped; `SignIn` has one button; no email template change |
| D27 | The server sends CORS headers to `chrome-extension://` and `moz-extension://` origins; no host permissions. No media-CDN permissions in v1: where the in-page fetch fails, the server fetches the audio | Manifests carry only the five permissions in every build (`src/manifest.test.ts`); self-hosted servers need no permission prompt; S2 marks such platforms `no` |
| D28 | The popup previews, then saves on **Save** | Note and collection go into the same `createItem` |
| D29 | `happy-dom` approved as a test-only dependency | The extractor fixture tests run in Vitest |

Also pinned: decision 34 (`CreateItemRequest` is `SavedPost` plus `source`, `thumbnail_url`, `note`, `collection_id`; `GET /v1/platforms`; `ItemCard.author` is an object); package name `@snipple/ui`; `ServerConfig.web_app_url` (the popup's "Open Snipple"); frames-only uploads are for image posts. The extension never sends a frames-only upload in v1 (frames go only with audio), so it stays within that rule.
