---
id: L4B-04
title: "Sign-in, auth callback, session guard, sign-out"
lane: lane-4b-web
size_h: 2.0
waits_for: [L5-11, L4B-03]
blocks: [L4B-08, L4B-10, L4B-11, L4B-12, L4B-13, L4B-14, L4B-15]
features: []
---

# L4B-04: Sign-in, auth callback, session guard, sign-out

## Why

People sign in to the web app with Google or an email link, and the app keeps signed-out people out of private pages. It must never become a phishing hop: the `next` redirect only goes to paths on our own site.

## What it must do

- `/sign-in`: "Continue with Google"; an email field and "Email me a sign-in link"; after sending: "Check your email for a sign-in link. Open it in this browser.". A signed-in visitor goes straight to `safeNext(next)`.
- `safeNext` returns `"/"` unless `next` starts with `/` and not `//` or `/\` after decoding once; a malformed escape (`decodeURIComponent` throws) also gives `"/"`.
- `/auth/callback` reads `code`, calls `exchangeCodeForSession`, then replaces the URL with `safeNext(next)`. On failure it shows `callbackError` text and a "Back to sign-in" link.
- `callbackError` copy:
  - an `error_description` param: "Sign-in didn't work: <description as text>." (one trailing `.` on the description is dropped first, so it never ends in `..`); `?error_description=Email+link+is+invalid` gives exactly "Sign-in didn't work: Email link is invalid."
  - an exchange error mentioning `code verifier`: "Open the link in the same browser you asked for it in."
  - any other exchange error: "That sign-in link has expired or was already used. Ask for a new one."
- `(app)/+layout.ts` and `sign-in/+page.ts` get the runtime with `loadRuntime()` (L4B-03). `(app)/+layout.ts` redirects to `/sign-in?next=<path+query>` (307) when there is no session.
- When `loadRuntime` fails it throws a 503 carrying `errorMessage`, and the root `routes/+error.svelte` shows a full-page `Alert tone="error"` with that message and "Try again" (`location.reload()`; no redirect loop). The same page answers an unknown URL (status 404) with "This page doesn't exist." and a "Go to Snipple" link to `/`. L4B-15's root route reuses it.
- `(shell)/+layout.svelte` shows an app bar: Search (`/`), Import (`/import`), Settings (`/settings`), Sign out. Sign out calls `signOut()`, then `goto("/sign-in")`.
- `signOut` signs out locally and clears the query cache. A 401 from any query or mutation signs out and goes to `/sign-in?next=<current page>`. The handler lives in `query-client.ts` and loads `signOut` with a dynamic `import("./sign-out.ts")`, because `sign-out.ts` imports `queryClient` (no import cycle).

## Gives

- `safe-next.ts`: `safeNext`.
- `modules/auth/lib/auth.ts`: `callbackUrl`, `signInWithGoogle`, `sendMagicLink`, `callbackError`.
- `sign-out.ts`: `signOut`.
- Routes `/sign-in`, `/auth/callback`, the `(app)` session guard (returns `{ rt }`) and the `(shell)` layout with `app-bar.svelte`.
- `routes/+error.svelte`: the full-page error with "Try again" (used by every route whose load calls `loadRuntime`).

## Uses

- `getRuntime`, `loadRuntime`, `Runtime`, `ApiError`, `errorMessage` from L4B-03.
- `queryClient` from L4B-02.
- `Button`, `Input` (`inputVariants`), `Alert`, `Spinner` from L5-11.
- Supabase Auth (Google and magic link), local Supabase for the manual check.

## Out of scope

- The MCP consent page that reuses this guard: L4B-11.
- Settings and the pages behind the app bar links: L4B-05a, L4B-05b, L4B-07, L4B-08; the root route `/` (landing or Find): L4B-15.
- Resetting analytics on sign-out: L4B-14.

## Done when

`bun run --cwd apps/web test -- safe-next auth && bun run --cwd apps/web check-types` passes.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) (Review Focus 1 and 4)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Auth", "Web app (`apps/web`, SvelteKit)"; decision 21.
- [docs/brand/voice.md](../../brand/voice.md) "Tone rules"; [docs/brand/design-language.md](../../brand/design-language.md) "Page rules"; [docs/brand/journeys.md](../../brand/journeys.md) "Web (`snipple.caygnus.com`)".
