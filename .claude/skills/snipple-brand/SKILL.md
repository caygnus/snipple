---
name: snipple-brand
description: Snipple's brand. Use when building or reviewing any Snipple screen, component, copy, icon, image, store listing, website or marketing asset, or when choosing a colour, font, word or layout for it.
---

# Snipple brand

The brand in one line: **the interface is quiet so your saves can be loud, and the one brand moment is the line they said.** Positioning: "Remember what they said? That's enough to find it." It works the same on every platform: never lead with one app, and never call it a bookmark manager, second brain or AI memory. The pitch stack, and why, is in `docs/brand/strategy.md`.

`docs/brand/` is the source of truth; this skill is the map. Read the file for the job before you draw or write, and use its values, not ones from memory.

| Job | Read |
|---|---|
| Any colour, light or dark, or a theme | `docs/brand/colour.md` (semantic tokens, contrast, the 8 themes) |
| Any text size or font | `docs/brand/type.md` |
| A screen, component or state | `docs/brand/components.md`, then `docs/brand/design-language.md` (page rules) and `docs/brand/journeys.md` (each page's one job) |
| Any words a user sees | `docs/brand/voice.md` (tone, words to use and avoid, store copy, toasts, empty states) |
| The logo, app icon or favicon | `docs/brand/logo.md`; files in `docs/brand/logo/` and `docs/brand/icon/` |
| Store art, the website, a share card | `docs/brand/strategy.md` (promise, narrative order), then `scripts/store.py` |

## The rules that hold everywhere

1. **Ink does the work; yellow marks what was found.** Highlighter yellow appears only behind matched words and in the logo's found half. Selection, active tabs, focus and buttons are ink.
2. **Colours are tokens** (`text-primary`, `highlight-bg`, ...), never raw hex in app code, so the 8 themes work.
3. **Hanken Grotesk for everything; Fraunces Italic only on the quote card;** Tiro Devanagari Hindi for Devanagari quotes. Nothing below 12sp, and no all-caps.
4. **The quote card is the signature:** form A in lists, form C at the top of Item. It is the only place Fraunces and yellow meet.
5. **Thumbnails are never covered** and every save shows its title. No illustration, no mascot, no AI imagery (sparkles, robots, brains, glow).
6. **Say the thing, name real things.** "Saved.", reels, recipes, places. Never "content", "items", "AI-powered", "download" or "snipples", and no exclamation marks in the app.
7. **Search is the only full pill;** corners are 8, 12, 16 or 24; targets at least 48dp.
8. **Destructive actions go last,** carry a word ("Delete save") and a confirm sheet.

## Making art

Generate, don't hand-draw: `python3 docs/brand/scripts/logo.py` writes `logo/` and `icon/`, and `python3 docs/brand/scripts/store.py` renders the feature graphic, screenshots and favicons from HTML (headless Chrome, fonts from Google Fonts). Change the script, re-run it, and look at the rendered image before saying it's done.

## Review checklist

Before calling Snipple UI or copy done, check each one:

- Yellow appears only on matches or the logo.
- Every colour is a token, and text pairs pass 4.5:1 in light and dark.
- The type styles come from `type.md`.
- The copy passes the words table in `voice.md`.
- The screen does its one job from `journeys.md`.
- Thumbnails are uncovered, and every target is at least 48dp.

Options, every logo round and the drawn components are on the design canvas linked from `docs/brand/README.md`.
