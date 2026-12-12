---
id: L4C-04
title: "Appearance: themes (D50)"
lane: lane-4c-android-features
size_h: 1.75
waits_for: [L4A-01, L4A-13a]
blocks: [L4C-03]
features: []
---

# L4C-04: Appearance: themes (D50)

## Why

People like to make the app theirs. You → Appearance offers eight colour themes, all free, kept on the device; Marker is the default and stays the brand everywhere else (architecture decisions 49 and 53).

## What it must do

- `ThemeChoice`: MARKER, CORAL, LAMP, NIGHT, PERIWINKLE, INK_AND_SAGE, CLAY, ROSE, each with a light and a dark `SnippleColors`. MARKER reuses L4A-01's `MarkerLight`/`MarkerDark` (`docs/brand/colour.md` "Tokens (Marker, the default theme)"); the other seven come from colour.md "Full tokens per theme".
- In Night dark, `actionPrimaryBg` is the yellow mark and `highlightText` is the page colour, by design.
- `ThemeStore`: DataStore key `theme`, default `MARKER`; an unknown stored name reads as `MARKER`.
- `SnippleTheme` takes a `ThemeChoice`; `MainActivity` collects `ThemeStore.choice` and passes it in.
- You gets an **Appearance** group after Connect with one row "Appearance" (→ `AppearanceRoute`). The screen lists one row per theme: two swatches (the theme's `mark` and `highlightBg` in the current light or dark mode) and its name ("Marker", "Coral", "Lamp", "Night", "Periwinkle", "Ink and sage", "Clay", "Rose"); the chosen one is checked; tapping applies it at once. Light or dark still follows the system.
- All eight themes are free, hosted and self-host alike. The choice stays on this device (no server field); another device starts on Marker.
- Marker stays the brand on the icon, store, web, extension and share cards.
- Tests: spot values per theme and mode from colour.md; `textPrimary` on `surfacePage` is at least 4.5:1 in every theme and mode (WCAG formula in the test); `ThemeStore` reads `MARKER` when empty and when the stored value is `"bogus"`.

## Gives

- `ThemeChoice` (`light`, `dark`, `label`), `ThemeStore`, `AppearanceRoute`, `settings/ui/AppearanceScreen.kt`; `SnippleTheme(choice, dark)`; the Appearance group in You.

## Uses

- `SnippleColors`, `MarkerLight`, `MarkerDark`, `SnippleTheme` from L4A-01.
- The You screen (`SettingsScreen`) from L4A-13a.

## Out of scope

- Marker tokens for web and extension: L5-11.

## Done when

`./gradlew :app:testDebugUnitTest --tests '*Themes*'` passes, and on a phone picking Clay recolours Find and You at once and survives an app restart.

## Read first

- Lane overview: [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md)
- Plan: [plan.md](plan.md)
- `docs/architecture.md`: "Android app (`apps/android`, Kotlin + Jetpack Compose)" (colour and themes); decisions 49, 50, 53 (53 wins: Marker is the default).
- `docs/plans/README.md`: D50.
- `docs/brand/colour.md` ("Tokens (Marker, the default theme)", "Themes (in-app, You → Appearance)", "Full tokens per theme", "Contrast (WCAG 2.2, computed with `scripts/palette.py`)"), `docs/brand/journeys.md` (You).
