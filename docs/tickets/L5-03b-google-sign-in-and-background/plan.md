# L5-03b: Google sign-in and background messages Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Google sign-in and background messages (part 2 of 2 of L5-03 "Server connection and Google sign-in")

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md) ("Global Constraints" apply to this ticket).

---

### L5-03b: Google sign-in and background messages

Split from L5-03 (auth, background API client, message handlers, boundary test). Depends on: L5-03a · Blocks: L5-05b, L5-06, L5-10 · Parallel with: L5-02, L5-04a, L5-04b, L5-04c, L5-05a · Size: 1.75 h · Features: F04

**Files**
- Create: `apps/extension/src/lib/auth.ts` (background only), `src/lib/api.ts` (background only), `src/lib/handlers.ts`; modify `src/entrypoints/background.ts` (wire `handleMessage`).
- Test: `src/lib/auth.test.ts`, `src/lib/handlers.test.ts`, `src/boundaries.test.ts`.

**Interfaces**
- Consumes: L5-03a's `server.ts`; `createApiClient` from `@snipple/api-client`; `Msg`, `ConnectReply`, `SignInReply` from L5-01.
- Produces:
```ts
// auth.ts (background only)
export class AuthError extends Error { code: 'cancelled' | 'failed' }
export const storageAdapter: { getItem(k: string): Promise<string | null>; setItem(k: string, v: string): Promise<void>; removeItem(k: string): Promise<void> };
export async function signInWithGoogle(): Promise<void>;          // throws AuthError
export async function getAccessToken(): Promise<string | null>;
export async function signOut(): Promise<void>;
export async function switchServer(input: string): Promise<ServerSettings>; // different baseUrl → signOut() first, then connectServer
// api.ts (background only)
export function backgroundApi(s: ServerSettings): ReturnType<typeof createApiClient>; // token from getAccessToken
// handlers.ts
export async function handleMessage(m: Msg): Promise<unknown>;
//   connect-server {url}  → switchServer(url)  → ConnectReply ({ ok: false, code } from ServerError)
//   connect-server {}     → ensureServer()     → ConnectReply
//   get-token             → ensureServer(), then getAccessToken() → string | null
//   sign-in-google        → ensureServer(), then signInWithGoogle() → SignInReply ({ ok: false, code } from AuthError)
//   sign-out              → signOut() → { ok: true }
//   capture, save         → added by L5-05b
```
- `background.ts`: `browser.runtime.onMessage.addListener((m, _sender, sendResponse) => { handleMessage(m as Msg).then(sendResponse); return true; })` (Chrome needs `sendResponse` plus `return true` for an async reply).

- [ ] **Step 1: proposed tests (written only when asked, each justified in the PR).**
  - `auth.test.ts` (`fakeBrowser`, `fetch` stubbed for Supabase, `local:server` seeded with `{ baseUrl: 'https://a.test', config: { supabase_url: 'https://aref.supabase.co', supabase_anon_key: 'k', … } }`): `storage adapter round-trips` (`setItem('k','v')`, `getItem('k') === 'v'`, `removeItem`, `getItem('k') === null`); `google sign-in exchanges the code` (`identity.getRedirectURL` → `'https://abc.chromiumapp.org/'`; `launchWebAuthFlow` resolves `'https://abc.chromiumapp.org/?code=c1'`; the authorize URL it received has `redirect_to=https://abc.chromiumapp.org/`; Supabase token endpoint called with `grant_type=pkce` and `auth_code=c1`; afterwards `getAccessToken()` → `'access-1'`); `closed auth window is cancelled` (`launchWebAuthFlow` rejects → `AuthError` code `cancelled`, `getAccessToken()` → `null`); `error in redirect fails` (`?error=access_denied` → `cancelled`); `sign out clears the session` (`getAccessToken()` → `null`); `connecting another server signs out first` (signed in on `a.test`, `switchServer('https://b.test')` with `/v1/config` stubbed → the `sb-aref-auth-token` key is gone from storage and `local:server.baseUrl === 'https://b.test'`); `same server keeps the session` (`switchServer('https://a.test/')` → `getAccessToken()` still `'access-1'`).
  - `handlers.test.ts` (`fakeBrowser`, `vi.mock('./auth')`): `get-token message returns the token` (`getAccessToken` mocked to `'tok'` → reply `'tok'`); `sign-out message signs out` (`signOut` called once, reply `{ ok: true }`); `connect-server message replies with the code` (`{ type: 'connect-server', url: 'ftp://x' }` → `{ ok: false, code: 'invalid' }`); `connect-server without url ensures the default` (empty storage → one `GET http://localhost:8080/v1/config`, reply `{ ok: true }`); `sign-in cancel replies cancelled` (`signInWithGoogle` rejects `AuthError('cancelled')` → `{ ok: false, code: 'cancelled' }`).
  - `boundaries.test.ts`: `popup never imports supabase`: starting at `src/entrypoints/popup/main.ts`, follow every static `import … from` / `import(…)` whose specifier is relative or starts with `@/` or `~/` (WXT's `srcDir` aliases), resolving `.ts`, `.svelte`, `/index.ts`; no visited file imports `@supabase/supabase-js`, and no visited path is `src/lib/auth.ts` or `src/lib/api.ts`. A second case seeds a temp popup file that imports `../../lib/api` through one intermediate file and expects the walk to report it (proves the walk is transitive).
- [ ] **Step 2:** `bun run --cwd apps/extension test -- auth boundaries handlers` → FAIL.
- [ ] **Step 3: Implement.**
  - Supabase's own key per project (`sb-<ref>-auth-token`) through `storageAdapter` on WXT `storage` (`local:` area), so switching servers never mixes sessions.
  - Supabase client memoised per `baseUrl`: `createClient(config.supabase_url, config.supabase_anon_key, { auth: { flowType: 'pkce', storage: storageAdapter, persistSession: true, autoRefreshToken: true, detectSessionInUrl: false } })`. Supabase Auth answers CORS for any origin, so it needs no host permission.
  - Google: `signInWithOAuth({ provider: 'google', options: { redirectTo: browser.identity.getRedirectURL(), skipBrowserRedirect: true, queryParams: { prompt: 'select_account' } } })` → `launchWebAuthFlow({ url, interactive: true })` → `exchangeCodeForSession(code)`. Runs in the background because the popup closes when the auth window takes focus.
  - `switchServer`: `const next = normalizeServerUrl(input); const prev = await getServer(); if (prev && prev.baseUrl !== next) await signOut(); return connectServer(next);`
  - `getAccessToken` = `(await supabase.auth.getSession()).data.session?.access_token ?? null` (refreshes when expired); `null` when no server is stored.
- [ ] **Step 4:** PASS. Load the dev build, print `browser.identity.getRedirectURL()` from the background console in Chrome and Firefox, and post both to the integration owner (Supabase redirect allowlist, C-01).

**Done when:** `bun run --cwd apps/extension test -- auth boundaries handlers` passes.
