# L4B-14: PostHog: page views, taps, errors, "Share usage data" Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** PostHog: page views, taps, errors, "Share usage data"

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md) ("Global Constraints" apply to this ticket).

---

### L4B-14: PostHog: page views, taps, errors, "Share usage data"

Depends on: L4B-04, L4B-05a, L4B-05b, L4B-06, L4B-07, L4B-08, L4B-09, L4B-10, L4B-11, L4B-15 (it edits their files) · Blocks: L4B-13 · Parallel with: L4B-12 · Size: 1.5 h (raised from 1 h: the explicit allowlist, the sharing gate and their tests) · Features: none (decision 35)

**Files**
- Create: `apps/web/src/lib/analytics.ts`, `apps/web/src/lib/analytics.test.ts`.
- Modify: `apps/web/src/lib/runtime.ts` (`initAnalytics(config, !!(await supabase.auth.getSession()).data.session)` after `getConfig` and `createClient`), `apps/web/src/lib/api-error.ts` (`this.name = "ApiError"` in the constructor, so `scrubEvent` can drop it), `apps/web/src/routes/+layout.svelte` (`afterNavigate` → `pageview(page.route.id)`), `apps/web/src/routes/(app)/+layout.ts` and `apps/web/src/routes/+page.ts` (L4B-15, only when `view === "find"`): `await syncSharing(rt)` before returning, `apps/web/src/modules/auth/callback-page.svelte` (`setSharing(false)` before `exchangeCodeForSession`), `apps/web/src/lib/sign-out.ts` (`resetAnalytics()`; also after account deletion), `apps/web/src/modules/settings/settings-page.svelte` (switch), the buttons in the tap list below.

**Interfaces**
```ts
export const TAP_TARGETS = ["search_submit", "filter_change", "open_original", "note_save", "import_upload", "telegram_link", "export_download", "upgrade", "manage_subscription", "delete_account", "consent_allow", "consent_deny"] as const;
export const KEPT_PROPS = [
  // capture plumbing posthog-js needs
  "token", "distinct_id", "$device_id", "$session_id", "$window_id", "$insert_id", "$time", "$lib", "$lib_version", "$is_identified", "$process_person_profile", "$anon_distinct_id",
  // device
  "$os", "$os_version", "$browser", "$browser_version", "$device_type", "$screen_height", "$screen_width", "$viewport_height", "$viewport_width", "$browser_language", "$timezone",
  // rewritten by scrubEvent (never passed through as captured)
  "$current_url", "$pathname", "$host", "$referrer", "$referring_domain",
  // ours and exceptions
  "route", "target", "$exception_list", "$exception_level",
] as const; // everything else is dropped, e.g. $initial_current_url, $initial_pathname, $initial_referrer, $session_entry_url, $raw_user_agent, $set, title
export function initAnalytics(config: ServerConfig, signedIn: boolean): void; // no-op without posthog_key; options as in Global Constraints; sharing = !signedIn
export function identify(userId: string): void;                // posthog.identify(userId), nothing else
export function setSharing(on: boolean): void;                 // sharing = on; on ? opt_in_capturing({ captureEventName: false }) : opt_out_capturing()
export function syncSharing(rt: Runtime): Promise<void>;       // try { const me = await queryClient.fetchQuery(meQuery(rt)); setSharing(me.share_usage_data); if (me.share_usage_data) identify(me.id); } catch { /* sharing stays off, page renders */ }
export function pageview(routeId: string | null): void;        // currentRoute = routeId ?? "unknown"; capture("$pageview", { route: currentRoute })
export function tap(target: (typeof TAP_TARGETS)[number]): void; // capture("ui_tap", { target })
export function resetAnalytics(): void;                        // posthog.reset(); sharing unchanged
export function scrubEvent(e: CaptureResult | null): CaptureResult | null; // null when e is null or sharing is off
```
- Module state in `analytics.ts`: `let sharing = true; let currentRoute = "unknown";` (`initAnalytics` sets `sharing = !signedIn`).
- `scrubEvent` (posthog-js `before_send`), in order: return `null` when `e` is `null` or `sharing` is false; return `null` when `e.event === "$exception"` and `e.properties.$exception_list?.[0]?.type === "ApiError"`; `route = e.properties.route ?? currentRoute`; keep only `KEPT_PROPS` keys in `e.properties`; then set `$current_url = location.origin + route`, `$pathname = route`, `$host = location.host`, `$referrer = "$direct"`, `$referring_domain = "$direct"`; for each frame in `$exception_list[*].stacktrace.frames`, `filename` and `abs_path` become `url.split(/[?#]/)[0]` when the URL contains `/_app/` (our bundle files) and `location.origin + route` otherwise (an inline script's frame carries the page URL with its query); delete top-level `e.$set` and `e.$set_once`. Exception messages are kept: they come from our code and libraries; `ApiError` (server text) is dropped above.
- `initAnalytics` runs once in `getRuntime` (L4B-03's memoised promise), after `getConfig` and `createClient`, with `signedIn` from `supabase.auth.getSession()`.
- `(app)/+layout.ts` after the session check, and `routes/+page.ts` when `view === "find"`: `await syncSharing(rt)` before returning (sharing first, then `identify` only when on; a failed `getMe` is swallowed so the page renders). `callback-page.svelte`: `setSharing(false)` before `exchangeCodeForSession`; the next page's `syncSharing` sets the real value.
- Settings switch "Share usage data" (on by default, under Usage): "Anonymous page views, taps and errors help us fix Snipple. Nothing you save or search is sent." Toggling → `updateMe({ share_usage_data })`, then `setSharing(value)`; cache set from the returned `Me`. Shown only when `config.posthog_key` is present.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`analytics.test.ts`, `posthog-js` mocked with `vi.mock`): `no init without key` (`initAnalytics({ ...config, posthog_key: undefined })` → `init` not called); `init options` (`persistence: "memory"`, `autocapture: false`, `disable_session_recording: true`, `capture_exceptions: true`); `identify sends only the id` (`identify("u1")` → `identify` called with `("u1")`, one argument); `setSharing(false)` calls `opt_out_capturing`; `scrubEvent` on a `$pageview` with `$current_url` `https://a.example/?q=my+secret`, `$pathname` `/`, `route` `/`, `$referrer` `https://a.example/items/abc?x=1`, `title` `"Pasta"`, `$initial_current_url` `https://a.example/?q=x`, `$session_entry_url` `https://a.example/?q=x`, `$host` `a.example` → `$current_url` `https://a.example/`, `$referrer` `$direct`, `$referring_domain` `$direct`, and no `title`, `$initial_current_url` or `$session_entry_url` key; `every kept key is in KEPT_PROPS` (`Object.keys(out.properties)` ⊆ `KEPT_PROPS`); `ui_tap uses the last page view's route` (`pageview("/items/[id]")`, then `scrubEvent` of `ui_tap` `{ target: "open_original", $current_url: "https://a.example/items/abc?x=1" }` → `target` kept, `$current_url` `https://a.example/items/[id]`, `$pathname` `/items/[id]`); `exception frames lose the page url` (a `$exception` whose frame `filename` is `https://a.example/?q=secret` → `https://a.example/items/[id]`; a frame `https://a.example/_app/immutable/chunks/x.js?v=1` → `https://a.example/_app/immutable/chunks/x.js`); `ApiError exceptions are dropped` (`$exception_list[0].type` `"ApiError"` → `null`); `nothing leaves while sharing is off` (`initAnalytics(config, true)` then `scrubEvent` of any event → `null`; after `setSharing(true)` → not `null`); `syncSharing with sharing off never identifies` (fake `getMe` returns `share_usage_data: false` → `opt_out_capturing` called, `identify` not called); `syncSharing survives a failed getMe` (fake `getMe` 501 → resolves, `identify` not called, `scrubEvent` still returns `null`).
- [ ] Step 2: FAIL. Step 3: Implement. Step 4: PASS.

**Done when:** `bun run --cwd apps/web test -- analytics && bun run --cwd apps/web check-types` passes, and with `POSTHOG_KEY` set to a PostHog test project on the local `snipple api`, PostHog's live events show `$pageview` with `route` `/items/[id]` and no query string.
