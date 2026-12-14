# L4A-17: Lane done check Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lane done check

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-17: Lane done check

Depends on: all, L4C-03 (Lane 4c) · Size: 0.75 h

Roadmap: "Every v1 screen against the API contract, including account deletion; share sheet and FCM push work on a real phone; signed APK and AAB produced".

- [ ] Step 1: `cd apps/android && ./gradlew testDebugUnitTest` → all green; `turbo run test --filter=android` from the root → green.
- [ ] Step 2: Every screen in L4A-16's table exists and is verified against staging or, for lanes not yet merged, against its MockWebServer tests; account deletion runs end to end on staging with a throwaway account (export downloaded first, then deleted, then sign-in with the same email creates a fresh empty account).
- [ ] Step 3: Share sheet on a real phone: share one post each from Instagram, TikTok, YouTube, LinkedIn, X, Reddit and Chrome → each appears in the library with `source = app` and the shared text as its post text.
- [ ] Step 4: FCM on a real phone: the FCM check from the Android README repeated with the release APK from L4A-15 (console test messages in `digest` and `reminders`).
- [ ] Step 5: PostHog on staging (if its `posthog_key` is set): the PostHog check from the Android README with the release APK; an exception thrown from the "Crash test" row of a debug build appears in PostHog error tracking with only the SDK's fields and `source`.
- [ ] Step 6: Signed APK and AAB: the L4A-15 prerelease run (or a newer one) is green.

**Done when:** Steps 1-6 are ticked in the lane PR.

Verified elsewhere instead: README Path 1 (share a Hindi/Marathi reel → ready, searchable) and Path 6 (digest push sent by Lane 6's worker, channel mute, `digest_events.opened_at`) in C-03; Google sign-in against the production Supabase project in C-04; `android-v1.0.0` release, Play closed test and the data-safety form in C-08.
