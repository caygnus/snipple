# Snipple brand book

Draft for review, 2026-12-13. The [published brand page](https://claude.ai/artifact/FapVpFZKw2X61efscoarcm) shows all of it visually (its source is a generated page kept in `.scratch/brand/`, which is not committed).

| File | What |
|---|---|
| [Design canvas](https://claude.ai/artifact/GfX6jng23hjJR9rbyjQQAc) | Layer-by-layer options as artboards: logo rounds, type, palettes, colour philosophy |
| [components.md](components.md) | Approved components: the quote card (A in lists, C on Item) and the base set |
| [logo.md](logo.md) | Approved logo: the split bookmark, why, geometry, files, rules |
| [journeys.md](journeys.md) | Journeys, page map, reviews, how each journey stands out (approved) |
| [type.md](type.md) | Approved type: Hanken Grotesk, Fraunces Italic quotes, Tiro Devanagari Hindi |
| [colour.md](colour.md) | Approved colour: Marker (ink, paper, highlighter yellow), tokens, contrast, in-app themes including Coral |
| [design-language.md](design-language.md) | The approved design language: bets and page rules |
| [strategy.md](strategy.md) | Audience, the one promise, personality, what Snipple is and isn't, how it sits next to Caygnus, distinctness rules |
| [research-landscape.md](research-landscape.md) | 16 cross-platform save-and-find products and 12 pitches compared; what's taken and what Snipple can own |
| [research-narrative.md](research-narrative.md) | How competing apps tell their story, and the words real users use |
| [voice.md](voice.md) | Tone rules, words to use and avoid, tagline and alternatives, Play Store, onboarding, empty state and toast copy |
| [visual.md](visual.md) | First pass (ultramarine and lime), fully superseded; kept for history |
| `logo/` | The split bookmark: tile mark, glyph, one-colour glyph, wordmark, lockups light and dark |
| `icon/` | Android adaptive icon layers, themed monochrome layer, Play 512 icon, favicon (SVG, ICO), apple-touch-icon |
| `store/` | Play feature graphic (1024×500) and the first three screenshots (1080×1920), from `scripts/store.py` |
| `.claude/skills/snipple-brand/` | The brand as an agent skill: which file to read for each job, the rules that hold everywhere, and a review checklist |
| `scripts/` | `logo.py` writes `logo/` and `icon/` (`outline_wordmark.py` makes the wordmark path); `palette.py` builds scales and checks contrast; `store.py` renders the store art and favicons |

## Decisions in this draft

- **Brand architecture:** Snipple is a standalone consumer brand, endorsed "by Caygnus" in the store developer name, site footer, About screen and legal pages; never on the icon or store art.
- **Promise:** save it in one tap, find it by what you remember.
- **Narrative:** lead with finding by what you remember and searching what was said; resurfacing comes last, because Albo (the leader, 100K+ installs) owns "finally do the things you save".
- **Positioning (revised 2026-12-13):** lead with "Remember what they said? That's enough to find it.", then "One search for every app you save from.", then trust ("We never ask for your password, and we can't lock you in."), in the voice "Save all you want. Finding it is our job." Sign-off: "Saving is easy. Finding is Snipple." Platform-neutral; see [strategy.md](strategy.md) and [research-landscape.md](research-landscape.md).
- **Logo:** the split bookmark: saved (white) above, found (yellow) below, tilted 8 degrees on ink ([logo.md](logo.md)).
- **Colour:** Marker is the brand: ink `#1C1B18`, paper `#FAF9F6`, highlighter yellow `#FFE14D` for found things only. Coral and six more palettes are in-app themes ([colour.md](colour.md)).
- **Components:** the quote card leads with the line they said (A) in results and digests, and shows it in context with timestamps (C) on Item; ink does the work and yellow only marks matches ([components.md](components.md)).
- **Type:** Hanken Grotesk for the interface, Fraunces Italic for quotes, Tiro Devanagari Hindi for Indian-language quotes ([type.md](type.md)).
- **Store art:** feature graphic F1: ink, the lead headline with "said" marked, and a quote card answering "that pasta place near the station". The three screenshots carry the lead, "Save from any app in one tap.", and the second beat. Options are on the design canvas (page Store art).
- **Saved items are "saves"**, never "snipples".

## Open for the owner to decide

1. `snipple.com` is for sale: Afternic buy-now price $9,888 (make-an-offer also open), checked 2026-12-13. Registered since 2004, moved to Afternic parking in Sep 2026, so Snipple Animation no longer uses it. Recommendation: don't buy now; register `snipple.app` and `getsnipple.com` (both unregistered on 2026-12-13) and revisit with an offer once there is traction.
2. Paid plan name: "Snipple Plus" proposed.

## Not done yet

- Store screenshots 4–6 (old saves, weekly roundup, open source and private), and real thumbnails in place of the colour placeholders once there are licensed sample posts.
- Official trademark and Play name search, social handles.
