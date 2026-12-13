# L1-08b: Pipeline (process_item) worker Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Pipeline (process_item) worker

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-08b: Pipeline (process_item) worker

Split from L1-08 (part 2 of 3). Depends on: L1-08a, L1-02, L1-04, L1-05, L1-07a (`TestErasedUserJobsCancel` runs its `deepen_item` worker) · Blocks: L1-08c, L1-14 · Parallel with: L1-06, L1-07b · Size: 2.5 h · Features: F05, F06, F07, F08, F15

**Files**
- Create: `server/internal/service/pipeline/process.go`, `server/internal/service/pipeline/process_test.go`, `server/internal/service/pipeline/isolation_test.go`
- Modify: `server/internal/repository/postgres/pipeline/queries.sql`, `server/internal/app/services.go`

**Interfaces**
- Consumes: `ports.AI`, `*quota.Service` (`ReserveTx`), `*river.Client[pgx.Tx]`, `*media.Store`, `*sources.Registry`, `cfg.AI.Models`, `*analytics.Client` (A-02); from L1-08a `UnderstandInput`, `buildUnderstandPrompt`, `understandSchema`, `capUnderstand`, `EmbedFields`, `EmbedText`.
- Produces: worker `processWorker` (`river.WorkerDefaults[jobs.ProcessItem]`, `Timeout()` 5 min) from `newProcessWorker(pool *pgxpool.Pool, ai ports.AI, q *quota.Service, rc *river.Client[pgx.Tx], store *media.Store, reg *sources.Registry, cfg *config.Configuration, an *analytics.Client, logger *zap.Logger) *processWorker`, registered via `app.WorkerReg`.
- Steps (each `[tx]` is its own short `WithUser` transaction; AI calls happen between them):
  1. `[tx]` load item (`record_status = 'active'`); not found → `river.JobCancel` (archived item or erased user). `wasBlocked := status == 'blocked'`. Unless blocked, set `processing`.
  2. Inputs: frames `frame-*` in the directory from `store.Path("items/<id>")` (depth full only, ≤3, sorted), audio `store.Path("items/<id>/audio.m4a")` if it exists (depth full only), caption, source summary, page text, existing transcript. Nothing at all → depth text: finalise `ready` without AI; depth full: finalise `failed`, error `no_content`.
  3. `[tx]` if `saves_charged_at` is null and not (`source = 'import'` and job depth `text`) (D31: text-only import processing is free; the first deepen of an import item, depth full, charges the save here): `ReserveTx(saves, 1)`; false → finalise `over_quota` (also for blocked items, so Lane 7's requeue finds them); true → set `saves_charged_at = now()`.
  4. Audio present and `transcript is null`: `[tx]` if `audio_charged_at` is null, `ReserveTx(audio_seconds, coalesce(audio_seconds, 600))` (null `audio_seconds` → also log `audio_seconds_missing` (warn) with `item_id`; false → finalise `over_quota`), set `audio_charged_at`. Then `Transcribe`; `[tx]` save `transcript` (`""` for no speech), `language`, `audio_seconds` if null.
     A `transcript` that came with the `SavedPost` (L1-05) or from a caption track (Lane 2, L2-13c) is not null, so this step never runs for it: no `Transcribe` call and no `audio_seconds` reservation. `language` is saved here only when the item's `language` is null (a source language is kept).
  5. Understand unless `understood_depth = 'full'` or (`understood_depth = 'text'` and job depth text): `system, user := buildUnderstandPrompt(UnderstandInput{…from the item, Images: frames})`, one `Complete{Model: MODEL_UNDERSTAND, Purpose:"understand", System: system, Prompt: user, Images: frames, MaxTokens: 8000, JSONSchema: understandSchema, UserID}`. `Refused` → finalise `needs_retry`, error `refusal`. `[tx]` save `capUnderstand(out)` (below) and `understood_depth = effectiveDepth` (the Finalise `depth` rule: `text` when the job was full but there was no audio, no frames and no transcript and the adapter reports `HasMedia`; else the job depth), so a later deepen with audio understands again.
  6. `Embed([EmbedText(EmbedFields{…from the saved item})], "document")`; `[tx]` upsert `item_embeddings` with `user_id` = the item's `user_id` (composite FK `(item_id, user_id)`) and `model = MODEL_EMBED` and finalise `ready` (or `blocked` if `wasBlocked`).
- Finalise (one tx): status; `error` (cleared on ready); `depth = effectiveDepth` (job depth, except `text` when the job was full but no audio, no frames, no transcript and the adapter reports `HasMedia`, so opening can deepen later; computed once after step 2 and shared with step 5); `processed_at = coalesce(processed_at, now())`; `updated_at`; if `source = 'telegram'` and status ∈ `ready`, `blocked`, `failed`, `over_quota`, `needs_retry` → `InsertTx(jobs.TelegramItemReady)`. After commit: `store.Delete("items/<id>/")`. Log `item_processed` with `item_id`, `status`, `depth`, `duration_ms` and `w.an.Track(ctx, userID, "item_processed", map[string]any{"status": status, "depth": depth, "duration_ms": ms})`.
- Errors: `*ports.AIUnavailableError` → `[tx]` status back to `queued` (Phase A lifecycle row "`processing` → `queued`": AI unavailable, the job snoozes; blocked stays blocked), `return river.JobSnooze(time.Until(e.RetryAt))`, media kept. `ErrAIDisabled` → same row and status, snooze 30 min (D17). `ErrAIPermanent` → finalise `failed` with the wrapped reason. Other errors → return them (River backoff); when `job.Attempt >= job.MaxAttempts` (6, Phase A) finalise `failed`, error `ai_unavailable`, before returning.
- Saving understand output: the caps and write rules of L1-08a ("Saving understand output"), in the step 5 `[tx]`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`testdb`, `media.New(t.TempDir())`, `portstest.FakeAI` with scripted responses, real `quota.Service`, `rivertest`; call `processWorker.Work` directly):
  - `TestProcessFullReel`: queued instagram item, `audio.m4a` + 3 frames written through `media.Store`, `source = telegram`; FakeAI transcript "नमस्ते …" language `hi`, understand JSON with `summary_original` in Devanagari, `ocr_text` "३ कप चावल", `structured.kind = recipe` → row `ready`, `depth = full`, all fields saved, `understood_depth = full`, embedding row with model `voyage/voyage-4`, `usage.saves = 1`, `usage.audio_seconds = items.audio_seconds`, `TelegramItemReady` inserted, `items/<id>/` removed; FakeAI got 3 images and a prompt containing `<post>`.
  - `TestRetryDoesNotRepay`: Embed fails transiently on attempt 1 → error returned, media kept; attempt 2 succeeds → `Transcribe` called once, `Complete` once, `usage.saves = 1`, `audio_seconds` charged once.
  - `TestRefusalNeedsRetry`: `Refused` → `needs_retry`, error `refusal`, media removed, `saves` charged once, `TelegramItemReady` inserted for a telegram item; re-save via L1-05 requeues it.
  - `TestOverQuota`: free saves limit 0 → `over_quota`, no AI calls, `TelegramItemReady` for a telegram item; audio over quota after saves ok → `over_quota`, `saves_charged_at` set.
  - `TestSourceTitleKept` (P10): item with `title = "Grandma's poha"` from the `SavedPost` → model title ignored; item without a title → model title saved.
  - `TestSourceLanguageKept`: item with `language = 'mr'`, understand JSON `language: "hi"` → stays `mr`; an item with null `language` → `hi`.
  - `TestSourceTranscriptSkipsTranscription`: queued item with `transcript = 'शब्द'` (from the `SavedPost`), `audio.m4a` + 1 frame, job depth full → `ready`, `Transcribe` called 0 times, `usage.audio_seconds = 0`, `audio_charged_at` null, `usage.saves = 1`, transcript unchanged, and the understand prompt contains `शब्द`.
  - `TestBlockedStaysBlocked`: blocked item with caption, job depth text → status stays `blocked`, summary saved, error kept, embedding written.
  - `TestSpendCapSnoozes`: `AIUnavailableError{RetryAt: t}` → `JobSnooze`, status back to `queued`, media kept.
  - `TestFinalAttemptFails`: transient error with `Attempt == MaxAttempts` → `failed`, `ai_unavailable`, media removed.
  - `TestDeletedItemCancels`: no row → `JobCancel`.
  - `TestErasedUserJobsCancel` (moved here from L1-11 in the rebalance): insert a `process_item` and a `deepen_item`, delete the user's `auth.users` row through the owner pool (the cascade account deletion relies on) → both workers return `JobCancel`.
  - `TestArchivedItemCancels`: archived item → `JobCancel`, no AI call, no quota charged.
  - `TestItemProcessedTracked`: `analytics.New` against a fake PostHog server gets one `item_processed` event with props exactly `{status, depth, duration_ms}`.
  - `TestImportTextFreeDeepenCharges` (D31): `source = import` item with a caption, job depth text → `ready`, AI called, `usage.saves` unchanged and `saves_charged_at` null; then a depth-full job with `audio.m4a` → `usage.saves` +1, `audio_seconds` charged, `saves_charged_at` set; a second full job charges nothing more.
  - `TestTextDepthNoContent`: import-style item, no caption → `ready`, no AI call, no quota charged.
  - `TestDeepenRerunsUnderstand`: `understood_depth = text`, job full with audio → `Complete` called again, `understood_depth = full`.
  - `TestFullWithoutMediaThenDeepen`: instagram item with a caption, job depth full, no files → `ready`, `depth = text`, `understood_depth = text`; then `audio.m4a` written and a second full job → `Complete` called twice in total, transcript saved, `understood_depth = full`, `depth = full`.
  - `TestAudioSecondsMissingLogged`: `audio.m4a` present, `audio_seconds` null → `usage.audio_seconds` reserved 600 before transcription, one `audio_seconds_missing` warn entry (zap `observer`) with `item_id`.
  - `TestIsolationPipeline`: job `{UserID: A, ItemID: B's}` → `JobCancel`, B's row and usage unchanged.
- [ ] Step 2: `go test ./internal/service/pipeline/` → FAIL.
- [ ] Step 3: implement.
- [ ] Step 4: PASS.

**Done when:** `cd server && go test ./internal/service/pipeline/ -count=1` → `ok`.
