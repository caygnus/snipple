---
id: L4B-14
title: "PostHog: page views, taps, errors, 'Share usage data'"
lane: lane-4b-web
size_h: 1.5
waits_for: [L4B-04, L4B-05a, L4B-05b, L4B-06, L4B-07, L4B-08, L4B-09, L4B-10, L4B-11, L4B-15]
blocks: [L4B-13]
features: []
---

# L4B-14: PostHog: page views, taps, errors, "Share usage data"

## Why

The team needs to see which pages people use, which buttons they tap and which errors they hit, to fix Snipple. Nothing a person saves or searches may reach PostHog, and they can turn it off in Settings (decision 35).

## What it must do

- `initAnalytics(config, signedIn)` runs once in `getRuntime`, after `getConfig` and after reading the Supabase session; it does nothing when `posthog_key` is absent. Options exactly as in the lane's Global Constraints: `persistence: "memory"`, `autocapture: false`, no automatic page views or page leaves, session recording off, `capture_exceptions: true`, `person_profiles: "identified_only"`, `before_send: scrubEvent`.
- Sharing gate: `scrubEvent` drops every event (returns `null`) unless sharing is on. Sharing starts on for a signed-out load and off for a signed-in one, so nothing (page view or exception) leaves before `getMe` says what the person chose. `/auth/callback` turns it off before `exchangeCodeForSession` for the same reason.
- After `getMe` (through `meQuery`, L4B-08) in `(app)/+layout.ts`, and in the root `routes/+page.ts` when its view is `find`: first `setSharing(me.share_usage_data)`, then `identify(me.id)` (the id only) only when sharing is on, before the page renders. A person who turned sharing off sends no `$identify` and no `$pageview`. A failed `getMe` (a 501 stub before L7-10, offline) is caught: no `identify`, sharing stays off, and the page still renders.
- `afterNavigate` sends `$pageview` with the route id (`/items/[id]`), never the real path or query; `pageview` also stores that route id as the current route for later events (`ui_tap`, `$exception`) that carry no `route`.
- `ui_tap` events with a fixed `target` from `TAP_TARGETS`, on these buttons: search submit, filter change, open original, note save, import upload, Telegram link, export download, upgrade, manage subscription, delete account, consent allow, consent deny.
- `scrubEvent` keeps only the properties in `KEPT_PROPS` (listed in the plan) and rewrites the URL-bearing ones: `$current_url` = origin + current route, `$pathname` = current route, `$host` = `location.host`, `$referrer` and `$referring_domain` = `$direct`. It deletes the top-level `$set` and `$set_once`, rewrites stack-frame file URLs outside `/_app/` to origin + current route (and strips `?` and `#` from the rest), and drops an `$exception` whose first exception type is `ApiError` (its message is server text that can echo input).
- `resetAnalytics()` on sign-out and after account deletion.
- Settings switch "Share usage data" (on by default, under Usage), shown only when `config.posthog_key` is set: "Anonymous page views, taps and errors help us fix Snipple. Nothing you save or search is sent." Toggling calls `updateMe({ share_usage_data })`, then `setSharing`.

## Gives

- `lib/analytics.ts`: `TAP_TARGETS`, `KEPT_PROPS`, `initAnalytics`, `identify`, `setSharing`, `pageview`, `tap`, `resetAnalytics`, `scrubEvent`.

## Uses

- `getRuntime`, `ServerConfig`, `ApiError` from L4B-03; `(app)/+layout.ts`, `callback-page.svelte` and `sign-out.ts` from L4B-04; `settings-page.svelte` and `meQuery` from L4B-08; the root `routes/+page.ts` from L4B-15.
- The tapped buttons from L4B-05a, L4B-05b, L4B-06, L4B-07, L4B-08, L4B-09, L4B-10, L4B-11.
- `getConfig` (`posthog_key`, `posthog_host`), `getMe`, `updateMe` (`share_usage_data`) from L7-10.

## Out of scope

- Server-side product events: Lanes 1 to 7 (architecture "Product analytics, errors and flags (PostHog)").
- The privacy policy text naming PostHog: C-08.

## Done when

`bun run --cwd apps/web test -- analytics && bun run --cwd apps/web check-types` passes, and with `POSTHOG_KEY` set to a PostHog test project on the local `snipple api`, PostHog's live events show `$pageview` with `route` `/items/[id]` and no query string.

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" PostHog line; Review Focus 6)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Product analytics, errors and flags (PostHog)", "Tools and packages (final, 2026-12-13)" > "Web app (`apps/web`, as kip's `apps/web`)"; decision 35.
