# L4A-14: PostHog analytics, errors and the "Share usage data" switch Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** PostHog analytics, errors and the "Share usage data" switch

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-14: PostHog analytics, errors and the "Share usage data" switch

Depends on: L4A-03, L4A-13 · Blocks: L4A-16 · Parallel with: L4A-11 · Size: 0.75 h · Features: — (architecture decision 35)

**Files** Create `$P/analytics/Analytics.kt` (← Runable `analytics/Analytics.kt`: `setup`, `screen`, `identify`, `captureError`, `reset`; no flags, person properties or attribution), `$P/analytics/AnalyticsEvent.kt` (← Runable `analytics/AnalyticsEvent.kt`: an enum of tap names such as `share_saved`, `search_mode_changed`, `ask_sent`, `collection_published`, `import_started`, `export_downloaded`, `upgrade_tapped`, `push_permission_answered`), `$P/analytics/ScreenNames.kt`; modify `SnippleApplication.kt`, `server/ServerConnection.kt` (calls `Analytics.setup` once per process when the saved config has `posthog_key`), `auth/AuthRepository.kt` (`identify(userId)` after sign-in, `reset()` on sign-out and after deletion), `MainActivity.kt` (screen view on each destination change), `log/Logger.kt`, `settings/MeApi.kt` (`share_usage_data`), `settings/SettingsViewModel.kt`, `settings/ui/SettingsScreen.kt`. Test: `$T/analytics/ScreenNamesTest.kt`, `$T/settings/SettingsViewModelTest.kt` (two cases).

**Interfaces**
```kotlin
object Analytics {
    fun setup(application: Application, key: String, host: String) // PostHogAndroidConfig: sessionReplay = false, captureScreenViews = false, captureDeepLinks = false, personProfiles = IDENTIFIED_ONLY, exception autocapture on
    fun screen(name: String); fun track(event: AnalyticsEvent)      // no properties: nothing a person wrote can reach PostHog
    fun identify(userId: String); fun captureError(error: Throwable, vararg tags: Pair<String, String>)
    fun optOut(out: Boolean); fun reset()
}
object ScreenNames { fun of(route: String?): String }   // "item/{id}" → "item"; null → "unknown"
```
A server change to one with another `posthog_key` takes effect at the next app start (the SDK sets up once per process). Settings gets "Share usage data" (on by default, from `Me.share_usage_data`) under Account with the detail "Anonymous screen views and crash reports. Never what you save." Toggling calls `updateMe {share_usage_data}` and `Analytics.optOut(!value)`; after sign-in, `Me.share_usage_data == false` opts out before any event.

- [ ] Step 1: Tests: `ScreenNamesTest` (`of("item/{id}") == "item"`, `of("collection/{id}?public={public}") == "collection"`, `of("library") == "library"`, `of(null) == "unknown"`); `SettingsViewModelTest.shareUsageOff` (toggle off → PATCH body `{"share_usage_data":false}` and the injected `optOut` lambda called with `true`); `optedOutAtSignIn` (`me.json` with `share_usage_data: false` → `optOut(true)` before any `screen` call recorded by the injected fake).
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*ScreenNames*' --tests '*SettingsViewModel*'` → FAIL. **Step 3:** Implement (the view model takes `optOut: (Boolean) -> Unit` so tests need no SDK). **Step 4:** PASS.
- [ ] Step 5: Debug build against a server with `posthog_key` set: open three screens → PostHog shows three `$screen` events with `distinct_id` = the user's UUID and no other properties than the SDK's device fields; switch off → no further events.

**Done when:** the Step 2 command passes and Step 5 shows the events in PostHog.
