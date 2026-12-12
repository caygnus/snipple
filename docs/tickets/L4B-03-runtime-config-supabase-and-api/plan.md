# L4B-03: Runtime: config, Supabase and API clients Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Runtime: config, Supabase and API clients

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-03: Runtime: config, Supabase and API clients

Depends on: L4B-02 · Blocks: L4B-04, L4B-05a, L4B-07, L4B-13, L4B-15 · Parallel with: none · Size: 1.5 h · Features: none (P6)

**Files**
- Create: `apps/web/src/lib/runtime.ts`, `apps/web/src/lib/runtime.test.ts`, `apps/web/src/lib/api-error.ts`, `apps/web/src/lib/api-error.test.ts`, `apps/web/src/lib/platforms.ts`, `apps/web/src/lib/platforms.test.ts`, `apps/web/src/lib/safe-href.ts`, `apps/web/src/lib/safe-href.test.ts` (used by search, item, import and settings).
- Modify: `apps/web/vite.config.ts` (dev-only `configureServer` middleware: when `SNIPPLE_DEV_CONFIG=1`, answer `GET /v1/config` with `{supabase_url: process.env.API_URL, supabase_anon_key: process.env.ANON_KEY, telegram_bot_username: process.env.SNIPPLE_DEV_TELEGRAM_BOT (key omitted when unset), web_app_url: "http://localhost:5173", billing_enabled: false, upgrade_enabled: false, push_enabled: false, play_url: "", mcp_url: "http://localhost:8080/mcp", version: "dev"}`; comment `shortcut: stands in for Lane 7's getConfig (L7-10) on day 1, delete in L4B-13`). Run it as `eval "$(supabase status -o env)" && SNIPPLE_DEV_CONFIG=1 bun run --cwd apps/web dev`; `supabase status -o env` prints `API_URL` and `ANON_KEY`, which is why the middleware reads those names. Add the command to the README's "Use it".

**Interfaces**
```ts
// runtime.ts
export type ServerConfig = components["schemas"]["ServerConfig"];
export type ApiClient = ReturnType<typeof createApiClient>;
export type Runtime = { serverUrl: string; config: ServerConfig; api: ApiClient; supabase: SupabaseClient };
export function getRuntime(): Promise<Runtime>; // memoised promise; serverUrl = location.origin; config = await unwrap(createApiClient(location.origin, async () => null).GET("/v1/config")), then createClient (PKCE options above) and the real createApiClient(serverUrl, getAccessToken); on rejection the memo is cleared (`memo = undefined`) before rethrowing, so the next call retries
export function loadRuntime(): Promise<Runtime>; // for route load functions: try { return await getRuntime() } catch (e) { error(503, errorMessage(e)) } (error from @sveltejs/kit; the root +error.svelte from L4B-04 renders it)
export function resetRuntime(): void; // tests only

// api-error.ts
export class ApiError extends Error { constructor(public status: number, public code: string, message: string) }
export function unwrap<T>(p: Promise<{ data?: T; error?: unknown; response: Response }>): Promise<T>; // call as unwrap(api.GET(...)); awaits p; a rejection (openapi-fetch throws TypeError on network failure) → ApiError(0, "network", "Network request failed"); !response.ok → ApiError(response.status, error.code ?? "unknown", error.message ?? response.statusText); else data
export function errorMessage(e: unknown): string; // a non-ApiError → "Something went wrong. Try again."

// safe-href.ts
export function safeHref(url: string | null | undefined): string | undefined; // http/https only

// platforms.ts
export const PLATFORM_SLUG = /^[a-z0-9][a-z0-9-]{0,39}$/;
export const platformsQuery: (rt: Runtime) => CreateQueryOptions<PlatformInfo[]>; // listPlatforms, staleTime Infinity
export function platformInfo(list: PlatformInfo[] | undefined, slug: string, serverUrl: string): { slug: string; name: string; iconUrl?: string };
// icon_url resolved against serverUrl, kept only if safeHref allows it; unknown slug → { name: slug, iconUrl: undefined } (generic icon)
export function authorLabel(a: Author | undefined): string | undefined; // "Name (@handle)", "Name", "@handle", or undefined
```
- `errorMessage` copy: status 0 → "Can't reach the server. Check your connection."; 429 → "Too many requests. Wait a minute and try again."; 501 → "This isn't ready on this server yet."; ≥ 500 → "Something went wrong on the server. Try again."; other 4xx → the body's `message` (server-written; rendered as text); not an `ApiError` → "Something went wrong. Try again.".
- `getAccessToken` passed to `createApiClient`: `async () => (await supabase.auth.getSession()).data.session?.access_token ?? null` (supabase-js refreshes an expired token there).

- [ ] Step 1: Failing tests. `runtime.test.ts` (stub `location.origin` = `https://a.example`): `getRuntime requests /v1/config once` (stub `fetch` returning a ServerConfig; two `getRuntime()` calls → one fetch to `https://a.example/v1/config`, `config.supabase_url` passed through); `getRuntime rejects with ApiError on 501`; `getRuntime retries after a rejection` (fetch answers 501 then a ServerConfig: the first call rejects, the second resolves, fetch called twice); `loadRuntime throws a 503 with the message` (fetch answers 501 → rejects with an object whose `status` is 503 and `body.message` is "This isn't ready on this server yet."). `platforms.test.ts`: `platformInfo([{slug: "instagram", name: "Instagram", icon_url: "/platform-icons/instagram.svg"}], "instagram", "https://a.example")` → `{ name: "Instagram", iconUrl: "https://a.example/platform-icons/instagram.svg" }`; `platformInfo(list, "mastodon", …)` → `{ name: "mastodon", iconUrl: undefined }`; an `icon_url` of `javascript:x` → `iconUrl: undefined`; `safe-href.test.ts`: `https://instagram.com/p/abc` kept; `http://x.com/a` kept; `javascript:alert(1)`, `JAVASCRIPT:alert(1)`, `data:text/html,x`, `vbscript:x`, `//evil.com`, `""`, `null` → `undefined`. `authorLabel({name: "Asha", handle: "asha"})` = `"Asha (@asha)"`, `({handle: "asha"})` = `"@asha"`, `({})` and `undefined` → `undefined`. `api-error.test.ts`: `unwrap` rejects with `ApiError` with `status 409`, `code "no_customer"` from a 409 body; `unwrap(Promise.reject(new TypeError("Failed to fetch")))` rejects with `ApiError` `status 0`, `code "network"`; `unwrap` of a 200 resolves to `data`; `errorMessage` returns each string above for 0, 429, 501, 503, `"name taken"` for a 409 whose message is `"name taken"`, and "Something went wrong. Try again." for `new Error("x")`.
- [ ] Step 2: `bun run --cwd apps/web test` → FAIL.
- [ ] Step 3: Implement.
- [ ] Step 4: PASS.

**Done when:** `bun run --cwd apps/web test -- runtime api-error platforms safe-href` passes.
