# Snipple colour

Approved 2026-12-13. **Marker** is the brand colour: highlighter yellow as a mark on ink and sand. The other palettes ship as optional in-app themes. This replaces the ultramarine and lime palette in [visual.md](visual.md).

Exploration, research and every option are on the [design canvas](https://claude.ai/artifact/GfX6jng23hjJR9rbyjQQAc) (pages Palettes, Colour philosophy, Accent first pass).

## Why Marker

- **It means the product.** Everyone already reads a yellow highlight as "this is the part you were looking for", and the brand's signature moment is the quote card with the matched words marked.
- **It's the open space.** Across the live CSS of 23 save, read and calm apps, blue, violet, coral, hot orange (mymind), teal (Perplexity) and green are taken; highlighter yellow as a mark is used only in small ways (Things, Apple Notes, Kagi).
- **It stands out on a phone** next to the red, blue and green tiles around it, because the icon is an ink tile with a yellow mark.

Rules that keep it ours:

1. **Yellow is a mark, never a tile or a background.** Snapchat and Bumble own yellow tiles.
2. **One accent, one job.** Yellow marks matched words, the active tab and the icon. Buttons are ink.
3. **Yellow is never text and never a focus ring on light grounds** (it is 1.2:1 on white). Use accent text `#8A5A00` or ink.
4. **In dark, the wash goes deep** (`#5A4B0E` behind light text), the way Medium does it, so it never glares.
5. **Red is only for destructive actions.**

## Tokens (Marker, the default theme)

Names say the job, not the colour, so themes and fixes stay a one-place change.

| Token | Light | Dark | Use |
|---|---|---|---|
| `surface-page` | `#FAF9F6` | `#151412` | Screen background (sand) |
| `surface-raised` | `#FFFFFF` | `#1F1E1B` | Cards, sheets, search field |
| `text-primary` | `#1C1B18` | `#F2F0EA` | Body and titles |
| `text-secondary` | `#6B6862` | `#A8A49C` | Dates, apps, hints |
| `line` | `#E8E6E1` | `#34322E` | Dividers, card borders |
| `action-primary-bg` | `#1C1B18` | `#F2F0EA` | Buttons |
| `action-primary-text` | `#FFFFFF` | `#151412` | Text on buttons |
| `mark` | `#FFE14D` | `#FFE14D` | The icon mark, the active-tab bar in dark |
| `highlight-bg` | `#FFF1A6` | `#5A4B0E` | Behind matched words |
| `highlight-text` | `#1C1B18` | `#F2F0EA` | Matched words |
| `accent-text` | `#8A5A00` | `#FFE14D` | Active tab label, links |
| `focus-ring` | `#1C1B18` | `#F2F0EA` | Keyboard and switch focus |
| `danger` | `#B3261E` | `#F2B8B5` | Delete, and nothing else |

## Contrast (WCAG 2.2, computed with `scripts/palette.py`)

| Pair | Colours | Ratio |
|---|---|---|
| Text on page | `#1C1B18` on `#FAF9F6` | 16.36:1 |
| Secondary text on page | `#6B6862` on `#FAF9F6` | 5.27:1 |
| Matched words | `#1C1B18` on `#FFF1A6` | 15.08:1 |
| Accent text on card | `#8A5A00` on `#FFFFFF` | 5.93:1 |
| Button | `#FFFFFF` on `#1C1B18` | 17.22:1 |
| Dark: text on page | `#F2F0EA` on `#151412` | 16.15:1 |
| Dark: secondary on card | `#A8A49C` on `#1F1E1B` | 6.71:1 |
| Dark: matched words | `#F2F0EA` on `#5A4B0E` | 7.53:1 |
| Dark: accent text on card | `#FFE14D` on `#1F1E1B` | 12.80:1 |
| Dark: button | `#151412` on `#F2F0EA` | 16.15:1 |
| Icon mark on ink tile | `#FFE14D` on `#1C1B18` | 13.23:1 |
| Danger | `#B3261E` on `#FFFFFF` / `#F2B8B5` on `#151412` | 6.54:1 / 10.78:1 |

## Scales

Built in OKLCH with `scripts/palette.py` (Radix-style 12 steps: 1–2 backgrounds, 3–5 fills, 6–8 borders, 9 solid, 10 hover, 11–12 text; dark steps turn warmer so yellow never goes olive). The tokens above are the steps in use.

- Yellow, hue 102, peak chroma 0.19, solid lightness 0.92: `#FEFDF6 #FBFAEB #F7F4D7 #F2EDBE #ECE3A1 #E2D784 #D2C560 #C0AF15 #FFE815 #FFD257 #7E5402 #381C00`
- Sand neutral, hue 85, chroma 0.006: `#FEFDFA #FAF9F7 #F4F2EE #ECEAE6 #E2E0DC #D6D4D0 #C4C2BE #AEACA8 #9A9894 #8E8C88 #5F5D5A #252421`

## Themes (in-app, You → Appearance)

Marker is the default and the only brand colour (icon, store, website, share cards, videos). People can pick another theme for the app; each has the same token names, light and dark, and passes the same contrast checks. Full values per theme are below.

| Theme | Mark | Highlight (light / dark) | Feeling |
|---|---|---|---|
| Marker (default) | `#FFE14D` | `#FFF1A6` / `#5A4B0E` | Found it |
| Lamp | `#FFB547` | `#FFE2BD` / `#5C3A12` | A warm light |
| Night | `#FFE14D` | `#FFF1A6` / `#FFE14D` | Dark-first, cinematic |
| Periwinkle | `#5A5FD8` | `#E4E5FF` / `#2E3170` | Soft, dreamy |
| Ink and sage | `#111111` | `#E3F0E6` / `#1F3A2A` | Quiet |
| Clay | `#C0582F` | `#F7DDD0` / `#5A2E1C` | Earthy |
| Rose | `#E8384F` | `#FFE1E5` / `#5A1A24` | Warm, confident |

Decided by the owner (architecture decision 49, plans D50): Android only in v1, all seven themes free, the choice kept on the device. The web app and extension stay on Marker.

### Full tokens per theme

Same 13 names as Marker. Checks per theme and mode: text-primary on surface-page, text-secondary on surface-raised, highlight-text on highlight-bg, accent-text on surface-raised, action-primary-text on action-primary-bg, danger on surface-raised (all must reach 4.5:1).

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

