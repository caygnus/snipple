# L4B-08: Settings: timezone, digest, Telegram, usage Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Settings: timezone, digest, Telegram, usage

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-08: Settings: timezone, digest, Telegram, usage

Depends on: L4B-04 · Blocks: L4B-09, L4B-13, L4B-14 · Parallel with: L4B-05a, L4B-05b, L4B-06, L4B-07 · Size: 1.5 h · Features: F13, F01

**Files**
- Create: `apps/web/src/lib/me.ts`, `apps/web/src/modules/settings/settings-page.svelte`, `apps/web/src/modules/settings/components/telegram-card.svelte`, `apps/web/src/modules/settings/components/digest-card.svelte`, `apps/web/src/modules/settings/lib/settings.ts`, `apps/web/src/modules/settings/lib/settings.test.ts`, `apps/web/src/routes/(app)/(shell)/settings/+page.svelte`.

**Interfaces**
```ts
export const DAYS: readonly string[]; // index = Me.digest.day, 0 = Sunday … 6 = Saturday
export function hourLabel(h: number): string; // Intl, hour only, e.g. "9 AM" in en-US
export function browserTimezone(): string;    // Intl.DateTimeFormat().resolvedOptions().timeZone
export function timezoneOptions(current: string): string[]; // Intl.supportedValuesOf("timeZone"), plus current if missing
export function telegramPollInterval(code: TelegramLinkCode | null, linked: boolean, now: number): number | false; // 3000 while a code is unexpired and not linked
export function usageRows(u: Usage): { label: string; text: string }[]; // rows Saves, Audio, Asks (no ai_tokens row); "12 of 100"; audio minutes = Math.ceil(audio_seconds / 60), limit / 60 → "4 of 60 min"; a -1 limit → "<used> (unlimited)", audio "<min> min (unlimited)"

// lib/me.ts
export const meQuery = (rt: Runtime) => ({ queryKey: ["me"] as const, queryFn: () => unwrap(rt.api.GET("/v1/me")) }); // also used by L4B-14's guard
```
- Switches (digest enabled, auto-file; L4B-14 adds "Share usage data"): native `<label><input type="checkbox" role="switch" bind:checked> <text></label>`, styled with tokens in the page; no `packages/ui` component.
- "Auto-file new saves into folders" switch (D46) in `settings-page.svelte`: `checked = me.auto_file`; change → `updateMe({ auto_file })` → `queryClient.setQueryData(["me"], returnedMe)`; error → `Alert tone="error"` with `errorMessage`.
- Timezone: select over `timezoneOptions`; when `me.timezone` differs from `browserTimezone()`, a "Use <browser zone>" button. Saves through `updateMe({ timezone })`; 422 → "That timezone isn't recognised." Cache set from the returned `Me`.
- Digest: enabled toggle, day select (`DAYS`), hour select (0-23, `hourLabel`) → `updateMe({ digest: {...} })`. Note under it: "The web app has no notifications. Your digest goes to Telegram and the Android app." When `!me.telegram_linked`: "Link Telegram below to get it here."
- Telegram card (hidden when `config.telegram_bot_username` is absent): linked → "Linked" + "Unlink"; Unlink shows an inline confirm (decision 50) "Unlink Telegram? Your digest stops going there." with `Button variant="danger"` "Unlink" and `Button variant="outline"` "Cancel"; confirm → `unlinkTelegram`, then `queryClient.invalidateQueries({ queryKey: ["me"] })`; not linked → "Link Telegram" → `createTelegramLinkCode` → shows `code` in `<code>`, an "Open Telegram" link to `safeHref(deep_link)`, "Or send /start <code> to @<bot_username>", "Expires at <time>" (`new Intl.DateTimeFormat(undefined, { timeStyle: "short" }).format(new Date(expires_at))`); `getMe` refetches on `telegramPollInterval` and the card flips to "Linked" when `telegram_linked` turns true.
- Usage: `usageRows(me.usage)` for the month (shown on every server; self-host shows "unlimited").
- Links at the bottom: "Download or delete your data" → `/delete-account`; privacy → `/privacy`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`settings.test.ts`): `DAYS[0]` = `"Sunday"`, `DAYS[6]` = `"Saturday"`; `usageRows({ saves: 12, audio_seconds: 240, asks: 3, ai_tokens: 9, month: "2026-12", limits: { saves: 100, audio_seconds: 3600, asks: -1 } })` → `[{label: "Saves", text: "12 of 100"}, {label: "Audio", text: "4 of 60 min"}, {label: "Asks", text: "3 (unlimited)"}]` (exactly three rows); with `audio_seconds: 90` the Audio text is `"2 of 60 min"`; with `limits.audio_seconds: -1` and `audio_seconds: 90` it is `"2 min (unlimited)"`; `telegramPollInterval(code expiring in 60 s, false, now)` = 3000, `(expired code, false, now)` = `false`, `(code, true, now)` = `false`, `(null, false, now)` = `false`; `timezoneOptions("Mars/Base")` contains `"Mars/Base"` and `"Europe/London"` (not `Asia/Kolkata`: V8's `Intl.supportedValuesOf("timeZone")` lists the CLDR name `Asia/Calcutta`); `timezoneOptions("Europe/London")` contains `"Europe/London"` once.
- [ ] Step 2: FAIL. Step 3: Implement. Step 4: PASS.

**Done when:** `bun run --cwd apps/web test -- settings && bun run --cwd apps/web check-types` passes.
