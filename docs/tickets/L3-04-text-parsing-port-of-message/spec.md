---
id: L3-04
title: "Text parsing (port of `message_text`, `URL_RE`, command split)"
lane: lane-3-telegram-legacy
size_h: 1.25
waits_for: [A-GATE]
blocks: [L3-05a, L3-05b]
features: [F01]
---

# L3-04: Text parsing (port of `message_text`, `URL_RE`, command split)

## Why

The bot has to read links out of forwarded posts, captions and hidden text links, and tell commands from notes, exactly as the Python bot did. This ticket ports that parsing as pure functions, with the legacy tests as the spec.

## What it must do

- `messageText` uses `Text`, or `Caption` when `Text` is empty.
- It appends the URL of every `text_link` entity, from `Entities`, or from `CaptionEntities` when `Entities` is empty. It joins with a space and trims.
- A message with no text (a sticker) gives `""`.
- `extractURLs` matches `https?://\S+`, then trims trailing `.,);]>'"`.
- It keeps first-seen order and drops repeats.
- `parseCommand` returns `ok` only when the text starts with `/`.
- The command is the first field, lowercased, with any `@botname` removed. The argument is the rest, trimmed, so `/find\nstripe` gives `("/find", "stripe")`.
- `helpText` is exactly: `"Forward me a post or send a link and I will save it.\nPlain text adds a note to the last save.\n/find <query> searches your saves.\n/remind <days> reminds you about the last save."` The first three lines are legacy `HELP`, verbatim.
- No I/O in any of these functions.

## Gives

- `messageText(m *models.Message) string`
- `extractURLs(text string) []string`
- `parseCommand(text string) (cmd, arg string, ok bool)`
- `helpText` constant

## Uses

- `models.Message` from `github.com/go-telegram/bot` v1.31.1, the version the lane pins.
- Legacy spec: `savebench/bot.py` and `tests/test_bot.py`.

## Out of scope

- Deciding what to do with a message (link, start, find, note): L3-05a and L3-05b.
- Reading updates from Telegram: L3-07a.
- Checking whether a link can be saved (`sources.Registry.Parse`): L3-05b.

## Done when

`cd server && go test ./internal/service/telegram/ -run 'MessageText|ExtractURLs|ParseCommand'` passes.

## Read first

- Lane overview: [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Telegram bot (inside the worker)".
- Decision 23 (no legacy data migration: only behaviour is ported).
