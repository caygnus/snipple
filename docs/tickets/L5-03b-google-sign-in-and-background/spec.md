---
id: L5-03b
title: "Google sign-in and background messages"
lane: lane-5-extension
size_h: 1.75
waits_for: [L5-03a]
blocks: [L5-05b, L5-06, L5-10]
features: [F04]
split_from: L5-03
---

# L5-03b: Google sign-in and background messages

## Why

The extension must know who the user is. Sign-in is Google only in v1, run from the background so the popup closing doesn't break it, and only the background holds the Supabase session so two contexts never race a refresh token.

## What it must do

- One Supabase client per `baseUrl`, PKCE flow, session stored through `storageAdapter` on WXT `storage` (`local:` area) under Supabase's own per-project key, so servers never mix sessions.
- Google sign-in: `signInWithOAuth` with `redirectTo: browser.identity.getRedirectURL()`, `skipBrowserRedirect: true`, `prompt: 'select_account'` → `launchWebAuthFlow` → `exchangeCodeForSession(code)`.
- A closed auth window or `?error=` in the redirect → `AuthError` `cancelled`; other failures → `failed`.
- `getAccessToken` returns the current access token (refreshing when expired) or `null`.
- `switchServer(input)`: connecting a different server signs out of the current one first; the same server keeps the session.
- `handleMessage` in `src/lib/handlers.ts` answers `connect-server` (with `url`: `switchServer`; without: `ensureServer`), `get-token`, `sign-in-google`, `sign-out`, replying `ConnectReply` / `SignInReply` instead of throwing. `background.ts` wires it to `runtime.onMessage` with `sendResponse` and `return true`.
- Only the background creates a Supabase client. Nothing reachable from `src/entrypoints/popup/main.ts`, followed through every import, imports `@supabase/supabase-js`, `lib/auth` or `lib/api` (test `popup never imports supabase`).
- Print `browser.identity.getRedirectURL()` in Chrome and Firefox from the dev build and post both to the integration owner.

## Gives

- `auth.ts` (background only): `storageAdapter`, `signInWithGoogle`, `getAccessToken`, `signOut`, `switchServer`, `AuthError` (`code: 'cancelled' | 'failed'`).
- `api.ts` (background only): `backgroundApi(s)`, token from `auth.ts`.
- `handlers.ts`: `handleMessage(m: Msg)`, which L5-05b extends with `capture` and `save`.
- The two redirect URLs for the Supabase allowlist (C-01, C-04).

## Uses

- `ServerSettings`, `normalizeServerUrl`, `connectServer`, `getServer`, `ensureServer`, `ServerError` from L5-03a.
- `createApiClient` from `@snipple/api-client` (A-03); Supabase Auth through `@supabase/supabase-js`; tests stub `fetch`.
- `Msg`, `ConnectReply`, `SignInReply` and the WXT project from L5-01.

## Out of scope

- The popup's sign-in screen and server form (L5-06).
- Email sign-in (dropped, D26; L5-08 was removed).
- Adding the redirect URLs to Supabase (C-01 staging, C-04 production).

## Done when

`bun run --cwd apps/extension test -- auth boundaries handlers` passes.

## Read first

- Lane overview: [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md` "Auth" and "Tools and packages (final, 2026-12-13)" > "Browser extension (`apps/extension`)".
- `docs/plans/README.md` D26, D27, P9.
