# Snipple type

Approved 2026-12-13. Replaces the Figtree-only type in [visual.md](visual.md). Options and the evaluation are on the [design canvas](https://claude.ai/artifact/GfX6jng23hjJR9rbyjQQAc) (pages Type, Type first four).

## The system

| Role | Typeface | Where |
|---|---|---|
| Interface | **Hanken Grotesk** (variable, 400–800) | Everything: titles, body, buttons, tabs, search |
| Quotes, Latin | **Fraunces Italic** (500, soft) | The quote card only: the words someone said, in results, Item, digest, share cards, recap, store art |
| Quotes, Hindi and Marathi | **Tiro Devanagari Hindi** (upright) | The quote card when the quote is in Devanagari |
| Interface, Hindi and Marathi | **Noto Sans Devanagari** | Titles and text in Devanagari |

The idea: the interface is quiet in Hanken, and the one playful, human note is Fraunces' soft italic on the quote card, because those are someone's words. Devanagari has no italic, so Indian-language quotes use an upright serif that matches the voice instead of falling back to a sans.

## Scale

Sizes in sp on Android (px on web), line height after the slash.

| Style | Size / line | Face and weight | Tracking | Use |
|---|---|---|---|---|
| Display | 40 / 44 | Hanken 800 | −3% | Onboarding, store art |
| Title | 28 / 32 | Hanken 700 | −3% | Screen titles ("What do you remember?") |
| Heading | 18 / 24 | Hanken 600 | −1% | Save titles, card titles |
| Body | 16 / 24 | Hanken 400 | 0 | Summaries, descriptions |
| Quote | 20 / 26 (results), 23 / 30 (Item, share) | Fraunces Italic 500 | 0 | The quote card |
| Label | 15 / 20 | Hanken 600 | 0 | Buttons, chips, tabs |
| Caption | 13 / 18 | Hanken 500 | 0 | App, date, "Said at 0:14" |

Unread or new items use the next weight up (Material's emphasized styles). No all-caps anywhere. The floor is 12/16 (Hanken 500), for tab labels only; nothing is smaller.

## Rules

1. **Fraunces only on the quote card.** Never for titles, buttons or body text; its playfulness works because it appears in one place.
2. **Quotes never below 18.** Fraunces italic loses its shape at small sizes.
3. **Pick the quote face by script,** not by the device language: a Hindi quote in an English UI still uses Tiro.
4. **The wordmark is Hanken Grotesk ExtraBold (800), lowercase, tracked -4.5%,** outlined to paths for the shipped files. See [logo.md](logo.md).

## Licences and availability

All four are under the SIL Open Font License 1.1: free for commercial use, embedding and bundling.

| Typeface | Web | Android (Compose) |
|---|---|---|
| Hanken Grotesk | Google Fonts; `@fontsource-variable/hanken-grotesk` | `GoogleFont("Hanken Grotesk")` or bundled variable TTF |
| Fraunces | Google Fonts (italic only); `@fontsource-variable/fraunces` | Bundle one static instance: Italic 500, soft, Latin subset (the variable file is large) |
| Tiro Devanagari Hindi | Google Fonts; `@fontsource/tiro-devanagari-hindi` | `GoogleFont("Tiro Devanagari Hindi")` or bundled TTF |
| Noto Sans Devanagari | Google Fonts | Usually on the device; `GoogleFont` as backup |

Not yet tested in a real build. Before shipping, render the scale in Compose at 12–23 sp, light and dark, on a low-density phone, and check Hanken's figures in lists of dates.

Also compared on 2026-12-13: Open Sans (most legible at 13px, but reads as the generic web default) and Geist (crisp, but reads as a developer tool). Hanken kept.
