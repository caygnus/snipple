# L5-01: Scaffold, manifest and builds Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Scaffold, manifest and builds

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md) ("Global Constraints" apply to this ticket).

---

### L5-01: Scaffold, manifest and builds

Depends on: A-GATE, L5-11 · Blocks: L5-02, L5-03a, L5-04a, L5-06, L5-10 · Parallel with: L5-02 Step 1 (browser checks, no code) · Size: 1.5 h · Features: F04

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
  | { phase: 'saved'; url: string; at: number; itemId: string; savedAt: string; // savedAt = CreateItemResponse.item.saved_at
      duplicate: boolean; requeued: boolean; withAudio: boolean }            // CreateItemResponse.restored is ignored: a restored item reads as a new save
  | { phase: 'error'; url: string; at: number; code: SaveErrorCode };
export type Msg =
  | { type: 'get-token' } | { type: 'sign-in-google' } | { type: 'sign-out' }
  | { type: 'connect-server'; url?: string }   // no url: connect the default server only if none is stored (L5-03a ensureServer)
  | { type: 'capture'; tabId: number }
  | { type: 'save'; tabId: number; capture: Capture; note?: string; collectionId?: string };
export type ConnectReply = { ok: true } | { ok: false; code: 'invalid' | 'insecure' | 'unreachable' | 'not_snipple' };
export type SignInReply = { ok: true } | { ok: false; code: 'cancelled' | 'failed' };
// Errors never cross a message as thrown objects: handlers reply with these shapes.
export function send<T>(m: Msg): Promise<T>;   // browser.runtime.sendMessage, typed
```

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) `manifest.test.ts` reads `.output/chrome-mv3/manifest.json` and `.output/firefox-mv3/manifest.json`:
  - `built manifests have exactly the five permissions`: both have `manifest_version === 3` and sorted `permissions` equal to `['activeTab','contextMenus','identity','scripting','storage']`; neither has `content_scripts`.
  - `no build has host permissions` (D27): the dev builds have neither `host_permissions` nor `optional_host_permissions`; the store build's missing `key` is checked in L5-09 (`test` builds without `SNIPPLE_STORE_BUILD`, as CI does, and needs no env).
  - `dev build pins ids`: Chrome `key` is a non-empty string; Firefox `browser_specific_settings.gecko.id === 'snipple@snipple.extension'` and `strict_min_version === '140.0'`.
- [ ] **Step 2:** `bun run --cwd apps/extension test` → FAIL (no build output).
- [ ] **Step 3: Implement.**
  - `package.json`: `"version": "1.0.0"` (L5-09's zip names read it); scripts: `dev` = `wxt`, `dev:firefox` = `wxt -b firefox`, `build` = `wxt build && wxt build -b firefox`, `zip` = `SNIPPLE_STORE_BUILD=1 wxt zip && SNIPPLE_STORE_BUILD=1 wxt zip -b firefox`, `check-types` = `wxt prepare && svelte-check --tsconfig ./tsconfig.json --fail-on-warnings`, `test` = `wxt build && wxt build -b firefox && vitest run`, `postinstall` = `wxt prepare`. Dependencies: `@snipple/api-client` and `@snipple/ui` as `workspace:*`, plus the Tech Stack versions above (`happy-dom` as a devDependency).
  - `wxt.config.ts`: `srcDir: 'src'`, `modules: ['@wxt-dev/module-svelte']`, `manifestVersion: 3`, Tailwind through `vite: () => ({ plugins: [tailwindcss()] })`, `manifest: ({ mode }) => …` building `name: 'Snipple'`, the five permissions, `action.default_title: 'Save to Snipple'`, `browser_specific_settings.gecko` (Firefox; L5-01 omits `data_collection_permissions`, L5-09 adds it), `key` unless `SNIPPLE_STORE_BUILD` is set. `outDirTemplate: '{{browser}}-mv{{manifestVersion}}{{modeSuffix}}' + (process.env.SNIPPLE_STORE_BUILD ? '-store' : '')`, so `wxt zip` builds into `.output/chrome-mv3-store` and `.output/firefox-mv3-store` and never replaces `.output/chrome-mv3`, which this ticket's tests read (zips still land in `.output/`). Throw at config load only when `SNIPPLE_STORE_BUILD` is set and `WXT_DEFAULT_SERVER_URL` is not; otherwise default to `http://localhost:8080`, so `bun run test` passes in CI with no env.
  - Chrome key: generate once (`openssl genrsa 2048 | openssl rsa -pubout -outform DER | base64`), commit only the public key in `wxt.config.ts`, discard the private key.
  - `vitest.config.ts` uses WXT's Vitest plugin (`WxtVitest()` from `wxt/testing`, so `fakeBrowser` and `#imports` work in tests).
- [ ] **Step 4:** `bun run --cwd apps/extension test` → PASS; `bun run --cwd apps/extension check-types` → PASS.

**Done when:** `bun run --cwd apps/extension test` passes, and `.output/chrome-mv3` loads unpacked in Chrome with no manifest warning on `chrome://extensions`.
