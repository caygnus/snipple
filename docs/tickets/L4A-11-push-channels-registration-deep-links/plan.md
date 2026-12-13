# L4A-11: Push: channels, registration, deep links Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Push: channels, registration, deep links

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-11: Push: channels, registration, deep links

Depends on: L4A-03, L4A-10 · Blocks: L4A-12, L4A-16 · Parallel with: L4A-13 · Size: 1.25 h · Features: F13

**Files**
- Create `$P/push/PushApi.kt` (`registerDevice`, `unregisterDevice`), `$P/push/PushService.kt` (← copy Runable `push/PushService.kt`, including the `handleIntent` override; no notification store), `$P/push/PushTray.kt` (← copy Runable `push/PushTray.kt`; channels `digest`, `reminders`), `$P/push/PushMessage.kt` (← Runable `push/PushMessage.kt`, keys `link`, `notification_id`, `kind`), `$P/push/PushRegistration.kt` (← Runable `push/PushRegistration.kt`, cut to: saved FCM token, `signedIn()`, `tokenChanged()`, `unregister()`, `forget()`; no updates toggle, no device id), `$P/push/ui/NotificationPermission.kt` (← copy Runable `push/ui/NotificationPermission.kt`).
- Modify `AndroidManifest.xml` (`PushService` with `com.google.firebase.MESSAGING_EVENT`; `POST_NOTIFICATIONS`; `default_notification_channel_id` = `reminders`; `default_notification_icon`), `AppServices.kt` (`pushTray` by lazy), `SnippleApplication.kt` (`services.pushTray.channels()` in `onCreate`, left out of L4A-01), `MainActivity.kt` (consume `LinkIntent` → `ItemRoute` / `DigestRoute`).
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
  - `PushMessageTest`: data `{link: "snipple://item/<item id>", notification_id: "reminder:<reminder id>", kind: "reminder"}`, title "Reminder", body "That pasta reel" → link kept, id kept, `kind == REMINDER`; `digestPayload` (`{link: "snipple://digest/<digest id>", notification_id: "digest:<digest id>", kind: "digest"}` → `LinkTarget.parse(link) == Digest(id)`, `notificationId == "digest:<digest id>"`, `kind == DIGEST`); `unknownKind` (`kind: "other"` → `kind == null`, message still shown); `rejectsForeignLinks` (`link = "https://evil.example"` → link `snipple://`, i.e. Home); missing title and body → null.
  - `ChannelTest`: `of("digest", REMINDER, Item(id)) == "digest"` (channel_id wins); `of(null, DIGEST, Item(id)) == "digest"`; `of(null, null, Digest(id)) == "digest"`; `of(null, null, Item(id)) == "reminders"`; `of("other", null, Home) == "reminders"`.
  - `PushApiTest`: register body `{"fcm_token":"tok"}` to `POST /v1/devices`; unregister `DELETE /v1/devices?fcm_token=a%3Ab` for token `a:b`; `signOutUnregistersFirst` (Supabase client on the same MockWebServer, a saved token → recorded order `DELETE /v1/devices?fcm_token=…`, then `POST /auth/v1/logout`).
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*Push*' --tests '*ChannelTest*'` → FAIL. **Step 3:** Implement. **Step 4:** PASS.
- [ ] Step 5 (real phone, debug build with `google-services.json` from Infisical): Firebase console test message with notification "Test", data `link = snipple://item/<a real id>`, `notification_id = reminder:<a reminder id>`, `kind = reminder`, channel `reminders`, app killed → the notification appears under the Reminders channel; tap opens the item. Mute the `digest` channel in system settings → a `reminders` message still shows.

**Permission timing (D47, `docs/brand/journeys.md`, approved 2026-12-13):** the notification permission (Android 13+) is asked after the first successful save, not at first open, with the reason on screen first ("Get your weekly 5 and the reminders you set"). Declining is remembered; You → Notifications can ask again.

**Done when:** the Step 2 command passes and Step 5 works on a real phone.
