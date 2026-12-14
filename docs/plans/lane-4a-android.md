# Lane 4a: Android App Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The native Android app in `apps/android`: share-sheet capture (F03) plus every v1 screen against the frozen API contract, Supabase sign-in, FCM push in the `digest` and `reminders` channels, and a signed APK and AAB built by the `android-v*` release workflow.

**Architecture:** One Gradle module `:app` built the way Runable v3's Android app is (`/Users/omkar/src-code/core-runable/v3/apps/android`): `SnippleApplication` → `AppServices` (every client `by lazy`, no DI framework) → `MainActivity` (Navigation Compose), one folder per feature with its `*Api.kt` (hand-written `@Serializable` request/response classes beside the code that uses them, against `api/openapi.yaml`), a `*ViewModel` exposing `StateFlow`s, and composables in `ui/`. The user types only a server URL; `getConfig` supplies the Supabase URL and anon key (P6), supabase-kt keeps the session, and one `ApiClient` over OkHttp adds the access token. A separate translucent `ShareActivity` saves shared links and returns the user to the app they shared from.

**Tech Stack:** Kotlin 2.4.10, AGP 9.1.1, Gradle wrapper 9.3.1 (Runable's), Compose `ui`/`foundation` 1.11.4, Material 3 1.4.0, `activity-compose` 1.13.0, `navigation-compose` 2.10.2, lifecycle 2.11.0, coroutines 1.11.0, OkHttp 4.12.0 (+ logging interceptor, debug only), `kotlinx-serialization-json` 1.11.0 (architecture lists 1.9.0; D22), supabase-kt `auth-kt` BOM 3.9.0 with Ktor's Android engine `io.ktor:ktor-client-android` 3.6.0 (D22; resolves `kotlinx-serialization-json` to 1.11.0), `androidx.credentials` 1.5.0 + `credentials-play-services-auth` 1.5.0 + `googleid` 1.1.1, `firebase-messaging` 26.0.0 + Google Services plugin 4.5.0, Coil 3.5.0 (`coil-compose`, `coil-network-okhttp`), DataStore Preferences 1.2.1, `androidx.browser` 1.9.0, Timber 5.0.1, `posthog-android` 4.3.4 (decision 35), `core-splashscreen` 1.2.0, `core-ktx` 1.17.0, WorkManager `androidx.work:work-runtime-ktx` 2.10.5 (not in Runable's catalog: the latest 2.10.x stable; used by the offline share queue and the import reminder). Test only: `kotlin("test")` (JUnit 4), `kotlinx-coroutines-test` 1.11.0, `com.squareup.okhttp3:mockwebserver` 4.12.0.

**Spec:** `docs/architecture.md` ("Android app", "Push notifications", "Device-side capture", "Search", "Account deletion", "Tools and packages > Android app", "Platform-neutral data layer", decisions 20, 21, 31, 34); `api/openapi.yaml` (schemas and operations: the only names this lane uses); `docs/plans/contracts.md` ("Push payload"); `docs/plans/README.md` (D2, D7, P6, F-ids); `docs/roadmap.md` Lane 4a; `docs/product.md` §6 (first run, wording); `docs/research/instagram-export.md`, `docs/research/platform-exports.md`; Runable `apps/android/AGENTS.md`.

## Global Constraints

- Colours by token name only, Marker by default (`docs/brand/colour.md`, architecture decision 53). A destructive action always carries a word and a confirm step, never colour alone.
- `minSdk = 26`, `targetSdk = 36`, `compileSdk = 37`; JVM target 17 (Runable); JDK from `mise.toml`.
- `applicationId` and `namespace` = the reverse of the hosted domain (D23); `com.caygnus.snipple` (for `snipple.caygnus.com`), final; the Firebase Android app is registered with it before hour 0. Source root `apps/android/app/src/main/java/com/caygnus/snipple`, written `$P` below; tests `apps/android/app/src/test/java/com/caygnus/snipple`, written `$T`.
- OkHttp stays 4.12.0 (with Coil's `coil-network-okhttp`); supabase-kt runs on Ktor's Android engine, so no OkHttp 5 reaches the classpath (D22). `kotlinx-serialization-json` resolves to 1.11.0 because supabase-kt 3.9.0 requires it (Gradle picks it over the catalog's 1.9.0); the catalog says 1.11.0 so the two agree.
- Push payload exactly as `docs/plans/contracts.md` "Push payload": `android.notification.channel_id` `digest` | `reminders`, `data {link, notification_id, kind}` with `kind` `digest` | `reminder`, `link` `snipple://digest/<digest_id>` or `snipple://item/<item_id>`.
- Only the operations and schemas in `api/openapi.yaml`, by their exact operationId and JSON names; every field `@SerialName("snake_case")`.
- `ApiJson = Json { ignoreUnknownKeys = true; explicitNulls = false }`; times are `java.time.Instant` through `api/Timestamps.kt`; ids are `String`.
- Requests go only to `<server>/v1/...`; the bearer token is added only by `ApiClient`; Coil, Custom Tabs and link-outs use `AppServices.network` (no auth header).
- Parsing code (`SharedText`, `LinkTarget`, `PushMessage`, `ServerUrl`, `ItemBanner`, `DigestDay`, `Timezones`) imports nothing from `android.*`, so JVM tests run without Robolectric.
- Share: `ACTION_SEND` with `text/plain` only; `createItem` body is the `SavedPost` fields `url` and `text` (shared text minus the URL) plus `source: "app"`; no `platform`, `title` or `author` (the server detects the platform); the phone never fetches post metadata (D7). Upload (`uploadItem`) is not used by Android.
- Platforms are free-text slugs (decision 34): no enum anywhere in the app. Names come from the no-auth `listPlatforms` (`GET /v1/platforms` → `PlatformInfo{slug, name, icon_url}`), cached in DataStore; filter chips are built from that list. Icons are bundled vector drawables for the built-in platforms (`ic_platform_{instagram,tiktok,youtube,linkedin,x,reddit,web}`, D38); any other slug gets `ic_platform_generic`, and an unknown slug missing from `listPlatforms` shows the slug as its name. `icon_url` is not loaded (no SVG decoder, D38).
- Untrusted content (caption, transcript, OCR text, page text, summary, `source_summary`, link-card and quoted-post text, structured fields, Ask answer) renders as plain `Text`: no autolink, no `LinkAnnotation`, no HTML. `author.url` and `extra` are not linked or rendered (`extra` is never shown). `author.avatar_url` and `LinkCard.image_url` are never loaded: they are third-party CDN URLs that expire and would leak the user's IP. Tappable links come only from `item.url`, the `url` of an item's `card`, `quote` and `in_reply_to` (same `Links.open`), `collection.public_url`, `TelegramLinkCode.deep_link` and billing `UrlResponse.url`, and `Links.open` refuses anything but `http`/`https` (`tg` is opened through `https://t.me/...`).
- Deep links: `snipple://item/<item id>`, `snipple://digest/<digest id>` (and `snipple://digest` = latest), `snipple://auth` (magic link return). Anything else opens Home.
- Push channels `digest` and `reminders`, created by `PushTray.channels()`, which `SnippleApplication.onCreate` calls.
- Logging through `log/Logger.kt` (Timber): debug tree in debug builds only; release logs warnings and errors with no user content (never URLs, post text, notes, Ask questions, emails, tokens).
- Strings shown to people live in `res/values/strings.xml`; English only in v1. Wording follows product.md §6 (no "second brain", "semantic search", downloader wording).
- Left out (architecture): Room, in-app review/update, RevenueCat, product flavours, PostHog session replay.
- PostHog (decision 35) only through `analytics/Analytics.kt`: set up from `getConfig.posthog_key`/`posthog_host` (absent = off), `identify` with the Supabase user UUID and no person properties, screen views (route name without arguments) and UI taps (`AnalyticsEvent`, no properties), exceptions; never content (URLs, ids in properties, post text, notes, questions, emails, search queries); session replay off; opted out locally when `Me.share_usage_data` is false. Core product events are sent by the server, not the app.
- Release builds come only from `.github/workflows/android-release.yml` on a published release tagged `android-v*` (decision 31): `versionName` = tag minus `android-v`, `versionCode` = workflow run number. Push CI runs no Android build; unit tests run locally (`turbo run test --filter=android`) and in that workflow.

## Review Focus

1. **Shared text that is not just a URL**: prose around the link, trailing punctuation, `(…)` in Wikipedia links, two links, upper-case scheme, no link, LinkedIn's `lnkd.in` short links, text over 200,000 characters. A wrong parse saves the wrong link or loses the post text. `SharedTextTest` covers these, with one case per app from the S2 fixtures in `app/src/test/resources/share/`.
2. **A notification tapped while the app is killed**: FCM puts `data` in the launch intent's extras, not in `intent.data`, so a deep link read only from `intent.data` opens Home. `PushService.handleIntent` (copied from Runable) builds the notification itself, and `LinkIntent` reads both. No test covers this yet; `LinkIntentTest.readsLinkFromExtras` and `PushMessageTest.rejectsForeignLinks` are where one belongs.
3. **Google ID-token nonce**: Supabase wants the raw nonce and Google wants its SHA-256 hex; Runable's `GoogleSignIn` passes the raw nonce to Google (its server is not Supabase), so a straight copy fails every Google sign-in. `auth/Nonce.kt` builds both; a `NonceTest` is where a test belongs.
4. **Bearer token leaving the server**: thumbnails are signed CDN URLs and billing URLs are Dodo's; a shared interceptor would send the Supabase token to both. `ApiClientTest.refusesAbsoluteUrls` and `thumbnailClientHasNoInterceptors` are where tests belong.
5. **Calendar values the server rejects or misreads**: digest `day` is 0 = Sunday while `java.time.DayOfWeek` is 1 = Monday … 7 = Sunday; some phones report `GMT+05:30`, which is not IANA and gets a 422. `DigestDayTest` and `TimezonesTest` cover them.

## Feature coverage

Lane 4a owns F03. The other rows are screens over behaviour owned by the lane named in README's table.

| Feature | Open tickets |
|---|---|
| F03 Android share-sheet app (owner) | L4A-04c, L4A-17 |
| F02 Import from exports (upload UI) | none open |
| F05, F06, F07, F08, F15 (item text, languages, OCR, structured info shown) | none open |
| F09 Search by vague memory (modes) | none open |
| F10 Filters | none open |
| F11 Ask your saves | none open |
| F13 Weekly digest and reminders (screens, push) | none open |
| F14 Related older saves | none open |
| F16 Export | L4A-13b |
| F17 Public folders | none open |
| F01 Telegram (link code in settings) | L4A-13b |
| Account deletion, billing (not features; required to ship) | L4A-13b |

## What this lane needs from others

Every server operation the app calls exists. View-model tests run against MockWebServer and the fixtures in `app/src/test/resources/contract/`, and screens draw with `@Preview` on fixture models. Lane 6 sends FCM messages in the `docs/plans/contracts.md` "Push payload" shape; Firebase console test messages with the same keys stand in for it. The Play listing's account-deletion URL is the web app's `/delete-account` page.

| Need | From | Until it lands |
|---|---|---|
| Staging server for the day-2 check | C-01 (day 2 morning, L4A-16) | the local `snipple api` |
| Hosted Supabase: Google provider with the app's web client id, redirect `snipple://**` | C-04a (staging uses it from C-01) | local Supabase (`supabase start`) with magic link via Inbucket; Google sign-in first tried on staging |
| Firebase project with the Android app; `google-services.json`, upload keystore and web client id in Infisical | user | debug builds without `google-services.json` (push off) |
| Self-host doc line: add the published app's Google web client id to the self-hoster's Supabase Google provider (D25) | C-05 | magic link |

## Ticket graph

```mermaid
graph LR
  L13b[L4A-13b You: Telegram, billing, export, deletion] --> L14[L4A-14 PostHog analytics + errors]
  L04c[L4A-04c why-saved chips] --> L16[L4A-16 checkpoint verification]
  L13b --> L16
  L14 --> L16
  C01[C-01 day-1 merge] --> L16
  L15[L4A-15 release workflow] --> L17[L4A-17 lane done check]
  L16 --> L17
  L4C03[L4C-03 Lane 4c done check] --> L17
```

| Track | Tickets in order |
|---|---|
| Session 1 (plumbing) | L4A-14 → L4A-15 |
| Session 2 (screens) | L4A-04c |
| Both, day 2 | L4A-16 → L4A-17 |

Lane 4c owns Find and Library, Ask, Folders, Reminders and digest, and the You screen (D47, D48; [lane-4c-android-features.md](lane-4c-android-features.md)), and builds L4A-13b. Lane 4a keeps the skeleton, ApiClient, first run and sign-in, share sheet (with offline queue and chips), item view, push, import, analytics and release.

## Tickets

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L4A-04c](../tickets/L4A-04c-why-saved-chips/spec.md) | \"Why I saved this\" chips (D48) | 0.5 h | nothing |
| [L4A-13b](../tickets/L4A-13b-telegram-billing-export-account-deletion/spec.md) | You: Telegram, billing, export, account deletion (built by Lane 4c) | 1.25 h | nothing |
| [L4A-14](../tickets/L4A-14-posthog-analytics-errors-and-the/spec.md) | PostHog analytics, errors and the 'Share usage data' switch | 0.75 h | L4A-13b |
| [L4A-15](../tickets/L4A-15-signing-and-the-android-release/spec.md) | Signing and the `android-release` workflow | 1.0 h | nothing |
| [L4A-16](../tickets/L4A-16-day-2-checkpoint-verification-against/spec.md) | Day-2 checkpoint verification against staging | 0.75 h | C-01, L4A-04c, L4A-14, L4A-13b |
| [L4A-17](../tickets/L4A-17-lane-done-check/spec.md) | Lane done check | 0.75 h | L4A-15, L4A-16, L4C-03 |

## Contract changes requested

1. **New file `.github/workflows/android-release.yml`** (decision 31): written by this lane in L4A-15, merged by the integration owner because `.github/workflows/*` is shared. Needs GitHub secrets `INFISICAL_CLIENT_ID`/`INFISICAL_CLIENT_SECRET` (the CI machine identity) and Infisical `prod` path `/android` holding the six `ANDROID_*` secrets.

## Decisions (README)

Answered by the user; recorded in README "Decisions taken".

| # | Decision | Where it lands |
|---|---|---|
| D22 | OkHttp stays 4.12.0; supabase-kt uses Ktor's Android engine (`io.ktor:ktor-client-android` 3.6.0), not the OkHttp engine, whose 3.6.0 release pulls OkHttp 5.5.0. `kotlinx-serialization-json` resolves to 1.11.0 (required by supabase-kt 3.9.0) instead of the listed 1.9.0. Architecture "Tools and packages > Android app" needs both lines updated. | Global Constraints |
| D23 | `applicationId` = `com.caygnus.snipple` (reverse of `snipple.caygnus.com`), final; registered as the Firebase Android app before hour 0. | Global Constraints |
| D24 | The share sheet saves at once and shows "Saved" for about 2.5 s (with "Open"), then returns to the source app; no note or collection step. Architecture decision 51 changes the copy: "Saved to Snipple" with an optional `Add a note` action (`docs/brand/voice.md` "Share-sheet toast"); still no required step. | `share/` (share sheet) |
| D25 | Google sign-in on self-hosted servers is documentation only: C-05's self-host doc tells self-hosters to add the published app's web client id to their Supabase Google provider; magic link works without it. No contract change. | What this lane needs from others (C-05) |
| D38 | No `coil-svg`: the app bundles vector drawables for the built-in platforms (instagram, tiktok, youtube, linkedin, x, reddit, web); other slugs get a generic icon; names still come from `listPlatforms`. | Global Constraints |

- D34 (added after drafting): when `getConfig.upgrade_enabled` is false (and `billing_enabled` is true), L4A-13b's billing section shows the plan and usage with a disabled "Paid plan coming soon" button instead of opening checkout; add a view-model test for it.
