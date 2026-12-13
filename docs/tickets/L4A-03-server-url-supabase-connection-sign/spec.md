---
id: L4A-03
title: "Server URL, Supabase connection, sign-in"
lane: lane-4a-android
size_h: 2.0
waits_for: [L4A-02]
blocks: [L4A-11, L4A-13a, L4A-14, L4A-16]
features: []
---

# L4A-03: Server URL, Supabase connection, sign-in

## Why

People need to get into the app: with Google in one tap or an email link, on the hosted server or their own. This ticket connects to a server, signs the person in, opens the app from links, and adds the Welcome screen that earns the sign-in.

## What it must do

- The user types only a server URL; `GET /v1/config` gives the Supabase URL and key. `ServerConnection.connect` saves the URL and config only on success, then builds the Supabase client (scheme `snipple`, host `auth`, PKCE).
- `ServerUrl.normalize`: adds `https://`, drops a trailing `/` and `/v1`; refuses `ftp://` and blanks; allows `http://` only when asked.
- A failed connect on the server screen says "No Snipple server answered at that address". Changing server signs out of the old one first.
- Google sign-in sends Google the SHA-256 hex of the nonce and Supabase the raw nonce (Review Focus 3).
- Magic link: OTP with redirect `snipple://auth`; a link opened on another device says "Open the link on this phone".
- Sign-out calls `beforeSignOut()` first, then signs out; falls back to local sign-out if the server call fails. `forgetLocally()` clears saved config except `server_url`.
- Deep links: `snipple://item/<item id>`, `snipple://digest[/<digest id>]`, `snipple://auth`, and the App Link `https://snipple.caygnus.com/items/<item id>` (D41); anything else opens Home. `LinkIntent` reads the link from `intent.data` or from push extras.
- Manifest: `MainActivity` `singleTask` with a `snipple` VIEW filter and an `autoVerify` https filter on `${appLinkHost}`, `pathPrefix="/items/"`.
- Debug-only shortcut: when `getConfig` answers 501, use `DEBUG_SUPABASE_*` with billing and push off (removed in L4A-16).
- Welcome before Sign in (D47): "Saving is easy. Finding is Snipple.", one quote-card example, "No passwords to your apps, ever". Sign in shows Google first, email link second, "Using your own server?" last and small.

## Gives

- `ServerUrl.normalize`, `ServerConnection` (`config`, `connect`, `supabase()`), `ServerConfig` + `ConfigApi`, `ServerSettings`.
- `AuthRepository` (`signedIn`, `signInWithGoogle`, `sendMagicLink`, `linkReturned`, `accessToken`, `refresh`, `signOut`, `forgetLocally`), with a `beforeSignOut` hook.
- `LinkTarget` (`Home`, `Item`, `Digest`, `Auth`, `parse`), `LinkIntent.from`, `PendingLinks`.
- `SignInRoute`, `SignInScreen`, `ServerScreen`, Welcome screen.

## Uses

- `ApiClient`, fixtures (`server_config.json`) from L4A-02; `BuildConfig` fields and `Links` from L4A-01.

## Out of scope

- Push unregister on sign-out: the hook is filled by L4A-11. Analytics `identify`/`reset`: L4A-14.
- Start and Pin Snipple: L4A-04a. Removing the debug shortcut: L4A-16. Settings' server row: L4A-13.

## Done when

the Step 2 command passes, and the debug build signs in by magic link against local Supabase on a real phone.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4a "Global Constraints" (deep links) and "Review Focus" item 3 (nonce).
- `docs/architecture.md`: "Auth", "Android app (`apps/android`, Kotlin + Jetpack Compose)"; decision 43.
- `docs/plans/README.md`: P6, D25, D41, D47.
- `docs/brand/journeys.md` (J1, J2; Welcome and Sign in in "Page map" → "Android"), `docs/brand/voice.md` ("Onboarding (first screen)"), `docs/brand/colour.md`, `docs/brand/type.md`.
