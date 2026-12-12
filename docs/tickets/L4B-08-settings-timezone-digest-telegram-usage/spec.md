---
id: L4B-08
title: "Settings: timezone, digest, Telegram, usage"
lane: lane-4b-web
size_h: 1.5
waits_for: [L4B-04]
blocks: [L4B-09, L4B-13, L4B-14]
features: [F13, F01]
---

# L4B-08: Settings: timezone, digest, Telegram, usage

## Why

Web users get their weekly digest on Telegram, since the web app has no notifications. Settings lets them set the digest day, hour and timezone, link Telegram, see the month's usage, and turn auto-filing into folders on or off.

## What it must do

- `getMe` is read through `meQuery(rt)` (`lib/me.ts`, query key `["me"]`), which L4B-14's session guard reuses; every `updateMe` sets that cache from the returned `Me`.
- Switches (digest enabled, auto-file, and L4B-14's "Share usage data") are a native `<input type="checkbox" role="switch">` with a `<label>`, styled with tokens in the page. No `packages/ui` component: L5-11 ships none and a checkbox is enough.
- Timezone select over every IANA zone (plus the current one if missing). When `me.timezone` differs from the browser's, a "Use <browser zone>" button. Saves via `updateMe({ timezone })`; 422: "That timezone isn't recognised." Cache set from the returned `Me`.
- Digest: enabled toggle, day select (`DAYS`, 0 = Sunday), hour select 0-23 (`hourLabel`, e.g. "9 AM"), saved via `updateMe({ digest })`.
- Note under the digest: "The web app has no notifications. Your digest goes to Telegram and the Android app." When Telegram is not linked: "Link Telegram below to get it here."
- Telegram card, hidden when `config.telegram_bot_username` is absent:
  - linked: "Linked" and "Unlink". Unlink asks first (decision 50: a destructive action carries a word and a confirm step): it shows "Unlink Telegram? Your digest stops going there." with "Unlink" (danger) and "Cancel"; confirming calls `unlinkTelegram`, then refetches `getMe`;
  - not linked: "Link Telegram" calls `createTelegramLinkCode`, shows the code in `<code>`, an "Open Telegram" link to `safeHref(deep_link)`, "Or send /start <code> to @<bot_username>", "Expires at <time>" (`<time>` = `new Intl.DateTimeFormat(undefined, { timeStyle: "short" }).format(new Date(expires_at))`).
  - `getMe` refetches every 3000 ms while a code is unexpired and not linked; the card flips to "Linked".
- Usage rows for the month, labels "Saves", "Audio", "Asks" (no row for `ai_tokens`): "12 of 100", "4 of 60 min" (seconds to minutes rounded up, so 90 s is "2"); a -1 limit gives "<used> (unlimited)" ("<used> min (unlimited)" for audio).
- "Auto-file new saves into folders" switch (D46) in `settings-page.svelte`, checked from `me.auto_file`; toggling calls `updateMe({ auto_file })` and sets the cache from the returned `Me`.
- Links at the bottom: "Download or delete your data" to `/delete-account`; privacy to `/privacy`.

## Gives

- `modules/settings/lib/settings.ts`: `DAYS`, `hourLabel`, `browserTimezone`, `timezoneOptions`, `telegramPollInterval`, `usageRows`.
- `lib/me.ts`: `meQuery`.
- `modules/settings/settings-page.svelte`, `components/telegram-card.svelte`, `components/digest-card.svelte`, route `routes/(app)/(shell)/settings/+page.svelte`.

## Uses

- The session guard and `(shell)` layout from L4B-04; `getRuntime`, `unwrap`, `safeHref`, `errorMessage` from L4B-03.
- `getMe`, `updateMe` (incl. `auto_file`) from L7-10; `createTelegramLinkCode`, `unlinkTelegram` from L3-02; `Me`, `Usage`, `TelegramLinkCode` types from A-03.
- Components from L5-11.

## Out of scope

- Export buttons and the billing card: L4B-09.
- `/privacy` and `/delete-account` pages: L4B-10.
- The "Share usage data" switch: L4B-14.
- Digest view and reminders on web (D21).

## Done when

`bun run --cwd apps/web test -- settings && bun run --cwd apps/web check-types` passes.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Resurfacing", "Telegram bot (inside the worker)", "Folders and auto-filing", "Billing and quotas (hosted only)"; decision 47.
- [docs/plans/README.md](../../plans/README.md): D21, D46.
- [docs/brand/voice.md](../../brand/voice.md) "Tone rules"; [docs/brand/design-language.md](../../brand/design-language.md) "Page rules".
