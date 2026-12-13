# L3-04: Text parsing (port of `message_text`, `URL_RE`, command split) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Text parsing (port of `message_text`, `URL_RE`, command split)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints" apply to this ticket).

---

### L3-04: Text parsing (port of `message_text`, `URL_RE`, command split)

Depends on: A-GATE · Blocks: L3-05a, L3-05b · Parallel with: L3-01, L3-02, L3-03a, L3-03b · Size: 1.25 h · Features: F01

**Files:** Create `server/internal/service/telegram/text.go`, `server/internal/service/telegram/text_test.go`.

**Interfaces** (pure functions, no I/O):
- `messageText(m *models.Message) string`. Uses `Text`, or `Caption` when `Text` is empty. Appends the `URL` of every entity of type `text_link` from `Entities`, or from `CaptionEntities` when `Entities` is empty. Joins with a space and trims.
- `extractURLs(text string) []string`. Applies regexp `https?://\S+`, then `strings.TrimRight(u, ".,);]>'\"")`. Keeps first-seen order and drops repeats.
- `parseCommand(text string) (cmd, arg string, ok bool)`. `ok` is true when the text starts with `/`. `cmd` is the first field, lowercased, with any `@botname` removed. `arg` is the rest, trimmed, split with `strings.Fields` semantics, so `/find\nstripe` works.
- Constants:
  - `helpText` = `"Forward me a post or send a link and I will save it.\nPlain text adds a note to the last save.\n/find <query> searches your saves.\n/remind <days> reminds you about the last save."` The first three lines are copied verbatim from legacy `HELP`.

- [ ] **Step 1: Failing table tests,** ported from `tests/test_bot.py`:
  - `TestMessageTextAppendsHiddenLinks`: `{"see this", text_link https://a.com/p, bold}` → `"see this https://a.com/p"`. A caption `"pic"` with a caption `text_link` `https://b.com` → `"pic https://b.com"`. A sticker-only message → `""`.
  - `TestExtractURLsStripsTrailingPunctuation`: each of `see https://a.com/p.`, `(https://a.com/p)`, `https://a.com/p, nice`, `'https://a.com/p'` → `["https://a.com/p"]`.
  - `TestExtractURLsOrderedUnique`: `"https://a.com/1\nhttps://b.com/2 and https://a.com/1 again, https://c.com/3."` → `[a.com/1, b.com/2, c.com/3]` (full URLs).
  - `TestParseCommand`: `/find@snipple_bot stripe` → `("/find", "stripe")`. `/find\nstripe` → `("/find", "stripe")`. `/settings` → `("/settings", "")`. `hello` → `ok=false`.
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** PASS.

**Done when:** `cd server && go test ./internal/service/telegram/ -run 'MessageText|ExtractURLs|ParseCommand'` passes.
