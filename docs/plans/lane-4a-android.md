# Lane 4a: Android App Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The native Android app in `apps/android`: share-sheet capture (F03) plus every v1 screen against the frozen API contract, Supabase sign-in, FCM push in the `digest` and `reminders` channels, and a signed APK and AAB built by the `android-v*` release workflow.

**Architecture:** One Gradle module `:app` built the way Runable v3's Android app is (`/Users/omkar/src-code/core-runable/v3/apps/android`): `SnippleApplication` → `AppServices` (every client `by lazy`, no DI framework) → `MainActivity` (Navigation Compose), one folder per feature with its `*Api.kt` (hand-written `@Serializable` request/response classes beside the code that uses them, against `api/openapi.yaml`), a `*ViewModel` exposing `StateFlow`s, and composables in `ui/`. The user types only a server URL; `getConfig` supplies the Supabase URL and anon key (P6), supabase-kt keeps the session, and one `ApiClient` over OkHttp adds the access token. A separate translucent `ShareActivity` saves shared links and returns the user to the app they shared from.

**Tech Stack:** Kotlin 2.4.10, AGP 9.1.1, Gradle wrapper 9.3.1 (Runable's), Compose `ui`/`foundation` 1.11.4, Material 3 1.4.0, `activity-compose` 1.13.0, `navigation-compose` 2.10.2, lifecycle 2.11.0, coroutines 1.11.0, OkHttp 4.12.0 (+ logging interceptor, debug only), `kotlinx-serialization-json` 1.11.0 (architecture lists 1.9.0; D22), supabase-kt `auth-kt` BOM 3.9.0 with Ktor's Android engine `io.ktor:ktor-client-android` 3.6.0 (D22; resolves `kotlinx-serialization-json` to 1.11.0), `androidx.credentials` 1.5.0 + `credentials-play-services-auth` 1.5.0 + `googleid` 1.1.1, `firebase-messaging` 26.0.0 + Google Services plugin 4.5.0, Coil 3.5.0 (`coil-compose`, `coil-network-okhttp`), DataStore Preferences 1.2.1, `androidx.browser` 1.9.0, Timber 5.0.1, `posthog-android` 4.3.4 (decision 35), `core-splashscreen` 1.2.0, `core-ktx` 1.17.0. Test only: `kotlin("test")` (JUnit 4), `kotlinx-coroutines-test` 1.11.0, `com.squareup.okhttp3:mockwebserver` 4.12.0.

**Spec:** `docs/architecture.md` ("Android app", "Push notifications", "Device-side capture", "Search", "Account deletion", "Tools and packages > Android app", "Platform-neutral data layer", decisions 20, 21, 31, 34); `docs/plans/phase-a-foundation.md` A-03 (schemas and operations: the only names this lane uses); `docs/plans/README.md` (D2, D7, P6, F-ids); `docs/roadmap.md` Lane 4a; `docs/product.md` §6 (first run, wording); `docs/plans/lane-2-fetcher-import.md` (import screen copy); `docs/research/instagram-export.md`, `docs/research/platform-exports.md`; Runable `apps/android/AGENTS.md`.

## Global Constraints

- `minSdk = 26`, `targetSdk = 36`, `compileSdk = 37`; JVM target 17 (Runable); JDK from `mise.toml` (A-01).
- `applicationId` and `namespace` = the reverse of the hosted domain (D23); `com.caygnus.snipple` (for `snipple.caygnus.com`), final; the Firebase Android app is registered with it before hour 0. Source root `apps/android/app/src/main/java/com/caygnus/snipple`, written `$P` below; tests `apps/android/app/src/test/java/com/caygnus/snipple`, written `$T`.
- OkHttp stays 4.12.0 (with Coil's `coil-network-okhttp`); supabase-kt runs on Ktor's Android engine, so no OkHttp 5 reaches the classpath (D22). `kotlinx-serialization-json` resolves to 1.11.0 because supabase-kt 3.9.0 requires it (Gradle picks it over the catalog's 1.9.0); the catalog says 1.11.0 so the two agree.
- Push payload exactly as phase-a "Push payload": `android.notification.channel_id` `digest` | `reminders`, `data {link, notification_id, kind}` with `kind` `digest` | `reminder`, `link` `snipple://digest/<digest_id>` or `snipple://item/<item_id>`.
- Only the operations and schemas in phase-a A-03, by their exact operationId and JSON names; every field `@SerialName("snake_case")`.
- `ApiJson = Json { ignoreUnknownKeys = true; explicitNulls = false }`; times are `java.time.Instant` through `api/Timestamps.kt`; ids are `String`.
- Requests go only to `<server>/v1/...`; the bearer token is added only by `ApiClient`; Coil, Custom Tabs and link-outs use `AppServices.network` (no auth header).
- Parsing code (`SharedText`, `LinkTarget`, `PushMessage`, `ServerUrl`, `ItemBanner`, `DigestDay`, `Timezones`) imports nothing from `android.*`, so JVM tests run without Robolectric.
- Share: `ACTION_SEND` with `text/plain` only; `createItem` body is the `SavedPost` fields `url` and `text` (shared text minus the URL) plus `source: "app"`; no `platform`, `title` or `author` (the server detects the platform); the phone never fetches post metadata (D7). Upload (`uploadItem`) is not used by Android.
- Platforms are free-text slugs (decision 34): no enum anywhere in the app. Names come from the no-auth `listPlatforms` (`GET /v1/platforms` → `PlatformInfo{slug, name, icon_url}`), cached in DataStore; filter chips are built from that list. Icons are bundled vector drawables for the built-in platforms (`ic_platform_{instagram,tiktok,youtube,linkedin,x,reddit,web}`, D38); any other slug gets `ic_platform_generic`, and an unknown slug missing from `listPlatforms` shows the slug as its name. `icon_url` is not loaded (no SVG decoder, D38).
- Untrusted content (caption, transcript, OCR text, page text, summary, `source_summary`, link-card and quoted-post text, structured fields, Ask answer) renders as plain `Text`: no autolink, no `LinkAnnotation`, no HTML. `author.url` and `extra` are not linked or rendered (`extra` is never shown). `author.avatar_url` and `LinkCard.image_url` are never loaded: they are third-party CDN URLs that expire and would leak the user's IP. Tappable links come only from `item.url`, the `url` of an item's `card`, `quote` and `in_reply_to` (same `Links.open`), `collection.public_url`, `TelegramLinkCode.deep_link` and billing `UrlResponse.url`, and `Links.open` refuses anything but `http`/`https` (`tg` is opened through `https://t.me/...`).
- Deep links: `snipple://item/<uuid>`, `snipple://digest/<uuid>` (and `snipple://digest` = latest), `snipple://auth` (magic link return). Anything else opens Home.
- Push channels `digest` and `reminders`, created in `SnippleApplication.onCreate`.
- Logging through `log/Logger.kt` (Timber): debug tree in debug builds only; release logs warnings and errors with no user content (never URLs, post text, notes, Ask questions, emails, tokens).
- Strings shown to people live in `res/values/strings.xml`; English only in v1. Wording follows product.md §6 (no "second brain", "semantic search", downloader wording).
- Left out (architecture): Room, in-app review/update, RevenueCat, product flavours, PostHog session replay.
- PostHog (decision 35) only through `analytics/Analytics.kt`: set up from `getConfig.posthog_key`/`posthog_host` (absent = off), `identify` with the Supabase user UUID and no person properties, screen views (route name without arguments) and UI taps (`AnalyticsEvent`, no properties), exceptions; never content (URLs, ids in properties, post text, notes, questions, emails, search queries); session replay off; opted out locally when `Me.share_usage_data` is false. Core product events are sent by the server, not the app.
- Release builds come only from `.github/workflows/android-release.yml` on a published release tagged `android-v*` (decision 31): `versionName` = tag minus `android-v`, `versionCode` = workflow run number. Push CI runs no Android build; unit tests run locally (`turbo run test --filter=android`) and in that workflow.

## Review Focus

1. **Shared text that is not just a URL**: prose around the link, trailing punctuation, `(…)` in Wikipedia links, two links, upper-case scheme, no link, LinkedIn's `lnkd.in` short links, text over 200,000 characters. A wrong parse saves the wrong link or loses the post text. Tests in L4A-04 (`SharedTextTest`, plus one case per app from S2 in L4A-05).
2. **A notification tapped while the app is killed**: FCM puts `data` in the launch intent's extras, not in `intent.data`, so a deep link read only from `intent.data` opens Home. `PushService.handleIntent` (copied from Runable) builds the notification itself, and `LinkIntent` reads both. Tests in L4A-11 (`LinkIntentTest.readsLinkFromExtras`, `PushMessageTest.rejectsForeignLinks`).
3. **Google ID-token nonce**: Supabase wants the raw nonce and Google wants its SHA-256 hex; Runable's `GoogleSignIn` passes the raw nonce to Google (its server is not Supabase), so a straight copy fails every Google sign-in. Test in L4A-03 (`NonceTest`).
4. **Bearer token leaving the server**: thumbnails are signed CDN URLs and billing URLs are Dodo's; a shared interceptor would send the Supabase token to both. Test in L4A-02 (`ApiClientTest.refusesAbsoluteUrls`, `thumbnailClientHasNoInterceptors`).
5. **Calendar values the server rejects or misreads**: digest `day` is 0 = Sunday while `java.time.DayOfWeek` is 1 = Monday … 7 = Sunday; some phones report `GMT+05:30`, which is not IANA and gets a 422. Tests in L4A-13 (`DigestDayTest`, `TimezonesTest`).

## Feature coverage

Lane 4a owns F03. The other rows are screens over behaviour owned by the lane named in README's table.

| Feature | Tickets |
|---|---|
| F03 Android share-sheet app (owner) | L4A-04, L4A-05, L4A-17 |
| F02 Import from exports (upload UI) | L4A-12 |
| F05, F06, F07, F08, F15 (item text, languages, OCR, structured info shown) | L4A-07 |
| F09 Search by vague memory (modes) | L4A-06 |
| F10 Filters | L4A-06, L4A-08 |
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
| Web account-deletion URL for the Play listing | Lane 4b | not needed until C-08 |
| Self-host doc line: add the published app's Google web client id to the self-hoster's Supabase Google provider (D25) | C-05 | magic link |

## Ticket graph

```mermaid
graph LR
  G[A-GATE] --> L01[L4A-01 project + build]
  L01 --> L02[L4A-02 ApiClient + contract models]
  L01 --> L05[L4A-05 S2 share research]
  L02 --> L03[L4A-03 server URL + sign-in]
  L02 --> L04[L4A-04 share sheet]
  L05 --> L04
  L02 --> L06[L4A-06 library, search, transcribe]
  L06 --> L07[L4A-07 item view]
  L07 --> L08[L4A-08 Ask]
  L07 --> L09[L4A-09 collections]
  L07 --> L10[L4A-10 reminders + digest]
  L06 --> L12[L4A-12 import upload]
  L03 --> L11[L4A-11 push]
  L10 --> L11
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
| Session 2 (screens) | L4A-05 (from L4A-01, needs the phone) → L4A-04 → L4A-06 → L4A-07 → L4A-08 → L4A-09 → L4A-10 → L4A-12 |
| Both, day 2 | L4A-16 → L4A-17 |

**After D47 and D48:** Find and Library (L4A-06), Ask (L4A-08), Folders (L4A-09), Reminders and digest (L4A-10) and Settings (L4A-13) belong to Lane 4c ([lane-4c-android-features.md](lane-4c-android-features.md)); Lane 4a keeps the skeleton, ApiClient, first run and sign-in, share sheet (with offline queue and chips), item view, push, import, analytics and release. Lane 4a 17.75 h, Lane 4c ≈ 13.75 h (themes added in D50). Before: ≈ 21 h (D43's item fields added 1 h to L4A-02, L4A-06 and L4A-07). Session 2 starts L4A-04 once L4A-02 is merged into the lane branch; until then it runs L4A-05 on the phone.

---

### L4A-01: Project skeleton and build

Depends on: A-GATE · Blocks: all · Parallel with: none · Size: 1.75 h · Features: — (the Marker theme, D50)

Copy, then cut. Runable files named on each line.

**Files**
- Create `apps/android/settings.gradle.kts` (← Runable `settings.gradle.kts`, `rootProject.name = "snipple-android"`, `include(":app")`), `apps/android/build.gradle.kts` (← Runable; plugins android-application, kotlin-compose, kotlin-serialization, google-services, all `apply false`; no r8 override), `apps/android/gradle/libs.versions.toml` (← Runable's, keeping only the entries in Tech Stack, plus `supabase-bom`, `supabase-auth`, `ktor-client-android` 3.6.0, `mockwebserver`, `kotlinx-coroutines-test`; `serializationJson = "1.11.0"`), `apps/android/gradle/wrapper/*` + `gradlew` (← Runable, Gradle 9.3.1), `apps/android/gradle.properties` (← Runable), `apps/android/.gitignore` (`app/google-services.json`, `*.jks`, `local.properties`), `apps/android/package.json`, `apps/android/AGENTS.md` (← Runable `AGENTS.md`: keep Structure, the feature-folder layout, MVVM, Compose rules; drop v0/v3, agent, crayon, Room, AppsFlyer, Intercom; keep "never call the analytics SDK directly"; add this plan's Global Constraints that are rules).
- Create `apps/android/app/build.gradle.kts` (← Runable `app/build.gradle.kts` minus flavours, Room, the PostHog Gradle plugin, i18n, diagrams), `app/proguard-rules.pro`, `app/src/main/AndroidManifest.xml`, `$P/SnippleApplication.kt` (← `RunableApplication.kt`: `Logger.plant()`, `services.pushTray.channels()`, Coil `ImageLoader` on `services.network`), `$P/LauncherActivity.kt` (← copy), `$P/MainActivity.kt` (splash, `NavHost` with empty routes `HomeRoute`, `SignInRoute`), `$P/AppServices.kt` (← `AppServices.kt`: `network`, `http` with debug-only `HttpLoggingInterceptor` at `BASIC`, `preferences` DataStore), `$P/log/Logger.kt` (← copy; release tree calls `Analytics.captureError(t, "source" to tag)` for errors, never the message, wired in L4A-14), `$P/ui/Links.kt` (← copy; add `isWeb`), `$P/ui/LoadFailed.kt`, `$P/ui/Loading.kt` (← copy `LoadingDots`, `Spinner` only), `$P/snackbar/Snackbars.kt` (← copy), `$P/ui/theme/{Color,Type,SavebenchTheme}.kt` (← Runable `ui/theme` without accent/agent colours).
- Create `$P/ui/theme/SnippleColors.kt` (an `@Immutable data class SnippleColors` with one field per token in `docs/brand/colour.md` "Tokens": `surfacePage`, `surfaceRaised`, `textPrimary`, `textSecondary`, `line`, `actionPrimaryBg`, `actionPrimaryText`, `mark`, `highlightBg`, `highlightText`, `accentText`, `focusRing`, `danger`; `MarkerLight` and `MarkerDark` with the values from that table), `$P/ui/theme/SnippleTheme.kt` (`SnippleTheme(dark = isSystemInDarkTheme())` provides `LocalSnippleColors` and maps the tokens onto `MaterialTheme.colorScheme`; no dynamic colour). Screens read `SnippleTheme.colors.<token>`, never a raw colour (D50). `$P/ui/theme/SnippleTypography.kt`: the scale in `docs/brand/type.md` (Display 40/44 800, Title 28/32 700, Heading 18/24 600, Body 16/24 400, Quote 20/26 and 23/30, Label 15/20 600, Caption 13/18 500) in Hanken Grotesk; Devanagari text falls back to Noto Sans Devanagari; the quote styles pick Fraunces Italic 500 (one bundled static Latin subset in `res/font/`) or Tiro Devanagari Hindi by the quote's script, following that file's Android column (D52).
- Test: `$T/BuildConfigTest.kt`, `$T/ui/theme/SnippleColorsTest.kt` (`MarkerLight.textPrimary == Color(0xFF1C1B18)`, `MarkerDark.highlightBg == Color(0xFF5A4B0E)`), `$T/ui/theme/SnippleTypographyTest.kt` (`quoteStyleFor("मुझे याद है")` uses Tiro Devanagari Hindi; `quoteStyleFor("I remember")` uses Fraunces Italic; `body.fontSize == 16.sp`).

**Interfaces** Produces: `apps/android/package.json` `{"name": "android", "private": true, "scripts": {"build": "./gradlew assembleDebug", "check-types": "./gradlew compileDebugKotlin", "test": "./gradlew testDebugUnitTest"}}`. `BuildConfig` fields from Gradle properties or `local.properties` keys `snipple.<key>`: `DEFAULT_SERVER_URL` (default `https://snipple.caygnus.com`), `GOOGLE_WEB_CLIENT_ID` (default empty = Google button hidden), `DEBUG_SUPABASE_URL` / `DEBUG_SUPABASE_ANON_KEY` (debug only, L4A-03). `versionName` from `snipple.versionName` (default `0.0.0-dev`), `versionCode` from `snipple.versionCode` (default `1`). Manifest placeholder `usesCleartextTraffic` = `true` for debug, `false` for release.

- [ ] Step 1: `BuildConfigTest.defaultsForDebug`: `BuildConfig.VERSION_NAME == "0.0.0-dev"`, `BuildConfig.DEFAULT_SERVER_URL.startsWith("https://")`.
- [ ] Step 2: `./gradlew testDebugUnitTest` → FAIL (no project).
- [ ] Step 3: Write the files. The Google Services plugin is applied only when `app/google-services.json` exists (`if (file("google-services.json").exists()) apply(plugin = "com.google.gms.google-services")`), so local builds and tests work without it.
- [ ] Step 4: Dependency check: `./gradlew :app:dependencies --configuration releaseRuntimeClasspath | grep -E "okhttp|serialization-json|ktor-client"`: only `com.squareup.okhttp3:okhttp:4.12.0`, no `okhttp-jvm` and no `ktor-client-okhttp` (D22); `kotlinx-serialization-json` resolves to 1.11.0.
- [ ] Step 5: `./gradlew testDebugUnitTest assembleDebug` → PASS; `bun install && turbo run test --filter=android` from the repo root → PASS.

**Done when:** `cd apps/android && ./gradlew testDebugUnitTest assembleDebug` ends `BUILD SUCCESSFUL` and the APK installs and opens to an empty sign-in screen on a phone (`adb install app/build/outputs/apk/debug/app-debug.apk`).

---

### L4A-02: ApiClient and contract models

Depends on: L4A-01 · Blocks: L4A-03, L4A-04, L4A-06 · Parallel with: L4A-05 · Size: 1.75 h · Features: —

**Files**
- Create `$P/api/ApiClient.kt` (← Runable `api/RpcClient.kt`: same `call` shape, `Dispatchers.IO`, error-body decoding; REST methods instead of RPC), `$P/api/ApiError.kt`, `$P/api/ApiJson.kt` (← Runable `stream` `AppJson`), `$P/api/Timestamps.kt` (← copy), `$P/item/ItemsApi.kt` (types `Author{id?, name?, handle?, url?, avatar_url?}` (`id` a `String`: TikTok and X ids are 19 digits), `ItemStatus`, `Depth`, `ItemCard` (`platform: String`, `kind: String?`, `author: Author?`, `sensitive: Boolean`), `LinkCard{url, title?, description?, image_url?}`, `PostRef` (only the fields the app shows: `url`, `platform?`, `kind?`, `title?`, `text?`, `author: Author?`; the rest is ignored), `Item` (adds `external_id`, `published_at`, `extra: JsonObject?`, and the D43 source fields `subtype?`, `source_summary?`, `source_tags: List<String>`, `community?`, `site_name?`, `edited_at?`, `text_partial: Boolean`, `card: LinkCard?`, `quote: PostRef?`, `in_reply_to: PostRef?`), `ItemDetail`, `Structured`, `CreateItemRequest` (only the `SavedPost` fields Android sends, `url` and `text`, then `source`, `thumbnail_url`, `note`, `collection_id`; all but `url` nullable), `CreateItemResponse`, `ItemPage`; methods in later tickets).
- Test: `$T/api/ApiClientTest.kt`, `$T/api/ContractJsonTest.kt`, fixtures `apps/android/app/src/test/resources/contract/{platforms,item_card,item_detail,create_item_response,item_page,search_response,ask_response,me,server_config,import,collection,reminder,digest,telegram_link_code,url_response,error_429,error_422}.json` (written by hand from `api/openapi.yaml`, every optional field present in at least one file).

**Interfaces** Produces:
```kotlin
class ApiError(val status: Int, val code: String?, message: String) : Exception(message)
class ApiClient(http: Lazy<OkHttpClient>, private val baseUrl: suspend () -> HttpUrl, private val token: suspend () -> String?, private val refresh: suspend () -> String?) {
    suspend inline fun <reified O> get(path: String, query: List<Pair<String, String>> = emptyList()): O
    suspend inline fun <reified I, reified O> post(path: String, body: I): O
    suspend inline fun <reified I, reified O> patch(path: String, body: I): O
    suspend fun delete(path: String, query: List<Pair<String, String>> = emptyList())
    suspend fun <T> send(path: String, build: Request.Builder.(HttpUrl) -> Unit, read: (Response) -> T): T // multipart, streams
}
```
`path` must start with `/v1/` (`require`). On 401 it calls `refresh()` once and retries once with the new token; a second 401 throws. 204 and empty bodies decode to `Unit`.

- [ ] Step 1: Tests (MockWebServer):
  - `addsBearer`: `token = { "t1" }` → recorded header `Authorization: Bearer t1`.
  - `refusesAbsoluteUrls`: `get<Unit>("https://cdn.example.com/x")` throws `IllegalArgumentException`, 0 requests recorded.
  - `retriesOnceAfter401`: responses 401, 200 `{}`; `refresh = { "t2" }` → 2 requests, the second with `Bearer t2`. With 401, 401 → `ApiError(status = 401)` and exactly 2 requests.
  - `decodesErrorBody`: 429 with `error_429.json` → `ApiError(429, "too_many_requests", "…")`.
  - `nonJsonError`: 502 `text/html` → `ApiError(502, code = null, message = "Request failed with status 502")`.
  - `thumbnailClientHasNoInterceptors`: `AppServices.network.interceptors.isEmpty()` (built with a plain `OkHttpClient()` as Runable's).
  - `ContractJsonTest.roundTrips_<fixture>` for every fixture: decode to its type, encode, `ApiJson.parseToJsonElement` equal to the input.
  - `unknownPlatformKept`: `item_card.json` with `"platform": "bluesky"` decodes to `platform == "bluesky"`; `item_detail.json` keeps `extra` as a `JsonObject` through the round trip.
  - `unknownFieldIgnored`: `item_card.json` plus `"new_field": 1` decodes.
  - `sourceFieldsDecode`: `item_detail.json` with `card`, `quote`, `in_reply_to`, `source_tags`, `sensitive: true` and `author.id "6582536342634676230"` decodes, and `author.id` equals that string exactly.
  - `requestOmitsNulls`: `CreateItemRequest(url = "https://x.com/i/status/1", source = "app")` encodes exactly `{"url":"https://x.com/i/status/1","source":"app"}`.
  - `instantParses`: `"2026-12-13T09:00:00Z"` → `Instant.parse` value.
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*ApiClientTest*' --tests '*ContractJsonTest*'` → FAIL.
- [ ] Step 3: Implement. Enums `ItemStatus`, `Depth`, `SearchMode` (closed sets in A-03) are Kotlin enums; `platform` is a `String`; they are with `@SerialName` per value.
- [ ] Step 4: Same command → PASS.

**Done when:** `./gradlew testDebugUnitTest --tests '*ApiClientTest*' --tests '*ContractJsonTest*'` → `BUILD SUCCESSFUL`, 15+ tests.

---

### L4A-03: Server URL, Supabase connection, sign-in

Depends on: L4A-02 · Blocks: L4A-11, L4A-13, L4A-16 · Parallel with: L4A-04, L4A-06 · Size: 2 h · Features: —

**Files**
- Create `$P/server/ServerConfig.kt` (`ServerConfig` with every A-03 field, including `web_app_url`, + `ConfigApi`), `$P/server/ServerUrl.kt`, `$P/server/ServerSettings.kt` (DataStore Preferences: `server_url`, `server_config` JSON), `$P/server/ServerConnection.kt`, `$P/auth/AuthRepository.kt` (supabase-kt; shape of Runable `auth/AuthRepository.kt` `signInWithGoogle`/`browserSignedIn`/`signedIn`, nothing else of it), `$P/auth/GoogleSignIn.kt` (← copy Runable `auth/GoogleSignIn.kt`, nonce hashed), `$P/auth/Nonce.kt`, `$P/auth/AuthViewModel.kt` (← Runable `auth/AuthViewModel.kt` shape), `$P/auth/SignInRoute.kt`, `$P/auth/ui/SignInScreen.kt` (Google button, email field + "Email me a sign-in link", "Using your own server?" row), `$P/auth/ui/ServerScreen.kt`, `$P/link/LinkTarget.kt`, `$P/link/LinkIntent.kt` (← Runable `link/`), `$P/link/PendingLinks.kt` (← copy).
- Modify `AndroidManifest.xml` (`MainActivity` `singleTask` with `VIEW` filter, scheme `snipple`; a second `VIEW` filter `android:autoVerify="true"`, scheme `https`, host `${appLinkHost}`, `pathPrefix="/items/"` (D41), with `appLinkHost` a manifest placeholder from `DEFAULT_SERVER_URL`'s host, `snipple.caygnus.com`), `AppServices.kt`, `MainActivity.kt`.
- Test: `$T/server/ServerUrlTest.kt`, `$T/auth/NonceTest.kt`, `$T/link/LinkTargetTest.kt`, `$T/link/LinkIntentTest.kt`, `$T/server/ServerConnectionTest.kt`.

**Interfaces**
```kotlin
object ServerUrl { fun normalize(input: String, allowHttp: Boolean): String? }
class ServerConnection(settings: ServerSettings, http: Lazy<OkHttpClient>, scope: CoroutineScope) {
    val config: StateFlow<ServerConfig?>
    suspend fun connect(url: String): ServerConfig   // GET /v1/config, then saves and (re)builds the SupabaseClient
    fun supabase(): SupabaseClient                   // Auth installed: scheme "snipple", host "auth", FlowType.PKCE
}
class AuthRepository(connection: ServerConnection, beforeSignOut: suspend () -> Unit = {}) { // AppServices passes { push.unregister() } from L4A-11
    val signedIn: StateFlow<Boolean>
    suspend fun signInWithGoogle(google: GoogleIdToken)  // IDToken, provider Google, nonce = google.rawNonce
    suspend fun sendMagicLink(email: String)            // OTP, redirectUrl "snipple://auth"
    suspend fun linkReturned(intent: Intent)            // supabase.handleDeeplinks(intent)
    suspend fun accessToken(): String?; suspend fun refresh(): String?
    suspend fun signOut()                               // beforeSignOut() first, then auth.signOut(); local sign-out if the server call fails
    suspend fun forgetLocally()                         // after deleteMe: signOut(SignOutScope.LOCAL), clears saved config except server_url
}
sealed interface LinkTarget { data object Home; data class Item(val id: String); data class Digest(val id: String?); data object Auth
    companion object { fun parse(link: String?): LinkTarget } }
data class LinkIntent(val target: LinkTarget, val fromPush: Boolean, val notificationId: String?) {
    companion object { fun from(action: String?, data: String?, extra: (String) -> String?): LinkIntent?; fun from(intent: Intent): LinkIntent? } }
```
Changing the server URL calls `signOut()` against the old server first. `ServerScreen` validates by calling `connect`; failure shows "No Snipple server answered at that address".

- [ ] Step 1: Tests:
  - `ServerUrlTest`: `normalize("example.org", false) == "https://example.org"`; `"https://x.org/" → "https://x.org"`; `"https://x.org/v1" → "https://x.org"`; `"http://10.0.2.2:8080"` → null when `allowHttp = false`, `"http://10.0.2.2:8080"` when true; `"ftp://x.org" → null`; `" " → null`.
  - `NonceTest.sha256Hex`: `Nonce.sha256Hex("abc") == "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"`; `GoogleSignIn` passes `Nonce.sha256Hex(raw)` to `setNonce` (asserted through `GoogleSignIn.options(clientId, raw).nonce`, the builder split out for the test).
  - `LinkTargetTest`: `snipple://item/2b0c6c1e-5a43-4f7e-9d0f-1c2b3a4d5e6f` → `Item(id)`; `snipple://item/not-a-uuid` → `Home`; `snipple://digest/<uuid>` → `Digest(uuid)`; `snipple://digest` → `Digest(null)`; `https://snipple.caygnus.com/items/<uuid>` → `Item(id)` (App Link, D41); `https://snipple.caygnus.com/settings` → `Home`; `https://other.example/items/<uuid>` → `Home`; `snipple://auth?code=x` → `Auth`; `https://evil.example/item/<uuid>` → `Home`; `snipple://item/<uuid>/extra` → `Home`; `null` → `Home`.
  - `LinkIntentTest.readsLinkFromData` (`ACTION_VIEW`, data `snipple://item/<uuid>`) → `Item`; `readsLinkFromExtras` (action `android.intent.action.MAIN`, data null, extras `link`, `notification_id = "n1"`) → `Item`, `fromPush = true`, `notificationId = "n1"`; neither → null.
  - `ServerConnectionTest.connectSavesConfig`: MockWebServer `server_config.json` → `config.value.billingEnabled == true`, saved URL equals the server URL; `connectRejects404` → throws, nothing saved.
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*ServerUrl*' --tests '*Nonce*' --tests '*Link*' --tests '*ServerConnection*'` → FAIL.
- [ ] Step 3: Implement. Debug-only shortcut in `ServerConnection.connect`: when `getConfig` answers 501 `not_implemented` and `BuildConfig.DEBUG`, use `DEBUG_SUPABASE_URL`/`DEBUG_SUPABASE_ANON_KEY` with `billing_enabled = false`, `push_enabled = false` (comment `shortcut: only until Lane 1's getConfig is on the checkpoint server; removed in L4A-16`). A magic link opened on another device fails PKCE: the screen says "Open the link on this phone".
- [ ] Step 4: Same command → PASS. On a phone against local Supabase (`supabase start`, server URL `http://<laptop-ip>:8080`, Inbucket at `:54324`): magic link signs in and `signedIn` turns true.

**Welcome screen (D47, `docs/brand/journeys.md`, approved 2026-12-13):** first open shows Welcome before Sign in: the line "Saving is easy. Finding is Snipple.", one quote-card example, and "No passwords to your apps, ever". Sign in then puts Google first, the email link second, and "Using your own server?" last and small. Test: a fresh install opens on Welcome; "Continue" opens Sign in.

**Done when:** the Step 2 command passes, and the debug build signs in by magic link against local Supabase on a real phone.

---

### L4A-04: Share sheet (F03)

Depends on: L4A-02, L4A-05 (fixtures only; start without them) · Blocks: L4A-16 · Parallel with: L4A-03, L4A-06 · Size: 3.75 h · Features: F03

**Files**
- Create `$P/share/SharedText.kt`, `$P/share/ShareActivity.kt` (translucent, `excludeFromRecents`, `taskAffinity=""`, `ACTION_SEND` + `text/plain` filter; reads `EXTRA_TEXT` as Runable `chat/SharedContent.kt` does, text only), `$P/share/ShareViewModel.kt`, `$P/share/PendingShare.kt` (← Runable `link/PendingLinks.kt`: one pending share in DataStore), `$P/share/ui/ShareSheet.kt`; modify `item/ItemsApi.kt` (`create`), `AndroidManifest.xml`.
- Test: `$T/share/SharedTextTest.kt`, `$T/share/ShareViewModelTest.kt`.

**Interfaces**
```kotlin
data class SharedText(val url: String, val text: String?) { companion object { fun parse(text: String?): SharedText? } }
class ItemsApi(api: ApiClient) { suspend fun create(request: CreateItemRequest): CreateItemResponse /* … */ }
sealed interface ShareState { Saving; NoLink; TooLong; SignedOut; RateLimited; data class Saved(val duplicate: Boolean, val requeued: Boolean, val restored: Boolean, val status: ItemStatus, val itemId: String); data class Failed(val retrying: Boolean) }
```
Parse: the first match of `(?i)https?://[^\s<>"]+`; strip trailing `.,;:!?'"]}` and a trailing `)` unless the URL holds a `(`; `text` = the shared text with that match removed, runs of spaces/tabs collapsed to one, each line trimmed, 3+ newlines collapsed to 2, trimmed, empty → null, cut at 200,000 characters (`SavedPost.text` limit). `url.length > 2048` → `TooLong` without a request. Signed out → the share is kept in `PendingShare`, the sheet offers "Sign in to save", and the app saves it right after sign-in. The sheet closes itself 2.5 s after `Saved` unless touched; "Open" goes to `snipple://item/<id>`. No note or collection step on the sheet (D24).

Messages: new → "Saved. You can search it in a minute."; `restored` → "Restored" (a deleted save brought back with its data, decision 37); `duplicate` → "Already saved"; `requeued` → "Saved again; trying it once more"; status `over_quota` → "Saved. You've reached this month's limit, so it will be read when the limit resets" (+ "Upgrade" when `billing_enabled`); 429 → "Too many saves in a minute. Try again shortly."; 400/422 → "That link can't be saved".

- [ ] Step 1: Tests:
  - `SharedTextTest`: `urlOnly` (`https://www.instagram.com/reel/C1a2B3c4D5e/?igsh=zz` → same URL, text null); `textThenUrl` (`"Check this out! #recipe https://vm.tiktok.com/ZMabc/"` → URL `https://vm.tiktok.com/ZMabc/`, text `"Check this out! #recipe"`); `trailingPunctuation` (`"see https://example.com/a."` → `https://example.com/a`); `parenthesesKept` (`https://en.wikipedia.org/wiki/Foo_(bar)`); `firstOfTwo` (`"a https://x.com/u/status/1 b https://y.com"` → URL `https://x.com/u/status/1`, text `"a b https://y.com"`); `upperCaseScheme` (`"HTTPS://Example.com/x"` matched); `noUrl` (`"just text"` → null); `nullText` → null; `textCut` (250,000-char text + URL → text length 200,000).
  - `ShareViewModelTest` (MockWebServer, `runTest`): `savesWithSourceApp` (request body exactly `{"url":"https://vm.tiktok.com/ZMabc/","text":"Check this out! #recipe","source":"app"}`, 201 → `Saved(duplicate = false)`); `duplicate` (200, `duplicate: true` → `Saved(duplicate = true)`); `restored` (200, `restored: true` → `Saved(restored = true)`, message "Restored"); `overQuota` (card status `over_quota` → `Saved(status = OVER_QUOTA)`); `rateLimited` (429 → `RateLimited`); `tooLongSkipsRequest` (2,049-char URL → `TooLong`, 0 requests); `signedOutKeepsShare` (token null → `SignedOut`, `PendingShare` holds the text, 0 requests).
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*SharedText*' --tests '*ShareViewModel*'` → FAIL.
- [ ] Step 3: Implement.
- [ ] Step 4: Same command → PASS.

**Start and Pin Snipple (D47, `docs/brand/journeys.md`, approved 2026-12-13):** after the first sign-in, Start offers two choices: "Bring in my saves" (opens Import, L4A-12) and "Save one post" (a 10-second demo of Share → Snipple). After the first successful save, Pin Snipple shows a short share-sheet animation with "Long-press Snipple, then Pin"; it is skippable and shown once (DataStore flag). Tests: Start shows once; Pin shows after the first save only.

**Offline queue and "why" chips (D48, architecture decision 48):**
- Offline: a share with no network (or a 5xx) is stored in a small Room-free queue (DataStore JSON list) and sent by a WorkManager job with a network constraint and backoff; the share screen says "Saved, will sync when you're online". Tests: airplane-mode share → queued; network back → `createItem` called once, queue empty.
- Chips on the share screen: "Recipe to try", "Place to visit", "Buy later", "Watch later", "Remind me this weekend". A chip's words go into the item's `note`; the remind chip also calls `createReminder` for the coming Saturday 10:00 local. One tap, then the screen closes.

**Done when:** the Step 2 command passes and, on a phone, sharing from Instagram shows the Snipple target and returns to Instagram after the sheet closes (save itself verified in L4A-16).

---

### L4A-05: S2 spike: what each app's share intent delivers

Depends on: L4A-01 · Blocks: L4A-04 fixtures · Parallel with: L4A-02, L4A-03 · Size: 0.75 h · Features: F03

**Files** Create `docs/research/s2-android-share.md`; modify `$T/share/SharedTextTest.kt` (one `s2_<app>` test per row).

- [ ] Step 1: Debug build only: `ShareActivity` logs with `Logger.d` the action, type, `EXTRA_TEXT`, `EXTRA_SUBJECT`, `clipData` item count, and extras keys. On one phone, share a public post from Instagram (reel and photo post), TikTok, YouTube (video and Short), LinkedIn, X, Reddit and Chrome.
- [ ] Step 2: Write the doc: a table per app (app version, action/type, `EXTRA_TEXT` shape with the post anonymised, `EXTRA_SUBJECT`, URL host such as `lnkd.in` / `vm.tiktok.com` / `youtu.be`, tracking params, whether the post's text is included) and a "Changes" section: (a) whether `EXTRA_SUBJECT` should become `text` when the text is URL-only (YouTube and Chrome put the title there; adopt only if it holds for both); (b) hosts no built-in adapter matches (`lnkd.in` is expected: it lands as `web` until resolved), posted to the Lane 2 owner (adapters in `pkg/sources`), not fixed here.
- [ ] Step 3: Add `s2_instagram`, `s2_tiktok`, `s2_youtube`, `s2_linkedin`, `s2_x`, `s2_reddit`, `s2_chrome` to `SharedTextTest` with the anonymised strings and expected URL/text.

**Done when:** the doc has 7 app rows and `./gradlew testDebugUnitTest --tests '*SharedTextTest*'` passes with the `s2_` cases.

---

### L4A-06: Library: browse, filters, search modes, "transcribe these"

**Owner: Lane 4c (second Android developer, D48).**

Depends on: L4A-02 · Blocks: L4A-07, L4A-12 · Parallel with: L4A-03, L4A-04 · Size: 2.75 h · Features: F09, F10, F05

**Files**
- Create `$P/search/SearchApi.kt` (`SearchMode`, `SearchResult`, `SearchResponse`), `$P/item/Filters.kt` (`Filters` + `toQuery()`), `$P/item/LibraryViewModel.kt`, `$P/item/ItemRoute.kt`, `$P/home/HomeRoute.kt` (tabs Library · Ask · Collections · More, as Runable `home/HomeTab.kt`), `$P/home/ui/HomeScreen.kt`, `$P/item/ui/LibraryScreen.kt` (search field on top, filter chips, mode menu, list, selection bar), `$P/item/ui/ItemCardView.kt`, `$P/item/ui/Thumbnail.kt`, `$P/item/Thumb.kt`, `$P/item/ui/FilterSheet.kt`, `$P/platform/PlatformsApi.kt` (`PlatformInfo`, `listPlatforms`), `$P/platform/PlatformsRepository.kt` (DataStore cache, refreshed at start and after a server change), `$P/platform/ui/PlatformIcon.kt` (slug → bundled drawable, else `ic_platform_generic`), `res/drawable/ic_platform_{instagram,tiktok,youtube,linkedin,x,reddit,web,generic}.xml` (Material Symbols-weight outlines, as Runable's icon rule); modify `item/ItemsApi.kt` (`list`, `transcribe`).
- Test: `$T/item/LibraryViewModelTest.kt`, `$T/item/FiltersTest.kt`, `$T/item/ThumbTest.kt`, `$T/platform/PlatformsRepositoryTest.kt`, `$T/platform/PlatformIconsTest.kt`.

**Interfaces**
```kotlin
data class Filters(val platforms: Set<String> = emptySet(), val author: String? = null, val collectionId: String? = null, val tag: String? = null,
                   val from: Instant? = null, val to: Instant? = null, val statuses: Set<ItemStatus> = emptySet()) { fun toQuery(): List<Pair<String, String>> }
class ItemsApi { suspend fun list(filters: Filters, cursor: String?, limit: Int = 30): ItemPage; suspend fun transcribe(ids: List<String>): TranscribeResult }
class PlatformsRepository(api: PlatformsApi, preferences: DataStore<Preferences>, scope: CoroutineScope) {
    val platforms: StateFlow<List<PlatformInfo>>; fun refresh(); fun info(slug: String): PlatformInfo // unknown → PlatformInfo(slug, slug, "")
}
object PlatformIcons { @DrawableRes fun of(slug: String): Int }   // built-in slugs → bundled drawable, else ic_platform_generic
sealed interface Thumb { data object None; data class Plain(val url: String); data class Blurred(val url: String); data object Hidden // placeholder + "Sensitive"
    companion object { fun of(card: ItemCard, revealed: Boolean, sdkInt: Int): Thumb } }   // pure Kotlin, no android.*
class SearchApi(api: ApiClient) { suspend fun search(q: String, mode: SearchMode?, filters: Filters, limit: Int = 50): SearchResponse }
class LibraryViewModel(items: ItemsApi, search: SearchApi) : ViewModel() {
    val state: StateFlow<LibraryState>
    fun setQuery(q: String); fun setMode(mode: SearchMode?); fun setFilters(f: Filters); fun loadMore(); fun refresh()
    fun toggleSelected(id: String); fun clearSelection(); fun transcribeSelected()
}
```
Query typing is debounced 300 ms; empty query browses (`listItems`), otherwise `search` (no cursor in the contract: one page of 50). `mode = null` sends no `mode` (server default). Date filters are the device's local start of day for `from` and end of day for `to`. Status chips ("Waiting" = `over_quota`, "Couldn't fetch" = `blocked`) apply to browse only: `search` takes no `status` (A-03), so the chips hide while a query is typed and `search` never sends `status`. Filter chips: one per `PlatformInfo` in `listPlatforms` order; author filter matches name or handle (server side). Card: platform icon + `PlatformInfo.name`, then `author.name` or `author.handle`. Thumbnail: `AsyncImage(model = card.thumbnail_url, placeholder = ic_platform_generic, error = ic_platform_generic)`; null URL → the same (signed CDN URLs expire). A `sensitive` card shows its thumbnail blurred with a "Sensitive" label until tapped (revealed state per card id, in the view model, not persisted): `Thumb.of` gives `Blurred` (`Modifier.blur(24.dp)`) on API 31+, and `Hidden` (the placeholder, nothing loaded) below 31, where `Modifier.blur` does nothing. `card.kind` is not shown in the list. Long-press starts selection; the bar offers Transcribe (disabled above 100), Move to folder (L4A-09), Delete. `fell_back_to_keyword` shows "Showing word matches only".

- [ ] Step 1: Tests:
  - `ThumbTest`: `sensitive` false → `Plain(url)`; `sensitive` true, not revealed → `Blurred(url)` at SDK 31 and `Hidden` at SDK 30; revealed → `Plain(url)`; null `thumbnail_url` → `None` either way.
  - `FiltersTest.query`: platforms {"instagram", "tiktok"}, author `chef` → `[("platform","instagram"),("platform","tiktok"),("author","chef")]`; statuses {OVER_QUOTA} → `("status","over_quota")`; `from = 2026-12-01T00:00:00Z` → `("from","2026-12-01T00:00:00Z")`.
  - `PlatformsRepositoryTest`: `fetchesAndCaches` (`platforms.json` → `platforms.value.size` equals the fixture count, DataStore holds it); `cachedWhenOffline` (server down → cached list still served); `unknownSlugName` (`info("my-forum").name == "my-forum"`); `PlatformIconsTest` (`of("instagram") == R.drawable.ic_platform_instagram`, `of("web") == R.drawable.ic_platform_web`, `of("bluesky") == R.drawable.ic_platform_generic`).
  - `LibraryViewModelTest`: `browsesOnStart` (path `/v1/items?limit=30`); `loadMoreUsesCursor` (`next_cursor: "c2"` → second path has `cursor=c2`; a page without `next_cursor` → `loadMore()` sends nothing); `queryUsesSearch` (`setQuery("pasta")`, `setMode(RERANK)`, advance 300 ms → path `/v1/search?q=pasta&mode=rerank&limit=50`); `fellBackShown` (`fell_back_to_keyword: true` → `state.fellBack`); `searchDropsStatus` (filters with statuses {OVER_QUOTA} and query `pasta` → the search path has no `status`; with an empty query the browse path has `status=over_quota`); `emptyQueryBrowses`; `transcribeSelected` (2 ids → body `{"item_ids":["a","b"]}`, response `{"queued":1,"skipped":1}` → `state.message == Transcribed(1, 1)`, selection empty); `transcribeOver100Disabled` (101 selected → `state.canTranscribe == false`, no request).
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*LibraryViewModel*' --tests '*FiltersTest*' --tests '*ThumbTest*' --tests '*PlatformsRepository*' --tests '*PlatformIcons*'` → FAIL.
- [ ] Step 3: Implement; `@Preview`s of `LibraryScreen` with fixture cards in every status.
- [ ] Step 4: Same command → PASS.

**Find is home (D47, `docs/brand/journeys.md`, approved 2026-12-13):** the app opens on **Find** (search-first): "What do you remember?", example chips, recent finds, and a waiting-for-import card when an import is waiting. Tabs are **Find · Library · You**; Library (this ticket's browse, filters and "Transcribe these") is the second tab. Find states: empty (no saves), waiting for an import, normal, typing, results, no results, Ask answer.

**Done when:** the Step 2 command passes and the previews render all eight statuses.

---

### L4A-07: Item view

Depends on: L4A-06 · Blocks: L4A-08, L4A-09, L4A-10 · Parallel with: L4A-12 · Size: 2.25 h · Features: F05, F06, F07, F08, F13, F14, F15

**Files** Create `$P/item/ItemViewModel.kt`, `$P/item/ItemBanner.kt`, `$P/item/SourceBlocks.kt`, `$P/item/ui/ItemScreen.kt`, `$P/item/ui/StructuredView.kt`, `$P/item/ui/SourceBlocksView.kt`, `$P/item/ui/NoteEditor.kt`, `$P/item/ui/RemindSheet.kt`; `$P/resurface/ResurfaceApi.kt` (`Reminder`, `createReminder`; L4A-10 adds the rest); modify `item/ItemsApi.kt` (`get`, `open`, `updateNote`, `delete`). Test: `$T/item/ItemViewModelTest.kt`, `$T/item/ItemBannerTest.kt`, `$T/item/SourceBlocksTest.kt`.

**Interfaces**
```kotlin
sealed interface ItemBanner { Working; data class OverQuota(val upgrade: Boolean); data class Blocked(val platform: String, val reason: String?); Failed; NeedsRetry
    companion object { fun of(item: Item, billingEnabled: Boolean): ItemBanner? } }
class ItemViewModel(id: String, items: ItemsApi, resurface: ResurfaceApi, config: StateFlow<ServerConfig?>) : ViewModel() {
    val state: StateFlow<ItemState>  // item: ItemDetail?, banner, deepening, showRelated, noteTooLong, failed
    fun saveNote(note: String); fun remind(days: Int); fun delete(); fun refresh()
}
// pure Kotlin, no android.*: what the item screen shows from the D43 source fields
data class LinkRow(val title: String?, val description: String?, val url: String?)        // url null unless Links.isWeb; no image field
data class QuoteBlock(val label: String, val handle: String?, val text: String?, val url: String?) // label "Quoting" or "Replying to"; text = PostRef text, else title
object SourceBlocks { fun meta(item: Item): String?; fun card(item: Item): LinkRow?; fun quotes(item: Item): List<QuoteBlock> } // meta: subtype · community · site_name joined with " · "
```
On entry: `openItem` once, then `getItem`. While `deepening` or status in {queued, fetching, processing}, poll `getItem` every 3 s, at most 40 times. `showRelated = status == ready && related.isNotEmpty()`. Sections (plain `Text`, collapsible when long): title, `SourceBlocks.meta` as one line of plain metadata text under the platform name, a "Sensitive" label when `sensitive` (the item screen loads no image, so there is nothing to blur), summary, `summary_original` with its `language`, author (`name`, `handle` as text; `avatar_url` never loaded), `published_at`, key points, structured (recipe ingredients and steps, places, products, tools: names and text only; product and tool `url` values are model output and are shown as text, not links), note, post text (`caption`), the link card (`LinkRow`: title, description and URL as plain text, the row opens `url` through `Links.open`; `image_url` is not loaded), the quoted post and the post it replies to (`QuoteBlock`: a small indented block with the label, `@handle` and plain text, tappable to `url` like `item.url`), the source's own summary (`source_summary`, labelled "From the page"), transcript, on-screen text, page text, collections, related cards. Related cards use the list's `Thumb` rule, so a sensitive one is blurred there too. Actions: Open original (`Links.open(item.url)`), Move to folder (sheet from L4A-09), Remind (1, 3, 7, 30 days), Delete (confirm dialog, then back with a snackbar). Banner copy: Working "Reading this post…"; OverQuota "Waiting: you've reached this month's limit" + Upgrade; Blocked "{PlatformInfo.name} didn't let us fetch this; the text you shared is kept" + `error`; NeedsRetry/Failed "Couldn't read this post. Share it again to retry."

- [ ] Step 1: Tests:
  - `ItemBannerTest`: `over_quota` + billing on → `OverQuota(upgrade = true)`, billing off → `OverQuota(upgrade = false)`; `blocked` with `error = "login required"` → `Blocked("instagram", "login required")`; `failed` → `Failed`; `needs_retry` → `NeedsRetry`; `queued`/`fetching`/`processing` → `Working`; `ready` → null.
  - `ItemViewModelTest`: `opensThenLoads` (requests in order `POST /v1/items/<id>/open`, `GET /v1/items/<id>`); `pollsUntilReady` (getItem answers processing, processing, ready → 3 GETs then none after advancing 30 s); `relatedHiddenUntilReady` (processing with `related: []` → `showRelated == false`); `saveNote` (PATCH body `{"note":"hi"}`); `noteTooLong` (5,001 chars → no request, `noteTooLong == true`); `remindDays` (POST `/v1/reminders` body `{"item_id":"<id>","days":7}`); `deleteSignalsBack` (DELETE → `state.deleted == true`).
  - `SourceBlocksTest`: `card {url: "https://a.test/x", title: "T", description: "D", image_url: "https://cdn.test/i.jpg"}` → `LinkRow("T", "D", "https://a.test/x")` (no image anywhere in the result); a card URL `javascript:alert(1)` → `url == null`; `quote {url, text: "q", author: {handle: "h"}}` → `QuoteBlock("Quoting", "h", "q", url)`; `in_reply_to` with only `title` → its text is the title; `meta` of `subtype "short"`, `community "r/cooking"` → `"short · r/cooking"`, and of none → null.
  - `LinksTest.isWeb`: `https://x.com` true, `javascript:alert(1)` false, `intent://x` false, `file:///sdcard/x` false.
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*ItemViewModel*' --tests '*ItemBanner*' --tests '*SourceBlocks*' --tests '*LinksTest*'` → FAIL.
- [ ] Step 3: Implement; previews for ready (with recipe), ready with a link card and a quote, sensitive, blocked, over_quota.
- [ ] Step 4: Same command → PASS.

**"Original deleted" badge (D48, architecture decision 48):** when `source_gone_at` is set, the item view shows "The original was deleted. Snipple kept it." under the quote card, and Library cards show a small badge.

**Done when:** the Step 2 command passes.

---

### L4A-08: Ask

**Owner: Lane 4c (second Android developer, D48).**

Depends on: L4A-07 · Blocks: L4A-16 · Parallel with: L4A-09, L4A-10 · Size: 0.75 h · Features: F11, F10

**Files** Create `$P/ask/AskApi.kt` (`AskRequest`, `AskResponse`, `Citation`), `$P/ask/AskViewModel.kt`, `$P/ask/ui/AskScreen.kt`. Test: `$T/ask/AskViewModelTest.kt`.

The answer is plain text; `[n]` markers stay as typed by the model. Below it, the citations as numbered `ItemCardView`s built from `citations[].item` (navigation by item id, never by text in the answer). `fell_back` → "Couldn't write an answer; these saves match best" over `fallback_results`. `over_quota` → "You've used this month's questions" + Upgrade when `billing_enabled`. 501 → "Ask isn't available on this server". Question 1..500 characters; the filter sheet from L4A-06 is reused.

- [ ] Step 1: Tests: `sendsQuestion` (body `{"question":"that pasta reel"}`; with `platforms = {"instagram"}` → `{"question":"…","filters":{"platforms":["instagram"]}}`); `citationsInOrder` (`ask_response.json` → `state.citations.map { it.n } == [1, 2]`, item ids from the fixture); `fellBack` (→ `state.fallback.size == 2`); `overQuota` (→ `state.overQuota.upgrade == billingEnabled`); `notImplemented` (501 → `state.unavailable`); `emptyQuestionNotSent` (`"  "` → 0 requests).
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*AskViewModel*'` → FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Ask is a mode of Find (D47, `docs/brand/journeys.md`, approved 2026-12-13):** no separate screen or tab. Find has an "Ask" switch next to the search field; with it on, the query goes to `ask` and the answer shows above the cited saves in the same results list.

**Done when:** `./gradlew testDebugUnitTest --tests '*AskViewModel*'` passes.

---

### L4A-09: Collections and public links

**Owner: Lane 4c (second Android developer, D48).**

Depends on: L4A-07 · Blocks: L4A-16 · Parallel with: L4A-08, L4A-10 · Size: 1.25 h · Features: F17

**Files** Create `$P/collection/CollectionsApi.kt`, `$P/collection/CollectionsViewModel.kt`, `$P/collection/CollectionRoute.kt`, `$P/collection/ui/CollectionsScreen.kt`, `$P/collection/ui/CollectionScreen.kt` (items via `listItems?collection_id=`), `$P/collection/ui/AddToCollectionSheet.kt` (used by L4A-06 and L4A-07). Test: `$T/collection/CollectionsViewModelTest.kt`.

Publish shows what becomes public, from product.md §4: "Anyone with the link sees each save's title, summary, your note and the link. Never captions, transcripts or thumbnails." Published collections show `public_url` with Copy and Share (`Links.copy`, `Links.share`, ← Runable `ui/Links.kt`).

- [ ] Step 1: Tests: `createConflict` (409 → `state.nameTaken`); `rename` (PATCH body `{"name":"Recipes"}`); `addItems` (POST `/v1/collections/<id>/items` body `{"item_ids":["a","b"]}`); `removeItem` (DELETE `/v1/collections/<id>/items/<item_id>`); `publishShowsUrl` (POST `/publish` → `state.collections[0].publicUrl == fixture public_url`); `unpublishClears` (DELETE `/publish` → `publicUrl == null`).
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** `./gradlew testDebugUnitTest --tests '*CollectionsViewModel*'` → PASS.

**Folders (D46):** the screen is titled "Folders" (API `collections`); auto-created folders show a small "Auto" label; the item view lists an item's folders and lets the owner remove it from one (it then never gets auto-filed back). Settings (L4A-13) gets an "Auto-file new saves into folders" switch bound to `auto_file`.

**Done when:** that command passes.

---

### L4A-10: Reminders and digest

**Owner: Lane 4c (second Android developer, D48).**

Depends on: L4A-07 · Blocks: L4A-11 · Parallel with: L4A-08, L4A-09 · Size: 0.75 h · Features: F13

**Files** Modify `$P/resurface/ResurfaceApi.kt` (add `Digest`; `listReminders`, `deleteReminder`, `getLatestDigest`, `markDigestOpened`); create `$P/resurface/RemindersViewModel.kt`, `$P/resurface/DigestViewModel.kt`, `$P/resurface/ResurfaceRoute.kt`, `$P/resurface/ui/{RemindersScreen,DigestScreen}.kt` (both under the More tab). Test: `$T/resurface/{RemindersViewModelTest,DigestViewModelTest}.kt`.

`DigestViewModel(linkId: String?)`: loads `getLatestDigest`; marks opened once per view model: `linkId` when it came from a link, else the latest digest's id. 404 → empty state "Your first digest comes on your digest day" with the day and hour from `Me`.

- [ ] Step 1: Tests: `remindersListed` (2 rows in fixture order); `deleteReminder` (DELETE `/v1/reminders/<id>`, row gone); `digestMarksOpenedOnce` (load twice → exactly one `POST /v1/digests/<latest id>/opened`); `marksLinkId` (`linkId = "d-old"` → POST `/v1/digests/d-old/opened`); `noDigestYet` (404 → `state.empty`, no POST).
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** `./gradlew testDebugUnitTest --tests '*RemindersViewModel*' --tests '*DigestViewModel*'` → PASS.

**Done when:** that command passes.

---

### L4A-11: Push: channels, registration, deep links

Depends on: L4A-03, L4A-10 · Blocks: L4A-16 · Parallel with: L4A-13 · Size: 1.25 h · Features: F13

**Files**
- Create `$P/push/PushApi.kt` (`registerDevice`, `unregisterDevice`), `$P/push/PushService.kt` (← copy Runable `push/PushService.kt`, including the `handleIntent` override; no notification store), `$P/push/PushTray.kt` (← copy Runable `push/PushTray.kt`; channels `digest`, `reminders`), `$P/push/PushMessage.kt` (← Runable `push/PushMessage.kt`, keys `link`, `notification_id`, `kind`), `$P/push/PushRegistration.kt` (← Runable `push/PushRegistration.kt`, cut to: saved FCM token, `signedIn()`, `tokenChanged()`, `unregister()`, `forget()`; no updates toggle, no device id), `$P/push/ui/NotificationPermission.kt` (← copy Runable `push/ui/NotificationPermission.kt`).
- Modify `AndroidManifest.xml` (`PushService` with `com.google.firebase.MESSAGING_EVENT`; `POST_NOTIFICATIONS`; `default_notification_channel_id` = `reminders`; `default_notification_icon`), `SnippleApplication.kt`, `MainActivity.kt` (consume `LinkIntent` → `ItemRoute` / `DigestRoute`).
- Test: `$T/push/PushMessageTest.kt`, `$T/push/PushApiTest.kt`, `$T/push/ChannelTest.kt`.

**Interfaces**
```kotlin
enum class PushKind { DIGEST, REMINDER }   // data.kind "digest" | "reminder"
data class PushMessage(val title: String, val body: String, val link: String, val notificationId: String?, val kind: PushKind?, val channelId: String?) {
    companion object { fun from(data: Map<String, String>, title: String?, body: String?, channelId: String?): PushMessage? } }
object Channels { const val DIGEST = "digest"; const val REMINDERS = "reminders"; fun of(channelId: String?, kind: PushKind?, target: LinkTarget): String }  // channel_id, else kind, else link target, else reminders
class PushRegistration(context: Context, api: () -> PushApi, preferences: DataStore<Preferences>, config: StateFlow<ServerConfig?>, scope: CoroutineScope) {
    suspend fun signedIn(); fun tokenChanged(fcmToken: String); suspend fun unregister(); suspend fun forget()
}
```
Registration runs only when `push_enabled`, `FirebaseApp.getApps(context).isNotEmpty()` (no `google-services.json` → no push) and notifications are allowed: after sign-in, after the permission answer, on `onNewToken` while signed in, and on each foreground if the token changed (Runable's `reconcile`). The permission prompt shows once after the first sign-in, only when `push_enabled`. `PushTray.show` picks the channel by `Channels.of`, and the tap intent is `ACTION_VIEW` with the `snipple://` link plus `LinkIntent.FROM_PUSH`/`NOTIFICATION_ID` extras. Debug builds have a Settings row "Copy FCM token" for console test messages (never logged).

- [ ] Step 1: Tests:
  - `PushMessageTest`: data `{link: "snipple://item/<item uuid>", notification_id: "reminder:<reminder uuid>", kind: "reminder"}`, title "Reminder", body "That pasta reel" → link kept, id kept, `kind == REMINDER`; `digestPayload` (`{link: "snipple://digest/<uuid>", notification_id: "digest:<uuid>", kind: "digest"}` → `LinkTarget.parse(link) == Digest(uuid)`, `notificationId == "digest:<uuid>"`, `kind == DIGEST`); `unknownKind` (`kind: "other"` → `kind == null`, message still shown); `rejectsForeignLinks` (`link = "https://evil.example"` → link `snipple://`, i.e. Home); missing title and body → null.
  - `ChannelTest`: `of("digest", REMINDER, Item(id)) == "digest"` (channel_id wins); `of(null, DIGEST, Item(id)) == "digest"`; `of(null, null, Digest(id)) == "digest"`; `of(null, null, Item(id)) == "reminders"`; `of("other", null, Home) == "reminders"`.
  - `PushApiTest`: register body `{"fcm_token":"tok"}` to `POST /v1/devices`; unregister `DELETE /v1/devices?fcm_token=a%3Ab` for token `a:b`; `signOutUnregistersFirst` (Supabase client on the same MockWebServer, a saved token → recorded order `DELETE /v1/devices?fcm_token=…`, then `POST /auth/v1/logout`).
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*Push*' --tests '*ChannelTest*'` → FAIL. **Step 3:** Implement. **Step 4:** PASS.
- [ ] Step 5 (real phone, debug build with `google-services.json` from Infisical): Firebase console test message with notification "Test", data `link = snipple://item/<a real id>`, `notification_id = reminder:<a reminder id>`, `kind = reminder`, channel `reminders`, app killed → the notification appears under the Reminders channel; tap opens the item. Mute the `digest` channel in system settings → a `reminders` message still shows.

**Permission timing (D47, `docs/brand/journeys.md`, approved 2026-12-13):** the notification permission (Android 13+) is asked after the first successful save, not at first open, with the reason on screen first ("Get your weekly 5 and the reminders you set"). Declining is remembered; You → Notifications can ask again.

**Done when:** the Step 2 command passes and Step 5 works on a real phone.

---

### L4A-12: Import upload

Depends on: L4A-06 · Blocks: L4A-16 · Parallel with: L4A-07 … L4A-10 · Size: 1 h · Features: F02

**Files** Create `$P/imports/ImportsApi.kt` (`Import` with `platform: String` and `format`; `create(resolver, uri)` streaming multipart through `ApiClient.send`, `list`, `get`), `$P/imports/ContentBody.kt` (an OkHttp `RequestBody` writing from `ContentResolver.openInputStream`, never reading the file into memory), `$P/imports/ImportViewModel.kt`, `$P/imports/ui/ImportScreen.kt` (no platform picker: the server detects the export; "Choose export file" via `ActivityResultContracts.OpenDocument` with `*/*`, since the server sniffs bytes and phones label CSV and NDJSON inconsistently; past imports with progress, platform shown through `PlatformsRepository.info`, `snipple` = "Snipple file"). Test: `$T/imports/ImportViewModelTest.kt`.

Copy: every string verbatim from `docs/plans/lane-2-fetcher-import.md` "Import screen copy" (title, intro, how it works, the four per-app steps, the Instagram **All time** warning shown always, the pace note), into `strings.xml` unchanged. Progress line "{searchable} of {total} searchable · {waiting} waiting · {failed} couldn't be fetched"; done "Done. {searchable} saves are searchable."; total 0 "Nothing new: everything in this file was already saved."; errors by response: 413 "That file is over 100 MB. Export only Saved (Instagram) or playlists (YouTube) and try again.", 415 `unsupported_file`, 422 `unrecognised_export`, 429 `too_many_imports` "You have 3 imports running. Wait for one to finish." (the other two also verbatim from that section); an import's `error` is shown as the server sent it.

- [ ] Step 1: Tests (the view model takes `name`, `size` and a `RequestBody` so no `ContentResolver` is needed): `multipartParts` (recorded body contains `name="file"; filename="saved_posts.json"`, and no `platform` part); `tooLarge` (size 104,857,601 → `state.error == R.string.import_error_413`, 0 requests); `unrecognised` (422 `unrecognised_export` → `R.string.import_error_unrecognised`); `tooManyImports` (429 `too_many_imports` → `R.string.import_error_too_many`); `progressLine` (searchable 120, total 300, waiting 170, failed 10 → "120 of 300 searchable · 170 waiting · 10 couldn't be fetched"); `nothingNew` (done with total 0 → the "Nothing new" string); `pollsUntilDone` (`getImport` answers running, running, done → 3 GETs 2 s apart, then none); `progress` (total 300, searchable 120 → `state.current.fraction == 0.4f`).
- [ ] Step 2: FAIL. **Step 3:** Implement. **Step 4:** `./gradlew testDebugUnitTest --tests '*ImportViewModel*'` → PASS.

**Waiting for your file (D47, `docs/brand/journeys.md`, approved 2026-12-13):** after the how-to step, Import shows a "Waiting for your file" state (also a card on Find) and schedules a local reminder for 24 hours later (WorkManager, a `reminders`-channel notification "Your Instagram file should be ready") that is cancelled when an upload starts. Progress shows counts ("1,240 of 2,000"). Test: the reminder is scheduled on entering the waiting state and cancelled on upload.

**Done when:** that command passes.

---

### L4A-13: Settings, Telegram, billing, export, account deletion

**Owner: Lane 4c (second Android developer, D48).**

Depends on: L4A-03 · Blocks: L4A-16 · Parallel with: L4A-11 · Size: 2 h · Features: F16, F01, F13

**Files**
- Create `$P/settings/MeApi.kt` (`Me`, `Usage`, `getMe`, `updateMe`, `deleteMe`, `export(format, sink)`), `$P/settings/DigestDay.kt`, `$P/settings/Timezones.kt`, `$P/settings/SettingsViewModel.kt` (← Runable `settings/ProfileViewModel.kt` shape), `$P/settings/AccountViewModel.kt` (← Runable `settings/AccountViewModel.kt`, deletion part only), `$P/settings/SettingsRoute.kt` (← Runable `settings/SettingsRoute.kt`), `$P/settings/ui/{SettingsScreen,DeleteAccountScreen,ExportRow}.kt`, `$P/telegram/TelegramApi.kt`, `$P/billing/BillingApi.kt` (`checkout()`, `portal()` → `UrlResponse`).
- Test: `$T/settings/{DigestDayTest,TimezonesTest,SettingsViewModelTest,AccountViewModelTest}.kt`.

**Interfaces**
```kotlin
object DigestDay { fun toApi(day: DayOfWeek): Int; fun fromApi(day: Int): DayOfWeek }   // 0 = Sunday
object Timezones { fun iana(id: String): String? }   // region ids only: ZoneId.of(id) is not a ZoneOffset and id is in ZoneId.getAvailableZoneIds()
```
Settings sections, top to bottom: account email and plan with usage (`saves`, `audio_seconds` as minutes, `asks` against limits; `-1` = "Unlimited"); Digest (on/off, day, hour) and timezone; Notifications (permission state + "Notification settings" opening `Settings.ACTION_APP_NOTIFICATION_SETTINGS`; hidden when `push_enabled = false`, where the digest note says "Digests and reminders arrive on Telegram"); Telegram (hidden when `telegram_bot_username` is absent; linked → "Unlink"; else "Link Telegram" → shows `code` and opens `deep_link`); Plan (hidden when `billing_enabled = false`; free → "Upgrade" from `createCheckoutSession`; paid → "Manage plan" from `createPortalSession`; opened with `Links.browse` in a Custom Tab; `Me` reloads on resume); Import (L4A-12); Export ("Download my data" JSON or CSV → `ActivityResultContracts.CreateDocument` with `snipple-export.json` / `.csv`, the response streamed into the chosen file); Server (URL, change → L4A-03 `ServerScreen`); Sign out; Delete account.

First sign-in on this install: if `me.timezone == "UTC"` and `Timezones.iana(device zone)` is non-null and not `UTC`, PATCH it once (DataStore flag `timezone_set`).

Delete account screen: what is deleted (every save, collection, reminder, the Telegram link, the account; the plan is cancelled), a "Download my data first" button (export), then a confirm button held for 2 s (Runable's "held to confirm" rule). The request sends `{"confirm":"DELETE"}`. On 204: `push.forget()`, `auth.forgetLocally()`, back to sign-in with "Your account is deleted". On 502: "Couldn't finish deleting. Try again." and the session stays.

- [ ] Step 1: Tests:
  - `DigestDayTest`: `toApi(SUNDAY) == 0`, `toApi(MONDAY) == 1`, `toApi(SATURDAY) == 6`; `fromApi(0) == SUNDAY`; round trip all seven.
  - `TimezonesTest`: `iana("Asia/Kolkata") == "Asia/Kolkata"`; `iana("UTC") == "UTC"`; `iana("GMT+05:30") == null`; `iana("Z") == null`; `iana("Mars/Base") == null`.
  - `SettingsViewModelTest`: `firstRunSetsTimezone` (me `UTC`, device `Asia/Kolkata`, flag unset → PATCH `{"timezone":"Asia/Kolkata"}`; flag set → no PATCH); `digestUpdate` (day WEDNESDAY, hour 20 → PATCH `{"digest":{"day":3,"hour":20}}`); `billingHiddenWhenOff` (`billing_enabled = false` → `state.plan == null`); `upgradeOpensCheckout` (plan free → POST `/v1/billing/checkout` → effect `OpenUrl("https://test.checkout.dodopayments.com/…")`); `portalNoCustomer` (409 `no_customer` → shows Upgrade instead); `nonHttpsUrlRefused` (`UrlResponse.url = "javascript:x"` → no effect, error shown); `telegramHiddenWithoutBot`; `linkCodeShown` (`telegram_link_code.json` → `state.telegram.code == "ABCD2345"`); `pushRowsHiddenWhenOff`; `exportStreams` (GET `/v1/export?format=csv`, body bytes written to a `ByteArrayOutputStream` equal the served bytes).
  - `AccountViewModelTest` (Supabase client pointed at the same MockWebServer): `deleteSendsConfirm` (POST `/v1/me/delete` body `{"confirm":"DELETE"}`, 204 → `forget` called, `state.deleted`); `delete502KeepsSession` (→ `state.failed`, `signedIn` still true).
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*DigestDay*' --tests '*Timezones*' --tests '*SettingsViewModel*' --tests '*AccountViewModel*'` → FAIL.
- [ ] Step 3: Implement. **Step 4:** Same command → PASS.

**Done when:** the Step 2 command passes.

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

---

### L4A-15: Signing and the `android-release` workflow

Depends on: L4A-01 · Blocks: L4A-17 · Parallel with: L4A-02 … L4A-14 · Size: 1 h · Features: —

Architecture decision 31. The workflow file is new; it lives in a shared directory, so the integration owner reviews it (Contract changes requested 1).

**Files** Create `.github/workflows/android-release.yml`, `apps/android/scripts/release-secrets.sh` (writes the keystore and `google-services.json` from env into `$RUNNER_TEMP` / `app/`); modify `apps/android/app/build.gradle.kts` (signing config `upload` from Gradle properties `snipple.signing.storeFile`, `.storePassword`, `.keyAlias`, `.keyPassword`, used for `release` when present; task `requireSigning` failing `assembleRelease`/`bundleRelease` when `-Psnipple.requireSigning=true` and the config is missing, so CI never ships a debug-signed APK).

Workflow:
- `on: release: types: [published]`; job `if: startsWith(github.event.release.tag_name, 'android-v')`; `permissions: contents: write`.
- Steps: checkout; `jdx/mise-action` (JDK); Infisical CLI login with the CI machine identity (`INFISICAL_CLIENT_ID`, `INFISICAL_CLIENT_SECRET` GitHub secrets, as A-11); `infisical run --env=prod --path=/android -- ./scripts/release-secrets.sh` (secrets `ANDROID_KEYSTORE_BASE64`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD`, `ANDROID_GOOGLE_SERVICES_JSON`, `ANDROID_GOOGLE_WEB_CLIENT_ID`); `VERSION="${TAG#android-v}"`; `infisical run … -- ./gradlew testReleaseUnitTest assembleRelease bundleRelease -Psnipple.versionName=$VERSION -Psnipple.versionCode=${{ github.run_number }} -Psnipple.requireSigning=true -Psnipple.signing.storeFile=$RUNNER_TEMP/upload.jks …`; `apksigner verify app/build/outputs/apk/release/app-release.apk`; `gh release upload "$TAG" app/build/outputs/apk/release/app-release.apk#snipple-$VERSION.apk`; `actions/upload-artifact` for `app/build/outputs/bundle/release/app-release.aab` named `snipple-$VERSION-aab`.
- Secrets never echoed; the keystore file is deleted in an `if: always()` step.

- [ ] Step 1: Local check with a throwaway keystore (`keytool -genkeypair -keystore /tmp/test.jks …`): `./gradlew assembleRelease -Psnipple.requireSigning=true` without signing properties → FAIL naming `snipple.signing.storeFile`; with them → `BUILD SUCCESSFUL` and `apksigner verify --print-certs` shows the throwaway certificate.
- [ ] Step 2: R8 check: install that release APK; sign in, open an item, share a link (R8 strips what serialization needs; kotlinx-serialization ships its rules, add `-keep` lines only for what fails).
- [ ] Step 3: Write the workflow; publish a **prerelease** `android-v0.9.0-rc1` on the repo → the run is green, the release has `snipple-0.9.0-rc1.apk`, the run has the AAB artifact. Delete the prerelease afterwards.

**Done when:** the `android-v0.9.0-rc1` run is green with the APK attached and `apksigner verify --print-certs snipple-0.9.0-rc1.apk` shows the upload key's SHA-256 from Infisical, and that SHA-256 is stored in Infisical prod as `SNIPPLE_ANDROID_CERT_SHA256` for the api's `assetlinks.json` (D41; C-08 adds the Play App Signing key).

---

### L4A-16: Day-2 checkpoint verification against staging

Depends on: C-01, L4A-03, L4A-04, L4A-08, L4A-09, L4A-11, L4A-12, L4A-13, L4A-14 · Blocks: L4A-17 · Parallel with: L4A-15 · Size: 0.75 h · Features: all screens

Day 2 morning (D2). Debug build on a real phone, server URL = the C-01 staging domain, hosted Supabase. Read `docs/plans/checkpoint-day1.md` first: a lane not merged there keeps its screens on MockWebServer until C-02.

- [ ] Step 1: Remove the debug `getConfig` 501 shortcut from `ServerConnection` (and the `DEBUG_SUPABASE_*` fields) once staging's `/v1/config` answers.
- [ ] Step 2: Walk each screen; tick when the real response decodes and the screen behaves:

| Screen | Operations | Lane |
|---|---|---|
| Server, sign-in (Google + magic link) | `getConfig`, Supabase Auth | 1, C-04 |
| Share sheet, library, search (4 modes), item, transcribe, export, delete account | `createItem`, `listItems`, `search`, `getItem`, `openItem`, `updateItem`, `deleteItem`, `transcribeItems`, `exportData`, `getMe`, `updateMe`, `deleteMe` | 1 |
| Import, platform names | `createImport`, `listImports`, `getImport`, `listPlatforms` | 2 |
| Telegram link | `createTelegramLinkCode`, `unlinkTelegram` | 3 |
| Ask, collections, reminders, digest, device registration | `ask`, collection ops, reminder ops, `getLatestDigest`, `markDigestOpened`, `registerDevice`, `unregisterDevice` | 6 |
| Plan | `createCheckoutSession`, `createPortalSession` (Dodo test mode) | 7 |

- [ ] Step 3: Any decode failure or field mismatch: capture the response, fix the Kotlin class if the app misread `api/openapi.yaml`, else post a contract bug to the integration owner with the operationId; add the real response as a fixture so `ContractJsonTest` covers it.

**Done when:** every row whose lane is merged at C-01 is ticked, and the rest are listed in the lane PR as "verified at C-02/C-03".

---

### L4A-17: Lane done check

Depends on: all, L4C-03 (Lane 4c) · Size: 0.75 h

Roadmap: "Every v1 screen against the API contract, including account deletion; share sheet and FCM push work on a real phone; signed APK and AAB produced".

- [ ] Step 1: `cd apps/android && ./gradlew testDebugUnitTest` → all green; `turbo run test --filter=android` from the root → green.
- [ ] Step 2: Every screen in L4A-16's table exists and is verified against staging or, for lanes not yet merged, against its MockWebServer tests; account deletion runs end to end on staging with a throwaway account (export downloaded first, then deleted, then sign-in with the same email creates a fresh empty account).
- [ ] Step 3: Share sheet on a real phone: share one post each from Instagram, TikTok, YouTube, LinkedIn, X, Reddit and Chrome → each appears in the library with `source = app` and the shared text as its post text.
- [ ] Step 4: FCM on a real phone: L4A-11 Step 5 repeated with the release APK from L4A-15 (console test messages in `digest` and `reminders`).
- [ ] Step 5: PostHog on staging (if its `posthog_key` is set): L4A-14 Step 5 with the release APK; an exception thrown from the "Crash test" row of a debug build appears in PostHog error tracking with only the SDK's fields and `source`.
- [ ] Step 6: Signed APK and AAB: the L4A-15 prerelease run (or a newer one) is green.

**Done when:** Steps 1-6 are ticked in the lane PR.

Verified elsewhere instead: README Path 1 (share a Hindi/Marathi reel → ready, searchable) and Path 6 (digest push sent by Lane 6's worker, channel mute, `digest_events.opened_at`) in C-03; Google sign-in against the production Supabase project in C-04; `android-v1.0.0` release, Play closed test and the data-safety form in C-08.

## Contract changes requested

1. **New file `.github/workflows/android-release.yml`** (decision 31): written by this lane in L4A-15, merged by the integration owner because `.github/workflows/*` is shared. Needs GitHub secrets `INFISICAL_CLIENT_ID`/`INFISICAL_CLIENT_SECRET` (the CI machine identity) and Infisical `prod` path `/android` holding the six `ANDROID_*` secrets.

## Decisions (README)

Answered by the user; recorded in README "Decisions taken".

| # | Decision | Where it lands |
|---|---|---|
| D22 | OkHttp stays 4.12.0; supabase-kt uses Ktor's Android engine (`io.ktor:ktor-client-android` 3.6.0), not the OkHttp engine, whose 3.6.0 release pulls OkHttp 5.5.0. `kotlinx-serialization-json` resolves to 1.11.0 (required by supabase-kt 3.9.0) instead of the listed 1.9.0. Architecture "Tools and packages > Android app" needs both lines updated. | Global Constraints, L4A-01 Step 4 |
| D23 | `applicationId` = `com.caygnus.snipple` (reverse of `snipple.caygnus.com`), final; registered as the Firebase Android app before hour 0. | Global Constraints, L4A-01 |
| D24 | The share sheet saves at once and shows "Saved" for about 2.5 s (with "Open"), then returns to the source app; no note or collection step. | L4A-04 |
| D25 | Google sign-in on self-hosted servers is documentation only: C-05's self-host doc tells self-hosters to add the published app's web client id to their Supabase Google provider; magic link works without it. No contract change. | What this lane needs from others (C-05) |
| D38 | No `coil-svg`: the app bundles vector drawables for the built-in platforms (instagram, tiktok, youtube, linkedin, x, reddit, web); other slugs get a generic icon; names still come from `listPlatforms`. | Global Constraints, L4A-06 |

- D34 (added after drafting): when `getConfig.upgrade_enabled` is false (and `billing_enabled` is true), L4A-13's billing section shows the plan and usage with a disabled "Paid plan coming soon" button instead of opening checkout; add a view-model test for it.
