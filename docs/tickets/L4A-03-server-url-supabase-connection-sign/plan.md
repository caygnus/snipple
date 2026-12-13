# L4A-03: Server URL, Supabase connection, sign-in Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Server URL, Supabase connection, sign-in

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-03: Server URL, Supabase connection, sign-in

Depends on: L4A-02 · Blocks: L4A-11, L4A-13, L4A-14, L4A-16 · Parallel with: L4A-04a, L4A-06a · Size: 2 h · Features: —

**Files**
- Create `$P/server/ServerConfig.kt` (`ServerConfig` with every A-03 field, including `web_app_url`, + `ConfigApi`), `$P/server/ServerUrl.kt`, `$P/server/ServerSettings.kt` (DataStore Preferences: `server_url`, `server_config` JSON), `$P/server/ServerConnection.kt`, `$P/auth/AuthRepository.kt` (supabase-kt; shape of Runable `auth/AuthRepository.kt` `signInWithGoogle`/`browserSignedIn`/`signedIn`, nothing else of it), `$P/auth/GoogleSignIn.kt` (← copy Runable `auth/GoogleSignIn.kt`, nonce hashed), `$P/auth/Nonce.kt`, `$P/auth/AuthViewModel.kt` (← Runable `auth/AuthViewModel.kt` shape), `$P/auth/SignInRoute.kt`, `$P/auth/ui/SignInScreen.kt` (Google button, email field + "Email me a sign-in link", "Using your own server?" row), `$P/auth/ui/ServerScreen.kt`, `$P/link/LinkTarget.kt`, `$P/link/LinkIntent.kt` (← Runable `link/`), `$P/link/PendingLinks.kt` (← copy).
- Modify `AndroidManifest.xml` (`MainActivity` `singleTask` with `VIEW` filter, scheme `snipple`; a second `VIEW` filter `android:autoVerify="true"`, scheme `https`, host `${appLinkHost}`, `pathPrefix="/app/items/"` (D41), with `appLinkHost` a manifest placeholder from the Gradle property `snipple.appLinkHost`, default `<web-host>` (set in Infisical, not in the repo), not the API host in `DEFAULT_SERVER_URL`), `AppServices.kt`, `MainActivity.kt`.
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
  - `LinkTargetTest`: `snipple://item/itm_0190f3a2-5a43-7f4e-9d0f-1c2b3a4d5e6f` → `Item(id)`; `snipple://item/not-an-id` → `Home`; `snipple://digest/<digest id>` → `Digest(id)`; `snipple://digest` → `Digest(null)`; `https://<web-host>/app/items/<item id>` → `Item(id)` (App Link, D41); `https://<web-host>/app/settings` → `Home`; `https://other.example/items/<item id>` → `Home`; `snipple://auth?code=x` → `Auth`; `https://evil.example/item/<item id>` → `Home`; `snipple://item/<item id>/extra` → `Home`; `null` → `Home`.
  - `LinkIntentTest.readsLinkFromData` (`ACTION_VIEW`, data `snipple://item/<item id>`) → `Item`; `readsLinkFromExtras` (action `android.intent.action.MAIN`, data null, extras `link`, `notification_id = "n1"`) → `Item`, `fromPush = true`, `notificationId = "n1"`; neither → null.
  - `ServerConnectionTest.connectSavesConfig`: MockWebServer `server_config.json` → `config.value.billingEnabled == true`, saved URL equals the server URL; `connectRejects404` → throws, nothing saved.
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*ServerUrl*' --tests '*Nonce*' --tests '*Link*' --tests '*ServerConnection*'` → FAIL.
- [ ] Step 3: Implement. Debug-only shortcut in `ServerConnection.connect`: when `getConfig` answers 501 `not_implemented` and `BuildConfig.DEBUG`, use `DEBUG_SUPABASE_URL`/`DEBUG_SUPABASE_ANON_KEY` with `billing_enabled = false`, `push_enabled = false` (temporary; deleted in L4A-16). A magic link opened on another device fails PKCE: the screen says "Open the link on this phone".
- [ ] Step 4: Same command → PASS. On a phone against local Supabase (`supabase start`, server URL `http://<laptop-ip>:8080`, Inbucket at `:54324`): magic link signs in and `signedIn` turns true.

**Welcome screen (D47, `docs/brand/journeys.md`, approved 2026-12-13):** first open shows Welcome before Sign in: the line "Saving is easy. Finding is Snipple.", one quote-card example, and "No passwords to your apps, ever". Sign in then puts Google first, the email link second, and "Using your own server?" last and small. Test: a fresh install opens on Welcome; "Continue" opens Sign in.

**Done when:** the Step 2 command passes, and the debug build signs in by magic link against local Supabase on a real phone.
