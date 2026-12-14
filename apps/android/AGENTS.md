# android agent rules

Follow these on every change to `apps/android`. The root [AGENTS.md](../../AGENTS.md) applies
where it fits Kotlin; the lane plan is [docs/plans/lane-4a-android.md](../../docs/plans/lane-4a-android.md)
(Global Constraints apply to every ticket). Brand: [docs/brand/](../../docs/brand/README.md).

## Structure

```text
app/                   The only module. Package com.caygnus.snipple.
  SnippleApplication   Process start: only what the first frame needs.
  AppServices          Every repository and client, each `by lazy`. No DI framework.
  LauncherActivity     The icon's entry; hands off to MainActivity (singleTask).
  MainActivity         Navigation between screens.
  ui/ ui/theme/        Shared components, loaders, colour tokens, type.
  log/                 Logger over Timber. Never android.util.Log.
  snackbar/            Every snackbar. Never a Toast or a screen's SnackbarHost.
  analytics/           PostHog. Never call the SDK directly.
  <feature>/           One folder per feature, laid out below.
```

A feature folder:

```text
items/
  ItemsApi.kt            What the feature needs from the server, and its types.
  ItemsRepository.kt     Storage and sync over ItemsApi.
  ItemsViewModel.kt      State holder and logic. No composables.
  ui/ItemList.kt         The screen. Each other view gets its own file named
                         for its main composable.
```

Rules:

- A file is named for its main type.
- A repository lives in the feature that owns its data, not the one that shows it.
- Composables live in `ui/`. Code outside `ui/` never imports a `ui/` package; only
  `MainActivity` and other `ui/` packages do.
- MVVM with one-way data: a view model exposes `StateFlow`s and plain methods the
  screen calls. No intent classes or reducers.
- Request and response types are `@Serializable` classes beside the code that uses
  them, against `api/openapi.yaml`.
- A new service is a constructor parameter, built once in `AppServices` with `by lazy`.
- A route carries ids and small values, never a list that grows with the user's data.
- Parsing code (`SharedText`, `LinkTarget`, `PushMessage`, `ServerUrl`, ...) imports
  nothing from `android.*`, so JVM tests run without Robolectric.

## Kotlin

- No comments, a failure is thrown or tagged, no repair paths, no single-call
  wrappers, config read in one place (`BuildConfig`).
- Fix the cause, never patch the symptom: no `delay` to dodge a race, no `catch`
  that hides a crash.
- Disk, JSON and network never run on the main thread.
- Strings shown to people live in `res/values/strings.xml`; English only in v1.
- Colours by token name only: `SnippleTheme.colors.<token>`, never a raw colour
  (architecture decision 53). A destructive action carries a word and a confirm
  step, never colour alone.
- Text sizes come from `SnippleTypography` or `MaterialTheme.typography`, never a
  per-call `fontSize`. Quotes use `quoteStyleFor(text)`, which picks the face by script.
- Text follows the phone's font size: a row's title and detail wrap.
- Untrusted content (captions, transcripts, summaries, answers) renders as plain
  `Text`: no autolink, no HTML. Links open only through `Links.open`, which
  refuses anything but `http` and `https`.
- Logs carry no user content: never URLs, post text, notes, questions, emails or tokens.
- Requests go only to `<server>/v1/...`; the bearer token is added only by `ApiClient`.
  Coil, Custom Tabs and link-outs use `AppServices.network`, which has no auth header.
- Platforms are free-text slugs (decision 34): no enum.
- Left out on purpose: Room, in-app review or update, RevenueCat, product flavours,
  PostHog session replay.

## Compose

- An effect is for the outside world only. A value from other state is
  `remember(key)` or `derivedStateOf`; never a `LaunchedEffect` that copies state
  into state. An effect is keyed on what it reads.
- Collect with `collectAsStateWithLifecycle`. Read state that changes every frame
  in a lambda modifier (`offset { }`, `graphicsLayer { }`).
- Lazy list items have a stable `key`. Composables take immutable models.
- Presses are ripples, never a scale.
- Loaders from `ui/Loading.kt`: `LoadingDots` centred, a 20dp `Spinner` in an icon's slot.
- A retry keeps the failed view on screen and shows progress in its button
  (`LoadFailed(retrying = ...)`).
- What the person just did is confirmed by `Snackbars.show`, with at most one action.

## Build config

Gradle properties or `local.properties` keys `snipple.<key>`: `defaultServerUrl`,
`appLinkHost` (the web host for App Links), `googleWebClientId` (empty hides the Google button), `debugSupabaseUrl` and
`debugSupabaseAnonKey` (debug only), `versionName`, `versionCode`. The Google Services
plugin applies only when `app/google-services.json` exists. Release builds come only
from the `android-v*` release workflow. It sets `signing.storeFile`, `signing.storePassword`,
`signing.keyAlias` and `signing.keyPassword` (the `upload` signing config for `release`) and
`requireSigning=true`, which fails `assembleRelease` and `bundleRelease` without a keystore.
The same workflow sets `defaultServerUrl` and `appLinkHost` from Infisical `prod` `/android`
(`ANDROID_DEFAULT_SERVER_URL`, `ANDROID_APP_LINK_HOST`); with `requireSigning=true` the build also
fails when either is missing or a placeholder. Debug builds keep the defaults.

## Check it

```bash
./gradlew testDebugUnitTest assembleDebug
./gradlew :app:dependencies --configuration releaseRuntimeClasspath | grep -E "okhttp|serialization-json|ktor-client"
```

Run a release build (`./gradlew :app:assembleRelease`) before pushing a dependency
change: R8 strips what reflection and serialization need.
