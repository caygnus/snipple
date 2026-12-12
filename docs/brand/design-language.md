# Snipple design language

Approved 2026-12-13. Built from the eight-system study in the `caygnus-design-head` skill (`references/design-languages.md`, github.com/caygnus/skills) and checked against every page in [journeys.md](journeys.md).

The idea in one line: **the interface is quiet so your saves can be loud, and the one brand moment is the line they said.**

## Bets

| Dimension | Decision | Learned from | Trade-off |
|---|---|---|---|
| Colour | White or near-black interface; thumbnails carry the colour; one accent with one job: search and the matched words | Spotify, Apple, Airbnb | A sparse library looks plain at first |
| Type | One free family; heavy and tight at large sizes, plain for body; heavier weight for unread | Material, Linear | No custom font, so layout and weight carry the brand |
| Shape | Search is the only full pill; corners 8, 12, 16, 24; inner corner = outer corner minus padding | Airbnb, Apple | Few shapes, so details must be exact |
| Space | 4dp grid, 16dp side margins, rich rows | Material, Linear | Dense lists need careful hierarchy |
| Depth | Flat tonal surfaces; the floating search bar is see-through with a 1px border, no blur | Material, Uber | Less "wow" than glass |
| Motion | Calm springs; two hero moments ("found it", "saved"); cross-fades under Reduce Motion | Material, Airbnb | Fewer delights |
| Icons | Material Symbols Rounded, outline; text labels on key icons | Material | Not bespoke |
| Imagery | Thumbnails never cropped past their shape or covered; no illustration, no mascot | Spotify | Empty states rely on words |
| Signature | **The quote card**: the matched spoken line, set large, matched words marked, with when it was said. Used in results, Item, digest, share cards, the monthly recap and store art | Original | Rests on transcript quality |
| Voice | Plain, never cold. Quick, never curt. A little wry on a find, never guilt-tripping. | Uber, Duolingo | Less playful than rivals |
| Accessibility | 48dp targets, text to 200%, contrast checked in both themes, colour never the only signal | Material, Apple | — |

## Page rules

1. **Home is a question.** Find opens with "What do you remember?", example chips from the person's own saves, and recent finds. Library is the second tab.
2. **Every save has a title** wherever a thumbnail appears.
3. **Sheets have a title** and rise from the bottom (Plan, Remind me, Move to folder).
4. **Progress is a count** ("1,240 of 2,000"), never a lone spinner.
5. **Item reading order:** quote card (why it matched) → Open in the app → summary → structured info → transcript, folded → note, remind, folder → delete.
6. **Every state says what happens next** ("We'll remind you tomorrow", "Transcripts as you open them").
7. **A reason before every permission:** our screen first, then Android's dialog.
8. **Destructive actions go last, in red**, and red means nothing else.
9. **The save toast carries the post's thumbnail** and goes from "Saved" to "Ready to find".

Tabs: Find · Library · You. Ask, filters and digest are not tabs.

Reference drawings: the Find home, found-it, library, toast, share card, sign in, Pin Snipple, item, import waiting, digest, plan sheet and You, shown in the session on 2026-12-13; the quote card and base set are specified in [components.md](components.md).
