# Snipple logo

Approved 2026-12-13: **the split bookmark**, "13d ink" in the logo lab.

![Snipple lockup](logo/lockup-light.svg)

## The idea

A bookmark split in two and tilted 8 degrees on an ink tile.

- **Top piece, white:** saved. Saving is the easy half.
- **Bottom piece, highlighter yellow:** found. It is the same yellow that marks matched words in results, so the icon carries the product's promise: "Saving is easy. Finding is Snipple."
- **The gap** gives "found" its own shape. That keeps the split visible at 24px and in Android's one-colour themed icons, where the yellow disappears.
- **The tilt** stops it reading as the stock Material bookmark glyph and adds a little play.

## Why this one

Thirteen rounds and five blind critiques, kept in `.scratch/brand/logo-lab/` with a contact sheet per round. The [design canvas](https://claude.ai/artifact/GfX6jng23hjJR9rbyjQQAc) (page "Logo rounds") shows them all. Each mark was tested large, at 48 and 24px, on a dark home screen between red apps, in a share-sheet circle and beside the wordmark.

| Round | Tried | Learned |
|---|---|---|
| 1–2 | Snipped corners, bites, frames, stacks, quote labels, waveforms | Rectangles read as files. Coral tiles vanish among YouTube, Pinterest and Airbnb. Red with yellow reads as fast food. |
| 3–5 | S and quote marks on a highlighter swipe, in Coral and Marker | The ink tile is the only one that stands out among red apps. A swipe through the middle reads as a strikethrough. |
| 6–9 | Grid, search pill, caret, lens, chat bubble, fuzzy-to-found shapes, ink S on marker | They read as Android system icons (toggle, battery, app drawer), a chat app or a generic search. A knockout S looks censored. |
| 10–13 | Bookmark plus highlight (the owner's pick) | A swipe across the bookmark reads as a cross. Highlighting the lower part fixes that. The gap and the tilt make it ownable and survive monochrome. |

Set aside: an ink S with a marker swipe on paper (round 9), a strong runner-up but a generic letter mark, and a paper-tile version of the bookmark (13b), more editorial but its edge fades on light backgrounds.

## Geometry

Drawn in a 100-unit tile by [`scripts/logo.py`](scripts/logo.py), which writes every file below.

The wordmark is outlined by [`scripts/outline_wordmark.py`](scripts/outline_wordmark.py) into `scripts/wordmark_path.py`. Re-run it only if the weight or tracking changes. It needs fontTools and the Hanken Grotesk variable font (SIL OFL 1.1, from `github.com/google/fonts`, `ofl/hankengrotesk/`), neither of which is kept in the repo. The outline matches the live font exactly, and the font's own spacing needed no optical correction for these letters (no kerning pairs apply).

- Bookmark: x 28–72, y 16–85, notch up to 73, top corners radius 6.
- Saved piece ends on y = 56 − 0.06x. Found piece starts on y = 59.5 − 0.06x, leaving a 3.5-unit gap that rises to the right.
- The whole glyph rotates 8 degrees clockwise about the centre.
- Colours: ink `#1C1B18`, white `#FFFFFF`, yellow `#FFE14D`. These are fixed in every theme.
- Pieces are plain paths with no clip paths, so Android Studio's SVG-to-VectorDrawable import keeps them exactly.

## Files

| File | Use |
|---|---|
| `logo/mark.svg` | App tile: ink rounded square with the glyph. Default mark everywhere. |
| `logo/mark-glyph.svg` | Glyph alone, for ink or dark photos. |
| `logo/mark-glyph-mono.svg` | Glyph in one colour (ink), for embossing, single-colour print, or light backgrounds where yellow fails. |
| `logo/wordmark-ink.svg`, `logo/wordmark-white.svg` | "snipple" in Hanken Grotesk 800, tracked −4.5%, outlined to one path (no font needed). |
| `logo/lockup-light.svg` | Tile plus ink wordmark, for light backgrounds. |
| `logo/lockup-dark.svg` | Bare glyph plus white wordmark, on ink. |
| `logo/lockup-white.svg` | The same without the ink ground, for pages that are already dark (the README in GitHub's dark mode). |
| `icon/ic_launcher_background.svg` | Adaptive icon background: solid ink, 108dp. |
| `icon/ic_launcher_foreground.svg` | Adaptive icon foreground. The glyph sits inside the 66dp safe circle (the script asserts it). |
| `icon/ic_launcher_monochrome.svg` | Android 13+ themed icon: the glyph in one colour; the gap keeps the split. |
| `icon/ic_launcher_playstore.svg`, `.png` | Play Store 512×512, full bleed (Play applies its own mask). |
| `icon/favicon.svg`, `favicon-32.png`, `favicon.ico` | Favicon, with the glyph enlarged 12% for 16 and 32px; the ICO holds 16, 32 and 48px. |
| `icon/apple-touch-icon.png` | 180×180, full bleed (iOS rounds it), for the website. |

## Rules

1. **Yellow is always the found half.** Never swap the colours, recolour the pieces, or put the yellow on top.
2. **The glyph needs ink or a dark photo behind it.** On white or paper, use the tile (`mark.svg`) or the one-colour glyph. Yellow on white is 1.3:1 and disappears.
3. **Keep the tilt, the gap and the proportions.** Don't straighten it, close the gap, or stretch it.
4. **Clear space** around the tile is a quarter of its width. **Minimum size** is 16px for the tile (favicon) and 20px tall for the lockup.
5. **The lockup puts the mark on the left**, sized to the wordmark's cap-to-descender height. The wordmark is always lowercase.
6. **Caygnus never appears on the icon or store art.** It stays the endorsement ("by Caygnus"), as [strategy.md](strategy.md) says.

## Still to do

- **Convert the icon layers** to `res/drawable` VectorDrawable XML in the Android project (Android Studio, "Vector Asset").
