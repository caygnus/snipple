# Lane 5: Browser Extension Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Chrome and Firefox MV3 extension that saves the post or page in the current tab (and any link through the context menu) to Snipple as a `SavedPost` (decision 34) filled with what the browser already shows: title, caption or body text, author, date, media links, and the audio and a video frame where the page allows.

**Architecture:** One WXT source in `apps/extension` builds both browsers. The background script owns everything with state or credentials: the Supabase session (Google through `identity.launchWebAuthFlow`), page capture (`scripting.executeScript` under `activeTab`, so no content scripts and no platform host permissions), media fetching (run inside the page, so the site's own CORS rules apply), and the save itself (`createItem` or `uploadItem` from `@snipple/api-client`). The Svelte 5 popup is a view: it asks the background for a capture and a token, shows a preview, sends the save, then shows "Saved" and the last 3 saves (`listItems` with `limit: 3`, newest first; `docs/brand/journeys.md`) while it polls `getItem` for the result.

**Tech Stack:** `wxt` 0.21.5, `@wxt-dev/module-svelte` 2.0.5, `svelte` 5.60.2, TypeScript 6.0.3, `tailwindcss` + `@tailwindcss/vite` 4.3.5, `@snipple/ui` (Lane 4b), `@snipple/api-client` (openapi-fetch 0.17.0), `@supabase/supabase-js` 2.120.0, `vitest` 5.1.2, `svelte-check` 4.8.0, `happy-dom` (extractor tests only, D29); bun workspaces, Turborepo, oxlint/oxfmt.

**Spec:** `docs/architecture.md` ("Device-side capture", "Tools and packages > Browser extension", "Auth", "Logging", decisions 16 and 21), `docs/roadmap.md` (Lane 5 row), `docs/architecture.md` "Platform-neutral data layer" (decision 34), `docs/plans/phase-a-foundation.md` (A-01 `packages/ui` skeleton, A-03 schemas (`SavedPost`, `Author`, `MediaHint`, `PlatformInfo`) and operations, "Item lifecycle contract"), `docs/plans/phase-c-integrate-ship.md` (C-01, C-04 step 3, C-08a–d), `docs/plans/README.md` (P6, P9, D26-D29).

## Global Constraints

- Colours by token name only, Marker by default (`docs/brand/colour.md`, architecture decision 53). A destructive action always carries a word and a confirm step, never colour alone.
- Directory: `apps/extension` only, plus `docs/research/s2-extension-capture.md` (L5-02) and `packages/ui` (L5-11, D49; shared with Lane 4b, which may add components after L5-11 merges). No server code, no edits to other shared files.
- Package name `extension` (C-01 runs `turbo run check-types test --filter=extension`); scripts `dev`, `dev:firefox`, `build`, `zip`, `check-types`, `test`.
- `manifestVersion: 3` for both browsers (WXT defaults Firefox to MV2; this config overrides it).
- Install-time permissions, exactly: `activeTab`, `contextMenus`, `identity`, `scripting`, `storage`. No `content_scripts`, no `tabs`, no `<all_urls>`, and no `host_permissions` or `optional_host_permissions` in any build: the server sends CORS headers to extension origins (D27), Supabase Auth answers CORS for any origin, and media is fetched inside the page.
- Firefox: `browser_specific_settings.gecko.id = "snipple@snipple.extension"` (fixed forever: the Google redirect URL derives from it), `strict_min_version = "140.0"` (first version with `data_collection_permissions`).
- Chrome dev builds carry a committed public `key` so every developer gets the same extension ID and Google redirect URL; store builds (`SNIPPLE_STORE_BUILD=1`) omit it because the Chrome Web Store rejects it, and build into `.output/<browser>-mv3-store` so they never overwrite the dev build the tests read (L5-01).
- `CreateItemRequest` = `SavedPost` + `{source, thumbnail_url, note, collection_id}`, always with `source = "extension"`. The extension sends `url`, `platform` (slug, only for the six platforms it recognises; else the server detects it), `external_id` (a string, in A-08's form), `kind`, `title`, `text` (caption, or post or page body: there is no `page_text` field), `text_partial`, `summary`, `site_name`, `language` (the last four on `web` only), `author {name, handle, url}`, `published_at`, `media` hints; it never sends `saved_at`, `collections`, `extra` or the other D43 fields. Limits from A-03: `url` ≤ 2048, `platform` matches `^[a-z0-9][a-z0-9-]{0,39}$`, `title` ≤ 500, `text` ≤ 200000, `summary` ≤ 2000, `site_name` ≤ 200, `language` ≤ 35, `thumbnail_url` ≤ 2048, `note` ≤ 5000; `media`: A-03 allows up to 20 hints (decision 45), and the extension caps itself at 5 (`LIMITS.mediaHints`, L5-04a); `uploadItem`: `audio` ≤ 25 MB (`audio/*` or `video/mp4`), `frames` ≤ 3 parts, each ≤ 5 MB (`image/jpeg|png|webp`).
- Default server URL comes from the build env `WXT_DEFAULT_SERVER_URL`. Store builds (`SNIPPLE_STORE_BUILD=1`, which the `zip` script sets) fail without it; every other build (dev, `test`, CI) falls back to `http://localhost:8080`. Everything else about a server comes from `GET /v1/config` (P6), including `web_app_url` for "Open Snipple".
- Sign-in is Google only in v1 (D26). No media-CDN permissions in v1: where the page fetch fails, the extension sends the text, URL and `media` hints and the server fetches the audio. The popup previews, then saves on **Save** (D28).
- Only the background script creates a Supabase client. The popup gets tokens and connects servers by message (`get-token`, `connect-server`), imports only `lib/server`, `lib/popup-api`, `lib/audio` and its own files, and never reaches `lib/auth` or `lib/api` through any import chain (L5-03b `popup never imports supabase`), so two contexts never race a refresh token.
- Platform names and icons in the popup come from `GET /v1/platforms` (`listPlatforms`, no auth), with a bundled generic icon and the slug as name for anything unknown; `ItemCard.author` is an `Author` object.
- Page and server text is shown as text: no `{@html}` anywhere in `src/`; links opened from the popup must be `http:` or `https:`.
- Post text and tokens are never written to `console.*` in non-dev builds.
- Error handling branches on the API error `code` and HTTP status (P9), never on message text. Errors never cross a message as thrown objects: handlers reply `ConnectReply` / `SignInReply` (L5-01).
- `Capture` (L5-01) uses camelCase (`externalId`, `publishedAt`, …); only L5-05a's `planSave` maps it to the request's snake_case and applies every limit.

## Review Focus

1. **Stale data after in-site navigation.** Instagram, TikTok and YouTube are single-page apps: JSON embedded at first load describes the first post, not the one now on screen. Attaching it would save post B's text and audio under post A's URL. Test: L5-04b–c `ignores embedded JSON whose id differs from the URL` (per platform with embedded data).
2. **A platform changes its markup, or injection is refused** (`chrome://`, the Web Store, the PDF viewer, `about:`). Saving must degrade to the URL, never fail. Tests: L5-04a `empty document yields url only`; L5-05b `capture failure still saves the url`.
3. **Oversized or odd input fails the whole save with 422 or 413.** Tests: L5-04a `media hints never carry blob: urls`, `clip keeps within limit and drops a split surrogate`, `long url loses query then fails`; L5-05a `limits are applied`, `audio over the cap is dropped`; L5-05b `upload 413 retries as createItem`, `url too long is rejected without a request`.
4. **Session trouble mid-save.** A refresh-token race between popup and background revokes the session; a context-menu save while signed out must say so. Tests: L5-03b `popup never imports supabase`; L5-05b `401 sets signed_out and badge "!"`.
5. **Permission creep and unsafe rendering get through store review or reach users.** Tests: L5-01 `built manifests have exactly the five permissions`; L5-06 `no {@html} in src`, `openExternal refuses javascript: urls`; L5-09 `every manifest permission has a justification`.

## Feature coverage

| Feature | Tickets |
|---|---|
| F04 Browser extension | L5-01, L5-02, L5-03a, L5-03b, L5-04a–c, L5-05a, L5-05b, L5-06, L5-07, L5-09, L5-10 |

## What this lane needs from others

| Need | From (owner) | Until then |
|---|---|---|
| `createApiClient(baseUrl, getAccessToken)` and `components["schemas"]` types in `@snipple/api-client` | A-03 (Phase A) | Exists at A-GATE |
| `getConfig` (L7-10); `createItem`, `uploadItem`, `getItem`, `listItems` (Lane 1) handlers | Lanes 7 and 1 | Vitest tests stub `fetch` with schema-typed bodies; real calls on day 2 morning against the C-01 staging server |
| `listPlatforms` (`GET /v1/platforms`, no auth) → `PlatformInfo[]` `{slug, name, icon_url}` | Lane 2 | The popup uses its fallback: slug as name, bundled generic icon |
| `listCollections` handler | Lane 6 | The popup hides the collection picker when the call fails (501 until Lane 6 merges) |
| `uploadItem` `meta` part: a text form field holding the CreateItemRequest JSON (pinned in A-03) | A-03 / Lane 1 | Exists at A-GATE |
| `packages/ui` skeleton (Tailwind 4 styles, CVA, bits-ui, empty `index.ts`) | Phase A A-01 | Exists at A-GATE; L5-11 fills it |
| Staging Supabase project: Google provider on; redirect URLs `https://<dev-chrome-id>.chromiumapp.org/**` and `https://<firefox-hash>.extensions.allizom.org/**` | C-01 (staging), C-04 step 3 (production) | Lane 5 posts both URLs (printed by L5-03b) to the integration owner before day-1 evening |
| CORS for `chrome-extension://` and `moz-extension://` origins on `/v1/*` | A-07 middleware (`TestCORSExtensionOnly`) | Exists at A-GATE; the local server works with the dev build as is |

## Ticket graph

```mermaid
graph LR
  U11[L5-11 packages/ui] --> L01
  U11 --> L06
  L01[L5-01 scaffold + manifest] --> L03a[L5-03a server]
  L03a --> L03b[L5-03b auth + handlers]
  L01 --> L02[L5-02 S2 capture spike]
  L01 --> L04a[L5-04a extract core]
  L04a --> L04[L5-04b–c platform extractors]
  L02 --> L04
  L02 --> L05a[L5-05a save plan + audio rule]
  L04a --> L05a
  L05a --> L05b[L5-05b save flow + badge]
  L03b --> L05b
  L03b --> L06[L5-06 popup]
  L05b --> L06
  L05b --> L07[L5-07 context menu]
  L06 --> L09[L5-09 store package]
  L07 --> L10[L5-10 lane done check]
  L09 --> L10
  L04 --> L10
```

| Track | Tickets in order |
|---|---|
| A (session 1) | L5-11 → L5-01 → L5-03a → L5-03b → L5-05b → L5-07 → L5-10 |
| B (session 2) | L5-02 (Step 1 starts at hour 0, needs no code; Steps 2–3 need L5-01's build) → L5-04a → L5-05a → L5-04b–c → L5-06 → L5-09 |

Track B's L5-06 codes against the message and state types L5-01 writes, so it starts before L5-05b lands. Target for the day-1 checkpoint: L5-01 to L5-05b green against stubs. Total about 21.5 h (L5-04a–c grew 0.25 h for D43's fields; L5-11 added 1.5 h and removed the 0.25 h of local stand-ins in L5-06, D49; the build review added 2.5 h: L5-03 split into L5-03a–b (+0.25 h, transitive boundary test, handler tests), L5-04a +0.25 h (helper tests, A-08 limits), L5-05 split into L5-05a–b (+0.5 h, audio rule in code, full mapping and flow tests), L5-06 +0.25 h (sign-out, self-hosted link, sign-in errors), L5-09 +0.25 h (zip test, data collection), L5-10 +1 h (16 live saves with polling)). L5-11 goes first so Lane 4b's L4B-04 has the components by about hour 1.5. L5-02 waits for L5-01 (about hour 3) because its Steps 2–3 run in the built extension; its browser-only Step 1 starts at hour 0, and L5-04a (which needs only L5-01: S2's one input to it, Firefox `content.fetch` in `fetchMedia`, is pinned in its plan) runs while L5-02 is written up. L5-08 (email code sign-in) was dropped by D26; ids are not renumbered.

## Tickets

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies; IDs in the graph above that end in a letter range (for example `L1-08a–c`) were split.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L5-01](../tickets/L5-01-scaffold-manifest-and-builds/spec.md) | Scaffold, manifest and builds | 1.5 h | A-GATE, L5-11 |
| [L5-02](../tickets/L5-02-s2-spike-what-an-mv3/spec.md) | S2 spike: what an MV3 extension can capture | 2.5 h | A-GATE, L5-01 |
| [L5-03a](../tickets/L5-03a-server-connection/spec.md) | Server connection | 1.0 h | L5-01 |
| [L5-03b](../tickets/L5-03b-google-sign-in-and-background/spec.md) | Google sign-in and background messages | 1.75 h | L5-03a |
| [L5-04a](../tickets/L5-04a-extract-core-limits-web/spec.md) | Extract core, limits and web pages | 1.5 h | L5-01 |
| [L5-04b](../tickets/L5-04b-instagram-tiktok-youtube-extractors/spec.md) | Instagram, TikTok and YouTube extractors | 1.0 h | L5-02, L5-04a |
| [L5-04c](../tickets/L5-04c-linkedin-x-reddit-extractors/spec.md) | LinkedIn, X and Reddit extractors | 1.0 h | L5-02, L5-04a |
| [L5-05a](../tickets/L5-05a-save-plan-audio-rule-and/spec.md) | Save plan, audio rule and error codes | 1.25 h | L5-02, L5-04a |
| [L5-05b](../tickets/L5-05b-save-flow-badge-and-handlers/spec.md) | Save flow, badge and message handlers | 1.75 h | L5-03a, L5-03b, L5-04a, L5-05a |
| [L5-06](../tickets/L5-06-popup/spec.md) | Popup | 2.5 h | L5-11, L5-01, L5-03a, L5-03b, L5-05a, L5-05b |
| [L5-07](../tickets/L5-07-context-menu-save-link-to/spec.md) | Context menu 'Save link to Snipple' | 0.5 h | L5-05b |
| [L5-09](../tickets/L5-09-store-package/spec.md) | Store package | 1.75 h | L5-06 |
| [L5-10](../tickets/L5-10-lane-done-check/spec.md) | Lane done check | 2.0 h | L5-01, L5-02, L5-03a, L5-03b, L5-04a, L5-04b, L5-04c, L5-05a, L5-05b, L5-06, L5-07, L5-09, L5-11, C-01 |
| [L5-11](../tickets/L5-11-packages-ui-components-moved-from/spec.md) | `packages/ui` components (moved from Lane 4b as L4B-01, D49) | 1.5 h | A-GATE |

## Contract changes requested

None. The earlier requests are settled: CORS for extension origins is in A-07 (D27), `happy-dom` is approved (D29), and A-03 pins `uploadItem` `meta` as a text form field holding JSON.

## Decisions (README)

The user answered this plan's open questions on 2026-12-13; README lists them.

| # | Decision | Effect on this plan |
|---|---|---|
| D26 | Google is the only sign-in in the extension for v1 | L5-08 (email code) dropped; `SignIn` has one button; no email template change |
| D27 | The server sends CORS headers to `chrome-extension://` and `moz-extension://` origins (A-07, `TestCORSExtensionOnly`); no host permissions. No media-CDN permissions in v1: where the in-page fetch fails, the server fetches the audio | Manifests carry only the five permissions in every build (L5-01 test); self-hosted servers need no permission prompt; S2 marks such platforms `no` |
| D28 | The popup previews, then saves on **Save** | Note and collection go into the same `createItem` (L5-06) |
| D29 | `happy-dom` approved as a test-only dependency | L5-04a–c's fixture tests run in Vitest |

Also pinned in Phase A since the draft: decision 34 (`CreateItemRequest` is `SavedPost` plus `source`, `thumbnail_url`, `note`, `collection_id`; `GET /v1/platforms`; `ItemCard.author` is an object); package name `@snipple/ui`; `ServerConfig.web_app_url` (the popup's "Open Snipple"); frames-only uploads are for image posts. The extension never sends a frames-only upload in v1 (L5-05a: frames go only with audio), so it stays within that rule.
