---
id: L3-05a
title: "Message handler: linking, strangers, groups, `/find`, help"
lane: lane-3-telegram-legacy
size_h: 1.5
waits_for: [L3-01, L3-04]
blocks: [L3-05b, L3-06, L3-07a]
features: [F01]
split_from: L3-05
---

# L3-05a: Message handler: linking, strangers, groups, `/find`, help

## Why

The bot now serves many users, so each message must first be tied to the right account. This part builds the handler that turns one message into one reply: it links a chat with `/start <code>`, turns strangers and group chats away, and answers `/find` and help.

## What it must do

- Group chats (`!in.Private`) get `""`: no reply, no save, no link, even for `/start <code>` with a live code.
- `/start <code>` redeems the code in `WithSystem`. Success: `"Linked to your Snipple account.\n\n" + helpText`, and log `telegram_linked` with `user_id`.
- A wrong or expired code: `"That code is wrong or expired. Get a new one in Snipple: You → Connect → Telegram on Android, Settings → Telegram on the web."`
- Any message from an unlinked chat, links included, gets `linkText` = `"This chat isn't linked to a Snipple account yet.\nIn Snipple, tap Link Telegram (You → Connect → Telegram on Android, Settings → Telegram on the web), then tap the link or send me the code.\n" + cfg.WebAppURL()`. The paths match brand journey J12 (`docs/brand/journeys.md`) and L4B-08's Settings card. Nothing is saved and `progress` is not called.
- `/find` with no argument: `"Usage: /find <what you remember>"`.
- `/find <q>` calls `searcher.Search` with `Mode: cfg.Search.DefaultMode` and `Limit: 3`, and renders at most the first 3 results even if the searcher returns more. Each result is `"n. <title or url>\n<url>"`, joined with `\n`. No results: `"Nothing found"`. A `Search` error: `"Search isn't working right now, try again"`, logged `telegram_find_failed` with `user_id` and the error.
- `/find@snipple_bot stripe` works like `/find stripe`.
- `/remind` is routed to `h.remind(ctx, uid, arg)`. This ticket adds a stub `remind` in `handler.go` that returns `helpText`, so the package compiles; L3-06 replaces it.
- Any other command, and `/start` with no code, gets `helpText`. A command never becomes a note.
- Every call logs one `telegram_update` with `user_id` (when linked), `kind`, `links` (count) and `duration_ms`. No message text, chat ids or codes in logs.

## Gives

- `type Incoming struct { ChatID, FromID int64; Private bool; Text string }`
- `NewHandler(cfg *config.Configuration, pool *pgxpool.Pool, reg *sources.Registry, saver ports.ItemSaver, searcher ports.Searcher, rc *river.Client[pgx.Tx], an *analytics.Client, logger *zap.Logger) *Handler`, provided in `internal/app/services.go` with `fx.Provide(NewHandler)`.
- `Handler` fields other tickets use: `tr tracker` (the local interface `tracker{ Track(ctx context.Context, userID uuid.UUID, event string, props map[string]any); CaptureError(ctx context.Context, err error, tags map[string]string) }`, holding `an`) and `now func() time.Time` (default `time.Now`). Tests overwrite both.
- The stub `(*Handler) remind(ctx context.Context, uid uuid.UUID, arg string) string` returning `helpText` (L3-06 replaces it).
- `recTracker` in `handler_test.go`, a `tracker` that records `Track` events with props and `CaptureError` tags (reused by L3-05b, L3-06, L3-07a).
- `(*Handler) Handle(ctx context.Context, in Incoming, progress func()) string`; an empty string means send nothing.
- `linkText` (reused by L3-05b and L3-07a tests).

## Uses

- `RedeemLinkCode`, `UserForChat` from L3-01.
- `parseCommand`, `helpText` from L3-04.
- `ports.Searcher`, `portstest.FakeSearcher{Calls []SearchCall; Results []ports.SearchResult; Err error}`, `portstest.FakeSaver{Calls []SaveCall; ErrFor map[string]error; PanicOn string}` from A-07 (Lane 1 implements the real searcher).
- `*sources.Registry` from `builtin.Module()`; tests build it with `builtin.NewRegistry(sources.Config{})` (A-08, `pkg/sources/builtin`).
- `config` (`telegram.*`, `search.default_mode`) from A-02; `analytics.Client` and `analytics.Nop()` from A-02; `db.WithSystem`, `testdb` from A-05.

## Out of scope

- Saving links, notes on the last save, and panic recovery (decision steps 5-7): L3-05b.
- `/remind <days>`: L3-06.
- Receiving updates and sending replies: L3-07a.

## Done when

`cd server && go test ./internal/service/telegram/ -run 'Stranger|Start|Group|Find|Help|Unknown' -count=1 && go test ./cmd/snipple/ -run TestModesResolve` passes.

## Read first

- Lane overview: [docs/plans/lane-3-telegram-legacy.md](../../plans/lane-3-telegram-legacy.md) ("Review Focus" item 1, group chats)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Telegram bot (inside the worker)", "Tenant isolation (applies to every component)", "Search", "Logging".
- Decision 30 (SECURITY DEFINER functions); planning decision D12 in docs/plans/README.md (private chats only).
