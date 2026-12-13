# L4C-04: Appearance: themes (D50) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Appearance: themes (D50)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md) ("Global Constraints" apply to this ticket), plus the Lane 4c line in [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md) "Global Constraints".

---

### L4C-04: Appearance: themes (D50)

Depends on: L4A-01 (Marker theme), L4A-13a · Blocks: L4C-03 · Size: 1.75 h · Features: themes (D50; free, Android only)

**Files**
- Create: `$P/ui/theme/Themes.kt` (`ThemeChoice`), `$P/ui/theme/ThemeStore.kt`, `$P/settings/ui/AppearanceScreen.kt` (`AppearanceRoute`); test `$T/ui/theme/ThemesTest.kt`.
- Modify: `$P/ui/theme/SnippleTheme.kt` (takes a `ThemeChoice`), `MainActivity.kt` (collects `ThemeStore.choice`, passes it to `SnippleTheme`; `composable<AppearanceRoute>`), `AppServices.kt` (`themeStore` by lazy), `$P/settings/ui/SettingsScreen.kt` (the Appearance group after Connect).

**Interfaces**
```kotlin
enum class ThemeChoice(val label: String, val light: SnippleColors, val dark: SnippleColors) {
    MARKER("Marker", MarkerLight, MarkerDark), CORAL("Coral", …), LAMP("Lamp", …), NIGHT("Night", …), PERIWINKLE("Periwinkle", …),
    INK_AND_SAGE("Ink and sage", …), CLAY("Clay", …), ROSE("Rose", …)   // values: colour.md "Full tokens per theme", one table per theme
}
class ThemeStore(preferences: DataStore<Preferences>) {
    val choice: Flow<ThemeChoice>               // key "theme"; missing or unknown name → MARKER
    suspend fun set(choice: ThemeChoice)        // stores choice.name
}
@Composable fun SnippleTheme(choice: ThemeChoice = ThemeChoice.MARKER, dark: Boolean = isSystemInDarkTheme(), content: @Composable () -> Unit)
@Serializable data object AppearanceRoute
```
Appearance rows: for each `ThemeChoice` in declaration order, two 20 dp swatches (`mark` and `highlightBg` of `if (dark) choice.dark else choice.light`), `label`, and a check on the chosen one; tap → `themeStore.set(choice)`, applied at once through `MainActivity`. All eight free, device only; Marker stays the brand everywhere else (icon, store, web, extension, share cards).

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) in `ThemesTest`:
  - `eightThemes`: `ThemeChoice.entries.map { it.label } == ["Marker", "Coral", "Lamp", "Night", "Periwinkle", "Ink and sage", "Clay", "Rose"]`; `MARKER.light === MarkerLight`, `MARKER.dark === MarkerDark`.
  - `spotValues` (from colour.md): `CORAL.light.actionPrimaryBg == Color(0xFFCF3440)`, `CORAL.dark.accentText == Color(0xFFFF8A8F)`; `LAMP.dark.highlightBg == Color(0xFF5C3A12)`; `NIGHT.dark.actionPrimaryBg == Color(0xFFFFE14D)` and `NIGHT.dark.highlightText == NIGHT.dark.surfacePage` (`0xFF0E0E0D`); `PERIWINKLE.dark.mark == Color(0xFF9DA2FF)`; `INK_AND_SAGE.light.mark == Color(0xFF111111)`; `CLAY.light.mark == Color(0xFFC0582F)`, `CLAY.dark.mark == Color(0xFFE07A55)`; `ROSE.light.highlightBg == Color(0xFFFFE1E5)`.
  - `contrast`: for every theme and mode, WCAG contrast of `textPrimary` on `surfacePage` ≥ 4.5 (relative luminance formula in the test).
  - `storeDefaults`: `ThemeStore.choice.first() == MARKER` when empty, and when key `theme` holds `"bogus"`; after `set(CLAY)` → `CLAY`.
- [ ] Step 2: `./gradlew :app:testDebugUnitTest --tests '*Themes*'` → FAIL. Step 3: implement. Step 4: PASS.

**Done when:** `./gradlew :app:testDebugUnitTest --tests '*Themes*'` passes, and on a phone picking Clay recolours Find and You at once and survives an app restart.
