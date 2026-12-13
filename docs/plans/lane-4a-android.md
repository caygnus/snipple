# Lane 4a: Android App Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The native Android app in `apps/android`: share-sheet capture (F03) plus every v1 screen against the frozen API contract, Supabase sign-in, FCM push in the `digest` and `reminders` channels, and a signed APK and AAB built by the `android-v*` release workflow.

**Architecture:** One Gradle module `:app` built the way Runable v3's Android app is (`/Users/omkar/src-code/core-runable/v3/apps/android`): `SnippleApplication` → `AppServices` (every client `by lazy`, no DI framework) → `MainActivity` (Navigation Compose), one folder per feature with its `*Api.kt` (hand-written `@Serializable` request/response classes beside the code that uses them, against `api/openapi.yaml`), a `*ViewModel` exposing `StateFlow`s, and composables in `ui/`. The user types only a server URL; `getConfig` supplies the Supabase URL and anon key (P6), supabase-kt keeps the session, and one `ApiClient` over OkHttp adds the access token. A separate translucent `ShareActivity` saves shared links and returns the user to the app they shared from.

**Tech Stack:** Kotlin 2.4.10, AGP 9.1.1, Gradle wrapper 9.3.1 (Runable's), Compose `ui`/`foundation` 1.11.4, Material 3 1.4.0, `activity-compose` 1.13.0, `navigation-compose` 2.10.2, lifecycle 2.11.0, coroutines 1.11.0, OkHttp 4.12.0 (+ logging interceptor, debug only), `kotlinx-serialization-json` 1.11.0 (architecture lists 1.9.0; D22), supabase-kt `auth-kt` BOM 3.9.0 with Ktor's Android engine `io.ktor:ktor-client-android` 3.6.0 (D22; resolves `kotlinx-serialization-json` to 1.11.0), `androidx.credentials` 1.5.0 + `credentials-play-services-auth` 1.5.0 + `googleid` 1.1.1, `firebase-messaging` 26.0.0 + Google Services plugin 4.5.0, Coil 3.5.0 (`coil-compose`, `coil-network-okhttp`), DataStore Preferences 1.2.1, `androidx.browser` 1.9.0, Timber 5.0.1, `posthog-android` 4.3.4 (decision 35), `core-splashscreen` 1.2.0, `core-ktx` 1.17.0, WorkManager `androidx.work:work-runtime-ktx` 2.10.5 (not in Runable's catalog: the latest 2.10.x stable; used by the offline share queue, L4A-04b, and the import reminder, L4A-12). Test only: `kotlin("test")` (JUnit 4), `kotlinx-coroutines-test` 1.11.0, `com.squareup.okhttp3:mockwebserver` 4.12.0.

**Spec:** `docs/architecture.md` ("Android app", "Push notifications", "Device-side capture", "Search", "Account deletion", "Tools and packages > Android app", "Platform-neutral data layer", decisions 20, 21, 31, 34); `docs/plans/phase-a-foundation.md` A-03 (schemas and operations: the only names this lane uses); `docs/plans/README.md` (D2, D7, P6, F-ids); `docs/roadmap.md` Lane 4a; `docs/product.md` §6 (first run, wording); `docs/plans/lane-2-fetcher-import.md` (import screen copy); `docs/research/instagram-export.md`, `docs/research/platform-exports.md`; Runable `apps/android/AGENTS.md`.

## Global Constraints

- Colours by token name only, Marker by default (`docs/brand/colour.md`, architecture decision 53). A destructive action always carries a word and a confirm step, never colour alone.
- `minSdk = 26`, `targetSdk = 36`, `compileSdk = 37`; JVM target 17 (Runable); JDK from `mise.toml` (A-01).
- `applicationId` and `namespace` = the reverse of the hosted domain (D23); `com.caygnus.snipple` (for `snipple.caygnus.com`), final; the Firebase Android app is registered with it before hour 0. Source root `apps/android/app/src/main/java/com/omkar273/snipple`, written `$P` below; tests `apps/android/app/src/test/java/com/omkar273/snipple`, written `$T`.
- OkHttp stays 4.12.0 (with Coil's `coil-network-okhttp`); supabase-kt runs on Ktor's Android engine, so no OkHttp 5 reaches the classpath (D22). `kotlinx-serialization-json` resolves to 1.11.0 because supabase-kt 3.9.0 requires it (Gradle picks it over the catalog's 1.9.0); the catalog says 1.11.0 so the two agree.
- Push payload exactly as phase-a "Push payload": `android.notification.channel_id` `digest` | `reminders`, `data {link, notification_id, kind}` with `kind` `digest` | `reminder`, `link` `snipple://digest/<digest_id>` or `snipple://item/<item_id>`.
- Only the operations and schemas in phase-a A-03, by their exact operationId and JSON names; every field `@SerialName("snake_case")`.
- `ApiJson = Json { ignoreUnknownKeys = true; explicitNulls = false }`; times are `java.time.Instant` through `api/Timestamps.kt`; ids are `String`.
- Requests go only to `<server>/v1/...`; the bearer token is added only by `ApiClient`; Coil, Custom Tabs and link-outs use `AppServices.network` (no auth header).
- Parsing code (`SharedText`, `LinkTarget`, `PushMessage`, `ServerUrl`, `ItemBanner`, `DigestDay`, `Timezones`) imports nothing from `android.*`, so JVM tests run without Robolectric.
- Share: `ACTION_SEND` with `text/plain` only; `createItem` body is the `SavedPost` fields `url` and `text` (shared text minus the URL) plus `source: "app"`; no `platform`, `title` or `author` (the server detects the platform); the phone never fetches post metadata (D7). Upload (`uploadItem`) is not used by Android.
- Platforms are free-text slugs (decision 34): no enum anywhere in the app. Names come from the no-auth `listPlatforms` (`GET /v1/platforms` → `PlatformInfo{slug, name, icon_url}`), cached in DataStore; filter chips are built from that list. Icons are bundled vector drawables for the built-in platforms (`ic_platform_{instagram,tiktok,youtube,linkedin,x,reddit,web}`, D38); any other slug gets `ic_platform_generic`, and an unknown slug missing from `listPlatforms` shows the slug as its name. `icon_url` is not loaded (no SVG decoder, D38).
- Untrusted content (caption, transcript, OCR text, page text, summary, `source_summary`, link-card and quoted-post text, structured fields, Ask answer) renders as plain `Text`: no autolink, no `LinkAnnotation`, no HTML. `author.url` and `extra` are not linked or rendered (`extra` is never shown). `author.avatar_url` and `LinkCard.image_url` are never loaded: they are third-party CDN URLs that expire and would leak the user's IP. Tappable links come only from `item.url`, the `url` of an item's `card`, `quote` and `in_reply_to` (same `Links.open`), `collection.public_url`, `TelegramLinkCode.deep_link` and billing `UrlResponse.url`, and `Links.open` refuses anything but `http`/`https` (`tg` is opened through `https://t.me/...`).
- Deep links: `snipple://item/<item id>`, `snipple://digest/<digest id>` (and `snipple://digest` = latest), `snipple://auth` (magic link return). Anything else opens Home.
- Push channels `digest` and `reminders`, created in `SnippleApplication.onCreate` (the call is added by L4A-11, which creates `PushTray`).
- Logging through `log/Logger.kt` (Timber): debug tree in debug builds only; release logs warnings and errors with no user content (never URLs, post text, notes, Ask questions, emails, tokens).
- Strings shown to people live in `res/values/strings.xml`; English only in v1. Wording follows product.md §6 (no "second brain", "semantic search", downloader wording).
- Left out (architecture): Room, in-app review/update, RevenueCat, product flavours, PostHog session replay.
- PostHog (decision 35) only through `analytics/Analytics.kt`: set up from `getConfig.posthog_key`/`posthog_host` (absent = off), `identify` with the Supabase user UUID and no person properties, screen views (route name without arguments) and UI taps (`AnalyticsEvent`, no properties), exceptions; never content (URLs, ids in properties, post text, notes, questions, emails, search queries); session replay off; opted out locally when `Me.share_usage_data` is false. Core product events are sent by the server, not the app.
- Release builds come only from `.github/workflows/android-release.yml` on a published release tagged `android-v*` (decision 31): `versionName` = tag minus `android-v`, `versionCode` = workflow run number. Push CI runs no Android build; unit tests run locally (`turbo run test --filter=android`) and in that workflow.

## Review Focus

1. **Shared text that is not just a URL**: prose around the link, trailing punctuation, `(…)` in Wikipedia links, two links, upper-case scheme, no link, LinkedIn's `lnkd.in` short links, text over 200,000 characters. A wrong parse saves the wrong link or loses the post text. Tests in L4A-04a (`SharedTextTest`, including one case per app from the S2 fixture files written in L4A-05).
2. **A notification tapped while the app is killed**: FCM puts `data` in the launch intent's extras, not in `intent.data`, so a deep link read only from `intent.data` opens Home. `PushService.handleIntent` (copied from Runable) builds the notification itself, and `LinkIntent` reads both. Tests in L4A-11 (`LinkIntentTest.readsLinkFromExtras`, `PushMessageTest.rejectsForeignLinks`).
3. **Google ID-token nonce**: Supabase wants the raw nonce and Google wants its SHA-256 hex; Runable's `GoogleSignIn` passes the raw nonce to Google (its server is not Supabase), so a straight copy fails every Google sign-in. Test in L4A-03 (`NonceTest`).
4. **Bearer token leaving the server**: thumbnails are signed CDN URLs and billing URLs are Dodo's; a shared interceptor would send the Supabase token to both. Test in L4A-02 (`ApiClientTest.refusesAbsoluteUrls`, `thumbnailClientHasNoInterceptors`).
5. **Calendar values the server rejects or misreads**: digest `day` is 0 = Sunday while `java.time.DayOfWeek` is 1 = Monday … 7 = Sunday; some phones report `GMT+05:30`, which is not IANA and gets a 422. Tests in L4A-13 (`DigestDayTest`, `TimezonesTest`).

## Feature coverage

Lane 4a owns F03. The other rows are screens over behaviour owned by the lane named in README's table.

| Feature | Tickets |
|---|---|
| F03 Android share-sheet app (owner) | L4A-04a–c, L4A-05, L4A-17 |
| F02 Import from exports (upload UI) | L4A-12 |
| F05, F06, F07, F08, F15 (item text, languages, OCR, structured info shown) | L4A-07 |
| F09 Search by vague memory (modes) | L4A-06a/b |
| F10 Filters | L4A-06a/b, L4A-08 |
| F11 Ask your saves | L4A-08 |
| F13 Weekly digest and reminders (screens, push) | L4A-07, L4A-10, L4A-11 |
| F14 Related older saves | L4A-07 |
| F16 Export | L4A-13 |
| F17 Public folders | L4A-09 |
| F01 Telegram (link code in settings) | L4A-13 |
| Account deletion, billing (not features; required to ship) | L4A-13 |

## What this lane needs from others

| Need | From | Until it lands |
|---|---|---|
| `api/openapi.yaml` and A-03 schemas | Phase A (A-03) | nothing to wait for: A-GATE |
| `getConfig`, `getMe`, `updateMe`, `deleteMe`, `createItem`, `listItems`, `getItem`, `updateItem`, `deleteItem`, `openItem`, `transcribeItems`, `search`, `exportData` | Lane 1 | MockWebServer with fixtures in `app/src/test/resources/contract/`; screens drawn with `@Preview` on fixture models; real server from C-01 (day 2 morning, L4A-16) |
| `listPlatforms` | Lane 2 | `platforms.json` fixture |
| `ask`, collections ops, `createReminder`/`listReminders`/`deleteReminder`, `getLatestDigest`, `markDigestOpened`, `registerDevice`, `unregisterDevice` | Lane 6 | same |
| `createImport`, `listImports`, `getImport`; the import screen copy | Lane 2 (`docs/plans/lane-2-fetcher-import.md`, its import-screen copy) | fixtures; until that plan exists, the architecture "Import" wording (searchable from metadata now, transcripts on open or "transcribe these", Instagram: pick **All time**) |
| `createTelegramLinkCode`, `unlinkTelegram` | Lane 3 | fixtures |
| `createCheckoutSession`, `createPortalSession` | Lane 7 | fixtures |
| FCM messages as phase-a "Push payload" (`channel_id`, `data {link, notification_id, kind}`) | Lane 6 (sender) | Firebase console test messages with the same keys |
| Hosted Supabase: Google provider with the app's web client id, redirect `snipple://**` | C-04 Step 3 (staging uses it from C-01) | local Supabase (`supabase start`) with magic link via Inbucket; Google sign-in first tried on staging |
| Firebase project with the Android app; `google-services.json`, upload keystore and web client id in Infisical | user, before hour 0 (roadmap) | debug builds without `google-services.json` (push off) |
| Web account-deletion URL for the Play listing | Lane 4b | not needed until C-08a–d |
| Self-host doc line: add the published app's Google web client id to the self-hoster's Supabase Google provider (D25) | C-05 | magic link |

## Ticket graph

```mermaid
graph LR
  G[A-GATE] --> L01[L4A-01 project + build]
  L01 --> L02[L4A-02 ApiClient + contract models]
  L01 --> L05[L4A-05 S2 share research]
  L02 --> L03[L4A-03 server URL + sign-in]
  L02 --> L04[L4A-04a–c share sheet]
  L05 --> L04
  L02 --> L06[L4A-06a/b library, search, transcribe]
  L06 --> L07[L4A-07 item view]
  L07 --> L08[L4A-08 Ask]
  L07 --> L09[L4A-09 collections]
  L07 --> L10[L4A-10 reminders + digest]
  L06 --> L12[L4A-12 import upload]
  L03 --> L11[L4A-11 push]
  L10 --> L11
  L11 --> L12
  L03 --> L13[L4A-13 settings, billing, export, deletion]
  L01 --> L15[L4A-15 release workflow]
  L03 --> L14[L4A-14 PostHog analytics + errors]
  L13 --> L14
  L03 & L04 & L08 & L09 & L11 & L12 & L13 & L14 --> L16[L4A-16 checkpoint verification]
  L15 & L16 --> L17[L4A-17 lane done check]
```

| Track | Tickets in order |
|---|---|
| Session 1 (plumbing) | L4A-01 → L4A-02 → L4A-03 → L4A-13 → L4A-14 → L4A-11 → L4A-15 |
| Session 2 (screens) | L4A-05 (from L4A-01, needs the phone) → L4A-04a–c → L4A-06a/b → L4A-07 → L4A-08 → L4A-09 → L4A-10 → L4A-12 |
| Both, day 2 | L4A-16 → L4A-17 |

**After D47 and D48:** Find and Library (L4A-06a/b), Ask (L4A-08), Folders (L4A-09), Reminders and digest (L4A-10) and Settings (L4A-13) belong to Lane 4c ([lane-4c-android-features.md](lane-4c-android-features.md)); Lane 4a keeps the skeleton, ApiClient, first run and sign-in, share sheet (with offline queue and chips), item view, push, import, analytics and release. Lane 4a 17.75 h, Lane 4c ≈ 13.75 h (themes added in D50). Before: ≈ 21 h (D43's item fields added 1 h to L4A-02, L4A-06a/b and L4A-07). Session 2 starts L4A-04a–c once L4A-02 is merged into the lane branch; until then it runs L4A-05 on the phone.

## Tickets

Each ticket is its own folder under [docs/tickets/](../tickets/README.md): `spec.md` (what and why) and `plan.md` (build steps and proposed tests). The front-matter in each `spec.md` is the source for sizes and dependencies; IDs in the graph above that end in a letter range (for example `L1-08a–c`) were split.

| Ticket | Title | Size | Waits for |
|---|---|---|---|
| [L4A-01](../tickets/L4A-01-project-skeleton-and-build/spec.md) | Project skeleton and build | 1.75 h | A-GATE |
| [L4A-02](../tickets/L4A-02-apiclient-and-contract-models/spec.md) | ApiClient and contract models | 1.75 h | L4A-01 |
| [L4A-03](../tickets/L4A-03-server-url-supabase-connection-sign/spec.md) | Server URL, Supabase connection, sign-in | 2.0 h | L4A-02 |
| [L4A-04a](../tickets/L4A-04a-share-sheet-save/spec.md) | Share sheet: save and first run (F03) | 2.5 h | L4A-02, L4A-05 |
| [L4A-04b](../tickets/L4A-04b-offline-share-queue/spec.md) | Offline share queue (D48) | 0.75 h | L4A-04a |
| [L4A-04c](../tickets/L4A-04c-why-saved-chips/spec.md) | \"Why I saved this\" chips (D48) | 0.5 h | L4A-04a, L4A-04b |
| [L4A-05](../tickets/L4A-05-s2-spike-what-each-app/spec.md) | S2 spike: what each app's share intent delivers | 0.75 h | L4A-01 |
| [L4A-07](../tickets/L4A-07-item-view/spec.md) | Item view | 2.25 h | L4A-06a |
| [L4A-11](../tickets/L4A-11-push-channels-registration-deep-links/spec.md) | Push: channels, registration, deep links | 1.25 h | L4A-03, L4A-10 |
| [L4A-12](../tickets/L4A-12-import-upload/spec.md) | Import upload | 1.0 h | L4A-06a, L4A-06b, L4A-11 |
| [L4A-14](../tickets/L4A-14-posthog-analytics-errors-and-the/spec.md) | PostHog analytics, errors and the 'Share usage data' switch | 0.75 h | L4A-03, L4A-13b |
| [L4A-15](../tickets/L4A-15-signing-and-the-android-release/spec.md) | Signing and the `android-release` workflow | 1.0 h | L4A-01 |
| [L4A-16](../tickets/L4A-16-day-2-checkpoint-verification-against/spec.md) | Day-2 checkpoint verification against staging | 0.75 h | C-01, L4A-03, L4A-04a, L4A-04b, L4A-04c, L4A-08, L4A-09, L4A-11, L4A-12, L4A-14, L4A-13a, L4A-13b |
| [L4A-17](../tickets/L4A-17-lane-done-check/spec.md) | Lane done check | 0.75 h | L4A-15, L4A-16, L4C-03 |

L4A-06a/b, L4A-08, L4A-09, L4A-10 and L4A-13 are owned by Lane 4c: see [lane-4c-android-features.md](lane-4c-android-features.md).

## Contract changes requested

1. **New file `.github/workflows/android-release.yml`** (decision 31): written by this lane in L4A-15, merged by the integration owner because `.github/workflows/*` is shared. Needs GitHub secrets `INFISICAL_CLIENT_ID`/`INFISICAL_CLIENT_SECRET` (the CI machine identity) and Infisical `prod` path `/android` holding the six `ANDROID_*` secrets.

## Decisions (README)

Answered by the user; recorded in README "Decisions taken".

| # | Decision | Where it lands |
|---|---|---|
| D22 | OkHttp stays 4.12.0; supabase-kt uses Ktor's Android engine (`io.ktor:ktor-client-android` 3.6.0), not the OkHttp engine, whose 3.6.0 release pulls OkHttp 5.5.0. `kotlinx-serialization-json` resolves to 1.11.0 (required by supabase-kt 3.9.0) instead of the listed 1.9.0. Architecture "Tools and packages > Android app" needs both lines updated. | Global Constraints, L4A-01 Step 4 |
| D23 | `applicationId` = `com.caygnus.snipple` (reverse of `snipple.caygnus.com`), final; registered as the Firebase Android app before hour 0. | Global Constraints, L4A-01 |
| D24 | The share sheet saves at once and shows "Saved" for about 2.5 s (with "Open"), then returns to the source app; no note or collection step. Architecture decision 51 changes the copy: "Saved to Snipple" with an optional `Add a note` action (`docs/brand/voice.md` "Share-sheet toast"); still no required step. | L4A-04a–c |
| D25 | Google sign-in on self-hosted servers is documentation only: C-05's self-host doc tells self-hosters to add the published app's web client id to their Supabase Google provider; magic link works without it. No contract change. | What this lane needs from others (C-05) |
| D38 | No `coil-svg`: the app bundles vector drawables for the built-in platforms (instagram, tiktok, youtube, linkedin, x, reddit, web); other slugs get a generic icon; names still come from `listPlatforms`. | Global Constraints, L4A-06a/b |

- D34 (added after drafting): when `getConfig.upgrade_enabled` is false (and `billing_enabled` is true), L4A-13's billing section shows the plan and usage with a disabled "Paid plan coming soon" button instead of opening checkout; add a view-model test for it.
