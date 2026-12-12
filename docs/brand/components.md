# Snipple components

Approved 2026-12-13. Drawn on the [design canvas](https://claude.ai/artifact/GfX6jng23hjJR9rbyjQQAc) (page Components) at 1px = 1dp, in Marker, light and dark. Colours are token names from [colour.md](colour.md), type styles are from [type.md](type.md), and the rules behind them are in [design-language.md](design-language.md).

Nothing here is tested in a real build yet. When the Android app starts, build these in Compose first and check them at 12–23sp on a low-density phone.

## The quote card (signature)

The line someone said, set large, with the words that matched marked. Two forms:

| Form | Where | Why |
|---|---|---|
| **A, quote first** | Find results, digest, share cards, monthly recap, store art | It says why the save matched before anything else, and stays calm in a list. |
| **C, transcript in context** | Item, at the top | It shows the matched line between the lines before and after, which proves Snipple listened. Too busy for a list. |

Set aside: B, thumbnail led. It is more colourful, but the quote gets half the width and wraps to four or five lines.

**Open dependency:** "said at 0:14" and form C's timestamps need the transcript stored with timed segments. Today `docs/architecture.md` keeps the transcript as one plain-text column, so this is a design gap for the architecture to close. Until it closes, drop the time and keep the quote.

### A, quote first

```
┌──────────────────────────────────────────┐  surface-raised, 1dp line border, corner 16, padding 16
│ “That's ▓compound interest▓: your money  │  Quote 20/26 (results, digest) or 23/30 (share, recap, store)
│ starts making its own money.”            │  at most 4 lines
│                                          │  14dp gap
│ ▮  Compound interest in 60 seconds       │  thumbnail 36×48, corner 6 · title 15/20, 600, one line
│ ▮  Instagram · said at 0:14              │  Caption
└──────────────────────────────────────────┘
```

- **Quote text:** Fraunces Italic 500 for Latin script, Tiro Devanagari Hindi for Devanagari. The face is picked by the quote's script, not the device language. Curly quotes. When the line starts or ends mid-sentence, it takes an ellipsis (…).
- **Cut to fit:** at most 4 lines. Long lines are cut around the match so the marked words always show.
- **Marked words:** `highlight-bg` behind `highlight-text`, corner 4, 3dp padding each side, and the wash breaks cleanly across lines. This is the only place yellow appears in the interface.
- **When the match isn't speech:** the card shows the caption or title text that matched, and the caption line says where it came from ("Instagram · in the caption"). The card looks the same.
- **No match text:** a save that matched only on app, date or folder shows as a list row, not a quote card.
- **Tap** opens Item. **Long press** opens the same menu as a list row.
- **Accessibility:** read as "Quote: … Matched: compound interest. Compound interest in 60 seconds, Instagram, said at 0:14." The mark is never the only signal, because the matched words are also named.

### C, transcript in context (Item)

```
▮  Compound interest in 60 seconds              thumbnail 36×48 · title 15/20, 600 · Caption: app · creator
0:11  So you put in a thousand rupees, right?    Caption time (30dp column) · Body 15/21, text-secondary
0:14  “That's ▓compound interest▓: your money    time in text-primary, 700 · Quote 23/30
      starts making its own money.”
0:17  And the earlier you start, the bigger it…  as the first line
```

- One line before and one after the match, cut to two lines each.
- **Tap a time** to open the video at that moment where the source app supports a start time (YouTube does; when it doesn't, the time still opens the post).
- Below the card, the Item order from design-language.md continues: Open in the app → summary → structured info → full transcript (folded) → note, remind, folder → delete.

## Base set

All targets are at least 48dp. Corners are 8, 12, 16 and 24; search is the only full pill.

| Component | Spec | Tokens |
|---|---|---|
| **Primary button** | 48dp tall, corner 12, Label 15/20, icon 20 with an 8dp gap. One per screen. | `action-primary-bg`, `action-primary-text` |
| **Secondary button** | Same size; a 1dp inside border, no fill. | `line`, `text-primary` |
| **Text button** | 48dp tall, 12dp side padding, underlined. For "Later" and "Not now". | `text-primary` |
| **Destructive** | Text button with an icon, always a word ("Delete save"), last on the page, and a confirm sheet. | `danger` |
| **Disabled** | Any button at 38% opacity, with a word for why ("Saving…"). | — |
| **Search** | 56dp tall, full pill, 18dp side padding, search icon, placeholder "Type what you remember" (the Find title above it asks "What do you remember?"). Focused: 2dp border in `text-primary`, back arrow, clear button. | `surface-raised`, `line`, `text-secondary` |
| **Chip** | 32dp tall (48dp touch area), corner 8, 14 medium, 1dp border. Selected: filled `text-primary` with `surface-page` text. Example chips carry a history icon. | `line`, `text-primary` |
| **Field** | Label (Caption, 600, `text-primary`) above; box corner 12, 1dp border, padding 12 × 14, Body 16/24. | `surface-raised`, `line` |
| **List row** | Thumbnail 48×64, corner 8; title 15/20, 600 (700 and a dot when new); Caption "App · date · folder"; trailing menu. 10dp vertical padding, divider above the list only. | `text-primary`, `text-secondary` |
| **Grid tile** | Thumbnail at 3:4, corner 12, never covered or cropped past its shape; title 14/18, 600, two lines; Caption app. | — |
| **Toast** | Inverse surface, corner 16, padding 10; post thumbnail 28×36, corner 5; text 14/20, 500; action underlined, 700. States and copy are in [voice.md](voice.md). | `surface-inverse`, `text-inverse` |
| **Sheet** | From the bottom, top corners 24, 4dp grab handle, always a title (Heading) and a line saying what happens, options 52dp tall, primary button last. Scrim behind. | `surface-raised` |
| **Tabs** | Find · Library · You, 72dp bar with a top divider. Active: filled icon in a 56×30 pill, label in `text-primary`. Inactive: outline icon, label in `text-secondary`. | `surface-selected` |

Icons are Material Symbols Rounded: outline at rest, filled when active.

## Rules

1. **Yellow lives in the quote card only** (and in the logo). Selection, active tabs and focus use ink.
2. **The quote card is the brand moment.** Fraunces appears nowhere else in the interface.
3. **Thumbnails are never covered.** No text, badges or gradients on top of them.
4. **Every sheet has a title**, and every button that does something lasting says what it does ("Remind me tonight", not "OK").
5. **Captions carry the figures:** dates, counts, "said at 0:14". Check in the build that Hanken's figures line up in lists of dates and counts; use tabular figures if they don't.
