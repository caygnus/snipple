# L3-05a: Message handler: linking, strangers, groups, `/find`, help Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Message handler: linking, strangers, groups, `/find`, help

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Global Constraints" apply to this ticket).

---

### L3-05a: Message handler: linking, strangers, groups, `/find`, help (split from L3-05)

Depends on: L3-01, L3-04 · Blocks: L3-05b, L3-06, L3-07a · Parallel with: L3-03a, L3-03b, L3-08 · Size: 1.5 h · Features: F01, linking

**Files**
- Create `server/internal/service/telegram/handler.go`, `server/internal/service/telegram/handler_test.go`.
- Modify `server/internal/app/services.go` (add `fx.Provide(NewHandler)`).

**Interfaces**
- `type Incoming struct { ChatID, FromID int64; Private bool; Text string }`. `Text` is already `messageText`.
- `NewHandler(cfg *config.Configuration, pool *pgxpool.Pool, reg *sources.Registry, saver ports.ItemSaver, searcher ports.Searcher, rc *river.Client[pgx.Tx], an *analytics.Client, logger *zap.Logger) *Handler`. `an` is stored in field `tr` behind the local interface `tracker{ Track(ctx context.Context, userID uuid.UUID, event string, props map[string]any); CaptureError(ctx context.Context, err error, tags map[string]string) }`, so tests can swap in `recTracker`. `NewHandler` also sets `now: time.Now`; L3-06's tests overwrite `h.now`.
- `recTracker` (`handler_test.go`): `struct{ mu sync.Mutex; Events []string; Props []map[string]any; Errors []map[string]string }`, implementing `tracker`. Later tickets in the package reuse it.
- Stub `func (h *Handler) remind(ctx context.Context, uid uuid.UUID, arg string) string { return helpText }` in `handler.go`, so `/remind` compiles now. L3-06 deletes it and writes the real one in `remind.go`.
- `(*Handler) Handle(ctx context.Context, in Incoming, progress func()) string`. An empty return means send nothing. `progress` is called once, before saving, only for a linked chat whose text has a URL and is not a command.

**Decision order** in `Handle` (steps 1-4 here; steps 5-7, links, plain-text notes and panic recovery, are L3-05b):
1. `!in.Private` → `""`. Group chats are ignored: no reply, no save, no link (README D12).
2. `/start <code>` → `RedeemLinkCode` in `WithSystem`.
   - A user returned → `"Linked to your Snipple account.\n\n" + helpText`, and log `telegram_linked` with `user_id`.
   - NULL → `"That code is wrong or expired. Get a new one in Snipple: You → Connect → Telegram on Android, Settings → Telegram on the web."`
3. `UserForChat(in.ChatID)` in `WithSystem`. When NULL → `linkText` = `"This chat isn't linked to a Snipple account yet.\nIn Snipple, tap Link Telegram (You → Connect → Telegram on Android, Settings → Telegram on the web), then tap the link or send me the code.\n" + cfg.WebAppURL()`. The two paths follow brand journey J12 (`docs/brand/journeys.md`: Android puts Telegram under You → Connect) and L4B-08's web Settings card. That covers every input, links included. Nothing is saved for strangers.
4. A command:
   - `/find` with no argument → `"Usage: /find <what you remember>"`.
   - `/find <q>` → `searcher.Search(ctx, uid, ports.SearchParams{Query: q, Mode: cfg.Search.DefaultMode, Limit: 3})`. The handler renders at most the first 3 results even if the searcher returns more (`results[:min(3, len(results))]`). Each renders as `"n. <title or url>\n<url>"`, joined with `\n`. No results → `"Nothing found"`. The fake's `Results` holds one `ports.SearchResult` whose `Items` are the cards; the handler renders `res.Items`.
   - `Search` returns an error → `"Search isn't working right now, try again"`, and log `telegram_find_failed` (warn) with `user_id` and `error`.
   - `/remind` → `h.remind(ctx, uid, arg)` (the stub until L3-06).
   - Anything else, including `/start` with no code → `helpText`.
   - A command never becomes a note.

Every call logs one `telegram_update` event with `user_id` (when linked), `kind` (`start|find|remind|links|note|help|unlinked|ignored`), `links` (count) and `duration_ms`.

- [ ] **Step 1: proposed tests** (written only when asked, each justified in the PR) (`testdb`; `portstest.FakeSaver{}` and `portstest.FakeSearcher{}` from A-07, with `len(saver.Calls)` / `len(searcher.Calls)` as call counts and `searcher.Calls[0]`'s recorded `ports.SearchParams`; `builtin.NewRegistry(sources.Config{})`; `analytics.Nop()` then `h.tr = &recTracker{}`; user A linked to chat 42). Ported cases keep the legacy names:
  - `TestStrangerGetsOnlyLinkText`: an unlinked chat sending `https://x.com/a/status/1` → reply starts `"This chat isn't linked"`; the saver has 0 calls; `progress` was not called.
  - `TestStartWithCodeLinks` and `TestStartBadCode`, with the exact replies above.
  - `TestGroupChatIgnored` (table): `Private:false` from linked user 42 with each of `/find x`, `https://a.com/1`, `a plain note`, `/start ABCD2345` (a live code), and `/remind 1` → every reply is `""`. The saver and searcher have 0 calls, no note is written, no reminder exists, `progress` was not called, and the code is still unredeemed.
  - `TestFindReturnsTop3WithLinks`: the fake returns 5 items titled `Stripe pricing i` → 6 lines. `lines[0]` starts `"1. Stripe pricing"`, `lines[1]` starts `"https://example.com/"`. The searcher got `Mode == "hybrid"` and `Limit == 3`.
  - `TestFindNoResults` → `"Nothing found"`. `TestFindUsage`: the reply contains `/find`.
  - `TestFindSearchError`: `FakeSearcher{Err: errors.New("boom")}` → exactly `"Search isn't working right now, try again"`, and one `telegram_find_failed` entry (zap `observer`).
  - `TestHelp`: `/start` → `helpText`. `TestUnknownCommandsAndBotname`: `/find@snipple_bot stripe` → starts `"1. "`; `/settings` → `helpText`; `/settings` leaves the note unchanged.
- [ ] **Step 2:** `go test ./internal/service/telegram/ -run 'Stranger|Start|Group|Find|Help|Unknown' -count=1` → FAIL.
- [ ] **Step 3:** Implement. **Step 4:** PASS.

**Done when:** the Step 2 command passes, and `go test ./cmd/snipple/ -run TestModesResolve` stays green.
