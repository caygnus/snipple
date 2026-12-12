# L4A-13a: You: account, usage, digest, notifications Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** You: account, usage, digest, notifications

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket).

---

### L4A-13a: You: account, usage, digest, notifications

**Owner: Lane 4c (second Android developer, D48).** Split from L4A-13 (part 1 of 2).

Depends on: L4A-03, L4A-06b, L4A-10, L4A-11, L4A-12 · Blocks: L4A-13b, L4A-16, L4C-03, L4C-04 · Parallel with: L4C-01, L4C-02 · Size: 1.5 h · Features: F13

**Files**
- Create `$P/settings/MeApi.kt` (`Me`, `DigestSettings`, `Usage`, `UsageLimits`, `MeUpdate`, `DigestUpdate`, `MeApi`), `$P/settings/DigestDay.kt`, `$P/settings/Timezones.kt` (`Timezones`, `TimezoneSync`), `$P/settings/SettingsViewModel.kt` (← Runable `settings/ProfileViewModel.kt` shape; `SettingsState`, `UsageView`), `$P/settings/SettingsRoute.kt` (← Runable `settings/SettingsRoute.kt`: the You tab composable, builds the view model from `AppServices`), `$P/settings/ui/SettingsScreen.kt`.
- Modify `$P/home/ui/HomeScreen.kt` (`HomeTab.YOU` renders `SettingsRoute`; `LaunchedEffect(Unit) { services.timezoneSync.run() }` when Home opens), `AppServices.kt` (`me`, `timezoneSync` by lazy).
- Test: `$T/settings/{DigestDayTest,TimezonesTest,TimezoneSyncTest,SettingsViewModelTest}.kt`; add `roundTrips_me` to `$T/api/ContractJsonTest.kt`. `SettingsViewModelTest` builds the view model in one helper `newViewModel(...)`, so L4A-13b and L4A-14 change one line when they add constructor parameters.

**Interfaces**
```kotlin
@Serializable enum class Plan { @SerialName("free") FREE, @SerialName("paid") PAID }
@Serializable data class DigestSettings(val enabled: Boolean, val day: Int, val hour: Int)
@Serializable data class UsageLimits(val saves: Int, @SerialName("audio_seconds") val audioSeconds: Int, val asks: Int)          // -1 = unlimited
@Serializable data class Usage(val month: String, val saves: Int, @SerialName("audio_seconds") val audioSeconds: Int, val asks: Int,
                               @SerialName("ai_tokens") val aiTokens: Long, val limits: UsageLimits)
@Serializable data class Me(val id: String, val email: String? = null, val timezone: String, val digest: DigestSettings, val plan: Plan, val usage: Usage,
                            @SerialName("telegram_linked") val telegramLinked: Boolean, @SerialName("share_usage_data") val shareUsageData: Boolean,
                            @SerialName("auto_file") val autoFile: Boolean)
@Serializable data class DigestUpdate(val enabled: Boolean? = null, val day: Int? = null, val hour: Int? = null)
@Serializable data class MeUpdate(val timezone: String? = null, val digest: DigestUpdate? = null, @SerialName("auto_file") val autoFile: Boolean? = null,
                                  @SerialName("share_usage_data") val shareUsageData: Boolean? = null)   // nulls omitted (ApiJson)
class MeApi(api: ApiClient) { suspend fun get(): Me /* GET /v1/me */; suspend fun update(body: MeUpdate): Me /* PATCH /v1/me */ }   // L4A-13b adds delete, export
object DigestDay { fun toApi(day: DayOfWeek): Int; fun fromApi(day: Int): DayOfWeek }   // 0 = Sunday
object Timezones { fun iana(id: String): String? }   // region ids only: ZoneId.of(id) is not a ZoneOffset and id is in ZoneId.getAvailableZoneIds()
class TimezoneSync(me: MeApi, preferences: DataStore<Preferences>, deviceZone: () -> String = { ZoneId.systemDefault().id }) {
    suspend fun run()   // flag "timezone_set" unset → getMe; if timezone == "UTC" and iana(device) not in {null, "UTC"} → PATCH {"timezone":device}; then set the flag
}
data class UsageView(val saves: String, val audioMinutes: String, val asks: String)   // "12 of 100"; limit -1 → "Unlimited"; minutes = ceil(seconds / 60) of limit seconds / 60
data class SettingsState(val me: Me? = null, val usage: UsageView? = null /* null when billing_enabled = false */, val pushRows: Boolean = false /* push_enabled */,
                         val otherZone: String? = null /* device IANA id when it differs from me.timezone */, val failed: Boolean = false)
class SettingsViewModel(me: MeApi, config: StateFlow<ServerConfig?>, deviceZone: () -> String = { ZoneId.systemDefault().id }) : ViewModel() {
    // L4A-13b inserts `telegram: TelegramApi, billing: BillingApi` after `me`; L4A-14 appends `optOut: (Boolean) -> Unit = Analytics::optOut, track: (AnalyticsEvent) -> Unit = Analytics::track`
    val state: StateFlow<SettingsState>
    fun load()                                                               // getMe; SettingsRoute calls it on every ON_RESUME
    fun setDigest(enabled: Boolean? = null, day: DayOfWeek? = null, hour: Int? = null)   // PATCH {"digest":{…given fields}}
    fun useDeviceZone()                                                      // PATCH {"timezone": otherZone}
    fun setAutoFile(on: Boolean)                                             // PATCH {"auto_file": on}
}
```
Screen (`strings.xml`): header email and "Free plan" / "Snipple Plus"; **Plan and usage** "Saves", "Audio minutes", "Questions" with the `UsageView` values; **Notifications** "Weekly digest" switch, day and hour pickers, time zone line `me.timezone` plus "Use this phone's time zone ({otherZone})" when set, rows "This week's digest" → `DigestRoute()`, "Your reminders" → `RemindersRoute`; when `pushRows`: "Notifications" with "On"/"Off" (`NotificationManagerCompat.areNotificationsEnabled()`), "Notification settings", "Turn on notifications" when off (`NotificationPermission.request()`), debug-only "Copy FCM token"; when not `pushRows`: the note "Digests and reminders arrive on Telegram"; **Your data** "Bring in my saves" → `ImportRoute`, switch "Auto-file new saves into folders"; **About** "Server" + URL + "Change" (→ `ServerScreen`), "Version {BuildConfig.VERSION_NAME}", "Sign out".

- [ ] Step 1: Tests:
  - `DigestDayTest`: `toApi(SUNDAY) == 0`, `toApi(MONDAY) == 1`, `toApi(SATURDAY) == 6`; `fromApi(0) == SUNDAY`; round trip all seven.
  - `TimezonesTest`: `iana("Asia/Kolkata") == "Asia/Kolkata"`; `iana("UTC") == "UTC"`; `iana("GMT+05:30") == null`; `iana("Z") == null`; `iana("Mars/Base") == null`.
  - `TimezoneSyncTest`: `firstRunSetsTimezone` (me `UTC`, device `Asia/Kolkata`, flag unset → PATCH `{"timezone":"Asia/Kolkata"}`, flag set); `nonUtcLeftAlone` (me `Europe/Berlin`, device `Asia/Kolkata` → no PATCH, flag set); `flagSetSkips` (flag set → 0 requests); `offsetDeviceSkipped` (me `UTC`, device `GMT+05:30` → no PATCH).
  - `SettingsViewModelTest`: `digestUpdate` (day WEDNESDAY, hour 20 → PATCH `{"digest":{"day":3,"hour":20}}`); `digestOff` (`setDigest(enabled = false)` → `{"digest":{"enabled":false}}`); `autoFileToggle` (`setAutoFile(false)` → `{"auto_file":false}`); `usageLines` (saves 12 of 100, `audio_seconds` 61 of 3600, asks 3 of −1 → `UsageView("12 of 100", "2 of 60", "Unlimited")`); `usageHiddenWhenBillingOff` (`billing_enabled = false` → `state.usage == null`); `pushRowsHiddenWhenOff` (`push_enabled = false` → `state.pushRows == false`); `useDeviceZone` (me `Asia/Kolkata`, device `Europe/London` → `otherZone == "Europe/London"`; `useDeviceZone()` → PATCH `{"timezone":"Europe/London"}`).
  - `ContractJsonTest.roundTrips_me` (fixture includes `auto_file` and `share_usage_data`).
- [ ] Step 2: `./gradlew testDebugUnitTest --tests '*DigestDay*' --tests '*Timezones*' --tests '*TimezoneSync*' --tests '*SettingsViewModel*' --tests '*ContractJsonTest*'` → FAIL.
- [ ] Step 3: Implement. **Step 4:** Same command → PASS.

**Done when:** the Step 2 command passes.
