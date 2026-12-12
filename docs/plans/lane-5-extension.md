# Lane 5: Browser Extension Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Chrome and Firefox MV3 extension that saves the post or page in the current tab (and any link through the context menu) to Snipple as a `SavedPost` (decision 34) filled with what the browser already shows: title, caption or body text, author, date, media links, and the audio and a video frame where the page allows.

**Architecture:** One WXT source in `apps/extension` builds both browsers. The background script owns everything with state or credentials: the Supabase session (Google through `identity.launchWebAuthFlow`), page capture (`scripting.executeScript` under `activeTab`, so no content scripts and no platform host permissions), media fetching (run inside the page, so the site's own CORS rules apply), and the save itself (`createItem` or `uploadItem` from `@snipple/api-client`). The Svelte 5 popup is a view: it asks the background for a capture and a token, shows a preview, sends the save, then polls `getItem` for the result and related saves.

**Tech Stack:** `wxt` 0.21.5, `@wxt-dev/module-svelte` 2.0.5, `svelte` 5.60.2, TypeScript 6.0.3, `tailwindcss` + `@tailwindcss/vite` 4.3.5, `@snipple/ui` (Lane 4b), `@snipple/api-client` (openapi-fetch 0.17.0), `@supabase/supabase-js` 2.120.0, `vitest` 5.1.2, `svelte-check` 4.8.0, `happy-dom` (extractor tests only, D29); bun workspaces, Turborepo, oxlint/oxfmt.

**Spec:** `docs/architecture.md` ("Device-side capture", "Tools and packages > Browser extension", "Auth", "Logging", decisions 16 and 21), `docs/roadmap.md` (Lane 5 row), `docs/architecture.md` "Platform-neutral data layer" (decision 34), `docs/plans/phase-a-foundation.md` (A-01 `packages/ui` skeleton, A-03 schemas (`SavedPost`, `Author`, `MediaHint`, `PlatformInfo`) and operations, "Item lifecycle contract"), `docs/plans/phase-c-integrate-ship.md` (C-01, C-04 step 3, C-08), `docs/plans/README.md` (P6, P9, D26-D29).

## Global Constraints

- Directory: `apps/extension` only, plus `docs/research/s2-extension-capture.md` (L5-02) and `packages/ui` (L5-11, D49; shared with Lane 4b, which may add components after L5-11 merges). No server code, no edits to other shared files.
- Package name `extension` (C-01 runs `turbo run check-types test --filter=extension`); scripts `dev`, `dev:firefox`, `build`, `zip`, `check-types`, `test`.
- `manifestVersion: 3` for both browsers (WXT defaults Firefox to MV2; this config overrides it).
- Install-time permissions, exactly: `activeTab`, `contextMenus`, `identity`, `scripting`, `storage`. No `content_scripts`, no `tabs`, no `<all_urls>`, and no `host_permissions` or `optional_host_permissions` in any build: the server sends CORS headers to extension origins (D27), Supabase Auth answers CORS for any origin, and media is fetched inside the page.
- Firefox: `browser_specific_settings.gecko.id = "snipple@snipple.extension"` (fixed forever: the Google redirect URL derives from it), `strict_min_version = "140.0"` (first version with `data_collection_permissions`).
- Chrome dev builds carry a committed public `key` so every developer gets the same extension ID and Google redirect URL; store builds (`SNIPPLE_STORE_BUILD=1`) omit it because the Chrome Web Store rejects it.
- `CreateItemRequest` = `SavedPost` + `{source, thumbnail_url, note, collection_id}`, always with `source = "extension"`. The extension sends `url`, `platform` (slug, only for the six platforms it recognises; else the server detects it), `external_id` (a string, in A-08's form), `kind`, `title`, `text` (caption, or post or page body: there is no `page_text` field), `text_partial`, `summary`, `site_name`, `language` (the last four on `web` only), `author {name, handle, url}`, `published_at`, `media` hints; it never sends `saved_at`, `collections`, `extra` or the other D43 fields. Limits from A-03: `url` ≤ 2048, `platform` matches `^[a-z0-9][a-z0-9-]{0,39}$`, `title` ≤ 500, `text` ≤ 200000, `summary` ≤ 2000, `site_name` ≤ 200, `language` ≤ 35, `media` ≤ 5 hints, `thumbnail_url` ≤ 2048, `note` ≤ 5000; `uploadItem`: `audio` ≤ 25 MB (`audio/*` or `video/mp4`), `frames` ≤ 3 parts, each ≤ 5 MB (`image/jpeg|png|webp`).
- Default server URL comes from the build env `WXT_DEFAULT_SERVER_URL`. Store builds (`SNIPPLE_STORE_BUILD=1`, which the `zip` script sets) fail without it; every other build (dev, `test`, CI) falls back to `http://localhost:8080`. Everything else about a server comes from `GET /v1/config` (P6), including `web_app_url` for "Open Snipple".
- Sign-in is Google only in v1 (D26). No media-CDN permissions in v1: where the page fetch fails, the extension sends the text, URL and `media` hints and the server fetches the audio. The popup previews, then saves on **Save** (D28).
- Only the background script creates a Supabase client. The popup gets tokens by message, so two contexts never race a refresh token.
- Platform names and icons in the popup come from `GET /v1/platforms` (`listPlatforms`, no auth), with a bundled generic icon and the slug as name for anything unknown; `ItemCard.author` is an `Author` object.
- Page and server text is shown as text: no `{@html}` anywhere in `src/`; links opened from the popup must be `http:` or `https:`.
- Post text and tokens are never written to `console.*` in non-dev builds.
- Error handling branches on the API error `code` and HTTP status (P9), never on message text.

## Review Focus

1. **Stale data after in-site navigation.** Instagram, TikTok and YouTube are single-page apps: JSON embedded at first load describes the first post, not the one now on screen. Attaching it would save post B's text and audio under post A's URL. Test: L5-04 `ignores embedded JSON whose id differs from the URL` (per platform with embedded data).
2. **A platform changes its markup, or injection is refused** (`chrome://`, the Web Store, the PDF viewer, `about:`). Saving must degrade to the URL, never fail. Tests: L5-04 `empty document yields url only`; L5-05 `capture failure still saves the url`.
3. **Oversized or odd input fails the whole save with 422 or 413.** Tests: L5-04 `media hints never carry blob: urls`, `clip keeps within limit and drops a split surrogate`, `long url loses query then fails`; L5-05 `audio over 25 MB is dropped`, `upload 413 retries as createItem`.
4. **Session trouble mid-save.** A refresh-token race between popup and background revokes the session; a context-menu save while signed out must say so. Tests: L5-03 `popup never imports supabase`; L5-05 `401 sets signed_out and badge "!"`.
5. **Permission creep and unsafe rendering get through store review or reach users.** Tests: L5-01 `built manifests have exactly the five permissions`; L5-06 `no {@html} in src`, `openExternal refuses javascript: urls`; L5-09 `every manifest permission has a justification`.

## Feature coverage

| Feature | Tickets |
|---|---|
| F04 Browser extension | L5-01, L5-02, L5-03, L5-04, L5-05, L5-06, L5-07, L5-09, L5-10 |

## What this lane needs from others

| Need | From (owner) | Until then |
|---|---|---|
| `createApiClient(baseUrl, getAccessToken)` and `components["schemas"]` types in `@snipple/api-client` | A-03 (Phase A) | Exists at A-GATE |
| `getConfig`, `createItem`, `uploadItem`, `getItem` handlers | Lane 1 | Vitest tests stub `fetch` with schema-typed bodies; real calls on day 2 morning against the C-01 staging server |
| `listPlatforms` (`GET /v1/platforms`, no auth) → `PlatformInfo[]` `{slug, name, icon_url}` | Lane 2 | The popup uses its fallback: slug as name, bundled generic icon |
| `listCollections` handler | Lane 6 | The popup hides the collection picker when the call fails (501 until Lane 6 merges) |
| `uploadItem` `meta` part: a text form field holding the CreateItemRequest JSON (pinned in A-03) | A-03 / Lane 1 | Exists at A-GATE |
| `packages/ui` skeleton (Tailwind 4 styles, CVA, bits-ui, empty `index.ts`) | Phase A A-01 | Exists at A-GATE; L5-11 fills it |
| Staging Supabase project: Google provider on; redirect URLs `https://<dev-chrome-id>.chromiumapp.org/**` and `https://<firefox-hash>.extensions.allizom.org/**` | C-01 (staging), C-04 step 3 (production) | Lane 5 posts both URLs (printed by L5-03) to the integration owner before day-1 evening |
| CORS for `chrome-extension://` and `moz-extension://` origins on `/v1/*` | A-07 middleware (`TestCORSExtensionOnly`) | Exists at A-GATE; the local server works with the dev build as is |

## Ticket graph

```mermaid
graph LR
  U11[L5-11 packages/ui] --> L01
  U11 --> L06
  L01[L5-01 scaffold + manifest] --> L03[L5-03 server + auth]
  L01 --> L04[L5-04 extractors]
  L02[L5-02 S2 capture spike] --> L04
  L03 --> L05[L5-05 save flow]
  L04 --> L05
  L03 --> L06[L5-06 popup]
  L05 --> L06
  L05 --> L07[L5-07 context menu]
  L06 --> L09[L5-09 store package]
  L07 --> L10[L5-10 lane done check]
  L09 --> L10
```

| Track | Tickets in order |
|---|---|
| A (session 1) | L5-11 → L5-01 → L5-03 → L5-05 → L5-07 → L5-10 |
| B (session 2) | L5-02 (starts at hour 0, needs no code) → L5-04 → L5-06 → L5-09 |

Track B's L5-06 codes against the message and state types L5-01 writes, so it starts before L5-05 lands. Target for the day-1 checkpoint: L5-01 to L5-05 green against stubs. Total about 19 h (L5-04 grew 0.25 h for D43's fields; L5-11 added 1.5 h and removed the 0.25 h of local stand-ins in L5-06, D49). L5-11 goes first so Lane 4b's L4B-04 has the components by about hour 1.5; Track B's L5-04 then waits about 0.5 h for L5-01, which L5-02's write-up fills. L5-08 (email code sign-in) was dropped by D26; ids are not renumbered.

---

### L5-01: Scaffold, manifest and builds

Depends on: A-GATE, L5-11 · Blocks: L5-03, L5-04 · Parallel with: L5-02 · Size: 1.5 h · Features: F04

**Files**
- Create: `apps/extension/package.json`, `wxt.config.ts`, `tsconfig.json`, `vitest.config.ts`, `src/entrypoints/background.ts` (empty `defineBackground`), `src/entrypoints/popup/{index.html,main.ts,App.svelte}` (placeholder), `src/app.css` (Tailwind import plus `@snipple/ui/styles`), `src/lib/messages.ts`, `src/public/icon/{16,32,48,96,128}.png` (placeholder mark), `.env.example` (`WXT_DEFAULT_SERVER_URL=http://localhost:8080`).
- Test: `apps/extension/src/manifest.test.ts`.

**Interfaces** (Produces, `src/lib/messages.ts`; both tracks build on these):
```ts
export type Capture = {
  url: string; isPost: boolean;
  platform?: string;   // slug, only for the six recognised platforms
  externalId?: string; title?: string;
  kind?: string;       // post kind slug (A-03 Slug): post, comment, video, article
  text?: string;       // caption, or post/page body
  textPartial?: true;  // text is only the page's description
  summary?: string; siteName?: string; language?: string; // web only
  author?: { name?: string; handle?: string; url?: string };
  publishedAt?: string; // ISO 8601
  thumbnailUrl?: string;
  media?: { kind: 'video' | 'audio' | 'image'; url: string }[]; // direct http(s) URLs only, ≤ 5
  frame?: string;      // data:image/jpeg;base64 of the current video frame
  restricted?: true;   // injection refused (chrome://, store pages, PDF viewer)
};
export type SaveErrorCode = 'signed_out' | 'rate_limited' | 'rejected' | 'unsupported_page'
  | 'server_unreachable' | 'server_error';
export type SaveState = { phase: 'saving'; url: string; at: number }
  | { phase: 'saved'; url: string; at: number; itemId: string; duplicate: boolean; requeued: boolean; withAudio: boolean }
  | { phase: 'error'; url: string; at: number; code: SaveErrorCode };
export type Msg =
  | { type: 'get-token' } | { type: 'sign-in-google' } | { type: 'sign-out' }
  | { type: 'connect-server'; url: string }
  | { type: 'capture'; tabId: number }
  | { type: 'save'; tabId: number; capture: Capture; note?: string; collectionId?: string };
export function send<T>(m: Msg): Promise<T>;   // browser.runtime.sendMessage, typed
```

- [ ] **Step 1: Failing test** `manifest.test.ts` reads `.output/chrome-mv3/manifest.json` and `.output/firefox-mv3/manifest.json`:
  - `built manifests have exactly the five permissions`: both have `manifest_version === 3` and sorted `permissions` equal to `['activeTab','contextMenus','identity','scripting','storage']`; neither has `content_scripts`.
  - `no build has host permissions` (D27): dev and store builds have neither `host_permissions` nor `optional_host_permissions`; the store build's missing `key` is checked in L5-09 (`test` builds without `SNIPPLE_STORE_BUILD`, as CI does, and needs no env).
  - `dev build pins ids`: Chrome `key` is a non-empty string; Firefox `browser_specific_settings.gecko.id === 'snipple@snipple.extension'` and `strict_min_version === '140.0'`.
- [ ] **Step 2:** `bun run --cwd apps/extension test` → FAIL (no build output).
- [ ] **Step 3: Implement.**
  - `package.json` scripts: `dev` = `wxt`, `dev:firefox` = `wxt -b firefox`, `build` = `wxt build && wxt build -b firefox`, `zip` = `SNIPPLE_STORE_BUILD=1 wxt zip && SNIPPLE_STORE_BUILD=1 wxt zip -b firefox`, `check-types` = `wxt prepare && svelte-check --tsconfig ./tsconfig.json --fail-on-warnings`, `test` = `wxt build && wxt build -b firefox && vitest run`, `postinstall` = `wxt prepare`. Dependencies: `@snipple/api-client` and `@snipple/ui` as `workspace:*`, plus the Tech Stack versions above (`happy-dom` as a devDependency).
  - `wxt.config.ts`: `srcDir: 'src'`, `modules: ['@wxt-dev/module-svelte']`, `manifestVersion: 3`, Tailwind through `vite: () => ({ plugins: [tailwindcss()] })`, `manifest: ({ mode }) => …` building name `snipple`, the five permissions, `action.default_title: 'Save to snipple'`, `browser_specific_settings` (Firefox; plus `data_collection_permissions` from L5-09), `key` unless `SNIPPLE_STORE_BUILD` is set. Throw at config load only when `SNIPPLE_STORE_BUILD` is set and `WXT_DEFAULT_SERVER_URL` is not; otherwise default to `http://localhost:8080`, so `bun run test` passes in CI with no env.
  - Chrome key: generate once (`openssl genrsa 2048 | openssl rsa -pubout -outform DER | base64`), commit only the public key in `wxt.config.ts`, discard the private key.
  - `vitest.config.ts` uses WXT's Vitest plugin (`WxtVitest()` from `wxt/testing`, so `fakeBrowser` and `#imports` work in tests).
- [ ] **Step 4:** `bun run --cwd apps/extension test` → PASS; `bun run --cwd apps/extension check-types` → PASS.

**Done when:** `bun run --cwd apps/extension test` passes, and `.output/chrome-mv3` loads unpacked in Chrome with no manifest warning on `chrome://extensions`.

---

### L5-02: S2 spike: what an MV3 extension can capture

Depends on: A-GATE (accounts only; no code needed) · Blocks: L5-04 · Parallel with: L5-01, L5-03 · Size: 2.5 h (time-boxed) · Features: F04

Answers architecture spike S2 for the extension. Anything not capturable falls back to URL + caption; the spike decides per platform, it does not build.

**Files:** Create `docs/research/s2-extension-capture.md`; `apps/extension/src/extract/fixtures/<platform>/{post.html,feed.html,stale.html}` (hand-written minimal HTML that copies the structure, ids and attribute names seen on real pages, with invented text: never copied captions or real usernames).

- [ ] **Step 1:** For each of Instagram, TikTok, YouTube, LinkedIn (required) and X, Reddit (selectors only), open 3 public posts (one video, one image or text, one reached by in-site navigation from a feed) in Chrome and Firefox, signed in and signed out. In DevTools (Chrome's console runs with the page's origin, like a Chrome content script), record:
  - post URL patterns and how a feed or home page differs;
  - title, text, author (name, handle, profile URL), external id, published time and thumbnail sources in order of reliability (DOM selector, JSON-LD, `og:*` meta, embedded JSON), and whether each survives in-site navigation;
  - the embedded JSON's post id field, so L5-04 can drop it when it describes another post;
  - media: the `<video>` `src` kind (`blob:` from MSE, or `https:`), whether a progressive file or an audio-only file URL appears in the DOM or embedded JSON, its size, and whether `fetch(url)` from the page succeeds (status, `Access-Control-Allow-Origin`, whether cookies or `Referer` matter);
  - whether `canvas.drawImage(video)` then `toDataURL('image/jpeg')` throws (tainted) or returns a frame.
- [ ] **Step 2:** Repeat the fetch and frame checks inside the built extension (L5-01 output, `executeScript` from the background console) in Firefox, where content-script `fetch` may run with the extension's origin: try both `fetch` and `content.fetch` (Firefox's page-origin fetch) and record which works.
- [ ] **Step 3:** Confirm a 20 MB string returns from `scripting.executeScript` in both browsers; if not, record the largest size that does (L5-05 caps audio to it).
- [ ] **Step 4:** Hypotheses to confirm or reject (not facts): Instagram reels play through MSE and expose a DASH manifest with an audio-only file in embedded JSON on hard loads only; TikTok's rehydration JSON carries `desc`, author `uniqueId`, a `playAddr` mp4 that needs the page's cookies, and a `music.playUrl` audio file; YouTube exposes no fetchable audio (signed MSE streams), only title, description and channel; LinkedIn video players carry mp4 sources in a data attribute; X plays HLS.
- [ ] **Step 5:** Write `docs/research/s2-extension-capture.md`: one table, rows = platforms, columns = post URL pattern, title / text / author / external id / published-time sources, survives navigation, media URL source, fetchable from page (Chrome / Firefox), frame capture, **audio verdict** (`yes` / `hard load only` / `no`). Where the page fetch fails, the verdict is `no` (no CDN permissions in v1; the server fetches), and the CDN origin is noted for a post-v1 revisit. Then the fixtures.

**Done when:** `docs/research/s2-extension-capture.md` has a verdict for all four required platforms and `ls apps/extension/src/extract/fixtures/*/post.html | wc -l` prints `6`.

---

### L5-03: Server connection and Google sign-in

Depends on: L5-01 · Blocks: L5-05, L5-06 · Parallel with: L5-02, L5-04 · Size: 2.5 h · Features: F04

**Files**
- Create: `apps/extension/src/lib/server.ts`, `src/lib/auth.ts` (background only), `src/lib/api.ts`; modify `src/entrypoints/background.ts` (message handlers `connect-server`, `get-token`, `sign-in-google`, `sign-out`).
- Test: `src/lib/server.test.ts`, `src/lib/auth.test.ts`, `src/boundaries.test.ts`.

**Interfaces**
- Consumes: `createApiClient(baseUrl: string, getAccessToken: () => Promise<string | null>)` and `components['schemas']['ServerConfig']` from `@snipple/api-client`.
- Produces:
```ts
// server.ts
export type ServerSettings = { baseUrl: string; config: components['schemas']['ServerConfig'] };
export function normalizeServerUrl(input: string): string;        // origin only; throws ServerError
export async function connectServer(input: string): Promise<ServerSettings>; // GET /v1/config, stores local:server
export async function getServer(): Promise<ServerSettings | null>;
export class ServerError extends Error { code: 'invalid' | 'insecure' | 'unreachable' | 'not_snipple' }
// auth.ts (background only)
export const storageAdapter: { getItem(k: string): Promise<string | null>; setItem(k: string, v: string): Promise<void>; removeItem(k: string): Promise<void> };
export async function signInWithGoogle(): Promise<void>;          // throws AuthError('cancelled' | 'failed')
export async function getAccessToken(): Promise<string | null>;
export async function signOut(): Promise<void>;
// api.ts
export function backgroundApi(s: ServerSettings): ReturnType<typeof createApiClient>; // token from auth.ts
export function popupApi(s: ServerSettings): ReturnType<typeof createApiClient>;      // token via send({type:'get-token'})
```

- [ ] **Step 1: Failing tests.**
  - `server.test.ts`: `normalizeServerUrl('snipple.example.com/')` → `'https://snipple.example.com'`; `'http://localhost:8080/'` → `'http://localhost:8080'`; `'https://x.example/app/'` → `'https://x.example'`; `'http://x.example'` throws `insecure` (plain http only for `localhost` and `127.0.0.1`); `'ftp://x.example'` throws `invalid`. `connectServer` with `fetch` stubbed to a ServerConfig JSON → returns `{baseUrl, config}` and `storage.getItem('local:server')` equals it; stubbed to `text/html` `<!doctype html>` (Caddy's SPA fallback on a non-snipple host) → `not_snipple`; JSON without `supabase_url` → `not_snipple`; `fetch` rejecting → `unreachable`.
  - `auth.test.ts` (`fakeBrowser`, `fetch` stubbed for Supabase): `storage adapter round-trips` (`setItem('k','v')`, `getItem('k') === 'v'`, `removeItem`, `getItem('k') === null`); `google sign-in exchanges the code` (`identity.getRedirectURL` → `'https://abc.chromiumapp.org/'`; `launchWebAuthFlow` resolves `'https://abc.chromiumapp.org/?code=c1'`; the authorize URL it received has `redirect_to=https://abc.chromiumapp.org/`; Supabase token endpoint called with `grant_type=pkce` and `auth_code=c1`; afterwards `getAccessToken()` → `'access-1'`); `closed auth window is cancelled` (`launchWebAuthFlow` rejects → `AuthError` code `cancelled`, `getAccessToken()` → `null`); `error in redirect fails` (`?error=access_denied` → `cancelled`); `sign out clears the session` (`getAccessToken()` → `null`).
  - `boundaries.test.ts`: `popup never imports supabase`: no file under `src/entrypoints/popup/` or `src/components/` imports `@supabase/supabase-js` or `lib/auth`.
- [ ] **Step 2:** `bun run --cwd apps/extension test` → FAIL.
- [ ] **Step 3: Implement.**
  - Storage keys: `local:server`; Supabase's own key per project (`sb-<ref>-auth-token`) through `storageAdapter` on WXT `storage` (`local:` area), so switching servers never mixes sessions.
  - Supabase client memoised per `baseUrl`: `createClient(config.supabase_url, config.supabase_anon_key, { auth: { flowType: 'pkce', storage: storageAdapter, persistSession: true, autoRefreshToken: true, detectSessionInUrl: false } })`. Supabase Auth answers CORS for any origin, so it needs no host permission.
  - Google: `signInWithOAuth({ provider: 'google', options: { redirectTo: browser.identity.getRedirectURL(), skipBrowserRedirect: true, queryParams: { prompt: 'select_account' } } })` → `launchWebAuthFlow({ url, interactive: true })` → `exchangeCodeForSession(code)`. Runs in the background because the popup closes when the auth window takes focus.
  - Connecting a different server signs out first. First run auto-connects `WXT_DEFAULT_SERVER_URL`.
  - `getAccessToken` = `(await supabase.auth.getSession()).data.session?.access_token ?? null` (refreshes when expired).
- [ ] **Step 4:** PASS. Load the dev build, print `browser.identity.getRedirectURL()` from the background console in Chrome and Firefox, and post both to the integration owner (Supabase redirect allowlist, C-01).

**Done when:** `bun run --cwd apps/extension test -- server auth boundaries` passes.

---

### L5-04: Page extractors

Depends on: L5-01, L5-02 · Blocks: L5-05 · Parallel with: L5-03 · Size: 3.25 h · Features: F04

**Files**
- Create: `apps/extension/src/extract/{index,generic,instagram,tiktok,youtube,linkedin,x,reddit,frame}.ts`, `src/lib/limits.ts`, `src/entrypoints/extract.ts` (WXT `defineUnlistedScript`; `main` returns `extract(document, new URL(location.href))`, which becomes the `executeScript` result), `src/extract/media.ts` (`fetchMedia`, self-contained so it can be passed as `executeScript({ func })`).
- Test: `src/extract/<platform>.test.ts` (one per platform, `// @vitest-environment happy-dom`), `src/lib/limits.test.ts`, `src/extract/index.test.ts`.

**Interfaces**
```ts
export function extract(doc: Document, loc: URL): Capture;          // never throws; dispatch by host
export function isPostUrl(loc: URL): boolean;
export function platformOf(host: string): 'instagram'|'tiktok'|'youtube'|'linkedin'|'x'|'reddit'|'web';
export const LIMITS: { url: 2048; title: 500; text: 200000; summary: 2000; siteName: 200; language: 35; thumbnailUrl: 2048; note: 5000; mediaHints: 5;
  audioBytes: 26214400; frameBytes: 5242880 };
export function clip(s: string | null | undefined, max: number): string | undefined; // trimmed; undefined when empty
export function fitUrl(url: string): string;                         // throws when it can't fit 2048
export function captureFrame(doc: Document): string | undefined;      // largest playing <video>, long side ≤ 1280 px, JPEG q 0.85
export async function fetchMedia(url: string, maxBytes: number): Promise<{ base64: string; type: string } | { error: 'too_large' | 'failed' }>;
```

**Rules** (pinned here; selectors and media sources come from `docs/research/s2-extension-capture.md`):
- `platformOf` strips `www.`, `m.`, `mobile.` and maps hosts exactly as A-08's `pkg/sources` adapters do, so client and server agree.
- `SavedPost` fields: the body always goes in `text` (Instagram and TikTok caption, YouTube description, Reddit self text, LinkedIn and X post body, web page body); `title` only where the platform has one (YouTube video title, Reddit post title, web `og:title`), and never a decorated one (savedpost-shape rule 4): a web `og:title` ending in ` | `, ` - `, ` – `, ` — ` or ` · ` followed by the `og:site_name` is dropped, and `document.title` is never used; the pipeline fills an empty title. `external_id` from the URL where it carries the id, in A-08's form (Instagram shortcode, TikTok video id, YouTube video id, X status id, Reddit `t3_<id>` or, for a comment permalink, `t1_<cid>`, LinkedIn `urn:li:activity:<id>`), else from the page per S2; `kind` from the URL (Instagram `/reel/`, `/reels/`, `/tv/` → `video`, `/p/` → `post`; TikTok and YouTube `video`; X and LinkedIn `post`; Reddit `post`, a comment permalink `comment`; web `article` when `og:type` is `article`, else none); `published_at` from `<time datetime>`, JSON-LD `datePublished` or `article:published_time`, kept only if `Date.parse` succeeds, sent as ISO 8601; `author.url` only if `http(s)`. Whether the server then fetches is its call (lifecycle contract: adapters without media process `text` at once).
- `web`: `author.name` from `meta[name=author]` or `article:author`; `text` from the `innerText` of the first of `article`, `main`, `[role=main]`, `body` with runs of 3+ newlines collapsed to 2; when that is empty, `og:description` or `meta[name=description]`, with `textPartial: true`. `summary` from `og:description`, else `meta[name=description]`; `siteName` from `og:site_name`; `language` from `document.documentElement.lang` when it matches `^[A-Za-z]{2,3}(-[A-Za-z0-9]{1,8})*$` (on the six platforms `lang` is the viewer's UI locale, so it is not sent there). No `platform` sent.
- `media` hints: any direct `http(s)` video, audio or image URL the page exposes for this post (`<video src>`, `<source src>`, `og:video`, embedded JSON per S2), at most 5, never `blob:` or `data:`. The fetcher may use them; the extension also tries to fetch the first `audio`, else `video`, hint as bytes (L5-05) when S2's verdict for the platform is `yes` or `hard load only`.
- `thumbnailUrl` from `og:image`, kept only if `http(s)`.
- Embedded JSON is used only when its post id equals the id in `loc`; otherwise DOM and meta only, and no `media` from it.
- On a known platform with `isPostUrl` false, return `{ url, isPost: false }` and nothing else: saving a feed URL with the feed's text helps nobody.
- Every field read is wrapped so a missing node yields `undefined`; only `textContent`/`innerText`/attribute values are read, never `innerHTML`.
- `fetchMedia` uses Firefox's `content.fetch` when it exists (page origin, per S2), else `fetch`; reads the body as a stream and aborts once `maxBytes` is exceeded.

- [ ] **Step 1: Failing tests.**
  - `index.test.ts`: `isPostUrl` true for `https://www.instagram.com/reel/C1a2B3/`, `https://www.tiktok.com/@a.b/video/7301234567890`, `https://www.youtube.com/watch?v=dQw4w9WgXcQ`, `https://youtube.com/shorts/abc123`, `https://youtu.be/dQw4w9WgXcQ`, `https://www.linkedin.com/posts/someone_topic-activity-7123-abcd`, `https://www.linkedin.com/feed/update/urn:li:activity:7123456/`, `https://x.com/someone/status/1790000000000000000`, `https://www.reddit.com/r/cooking/comments/1abcde/title/`; false for `https://www.instagram.com/`, `https://www.linkedin.com/feed/`, `https://x.com/home`, `https://www.youtube.com/`, `https://www.reddit.com/r/cooking/`. `empty document yields url only`: `extract(<empty doc>, 'https://example.com/a')` → `{ url: 'https://example.com/a', isPost: true }` with no other keys.
  - Per platform (`instagram.test.ts` etc.): fixture `post.html` at its URL → `platform` is the slug, `text` equals the fixture's invented text exactly, `author.name === 'Fixture Author'` and `author.handle === 'fixture_author'`, `external_id` equals the id in the URL in A-08's form (`reddit.test.ts`: `t3_1abcde`, and `t1_<cid>` with `kind === 'comment'` for a comment permalink; `linkedin.test.ts`: `urn:li:activity:<id>`), `kind` as the URL rule says, and no `summary`, `siteName` or `language`; `feed.html` → `isPost === false` and no `text`; `ignores embedded JSON whose id differs from the URL` (`stale.html`) → text from the DOM, no `media` from the JSON; where S2 found a media URL, `post.html` → `media[0]` equals `{ kind: 'video', url: <fixture URL> }` (or `audio`).
  - `generic.test.ts`: page with `<article>` and `<nav>` → `text` excludes the nav text and `platform` is absent; `og:title` `T` → `title === 'T'`; `og:title` `T | Example` with `og:site_name` `Example` → no `title`; `og:description` `D` → `summary === 'D'`; an empty body with `og:description` `D` → `text === 'D'` and `textPartial === true`; `og:site_name` `Example` → `siteName === 'Example'`; `<html lang="hi">` → `language === 'hi'`, `lang="not a tag!"` → absent; `og:type` `article` → `kind === 'article'`; `article:published_time` `2026-11-02T10:00:00+05:30` → `published_at === '2026-11-02T04:30:00.000Z'`, `not a date` → absent; `og:image` `javascript:x` → no `thumbnailUrl`; `media hints never carry blob: urls` (`<video src="blob:https://a.test/1">` and `<video src="https://cdn.test/v.mp4">` → `media` equals `[{ kind: 'video', url: 'https://cdn.test/v.mp4' }]`; seven `<video>` elements with `https:` sources → 5 hints).
  - `limits.test.ts`: `clip keeps within limit and drops a split surrogate` (`'a'.repeat(499) + '😀'` with max 500 → length 499, no lone surrogate); `clip('  ', 10)` → `undefined`; `long url loses query then fails` (`fitUrl` of a 2100-char URL whose path is 40 chars → origin + path, no `?`; a 2100-char path → throws).
- [ ] **Step 2:** `bun run --cwd apps/extension test -- extract limits` → FAIL.
- [ ] **Step 3:** Implement per the rules. `captureFrame` returns `undefined` on a tainted canvas (`SecurityError`) or when no `<video>` has `readyState >= 2`.
- [ ] **Step 4:** PASS. Then in the dev build, run the extractor through `executeScript` on one real post per platform in Chrome and Firefox and compare with the S2 table.

**Done when:** `bun run --cwd apps/extension test -- extract limits` passes, and the manual run returns a non-empty `text` on all six platforms in both browsers.

---

### L5-05: Save flow in the background

Depends on: L5-03, L5-04 · Blocks: L5-06, L5-07 · Parallel with: none (track A) · Size: 2.5 h · Features: F04

**Files**
- Create: `apps/extension/src/lib/save.ts`; modify `src/entrypoints/background.ts` (handlers `capture`, `save`).
- Test: `src/lib/save.test.ts`, `src/lib/save.flow.test.ts`.

**Interfaces**
- Consumes: `createItem` (`POST /v1/items`, CreateItemRequest → 201/200 CreateItemResponse), `uploadItem` (`POST /v1/items/upload`, multipart `meta` + `audio`? + `frames`?), `backgroundApi`, `extract`, `fetchMedia`, `LIMITS`, `clip`, `fitUrl`.
- Produces:
```ts
type Req = components['schemas']['CreateItemRequest'];
export type SavePlan = { kind: 'create'; body: Req } | { kind: 'upload'; meta: Req; audio: Blob; frames: Blob[] };
export function planSave(c: Capture, audio: Blob | null, frames: Blob[], extra: { note?: string; collectionId?: string }): SavePlan;
export function toSaveError(status: number | 'network'): SaveErrorCode;
export async function captureTab(tabId: number): Promise<Capture>;   // executeScript files ['/extract.js']; refusal → { url, isPost: true, restricted: true }
export async function saveTab(tabId: number, c: Capture, extra: { note?: string; collectionId?: string }): Promise<SaveState>;
export async function saveUrl(url: string, tabId: number): Promise<SaveState>;   // context menu: URL only
```
- State lives in `storage.session` key `save:<tabId>` (survives the popup closing; cleared with the browser session). Badge per tab via `browser.action.setBadgeText({ tabId, text })`: `…` saving, `✓` saved, `!` error.

**Decisions** (the lifecycle contract makes these matter):
- Audio bytes: `fetchMedia` on the first `audio` hint, else the first `video` hint, only when S2's verdict for the platform is `yes` or `hard load only`. The hints are sent either way.
- `uploadItem` only when there is audio. Frames go with the audio. Frames without audio are dropped and the save becomes `createItem`, because an upload with frames only goes straight to `process_item` and the server would never fetch the video's audio.
- Audio over `LIMITS.audioBytes` (or over the `executeScript` size S2 measured), or a frame over `LIMITS.frameBytes`, is dropped, not an error.
- An upload answered 413 or 415 is retried once as `createItem` with the same text fields.
- A capture failure or `restricted` capture still saves the tab URL with `createItem` when it is `http(s)`; other schemes end as `unsupported_page` without a request.

- [ ] **Step 1: Failing tests.**
  - `save.test.ts` (`planSave`): `create when no media` (`{url:'https://x.com/a/status/1', isPost:true, platform:'x', externalId:'1', text:'p', author:{handle:'a'}}` → `{kind:'create', body:{url, source:'extension', platform:'x', external_id:'1', text:'p', author:{handle:'a'}}}`, no other keys); `media hints pass through` (two hints → `body.media` deep-equals them, also in `meta` when uploading); `upload when audio` (1 KB audio + 1 frame → `kind 'upload'`, `frames.length === 1`, `meta.source === 'extension'`); `frames without audio become create`; `audio over 25 MB is dropped` (26214401 bytes → `create`); `frame over 5 MB is dropped`; `note and collection pass through` (`note: 'n'`, `collectionId: '6f1c…'` → `body.note === 'n'`, `body.collection_id === '6f1c…'`); `empty strings omitted` (`text: ''`, `author: {}` → no `text` or `author` key); `source fields pass through` (`kind: 'article', summary: 's', textPartial: true, siteName: 'E', language: 'hi'` → `body.kind === 'article'`, `body.summary === 's'`, `body.text_partial === true`, `body.site_name === 'E'`, `body.language === 'hi'`). `toSaveError`: 401 → `signed_out`, 429 → `rate_limited`, 400 and 422 → `rejected`, 500/502/503 → `server_error`, `'network'` → `server_unreachable`.
  - `save.flow.test.ts` (`fakeBrowser`, `fetch` stubbed, token `tok`, server `https://sb.test`): `saveUrl('https://www.instagram.com/reel/ABC/', 7)` → exactly one request `POST https://sb.test/v1/items` with header `Authorization: Bearer tok` and JSON body `{"url":"https://www.instagram.com/reel/ABC/","source":"extension"}`; `save:7` phase `saved`; badge text for tab 7 is `✓`. `upload 413 retries as createItem` → second request `POST /v1/items` with JSON. `401 sets signed_out and badge "!"`. `capture failure still saves the url` (`executeScript` rejects → one `createItem` with the tab URL). `saveUrl('javascript:alert(1)', 7)` → no request, `unsupported_page`. `multipart carries meta as text` → the upload's `FormData` has `meta` as a string that parses to the CreateItemRequest, `audio` a Blob of type `audio/mp4`, one `frames` part `image/jpeg`.
- [ ] **Step 2:** FAIL.
- [ ] **Step 3: Implement.** Multipart through openapi-fetch: `client.POST('/v1/items/upload', { body: form as never, bodySerializer: (b) => b })` so the browser sets the boundary. Base64 from `fetchMedia` becomes a `Blob` in the background. The background never logs capture fields.
- [ ] **Step 4:** PASS.

**Done when:** `bun run --cwd apps/extension test -- save` passes.

---

### L5-06: Popup

Depends on: L5-11, L5-03, L5-05 (for the live wiring; the UI codes against L5-01's types from the start) · Blocks: L5-09 · Parallel with: L5-07 (the UI starts before L5-05 lands) · Size: 2.25 h · Features: F04

**Files**
- Create: `apps/extension/src/entrypoints/popup/App.svelte` (screen switch), `src/components/{ServerForm,SignIn,Preview,Result,Hint}.svelte`, `src/lib/poll.ts`, `src/lib/status.ts`, `src/lib/links.ts`, `src/lib/platforms.ts`, `src/public/generic.svg`.
- Test: `src/lib/poll.test.ts`, `src/lib/status.test.ts`, `src/lib/links.test.ts`, `src/lib/platforms.test.ts`, `src/static.test.ts`.

**Interfaces**
```ts
export const FINAL: ItemStatus[] = ['ready','failed','needs_retry','over_quota','blocked'];
export async function pollItem(get: (id: string) => Promise<ItemDetail>, id: string,
  o?: { intervalMs?: number; timeoutMs?: number }): Promise<{ item: ItemDetail; timedOut: boolean }>; // 2000 / 180000
export function statusLine(s: ItemStatus): string;
export function openExternal(url: string): void;   // browser.tabs.create only for http(s); otherwise no-op
export function platformLabel(slug: string, list: PlatformInfo[] | null, baseUrl: string): { name: string; iconUrl: string };
// list from listPlatforms, cached in local:platforms for 24 h; icon_url resolved against baseUrl, http(s) only; unknown → { name: slug, iconUrl: bundled generic.svg }
```
- Components come from `@snipple/ui` (L5-11): `Button`, `Input`, `Card`, `Alert`, `Spinner`, with the props listed there.

**Screens** (360 px wide; every interactive element keyboard-reachable with a visible label):
1. No server stored → connect to `WXT_DEFAULT_SERVER_URL` silently; "Use a self-hosted server" opens `ServerForm` (errors: `invalid`/`insecure` "Enter an https:// address", `unreachable` "Couldn't reach that server", `not_snipple` "That address isn't a Snipple server").
2. No token → `SignIn`: one "Continue with Google" button (D26).
3. `capture` message → `restricted` with non-http(s) URL or nothing to save: `Hint` "This page can't be saved."; `isPost: false`: `Hint` "Open the post itself to save it, or right-click a post link and choose Save link to snipple."
4. `Preview`: platform icon and name (`platformLabel`), title, author (`name`, else `@handle`), first 280 characters of `text`, "Audio: from this page" when an audio or video hint is present and S2's verdict for the platform is `yes`, else "Audio: Snipple will fetch it", note (`textarea`, 5000), collection `select` (from `listCollections`; hidden if that call fails), **Save** (focused; Enter saves).
5. `Result`: reads `save:<tabId>`; when it matches the tab URL and is under 10 minutes old, shows it on reopen too. `saved` → `pollItem` while the popup is open; shows `statusLine`, title and summary when `ready`, up to 3 `related` cards (platform icon, title or URL, `author.name` or `author.handle`; click → `openExternal(card.url)`), "Open Snipple" → `openExternal(config.web_app_url)`. `duplicate` → "Already saved", `requeued` → "Saving again". `error` → an `Alert` per code: `signed_out` → back to SignIn, `rate_limited` "Too many saves; try again in a minute.", `rejected` "Snipple can't save this link.", `server_unreachable` "Couldn't reach snipple.", `server_error` "Something went wrong on the server. Try again."

- [ ] **Step 1: Failing tests.** `pollItem` with fake timers: statuses `queued`, `processing`, `ready` → resolves after 3 calls with `timedOut: false`; always `processing` → resolves at 180 s with `timedOut: true`. `statusLine`: `queued`/`fetching`/`processing` → `'Saving…'`, `ready` → `'Saved'`, `blocked` → `'Saved. Couldn't fetch the video, so the caption was kept.'`, `over_quota` → `'Saved. Over this month's limit; it will be processed after an upgrade or next month.'`, `failed` → `'Saved the link, but processing failed.'`, `needs_retry` → `'Saved the link; processing will be retried.'`. `openExternal refuses javascript: urls` (`tabs.create` not called for `javascript:alert(1)`, called for `https://a.test/x`). `no {@html} in src` (`static.test.ts` scans every `.svelte` file under `src/`). `platformLabel`: `('instagram', [{slug:'instagram', name:'Instagram', icon_url:'/platform-icons/instagram.svg'}], 'https://sb.test')` → `{ name: 'Instagram', iconUrl: 'https://sb.test/platform-icons/instagram.svg' }`; `('bluesky', same list, …)` → `{ name: 'bluesky', iconUrl: <generic> }`; list `null` (call failed) → generic; `icon_url` `javascript:x` → generic.
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS; `check-types` clean.

**Done when:** `bun run --cwd apps/extension test -- poll status links platforms static` passes and, in the dev build against stubs or the local server, a save from the popup shows "Saving…" then the result.

---

### L5-07: Context menu "Save link to Snipple"

Depends on: L5-05 · Blocks: L5-10 · Parallel with: L5-06 · Size: 0.5 h · Features: F04

**Files:** Modify `apps/extension/src/entrypoints/background.ts`; test `src/contextmenu.test.ts`.

- [ ] **Step 1: Failing tests** (`fakeBrowser`): after `runtime.onInstalled` fires, `contextMenus.create` was called once with `{ id: 'save-link', title: 'Save link to snipple', contexts: ['link'] }`; firing `contextMenus.onClicked` with `{ menuItemId: 'save-link', linkUrl: 'https://www.tiktok.com/@a/video/1' }` and tab `{ id: 3 }` calls `saveUrl('https://www.tiktok.com/@a/video/1', 3)`.
- [ ] **Step 2:** FAIL. **Step 3:** Register in `onInstalled`; the click handler calls `saveUrl`; result shows as the tab's badge and in the popup's Result screen. **Step 4:** PASS.

**Done when:** `bun run --cwd apps/extension test -- contextmenu` passes; right-clicking a link in the dev build shows the item and the badge turns `✓` against the local server or stub.

---

### L5-09: Store package

Depends on: L5-06 · Blocks: L5-10 · Parallel with: L5-07 · Size: 1.5 h · Features: F04

Store submission itself is C-08. This ticket produces what C-08 uploads.

**Files**
- Create: `apps/extension/store/chrome.md` (name, summary ≤ 132 characters, description, category Productivity, single-purpose statement, a permission-justification table, remote code "No", privacy-practices answers), `store/firefox.md` (summary ≤ 250 characters, description, categories, reviewer notes with build steps, note that the owner enters a reviewer test account in the AMO form at C-08 and never commits it), `store/privacy.md` (what the extension sends: the saved URL, title, text, the page's description, site name and language, author, publish date, media links, note, and audio and one frame when captured; the Google account email used to sign in; nothing read on pages the user doesn't save).
- Modify: `wxt.config.ts` (`zip.artifactTemplate: 'snipple-{{version}}-{{browser}}.zip'`, `zip.sourcesTemplate: 'snipple-{{version}}-sources.zip'`, `zip.sourcesRoot: '../..'`, `zip.includeSources` / `excludeSources` so the sources zip holds `apps/extension/**`, `packages/ui/**`, `packages/api-client/**`, root `package.json`, `bun.lock`, `turbo.json`, `mise.toml`, and no `node_modules`, `.output` or `.env`; Firefox `data_collection_permissions.required` per `store/privacy.md`, checked against Mozilla's category list when written).
- Test: `src/store.test.ts`.

Permission justifications (copied into `chrome.md`):

| Permission | Why |
|---|---|
| `activeTab` | Reads the post the user is looking at, only after they click the toolbar button or the menu item. |
| `scripting` | Runs the page reader in that tab at that moment; no script runs on any page otherwise. |
| `storage` | Keeps the sign-in session, the server address and the last save's status. |
| `identity` | Opens Google sign-in in a browser window. |
| `contextMenus` | Adds "Save link to Snipple" to the right-click menu on links. |

- [ ] **Step 1: Failing tests:** `every manifest permission has a justification` (each permission in `.output/chrome-mv3/manifest.json` appears in the first column of `chrome.md`'s table); `chrome summary fits` (the line after `## Summary` ≤ 132 characters); `sources zip is complete` (after `bun run zip`, the sources zip lists `packages/api-client/src/index.ts` and `apps/extension/wxt.config.ts` and no path containing `node_modules/`); `store manifest has no key` (the `manifest.json` inside `snipple-1.0.0-chrome.zip` has no `key`, no `host_permissions` and no `optional_host_permissions`).
- [ ] **Step 2:** FAIL. **Step 3:** Write the files and zip config; screenshots (1280×800) are taken in L5-10. **Step 4:** PASS.

**Done when:** `WXT_DEFAULT_SERVER_URL=https://snipple.example bun run --cwd apps/extension zip && ls apps/extension/.output/*.zip` lists `snipple-1.0.0-chrome.zip`, `snipple-1.0.0-firefox.zip`, `snipple-1.0.0-sources.zip`.

---

### L5-11: `packages/ui` components (moved from Lane 4b as L4B-01, D49)

Depends on: A-GATE · Blocks: L5-01, L5-06, Lane 4b L4B-04 · Parallel with: L5-02 · Size: 1.5 h · Features: none (shared UI; the web app and this extension both import it)

**Files**
- Modify: `packages/ui/package.json` (deps `bits-ui` 2.24.1, `class-variance-authority`; peer deps `svelte` 5.60.2, `@lucide/svelte` 1.91.0; devDeps `svelte-check` 4.8.0, `typescript`; script `check-types` = `svelte-check --tsconfig ./tsconfig.json --fail-on-warnings`; exports `.` → `./src/index.ts` with the `svelte` condition, `./styles` → `./src/styles/index.css`, as kip), `packages/ui/src/index.ts`, `packages/ui/src/styles/tokens.css` (the Marker tokens from `docs/brand/colour.md` "Tokens" as `light-dark()` pairs, named as there: `--color-surface-page`, `--color-surface-raised`, `--color-text-primary`, `--color-text-secondary`, `--color-line`, `--color-action-primary-bg`, `--color-action-primary-text`, `--color-mark`, `--color-highlight-bg`, `--color-highlight-text`, `--color-accent-text`, `--color-focus-ring`, `--color-danger`; components use only these, never kip's palette names; D50; plus the type from `docs/brand/type.md`: `--font-sans` Hanken Grotesk with Noto Sans Devanagari as fallback, and the size steps as `--text-*` from that file's web column; no quote-card fonts, since neither the web app nor the popup draws the quote card; D52), `packages/ui/README.md`, `packages/ui/AGENTS.md` (kip's, `@repo/ui` → `@snipple/ui`; the spinner line becomes "Loading boxes are skeletons; `Spinner` is only for a pending button or a short wait under a button").
- Create: `src/components/button/button-variants.ts`, `src/components/button/button.svelte`, `src/components/input/input-variants.ts`, `src/components/input/input.svelte`, `src/components/card/card-variants.ts`, `src/components/card/card.svelte`, `src/components/alert/alert-variants.ts`, `src/components/alert/alert.svelte`, `src/components/spinner/spinner.svelte`.

**Interfaces** (Produces; the popup and the web app import exactly these)
```ts
export { buttonVariants } // variant: "primary" | "outline" | "ghost" | "danger"; size: "sm" | "default" | "lg"
export { default as Button } // props: { variant?, size?, busy?: boolean, href?: string, class?: string, children: Snippet } & HTMLButtonAttributes; renders <a> when href is set
export { inputVariants }   // kip's 48 px field; also used on <select> and <textarea>
export { default as Input } // props: { value?: string ($bindable), invalid?: boolean, class?: string } & HTMLInputAttributes; aria-invalid when invalid
export { cardVariants }    // padding: "sm" | "default"; 1px border-border, rounded-xl, bg-surface-raised
export { default as Card } // props: { padding?, class?: string, children: Snippet }; a <section>
export { alertVariants }   // tone: "info" | "success" | "error"
export { default as Alert } // props: { tone, children }; role="alert" for error, role="status" otherwise
export { default as Spinner } // props: { class?: string, label?: string }; LoaderCircle + animate-spin motion-reduce:animate-none; aria-hidden unless label
```
- "Toast" is `Alert` shown inline where the action happened; the popup uses `Alert` for its toasts (kip has no toast component; neither popup nor web needs a toast queue).
- Kip files to follow: `packages/ui/AGENTS.md`, `README.md`, `src/styles/{tokens,base,index}.css`, `src/components/{button,input}/*-variants.ts` (same paths in `kip/packages/ui`); `Spinner` from kip's inline `LoaderCircle` in `modules/chat/chat-page.svelte`.
- `bits-ui` stays a dependency for the first dialog a screen needs; no v1 web screen needs one (deletion confirms by typing `DELETE`), so no wrapper is written now.

- [ ] Step 1: Write the export lines in `src/index.ts` first and run `bun run --cwd packages/ui check-types` → FAIL (the component files don't exist yet).
- [ ] Step 2: Write the variants (copy kip's `buttonVariants`/`inputVariants`, add `ghost` = `text-primary-100 hover:bg-hover`, `danger` = `bg-danger text-on-danger hover:opacity-90`), `button.svelte` (busy → `disabled`, `aria-busy="true"`, `Spinner` before the label, label kept), `input.svelte`, `card.svelte`, `alert.svelte`, `spinner.svelte`. Class merging is Svelte 5's `class={[...]}`; no `tailwind-merge`.
- [ ] Step 3: README: usage snippet; "Apps import `@snipple/ui/styles` once after Tailwind and add `@source \"<path to>/packages/ui/src\"`" (kip `globals.css`).
- [ ] Step 4: `check-types` → PASS. Post the export list to Lane 4b.

**Done when:** `bun run --cwd packages/ui check-types` exits 0 and `grep -c "export" packages/ui/src/index.ts` ≥ 9.

---

### L5-10: Lane done check

Depends on: L5-01 … L5-07, L5-09, L5-11, C-01 staging (Google on, redirect URLs added) (day 2 morning) · Blocks: C-02 · Size: 1 h · Features: F04

Roadmap: "Chrome and Firefox builds save with captions (and audio where the page allows)".

- [ ] **Step 1 (fakes, any time):** `bun run --cwd apps/extension check-types && bun run --cwd apps/extension test` → all green, including the manifest, save-flow and store tests.
- [ ] **Step 2 (fakes):** the store zips from L5-09's Done-when exist.
- [ ] **Step 3 (staging, day 2 morning):** dev builds with `WXT_DEFAULT_SERVER_URL=https://<staging-domain>`; load `.output/chrome-mv3` unpacked in Chrome and `.output/firefox-mv3/manifest.json` as a temporary add-on in Firefox. In each browser: sign in with Google; save one public Instagram reel, TikTok video, YouTube video, LinkedIn post, X post, Reddit post and article page from the popup, and one link through the context menu. For each item:
  `curl -s -H "Authorization: Bearer $TOKEN" https://<staging-domain>/v1/items/<id> | jq '{source, platform, external_id, author, status, caption: (.caption // "" | length), transcript: (.transcript // "" | length)}'`
  expects `source: "extension"`, the right `platform` slug, `external_id` and `author` set where S2 found them, `caption` (where the server stores `text`) > 0, and for every platform with S2 audio verdict `yes`: the popup said "Audio: from this page" and `transcript` > 0 once `ready`. (`$TOKEN`: a staging test account's access token from the background console; never committed.)
- [ ] **Step 4:** Append a "Day-2 results" table (platform × browser: caption ✓/✗, audio from page ✓/✗/n.a.) to `docs/research/s2-extension-capture.md`; take two 1280×800 screenshots (preview, result) into `apps/extension/store/`.
- [ ] **Step 5:** If C-01 did not merge Lane 1, run Step 3 at C-02 instead and say so in the team channel.

**Done when:** Steps 1-2 pass, and the Step 3 table shows every platform saved with text in both browsers and audio on each platform S2 marked `yes`.

Verified elsewhere instead: Google sign-in with the store-assigned Chrome ID (C-04 step 3 redirect URLs), store submissions (C-08), how well the server summarises and transcribes what the extension sent (Lane 1, C-03), over-quota display with real billing (C-03 path 4).

---

## Contract changes requested

None. The earlier requests are settled: CORS for extension origins is in A-07 (D27), `happy-dom` is approved (D29), and A-03 pins `uploadItem` `meta` as a text form field holding JSON.

## Decisions (README)

The user answered this plan's open questions on 2026-12-13; README lists them.

| # | Decision | Effect on this plan |
|---|---|---|
| D26 | Google is the only sign-in in the extension for v1 | L5-08 (email code) dropped; `SignIn` has one button; no email template change |
| D27 | The server sends CORS headers to `chrome-extension://` and `moz-extension://` origins (A-07, `TestCORSExtensionOnly`); no host permissions. No media-CDN permissions in v1: where the in-page fetch fails, the server fetches the audio | Manifests carry only the five permissions in every build (L5-01 test); self-hosted servers need no permission prompt; S2 marks such platforms `no` |
| D28 | The popup previews, then saves on **Save** | Note and collection go into the same `createItem` (L5-06) |
| D29 | `happy-dom` approved as a test-only dependency | L5-04's fixture tests run in Vitest |

Also pinned in Phase A since the draft: decision 34 (`CreateItemRequest` is `SavedPost` plus `source`, `thumbnail_url`, `note`, `collection_id`; `GET /v1/platforms`; `ItemCard.author` is an object); package name `@snipple/ui`; `ServerConfig.web_app_url` (the popup's "Open Snipple"); frames-only uploads are for image posts. The extension never sends a frames-only upload in v1 (L5-05: frames go only with audio), so it stays within that rule.
