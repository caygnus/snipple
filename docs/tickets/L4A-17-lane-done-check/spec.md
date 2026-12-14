---
id: L4A-17
title: "Lane done check"
lane: lane-4a-android
size_h: 0.75
waits_for: [L4A-15, L4A-16, L4C-03]
blocks: [C-02]
features: []
---

# L4A-17: Lane done check

## Why

Before the final merge, the Android lane proves what the roadmap promises: every v1 screen works against the API contract, including account deletion; the share sheet and FCM push work on a real phone; a signed APK and AAB are produced.

## What it must do

- Step 1: `cd apps/android && ./gradlew testDebugUnitTest` is all green, and `turbo run test --filter=android` from the root is green.
- Step 2: every screen in L4A-16's table exists and is verified on staging or, for lanes not yet merged, by its MockWebServer tests.
- Account deletion end to end on staging with a throwaway account: export downloaded first, then deleted, then signing in with the same email creates a fresh empty account.
- Step 3: share one post each from Instagram, TikTok, YouTube, LinkedIn, X, Reddit and Chrome on a real phone; each appears in the library with `source = app` and the shared text as its post text.
- Step 4: repeat the FCM check from the Android README with the release APK from L4A-15 (console test messages in `digest` and `reminders`).
- Step 5: if staging has a `posthog_key`, repeat the PostHog check from the Android README with the release APK; an exception from the debug build's "Crash test" row appears in PostHog error tracking with only the SDK's fields and `source`.
- Step 6: the L4A-15 prerelease run (or a newer one) is green.

## Gives

- The ticked lane PR checklist. Nothing other tickets use in code.

## Uses

- The release workflow and APK from L4A-15; the checkpoint table from L4A-16; Lane 4c's done check from L4C-03.

## Out of scope

- README Path 1 (Hindi/Marathi reel → searchable) and Path 6 (digest push from Lane 6's worker): C-03.
- Google sign-in on production Supabase: C-04. `android-v1.0.0`, Play closed test and the data-safety form: C-08.

## Done when

Steps 1-6 are ticked in the lane PR.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- `docs/roadmap.md` (Lane 4a done line).
- `docs/architecture.md`: "Android app (`apps/android`, Kotlin + Jetpack Compose)", "Account deletion", "Push notifications"; decision 31.
