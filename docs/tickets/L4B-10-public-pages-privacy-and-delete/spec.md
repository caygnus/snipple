---
id: L4B-10
title: "Public pages: `/privacy` and `/delete-account`"
lane: lane-4b-web
size_h: 1.5
waits_for: [L4B-04, L4B-09]
blocks: [L4B-13, L4B-14]
features: [F16]
---

# L4B-10: Public pages: `/privacy` and `/delete-account`

## Why

Google Play needs a privacy policy page and a web page where anyone can delete their account. Both are prerendered so they open without JavaScript for store reviewers. Deletion offers the export first, so nobody loses their saves by accident.

## What it must do

- `/privacy` (prerendered): placeholder heading "Privacy policy" and "The policy is published with the first release." C-08 writes the real text in the same file.
- `/delete-account` (prerendered, reachable signed out). Static part: "Delete your Snipple account", the steps (1 sign in, 2 download your data, 3 type DELETE), and: "All your saves, notes, folders and imports, your Telegram link, apps you connected through MCP, and your sign-in. A paid subscription is cancelled. This can't be undone."
- Interactive part (`delete-flow.svelte`, mounted in the browser only):
  - no session: "Sign in to continue" links to `/sign-in?next=/delete-account`;
  - signed in: shows the email, the export buttons first ("Download your data first"), then a `DELETE` field and a danger button enabled only when `canDelete`;
  - calls `deleteMe({ confirm: "DELETE" })`; 204: `signOut()` and "Your account is deleted.";
  - error: `deleteErrorMessage`, button enabled again.
- `canDelete` is true only when the trimmed text is exactly `DELETE`.
- `deleteErrorMessage`: 502 gives "We couldn't finish deleting your account. Nothing is half-deleted on your side; try again in a minute."; anything else gives `errorMessage`.
- `/privacy` and `/delete-account` link to each other.

## Gives

- `modules/account/lib/delete.ts`: `DeleteStep`, `canDelete`, `deleteErrorMessage`.
- `modules/legal/privacy-page.svelte` (C-08 fills it), `modules/legal/components/legal-article.svelte`.
- Routes `(public)/privacy` and `(public)/delete-account`; build files `build/privacy.html`, `build/delete-account.html`.

## Uses

- `export-buttons.svelte` from L4B-09.
- `signOut` and the sign-in page from L4B-04; `getRuntime`, `errorMessage`, `ApiError` from L4B-03.
- `deleteMe` and `getMe` from L7-10.
- `Button` (`danger`), `Input`, `Alert` from L5-11.

## Out of scope

- The privacy policy text, which must name PostHog: C-08.
- Server-side deletion and cancelling the subscription: L7-10, L7-08.
- The `delete_account` tap and analytics reset after deletion: L4B-14.

## Done when

`bun run --cwd apps/web test -- delete && bun run --cwd apps/web build && grep -q "Privacy policy" apps/web/build/privacy.html` exits 0.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Account deletion", "Product analytics, errors and flags (PostHog)"; decisions 12, 37.
- [docs/brand/journeys.md](../../brand/journeys.md) "Web (`snipple.caygnus.com`)"; [docs/brand/voice.md](../../brand/voice.md) "Tone rules".
