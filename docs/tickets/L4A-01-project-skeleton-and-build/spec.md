---
id: L4A-01
title: "Project skeleton and build"
lane: lane-4a-android
size_h: 1.75
waits_for: [A-GATE]
blocks: [L4A-02, L4A-05, L4A-15, L4C-04]
features: []
---

# L4A-01: Project skeleton and build

## Why

Every Android ticket needs one Gradle project that builds, tests and installs. This ticket sets it up the way Runable v3's app is built, and adds the Marker colours and the brand type so no screen uses a raw colour or font.

## What it must do

- Copy Runable's Gradle files, then cut: one module `:app`, `rootProject.name = "snipple-android"`, Gradle 9.3.1, only the Tech Stack entries (including `androidx.work:work-runtime-ktx` 2.10.5) plus `supabase-bom`, `supabase-auth`, `ktor-client-android` 3.6.0, `mockwebserver`, `kotlinx-coroutines-test`; `serializationJson = "1.11.0"`.
- No flavours, Room, PostHog Gradle plugin, i18n or diagrams.
- Apply the Google Services plugin only when `app/google-services.json` exists, so local builds and tests work without it.
- `.gitignore` covers `app/google-services.json`, `*.jks` and `local.properties`.
- The release classpath has only `com.squareup.okhttp3:okhttp:4.12.0`: no `okhttp-jvm`, no `ktor-client-okhttp`; `kotlinx-serialization-json` resolves to 1.11.0 (D22).
- App shell copied from Runable: `SnippleApplication` (`Logger.plant()` and Coil's `ImageLoader`; the push channels call is added in L4A-11, which creates `PushTray`), `LauncherActivity`, `MainActivity` (splash, `NavHost` with empty `HomeRoute` and `SignInRoute`), `AppServices`, `Logger`, `Links` (plus `isWeb`), `LoadFailed`, `Loading`, `Snackbars`.
- `AppServices.http` logs at `BASIC` in debug builds only.
- `SnippleColors` holds the 13 tokens from `docs/brand/colour.md`; `MarkerLight` and `MarkerDark` use that table's values. `SnippleTheme` follows the system's dark mode and maps the tokens onto `MaterialTheme.colorScheme`; no dynamic colour. Screens read `SnippleTheme.colors.<token>` (D50).
- `SnippleTypography` uses the `docs/brand/type.md` scale in Hanken Grotesk; Devanagari falls back to Noto Sans Devanagari; quote styles pick Fraunces Italic 500 or Tiro Devanagari Hindi by the quote's script (D52).
- `apps/android/AGENTS.md` is Runable's, trimmed, plus this lane's rules.
- Tests: `MarkerLight.textPrimary == Color(0xFF1C1B18)`, `MarkerDark.highlightBg == Color(0xFF5A4B0E)`, `body.fontSize == 16.sp`, and the quote font by script.

## Gives

- `apps/android/package.json` with scripts `build`, `check-types`, `test` (for `turbo run test --filter=android`).
- `BuildConfig` fields `DEFAULT_SERVER_URL` (default `https://snipple.caygnus.com`), `GOOGLE_WEB_CLIENT_ID` (empty hides the Google button), `DEBUG_SUPABASE_URL`, `DEBUG_SUPABASE_ANON_KEY`; `versionName` from `snipple.versionName` (default `0.0.0-dev`), `versionCode` from `snipple.versionCode` (default `1`).
- Manifest placeholder `usesCleartextTraffic` (`true` debug, `false` release).
- `AppServices` (`network`, `http`, `preferences`), `log/Logger.kt`, `ui/Links.kt`, `ui/Loading.kt`, `ui/LoadFailed.kt`, `snackbar/Snackbars.kt`.
- `SnippleColors`, `MarkerLight`, `MarkerDark`, `LocalSnippleColors`, `SnippleTheme`, `SnippleTypography`, `quoteStyleFor`.

## Uses

- Repo skeleton, `mise.toml` (JDK) and turbo from A-01 (behind A-GATE).

## Out of scope

- `ApiClient` and contract models: L4A-02. Sign-in screen content: L4A-03. `PushTray` and `services.pushTray.channels()`: L4A-11.
- `Analytics.captureError` in the release log tree: wired in L4A-14.
- The other six themes and the theme picker: L4C-04. Release signing: L4A-15.

## Done when

`cd apps/android && ./gradlew testDebugUnitTest assembleDebug` ends `BUILD SUCCESSFUL` and the APK installs and opens to an empty sign-in screen on a phone (`adb install app/build/outputs/apk/debug/app-debug.apk`).

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4a **Tech Stack** line and "Global Constraints".
- `docs/architecture.md`: "Android app (`apps/android`, Kotlin + Jetpack Compose)"; "Tools and packages (final, 2026-12-13)" → "Android app (`apps/android`, versions as Runable v3's `gradle/libs.versions.toml`)"; decisions 21, 40, 49.
- `docs/plans/README.md`: D22, D23, D50, D52.
- `docs/brand/colour.md` ("Tokens (Marker, the default theme)"), `docs/brand/type.md` ("Scale", "Rules").
