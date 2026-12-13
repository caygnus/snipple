# L5-06: Popup Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Popup

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md) ("Global Constraints" apply to this ticket).

---

### L5-06: Popup

Depends on: L5-11, L5-01, L5-03a, L5-03b, L5-05a, L5-05b (for the live wiring; the UI codes against L5-01's types from the start) · Blocks: L5-09, L5-10 · Parallel with: L5-07 (the UI starts before L5-05b lands) · Size: 2.5 h · Features: F04

**Files**
- Create: `apps/extension/src/entrypoints/popup/App.svelte` (screen switch), `src/components/{ServerForm,SignIn,Preview,Result,Hint}.svelte`, `src/lib/poll.ts`, `src/lib/status.ts`, `src/lib/links.ts`, `src/lib/platforms.ts`, `src/public/generic.svg`.
- Test: `src/lib/poll.test.ts`, `src/lib/status.test.ts`, `src/lib/links.test.ts`, `src/lib/platforms.test.ts`, `src/static.test.ts`. L5-03b's `boundaries.test.ts` must stay green with the real popup.

**Interfaces**
```ts
export const FINAL: ItemStatus[] = ['ready','failed','needs_retry','over_quota','blocked'];
export async function pollItem(get: (id: string) => Promise<ItemDetail>, id: string,
  o?: { intervalMs?: number; timeoutMs?: number }): Promise<{ item: ItemDetail; timedOut: boolean }>; // 2000 / 180000
export function statusLine(s: ItemStatus): string;
export function duplicateLine(savedAt: string): string;  // 'You saved this on ' + new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'long' }).format(new Date(savedAt))
export function openExternal(url: string): void;   // browser.tabs.create only for http(s); otherwise no-op
export function platformLabel(slug: string, list: PlatformInfo[] | null, baseUrl: string): { name: string; iconUrl: string };
// list from listPlatforms, cached in local:platforms for 24 h; icon_url resolved against baseUrl, http(s) only; unknown → { name: slug, iconUrl: bundled generic.svg }
```
- Components come from `@snipple/ui` (L5-11): `Button`, `Input`, `Card`, `Alert`, `Spinner`, with the props listed there. The note `<textarea>` and folder `<select>` are native elements with `class={inputVariants()}`.
- Imports allowed in the popup: `lib/messages`, `lib/server` (`getServer`), `lib/popup-api`, `lib/audio`, and this ticket's `lib/*`; never `lib/auth`, `lib/api`, `lib/save` or `@supabase/supabase-js` (L5-03b's walk checks it).

**Screens** (360 px wide; every interactive element keyboard-reachable with a visible label):
1. On open: `await send<ConnectReply>({ type: 'connect-server' })`, then `getServer()`. A failed reply (default server unreachable) shows `ServerForm` with the reply's copy.
2. No token (`send<string | null>({ type: 'get-token' })` → `null`) → `SignIn`: one "Continue with Google" button (D26) sending `sign-in-google`; reply `{ ok: false, code: 'failed' }` → `Alert` (error) "Couldn't sign in with Google. Try again."; `cancelled` → no message. Below it, small and last (journeys.md J1): a "Use a self-hosted server" link → `ServerForm` (sends `{ type: 'connect-server', url }`; errors by `ConnectReply.code`: `invalid`/`insecure` "Enter an https:// address", `unreachable` "Couldn't reach that server", `not_snipple` "That address isn't a Snipple server"; success → `SignIn`).
3. Signed in, every screen: a footer `Button` (`variant="ghost"`, `size="sm"`) "Sign out" → `send({ type: 'sign-out' })` → `SignIn`.
4. `capture` message → `restricted` with a non-`http(s)` URL: `Hint` "This page can't be saved."; `isPost: false`: `Hint` "Open the post itself to save it, or right-click a post link and choose Save link to Snipple."; `restricted` with an `http(s)` URL: `Preview` showing the URL only.
5. `Preview`: platform icon and name (`platformLabel`), title (else the URL), author (`name`, else `@handle`), first 280 characters of `text`, "Audio: from this page" when `wantsAudio(capture)` (L5-05a) else "Audio: Snipple will fetch it", note (`<textarea maxlength="5000">`), folder `<select>` (from `listCollections`; hidden if that call fails), **Save** (focused; Enter saves).
6. `Result`: reads `save:<tabId>`; when its `url` matches the tab URL and it is under 10 minutes old, shows it on reopen too (a context-menu save stores the link URL, so it never matches; L5-07). `saved` → at once the line `statusLine(status)` ("Saved" while processing; journeys.md), or `duplicateLine(savedAt)` when `duplicate`, or "Saving again" when `requeued`; `restored` is not read (shown as a new save); and the last 3 saves from `listItems({ limit: 3 })` (no `sort`: the server's default, newest first) as cards (platform icon, title or URL, `author.name` or `author.handle`; click → `openExternal(card.url)`); `pollItem` while the popup is open updates the line, shows title and summary when `ready`, and refetches the last 3 once when it resolves; "Open Snipple" → `openExternal(config.web_app_url)`. `error` → an `Alert` per code: `signed_out` → back to SignIn, `rate_limited` "Too many saves; try again in a minute.", `rejected` "Snipple can't save this link.", `server_unreachable` "Couldn't reach Snipple.", `server_error` "Something went wrong on the server. Try again.", `unsupported_page` "This page can't be saved."

- [ ] **Step 1: proposed tests (written only when asked, each justified in the PR).** `pollItem` with fake timers: statuses `queued`, `processing`, `ready` → resolves after 3 calls with `timedOut: false`; always `processing` → resolves at 180 s with `timedOut: true`. `statusLine`: `queued`/`fetching`/`processing` → `'Saved'`, `ready` → `'Saved'`, `blocked` → `'Saved. Couldn't fetch the video, so the caption was kept.'`, `over_quota` → `'Saved. Over this month's limit; it will be processed after an upgrade or next month.'`, `failed` → `'Saved the link, but processing failed.'`, `needs_retry` → `'Saved the link; processing will be retried.'`. `duplicateLine('2026-03-03T12:00:00Z')` → `'You saved this on 3 March'`. `openExternal refuses javascript: urls` (`tabs.create` not called for `javascript:alert(1)`, called for `https://a.test/x`). `no {@html} in src` (`static.test.ts` scans every `.svelte` file under `src/`). `platformLabel`: `('instagram', [{slug:'instagram', name:'Instagram', icon_url:'/platform-icons/instagram.svg'}], 'https://sb.test')` → `{ name: 'Instagram', iconUrl: 'https://sb.test/platform-icons/instagram.svg' }`; `('bluesky', same list, …)` → `{ name: 'bluesky', iconUrl: <generic> }`; list `null` (call failed) → generic; `icon_url` `javascript:x` → generic.
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS (including `boundaries`); `check-types` clean.

**Done when:** `bun run --cwd apps/extension test -- poll status links platforms static boundaries` passes and, in the dev build against stubs or the local server, a save from the popup shows "Saved" and the last 3 saves, and "Sign out" returns to "Continue with Google".
