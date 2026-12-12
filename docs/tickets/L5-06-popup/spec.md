---
id: L5-06
title: "Popup"
lane: lane-5-extension
size_h: 2.5
waits_for: [L5-11, L5-01, L5-03a, L5-03b, L5-05a, L5-05b]
blocks: [L5-09, L5-10]
features: [F04]
---

# L5-06: Popup

## Why

The popup is what the user sees: it previews what the extension read from the page, saves on **Save** (D28), and then shows "Saved" and the last 3 saves (`docs/brand/journeys.md`, J10 and "Extension and Telegram"). It is a view only; the background does the work.

## What it must do

- 360 px wide; every control reachable by keyboard with a visible label.
- On open, send `{ type: 'connect-server' }` (no `url`) and wait: the background connects `WXT_DEFAULT_SERVER_URL` silently if no server is stored (L5-03a `ensureServer`). The popup never imports `connectServer`, `lib/auth` or `lib/api`; it reads the server with `getServer` and calls the API through `popupApi` (L5-03a).
- No token: `SignIn` with one "Continue with Google" button (D26) and, last and small (J1), a "Use a self-hosted server" link that opens `ServerForm`. `ServerForm` sends `{ type: 'connect-server', url }` and shows per `ConnectReply.code`: `invalid`/`insecure` "Enter an https:// address", `unreachable` "Couldn't reach that server", `not_snipple` "That address isn't a Snipple server".
- Sign-in replies: `cancelled` → stay on `SignIn`, no message; `failed` → `Alert` "Couldn't sign in with Google. Try again."
- Signed in: a footer "Sign out" button sends `{ type: 'sign-out' }` and returns to `SignIn`.
- Nothing to save (a `restricted` capture whose URL is not `http(s)`): `Hint` "This page can't be saved."; a feed (`isPost: false`): `Hint` "Open the post itself to save it, or right-click a post link and choose Save link to Snipple." A `restricted` capture with an `http(s)` URL goes to `Preview` with the URL only.
- `Preview`: platform icon and name, title (else the URL), author (`name`, else `@handle`), first 280 characters of `text`, "Audio: from this page" when `wantsAudio(capture)` (L5-05a, the rule the save uses) else "Audio: Snipple will fetch it", a note `<textarea>` (5000) and a folder `<select>` from `listCollections` (hidden if that call fails), both styled with `class={inputVariants()}` (L5-11 has no textarea or select component), and **Save** (focused; Enter saves).
- `Result`: reads `save:<tabId>`; shown on reopen when its `url` matches the tab URL and it is under 10 minutes old (a context-menu save stores the link's URL, so it never shows here; L5-07). As soon as the save returns, the line `statusLine(status)` (every status gives a line starting "Saved") and the last 3 saves: `listItems` with `limit: 3` (the server's default order, newest first), each card a click → `openExternal`. While open, `pollItem` every 2 s up to 180 s updates the line, shows title and summary when `ready`, and refetches the last 3 once when the poll ends. "Open Snipple" → `config.web_app_url`. `duplicate` → `duplicateLine(savedAt)` ("You saved this on 3 March", voice.md); `requeued` → "Saving again"; `restored` is shown as a new save.
- Errors: `signed_out` → back to SignIn; `rate_limited` "Too many saves; try again in a minute."; `rejected` "Snipple can't save this link."; `server_unreachable` "Couldn't reach Snipple."; `server_error` "Something went wrong on the server. Try again."; `unsupported_page` "This page can't be saved."
- `statusLine` copy exactly as the plan's Step 1.
- `openExternal` opens only `http:`/`https:` URLs. No `{@html}` in any `.svelte` file under `src/`.
- `platformLabel`: names and icons from `listPlatforms`, cached in `local:platforms` for 24 h; `icon_url` resolved against the server, `http(s)` only; unknown or failed → slug as name and the bundled `generic.svg`.

## Gives

- `poll.ts` (`FINAL`, `pollItem`), `status.ts` (`statusLine`, `duplicateLine`), `links.ts` (`openExternal`), `platforms.ts` (`platformLabel`); the popup screens.

## Uses

- `Button`, `Input`, `inputVariants`, `Card`, `Alert`, `Spinner` from `@snipple/ui` (L5-11).
- `Msg`, `send`, `Capture`, `SaveState`, `ConnectReply`, `SignInReply` from L5-01; `getServer`, `ServerSettings`, `popupApi` from L5-03a; the `connect-server`, `get-token`, `sign-in-google`, `sign-out` handlers from L5-03b; `wantsAudio` from L5-05a; the `capture` and `save` handlers and `save:<tabId>` from L5-05b.
- `getItem` and `listItems` (Lane 1), `listPlatforms` (Lane 2), `listCollections` (Lane 6), `ServerConfig.web_app_url` (P6).

## Out of scope

- Capture, upload and badge logic (L5-05b); the context menu (L5-07); store listing and screenshots (L5-09, L5-10).
- Component tests for the screens: the manual Done-when run covers them (no `@testing-library/svelte` in v1).

## Done when

`bun run --cwd apps/extension test -- poll status links platforms static boundaries` passes and, in the dev build against stubs or the local server, a save from the popup shows "Saved" and the last 3 saves, and "Sign out" returns to "Continue with Google".

## Read first

- Lane overview: [docs/plans/lane-5-extension.md](../../plans/lane-5-extension.md)
- Plan: [plan.md](plan.md)
- Brand: [docs/brand/voice.md](../../brand/voice.md) "Tone rules", "Words" and "Share-sheet toast", [docs/brand/journeys.md](../../brand/journeys.md) J1 and "Extension and Telegram", [docs/brand/design-language.md](../../brand/design-language.md), [docs/brand/colour.md](../../brand/colour.md).
- `docs/architecture.md` "Platform-neutral data layer" (decision 34), "Folders and auto-filing"; decisions 21 and 49.
- `docs/plans/README.md` D26, D28, D49, P6, P9.
