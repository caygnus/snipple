# Snipple colour

Approved 2026-12-13, changed twice that day. **Marker is the brand: ink, paper and highlighter yellow.** Ink and white carry the interface, and yellow has one job: marking what was found. That's the matched words in results and the found half of the logo. Coral, the brand for a few hours, is now an in-app theme. This replaces the ultramarine and lime palette in [visual.md](visual.md).

Why it changed: the logo layer settled it. In 13 rounds of logo tests, every coral tile disappeared among YouTube, Pinterest, Airbnb and Zomato on a real home screen. Red with yellow also read as fast food. The ink tile was the only one that stood out, and its yellow is the in-app highlight. See [logo.md](logo.md).

Exploration and every option are on the [design canvas](https://claude.ai/artifact/GfX6jng23hjJR9rbyjQQAc) (pages Logo rounds, Palettes, Colour philosophy, Accent first pass).

## Why Marker

- **Yellow means "this is the part".** Everyone reads a highlighter swipe that way, and finding is the product's promise ("Saving is easy. Finding is Snipple.").
- **Stands out where it lives.** Most of the apps it sits beside on a home screen and in the share sheet are red, pink or blue. Ink with a yellow mark stands out.
- **Calm and premium.** Ink and paper keep the interface quiet, so the thumbnails supply the colour, as [design-language.md](design-language.md) asks.
- **Clear of look-alikes.** Not Snapchat (a yellow tile), not Google Keep (a yellow tile with a bulb), not fast food (red with yellow).

Rules:

1. **Yellow marks found things and nothing else.** The wash goes behind matched words and into the found half of the logo. Selection, buttons, warnings and decoration never use it.
2. **Yellow is never text and never on white.** It is 1.3:1 on white, so it sits on ink (13.2:1) or behind ink text as the pale wash `#FFF1A6`.
3. **Ink is the action colour.** Buttons are ink with white text in light mode and paper with ink text in dark mode. Hierarchy comes from fill against outline, not from hue.
4. **Destructive actions always carry a word and a confirm sheet.** Colour is never the only signal.
5. **The logo uses its own fixed colours** (`#1C1B18`, `#FFFFFF`, `#FFE14D`) in every theme.

## Tokens (Marker, the default theme)

Names describe the job, not the colour, so themes and fixes stay a one-place change.

| Token | Light | Dark | Use |
|---|---|---|---|
| `surface-page` | `#FAF9F6` | `#151412` | Screen background (paper) |
| `surface-raised` | `#FFFFFF` | `#1F1E1B` | Cards, sheets, search field |
| `text-primary` | `#1C1B18` | `#F2F0EA` | Body and titles |
| `text-secondary` | `#6B6862` | `#A8A49C` | Dates, apps, hints |
| `line` | `#E8E6E1` | `#34322E` | Dividers, card borders |
| `action-primary-bg` | `#1C1B18` | `#F2F0EA` | Buttons |
| `action-primary-text` | `#FFFFFF` | `#151412` | Text on buttons |
| `mark` | `#FFE14D` | `#FFE14D` | The logo's found half (never interface chrome) |
| `highlight-bg` | `#FFF1A6` | `#5A4B0E` | Behind matched words |
| `highlight-text` | `#1C1B18` | `#F2F0EA` | Matched words |
| `accent-text` | `#8A5A00` | `#FFE14D` | Active tab label, links |
| `focus-ring` | `#1C1B18` | `#F2F0EA` | Keyboard and switch focus |
| `danger` | `#B3261E` | `#F2B8B5` | Delete, always with a word and a confirm sheet |

Three more tokens are derived from those, so every theme gets them without new values:

| Token | Rule | Marker light / dark | Use |
|---|---|---|---|
| `surface-inverse` | = `text-primary` | `#1C1B18` / `#F2F0EA` | Toasts |
| `text-inverse` | = `surface-page` | `#FAF9F6` / `#151412` | Text on toasts (16.4:1 / 16.2:1) |
| `surface-selected` | `text-primary` at 8% over `surface-page` (10% in dark) | `#E8E7E4` / `#2B2A28` | Active-tab pill |

## Contrast (WCAG 2.2, computed with `scripts/palette.py`)

| Pair | Colours | Ratio |
|---|---|---|
| Text on page | `#1C1B18` on `#FAF9F6` | 16.36:1 |
| Secondary text on card | `#6B6862` on `#FFFFFF` | 5.55:1 |
| Secondary text on page | `#6B6862` on `#FAF9F6` | 5.27:1 |
| Matched words | `#1C1B18` on `#FFF1A6` | 15.08:1 |
| Accent text on page | `#8A5A00` on `#FAF9F6` | 5.63:1 |
| Button | `#FFFFFF` on `#1C1B18` | 17.22:1 |
| Danger on page | `#B3261E` on `#FAF9F6` | 6.21:1 |
| Logo: white on ink tile | `#FFFFFF` on `#1C1B18` | 17.22:1 |
| Logo: yellow on ink tile | `#FFE14D` on `#1C1B18` | 13.23:1 |
| Dark: text on page | `#F2F0EA` on `#151412` | 16.15:1 |
| Dark: text on card | `#F2F0EA` on `#1F1E1B` | 14.63:1 |
| Dark: secondary on card | `#A8A49C` on `#1F1E1B` | 6.71:1 |
| Dark: matched words | `#F2F0EA` on `#5A4B0E` | 7.53:1 |
| Dark: accent text on card | `#FFE14D` on `#1F1E1B` | 12.80:1 |
| Dark: button | `#151412` on `#F2F0EA` | 16.15:1 |
| Dark: danger on card | `#F2B8B5` on `#1F1E1B` | 9.76:1 |

## Scales

Built in OKLCH with `scripts/palette.py` (Radix-style 12 steps). The yellow scale below is the highlight and the logo's found half. The components layer generates an ink scale if it needs more steps.

- Yellow, hue 102, peak chroma 0.19, solid lightness 0.92: `#FEFDF6 #FBFAEB #F7F4D7 #F2EDBE #ECE3A1 #E2D784 #D2C560 #C0AF15 #FFE815 #FFD257 #7E5402 #381C00`

## Themes (in-app, You → Appearance)

Marker is the default and the only brand palette: icon, store, website, share cards, videos. People can pick another theme for the app. Each theme has the same token names, light and dark, and passes the same contrast checks. Full values for each are below.

| Theme | Mark | Highlight (light / dark) | Feeling |
|---|---|---|---|
| Marker (default) | `#FFE14D` | `#FFF1A6` / `#5A4B0E` | Found it |
| Coral | `#F2545B` | `#FFF1A6` / `#5A4B0E` | Warm, confident |
| Lamp | `#FFB547` | `#FFE2BD` / `#5C3A12` | A warm light |
| Night | `#FFE14D` | `#FFF1A6` / `#FFE14D` | Dark-first, cinematic |
| Periwinkle | `#5A5FD8` | `#E4E5FF` / `#2E3170` | Soft, dreamy |
| Ink and sage | `#111111` | `#E3F0E6` / `#1F3A2A` | Quiet |
| Clay | `#C0582F` | `#F7DDD0` / `#5A2E1C` | Earthy |
| Rose | `#E8384F` | `#FFE1E5` / `#5A1A24` | Warm, confident |

The owner decided this (architecture decision 49, plans D50): Android only in v1, all seven extra themes free, and the choice kept on the device. The web app and extension use the default theme. Changes on 2026-12-13: Coral replaced Marker as the default, then Marker came back once the logo was chosen.

### Full tokens per theme

Each theme uses the same 13 token names as the default. Checks per theme and mode: text-primary on surface-page, text-secondary on surface-raised, highlight-text on highlight-bg, accent-text on surface-raised, action-primary-text on action-primary-bg, danger on surface-raised (all must reach 4.5:1).

#### Coral

Brand coral `#F2545B` is never small text and never a button with white text (3.39:1). Buttons use `#CF3440`.

| Token | Light | Dark | Use |
|---|---|---|---|
| `surface-page` | `#FFFFFF` | `#151313` | Screen background |
| `surface-raised` | `#F7F7F7` | `#1F1C1C` | Cards, sheets, search field |
| `text-primary` | `#222222` | `#F5F2F2` | Body and titles |
| `text-secondary` | `#6A6A6A` | `#A8A2A2` | Dates, apps, hints |
| `line` | `#EBEBEB` | `#332E2E` | Dividers, card borders |
| `action-primary-bg` | `#CF3440` | `#FF6B70` | Buttons |
| `action-primary-text` | `#FFFFFF` | `#151313` | Text on buttons |
| `mark` | `#F2545B` | `#F2545B` | Active-tab bar |
| `highlight-bg` | `#FFF1A6` | `#5A4B0E` | Behind matched words |
| `highlight-text` | `#222222` | `#F5F2F2` | Matched words |
| `accent-text` | `#C8323D` | `#FF8A8F` | Active tab label, links |
| `focus-ring` | `#222222` | `#F5F2F2` | Keyboard and switch focus |
| `danger` | `#B42318` | `#F2B8B5` | Delete, always with a word and a confirm sheet |

Contrast: light lowest 4.93:1; dark lowest 6.69:1.

#### Lamp

| Token | Light | Dark |
|---|---|---|
| `surface-page` | `#FAF8F5` | `#171411` |
| `surface-raised` | `#FFFFFF` | `#221E1A` |
| `text-primary` | `#221E1A` | `#F5EFE8` |
| `text-secondary` | `#6E6760` | `#ABA299` |
| `line` | `#EAE5DF` | `#383029` |
| `action-primary-bg` | `#221E1A` | `#F5EFE8` |
| `action-primary-text` | `#FFFFFF` | `#171411` |
| `mark` | `#FFB547` | `#FFB547` |
| `highlight-bg` | `#FFE2BD` | `#5C3A12` |
| `highlight-text` | `#221E1A` | `#F5EFE8` |
| `accent-text` | `#9A4F00` | `#FFB547` |
| `focus-ring` | `#221E1A` | `#F5EFE8` |
| `danger` | `#B3261E` | `#F2B8B5` |

Contrast: light lowest 5.57:1; dark lowest 6.59:1.

#### Night

| Token | Light | Dark |
|---|---|---|
| `surface-page` | `#F6F5F2` | `#0E0E0D` |
| `surface-raised` | `#FFFFFF` | `#1A1A18` |
| `text-primary` | `#141412` | `#F4F3EE` |
| `text-secondary` | `#67655F` | `#A3A19A` |
| `line` | `#E5E3DE` | `#2C2B28` |
| `action-primary-bg` | `#141412` | `#FFE14D` |
| `action-primary-text` | `#FFFFFF` | `#0E0E0D` |
| `mark` | `#FFE14D` | `#FFE14D` |
| `highlight-bg` | `#FFF1A6` | `#FFE14D` |
| `highlight-text` | `#141412` | `#0E0E0D` |
| `accent-text` | `#8A5A00` | `#FFE14D` |
| `focus-ring` | `#141412` | `#F4F3EE` |
| `danger` | `#B3261E` | `#F2B8B5` |

Contrast: light lowest 5.83:1; dark lowest 6.74:1.

#### Periwinkle

| Token | Light | Dark |
|---|---|---|
| `surface-page` | `#FAFAFB` | `#131419` |
| `surface-raised` | `#FFFFFF` | `#1D1E25` |
| `text-primary` | `#18181F` | `#EEEEF5` |
| `text-secondary` | `#64647A` | `#A2A3B5` |
| `line` | `#E6E6EE` | `#30313B` |
| `action-primary-bg` | `#18181F` | `#EEEEF5` |
| `action-primary-text` | `#FFFFFF` | `#131419` |
| `mark` | `#5A5FD8` | `#9DA2FF` |
| `highlight-bg` | `#E4E5FF` | `#2E3170` |
| `highlight-text` | `#18181F` | `#EEEEF5` |
| `accent-text` | `#4A4FC4` | `#B5B9FF` |
| `focus-ring` | `#18181F` | `#EEEEF5` |
| `danger` | `#B3261E` | `#F2B8B5` |

Contrast: light lowest 5.76:1; dark lowest 6.68:1.

#### Ink and sage

| Token | Light | Dark |
|---|---|---|
| `surface-page` | `#FFFFFF` | `#121212` |
| `surface-raised` | `#F7F7F7` | `#1C1C1C` |
| `text-primary` | `#111111` | `#F2F2F2` |
| `text-secondary` | `#6A6A6A` | `#A0A0A0` |
| `line` | `#EBEBEB` | `#2C2C2C` |
| `action-primary-bg` | `#111111` | `#F2F2F2` |
| `action-primary-text` | `#FFFFFF` | `#121212` |
| `mark` | `#111111` | `#F2F2F2` |
| `highlight-bg` | `#E3F0E6` | `#1F3A2A` |
| `highlight-text` | `#111111` | `#F2F2F2` |
| `accent-text` | `#2F5A3F` | `#9CCBAA` |
| `focus-ring` | `#111111` | `#F2F2F2` |
| `danger` | `#B3261E` | `#F2B8B5` |

Contrast: light lowest 5.05:1; dark lowest 6.52:1.

#### Clay

| Token | Light | Dark |
|---|---|---|
| `surface-page` | `#FBF8F5` | `#1A1715` |
| `surface-raised` | `#FFFFFF` | `#25211E` |
| `text-primary` | `#26211E` | `#F5EEE8` |
| `text-secondary` | `#6F6660` | `#ADA39B` |
| `line` | `#ECE5DF` | `#3A332E` |
| `action-primary-bg` | `#26211E` | `#F5EEE8` |
| `action-primary-text` | `#FFFFFF` | `#1A1715` |
| `mark` | `#C0582F` | `#E07A55` |
| `highlight-bg` | `#F7DDD0` | `#5A2E1C` |
| `highlight-text` | `#26211E` | `#F5EEE8` |
| `accent-text` | `#A34A26` | `#E8957A` |
| `focus-ring` | `#26211E` | `#F5EEE8` |
| `danger` | `#B3261E` | `#F2B8B5` |

Contrast: light lowest 5.61:1; dark lowest 6.46:1.

#### Rose

| Token | Light | Dark |
|---|---|---|
| `surface-page` | `#FDFAFA` | `#171314` |
| `surface-raised` | `#FFFFFF` | `#201B1C` |
| `text-primary` | `#1F1A1B` | `#F5ECEE` |
| `text-secondary` | `#6B6264` | `#A89C9E` |
| `line` | `#EEE4E6` | `#3A3133` |
| `action-primary-bg` | `#1F1A1B` | `#F5ECEE` |
| `action-primary-text` | `#FFFFFF` | `#171314` |
| `mark` | `#E8384F` | `#E8384F` |
| `highlight-bg` | `#FFE1E5` | `#5A1A24` |
| `highlight-text` | `#1F1A1B` | `#F5ECEE` |
| `accent-text` | `#B4233A` | `#FF8A9A` |
| `focus-ring` | `#1F1A1B` | `#F5ECEE` |
| `danger` | `#B3261E` | `#F2B8B5` |

Contrast: light lowest 5.91:1; dark lowest 6.41:1.

