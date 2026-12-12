# L4A-13b: You: Telegram, billing, export, account deletion Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** You: Telegram, billing, export, account deletion

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-13b: You: Telegram, billing, export, account deletion

**Owner: Lane 4c (second Android developer, D48).** Split from L4A-13 (part 2 of 2).

Depends on: L4A-13a · Blocks: L4A-14, L4A-16, L4C-03 · Parallel with: L4C-04 · Size: 1.25 h · Features: F16, F01

**Files**
- Create `$P/telegram/TelegramApi.kt`, `$P/billing/BillingApi.kt`, `$P/settings/AccountViewModel.kt` (← Runable `settings/AccountViewModel.kt`, deletion part only), `$P/settings/ui/DeleteAccountScreen.kt`, `$P/settings/ui/ExportRow.kt`.
- Modify `$P/settings/MeApi.kt` (`delete`, `export`, `ExportFormat`), `$P/settings/SettingsViewModel.kt`, `$P/settings/SettingsRoute.kt` (collects `effects`: `OpenUrl` → `Links.browse`, `OpenLink` → `Links.open`), `$P/settings/ui/SettingsScreen.kt` (Connect group, plan button, Export and Delete account rows), `MainActivity.kt` (`composable<DeleteAccountRoute>`), `AppServices.kt` (`telegram`, `billing` by lazy).
- Test: add cases to `$T/settings/SettingsViewModelTest.kt` (update its `newViewModel` helper for the new constructor), create `$T/settings/AccountViewModelTest.kt`; add `roundTrips_telegram_link_code` and `roundTrips_url_response` to `$T/api/ContractJsonTest.kt`.

**Interfaces**
```kotlin
@Serializable data class TelegramLinkCode(val code: String, @SerialName("deep_link") val deepLink: String, @SerialName("expires_at") val expiresAt: Instant)
class TelegramApi(api: ApiClient) { suspend fun createLinkCode(): TelegramLinkCode /* POST /v1/telegram/link-code */; suspend fun unlink() /* DELETE /v1/telegram/link */ }
@Serializable data class UrlResponse(val url: String)
class BillingApi(api: ApiClient) { suspend fun checkout(): UrlResponse /* POST /v1/billing/checkout */; suspend fun portal(): UrlResponse /* POST /v1/billing/portal */ }
enum class ExportFormat { JSON, CSV }   // query value lowercase
class MeApi {   // adds to L4A-13a
    suspend fun delete()                                            // POST /v1/me/delete {"confirm":"DELETE"} → 204
    suspend fun export(format: ExportFormat, sink: OutputStream)    // GET /v1/export?format=json|csv through ApiClient.send, body copied to sink, never held in memory
}
sealed interface PlanAction { data object Upgrade; data object Manage; data object ComingSoon }
data class TelegramState(val linked: Boolean, val code: String? = null)
sealed interface SettingsEffect { data class OpenUrl(val url: String); data class OpenLink(val url: String) }
// SettingsState gains: val plan: PlanAction? = null /* null when billing off */, val telegram: TelegramState? = null /* null without bot */, val exported: Boolean = false
class SettingsViewModel(me: MeApi, telegram: TelegramApi, billing: BillingApi, config: StateFlow<ServerConfig?>,
                        deviceZone: () -> String = { ZoneId.systemDefault().id }) : ViewModel() {   // final shape; L4A-14 appends optOut, track
    val effects: Flow<SettingsEffect>
    fun upgrade(); fun managePlan(); fun linkTelegram(); fun unlinkTelegram()   // unlink runs after the dialog
    suspend fun export(format: ExportFormat, sink: OutputStream)
}
@Serializable data object DeleteAccountRoute
class AccountViewModel(me: MeApi, auth: AuthRepository, forgetPush: suspend () -> Unit) : ViewModel() {   // route passes services.push::forget
    val state: StateFlow<AccountState>   // deleting, deleted, failed
    fun delete()
}
```
Plan rules: `billing_enabled = false` → `plan = null`; `me.plan == PAID` → `Manage`; free and `upgrade_enabled` → `Upgrade`; free and not `upgrade_enabled` → `ComingSoon` (disabled button "Paid plan coming soon", no request). `upgrade()` → `checkout()`; 409 `upgrade_unavailable` → `plan = ComingSoon`. `managePlan()` → `portal()`; 409 `no_customer` → `plan = Upgrade` (`ComingSoon` when upgrades are off). A URL whose scheme is not `https` emits nothing and shows "Couldn't open that page". Telegram: `linkTelegram()` → `telegram.code` set and `OpenLink(deep_link)`; `unlinkTelegram()` → DELETE, then `load()`. Delete screen copy: heading "Delete your account", list "Every save", "Every folder", "Every reminder", "The Telegram link", "Your account", then "Your plan is cancelled."; buttons "Download my data first" (JSON export through `ExportRow`) and "Delete my account" (held 2 s, Runable's "held to confirm" rule, `danger` plus the word). 204 → `forgetPush()`, `auth.forgetLocally()`, navigate to L4A-03's sign-in with the snackbar "Your account is deleted". 502 or other error → "Couldn't finish deleting. Try again.", session kept.

- [ ] Step 1: Tests:
  - `SettingsViewModelTest`: `upgradeOpensCheckout` (plan free → POST `/v1/billing/checkout` → effect `OpenUrl("https://test.checkout.dodopayments.com/…")`); `upgradeComingSoon` (`upgrade_enabled = false` → `state.plan == ComingSoon`, `upgrade()` sends nothing); `checkoutUpgradeUnavailable` (409 `upgrade_unavailable` → `state.plan == ComingSoon`); `portalNoCustomer` (paid → `Manage`; 409 `no_customer` → `state.plan == Upgrade`); `nonHttpsUrlRefused` (`UrlResponse.url = "javascript:x"` → no effect, error shown); `billingHiddenWhenOff` (`billing_enabled = false` → `state.plan == null`); `telegramHiddenWithoutBot` (no `telegram_bot_username` → `state.telegram == null`); `linkCodeShown` (`telegram_link_code.json` → `state.telegram.code == "ABCD2345"`, effect `OpenLink(<fixture deep_link>)`); `telegramUnlink` (linked → `DELETE /v1/telegram/link`, then `GET /v1/me` with `telegram_linked: false` → `state.telegram.linked == false`); `exportStreams` (GET `/v1/export?format=csv`, bytes written to a `ByteArrayOutputStream` equal the served bytes).
  - `AccountViewModelTest` (Supabase client pointed at the same MockWebServer): `deleteSendsConfirm` (POST `/v1/me/delete` body `{"confirm":"DELETE"}`, 204 → `forgetPush` called once, `state.deleted`); `delete502KeepsSession` (→ `state.failed`, `forgetPush` not called, `signedIn` still true).
  - `ContractJsonTest.roundTrips_telegram_link_code`, `roundTrips_url_response`.
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*SettingsViewModel*' --tests '*AccountViewModel*' --tests '*ContractJsonTest*'` → FAIL.
- [ ] Step 3: Implement. **Step 4:** Same command → PASS.

**Done when:** the Step 2 command passes.
