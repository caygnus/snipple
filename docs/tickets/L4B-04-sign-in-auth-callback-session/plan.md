# L4B-04: Sign-in, auth callback, session guard, sign-out Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Sign-in, auth callback, session guard, sign-out

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-04: Sign-in, auth callback, session guard, sign-out

Depends on: L5-11 (Lane 5), L4B-03 · Blocks: L4B-08, L4B-10, L4B-11, L4B-12, L4B-13, L4B-14, L4B-15 · Parallel with: L4B-05a, L4B-05b, L4B-07 · Size: 2 h · Features: none

**Files**
- Create: `apps/web/src/lib/safe-next.ts`, `apps/web/src/lib/safe-next.test.ts`, `apps/web/src/lib/sign-out.ts`, `apps/web/src/modules/auth/sign-in-page.svelte`, `apps/web/src/modules/auth/callback-page.svelte`, `apps/web/src/modules/auth/lib/auth.ts`, `apps/web/src/modules/auth/lib/auth.test.ts`, `apps/web/src/modules/auth/components/google-icon.svelte`, `apps/web/src/routes/sign-in/+page.ts`, `apps/web/src/routes/sign-in/+page.svelte`, `apps/web/src/routes/auth/callback/+page.svelte`, `apps/web/src/routes/(app)/+layout.ts`, `apps/web/src/routes/(app)/(shell)/+layout.svelte`, `apps/web/src/lib/components/app-bar.svelte`, `apps/web/src/routes/+error.svelte`.
- Modify: `apps/web/src/lib/query-client.ts` (401 handler on both caches).

**Interfaces**
```ts
export function safeNext(next: string | null): string; // "/" unless next starts with "/" and not "//" or "/\\" after decoding once; "/" when decodeURIComponent throws
export function callbackUrl(origin: string, next: string): string; // `${origin}/auth/callback?next=${encodeURIComponent(safeNext(next))}`
export function signInWithGoogle(rt: Runtime, next: string): Promise<void>; // supabase.auth.signInWithOAuth({ provider: "google", options: { redirectTo: callbackUrl(...) } })
export function sendMagicLink(rt: Runtime, email: string, next: string): Promise<void>; // supabase.auth.signInWithOtp({ email, options: { emailRedirectTo: callbackUrl(...) } })
export function callbackError(params: URLSearchParams, exchangeError?: { message: string }): string | null;
export function signOut(): Promise<void>; // supabase.auth.signOut({ scope: "local" }), queryClient.clear()
```
- `/sign-in` (kip's page): "Continue with Google"; an email field and "Email me a sign-in link" (`inputVariants`, `Button busy`); after sending: "Check your email for a sign-in link. Open it in this browser.". `+page.ts` sends a signed-in user to `safeNext(next)`.
- `/auth/callback`: reads `code`, calls `supabase.auth.exchangeCodeForSession(code)`, then `goto(safeNext(next), { replaceState: true })`; on failure shows `callbackError` text and a "Back to sign-in" link.
- `callbackError` copy: an `error_description` param → `"Sign-in didn't work: " + description.replace(/\.$/, "") + "."` (text); an exchange error whose message mentions `code verifier` → "Open the link in the same browser you asked for it in."; any other exchange error → "That sign-in link has expired or was already used. Ask for a new one."
- `(app)/+layout.ts`: `const rt = await loadRuntime(); const { data } = await rt.supabase.auth.getSession(); if (!data.session) redirect(307, "/sign-in?next=" + encodeURIComponent(url.pathname + url.search));` returns `{ rt }`. `sign-in/+page.ts` also starts with `await loadRuntime()`.
- `routes/+error.svelte` (reads `page` from `$app/state`): `page.status === 404` → `<h1>` "This page doesn't exist." and a link "Go to Snipple" to `/`; any other status → full-page `Alert tone="error"` with `page.error?.message` (the `errorMessage` text `loadRuntime` put there) and a `Button` "Try again" whose click is `location.reload()` (a fresh load re-runs `getRuntime`; no redirect, so no loop).
- `query-client.ts`: `const on401 = async (e: Error) => { if (!(e instanceof ApiError) || e.status !== 401) return; const { signOut } = await import("./sign-out.ts"); await signOut(); await goto("/sign-in?next=" + encodeURIComponent(location.pathname + location.search)); };` passed as `new QueryCache({ onError: on401 })` and `new MutationCache({ onError: on401 })` (the dynamic import breaks the cycle: `sign-out.ts` imports `queryClient`).
- `(shell)/+layout.svelte`: `app-bar.svelte` with links Search (`/`), Import (`/import`), Settings (`/settings`), and a Sign out button: `await signOut(); await goto("/sign-in");`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR). `safe-next.test.ts`: `safeNext("/settings?x=1")` = `"/settings?x=1"`; `"/oauth/consent?authorization_id=abc"` kept; `null`, `""`, `"//evil.com"`, `"/\\evil.com"`, `"https://evil.com"`, `"javascript:alert(1)"`, `"/%2F%2Fevil.com"`, `"evil.com"`, `"/%E0%A4%A"` (malformed escape) → `"/"`. `auth.test.ts`: `callbackUrl("https://a.example", "//evil.com")` = `"https://a.example/auth/callback?next=%2F"`; `callbackError(new URLSearchParams("error_description=Email+link+is+invalid"))` = `"Sign-in didn't work: Email link is invalid."`; `("error_description=Link+expired.")` = `"Sign-in didn't work: Link expired."` (no double period); an exchange error `"invalid request: both auth code and code verifier should be non-empty"` → `"Open the link in the same browser you asked for it in."`; `"invalid flow state"` → `"That sign-in link has expired or was already used. Ask for a new one."`; `null` when neither is present.
- [ ] Step 2: FAIL. Step 3: Implement. Step 4: PASS; by hand against local Supabase (`supabase start`, Inbucket at `http://127.0.0.1:54324`): magic link round trip lands on `/settings` when started from `/sign-in?next=/settings`.

**Done when:** `bun run --cwd apps/web test -- safe-next auth && bun run --cwd apps/web check-types` passes.
