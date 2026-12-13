# L1-14: Lane done check Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lane done check

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-1-server-core.md](../../plans/lane-1-server-core.md) ("Global Constraints" apply to this ticket).

---

### L1-14: Lane done check

Depends on: L1-01, L1-02, L1-03a, L1-03b, L1-04, L1-05, L1-06, L1-07a, L1-07b, L1-08a, L1-08b, L1-08c, L1-09, L1-13, L1-15 · Blocks: C-02 · Size: 1 h · Features: all of the lane

**Files**
- Create: `server/internal/service/pipeline/lanedone_test.go`, `server/internal/service/pipeline/live_test.go`, and, added later by the team member who runs the live test, `server/internal/service/pipeline/testdata/{hi-10s.m4a,mr-10s.m4a,frame-devanagari.jpg}` (recorded and photographed for this test; no third-party content). `TestLaneDoneReelToSearch` needs none of them.

Roadmap: "A shared reel's audio and frames become a summarised, searchable item (Hindi/Marathi too); keyword/embedding/hybrid/rerank and filters work; quotas reserve atomically; spend cap and circuit breaker tested; export and account deletion work". After the rebalance (D45) export and account deletion are Lane 7's (L7-11, L7-10) and rerank is built in Phase C, so this check covers the rest.

- Fake Gateway (`httptest.Server`, one handler per path):
  - `POST /v4/ai/transcription-model` → `{"text": "आज हम पोहे बनाएंगे", "language": "hi", "durationInSeconds": 10}`.
  - `POST /v1/messages` → an Anthropic Messages body `{"id": "msg_1", "type": "message", "role": "assistant", "model": "claude-haiku-5-5", "content": [{"type": "text", "text": <understand JSON>}], "stop_reason": "end_turn", "usage": {"input_tokens": 1000, "output_tokens": 200}}`, where the understand JSON is `{"title": "Poha recipe", "summary": "A quick poha breakfast recipe.", "summary_original": "झटपट पोहे की रेसिपी।", "key_points": ["rinse the flakes"], "tags": ["poha", "breakfast", "recipe"], "language": "hi", "content_type": "recipe", "ocr_text": "३ कप चावल", "structured": {"kind": "other", "recipe": {"ingredients": [], "steps": []}, "places": [], "products": [], "tools": []}, "folder": {"name": ""}}`.
  - `POST /v1/embeddings` → `{"data": [{"embedding": v_i} …], "usage": {"total_tokens": 10}}`, one `v_i` per input, built with the same SHA-256 rule as `portstest.FakeAI.Embed` (1024 floats, unit length).
- Synthetic upload files, built in the test: audio = `\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom` followed by 1,000 zero bytes; frame = `jpeg.Encode` of a 1×1 `image.RGBA`.
- [ ] Step 1: `TestLaneDoneReelToSearch` (real `pkg/ai` client + `internal/service/ai` adapter against the fake Gateway above; real quota, items, search; Lane 2 simulated): `uploadItem` with the synthetic audio + frame via `humatest` → `FetchItem{Want:"prepare"}` inserted; test copies `upload-audio` to `audio.m4a`, sets `audio_seconds = 10`, status `queued` (Lane 2's job), runs `processWorker` → `ready`, `language = "hi"`, `summary_original` contains a Devanagari rune (`unicode.Is(unicode.Devanagari, r)`), `ocr_text` set, `media dir` removed; then `search` in each mode `keyword`, `embedding`, `hybrid` with the English word `poha` → the item is in the top 3 (it is the user's only item); same with filter `platform=instagram` → found, `platform=youtube` → empty
- [ ] Step 2: `TestLiveHindiMarathi` (skipped unless `SNIPPLE_LIVE_AI=1` and `AI_GATEWAY_API_KEY` are set and the three testdata files exist; the engineer writes it, the team member holding the key runs it): same flow against the real Gateway for `hi-10s.m4a` and `mr-10s.m4a`; asserts `language ∈ {hi, mr}` respectively, English `summary` non-empty, `summary_original` Devanagari, hybrid search with an English paraphrase finds each item; prints `ai_call` costs.
- [ ] Step 3: run the lane suite and gates:

```
cd server && go test -race ./pkg/ai/... ./pkg/hybridsearch/... ./pkg/textclean/... ./internal/service/items/... ./internal/service/pipeline/... ./internal/service/search/... ./internal/service/quota/... ./internal/service/ai/... -count=1
cd server && go test ./internal/... -run Isolation -count=1
cd server && go test ./internal/... -run Archived -count=1
cd server && go test ./internal/db/ -run TestQueriesFilterArchived -count=1
cd server && go test -race ./internal/service/quota/ ./pkg/ai/ -run 'Concurrent|Isolation|SpendCap|Breaker|KillSwitch' -count=1   # GATE_QUOTA_COMMAND (the one definition)
cd server && golangci-lint run ./pkg/ai/... ./pkg/hybridsearch/... ./pkg/textclean/...
cd server && go test ./cmd/snipple/ -run TestModesResolve
```

Live run, by the team member holding the Gateway key, after adding the testdata files (output pasted into the PR):

```
cd server && SNIPPLE_LIVE_AI=1 go test ./internal/service/pipeline/ -run Live -v -count=1   # with AI_GATEWAY_API_KEY from Infisical
```

**Done when:** every command in Step 3 prints `ok`, `golangci-lint` reports no depguard finding, and `TestModesResolve` is green with both blocks and all five Lane 1 domain modules (`ai`, `items`, `pipeline`, `search`, `quota`) filled. The live run (both Hindi and Marathi items found) is the key holder's step before C-01.

Verified at C-01 / Phase C instead: a real `fetch_item` (Lane 2) feeding the pipeline; a share from the Android app (C-03 path 1); Telegram "ready" reply using `telegram_item_ready` and `Related` (C-01); over-quota → Dodo upgrade → requeue (C-03 path 4); account deletion cancelling a real Dodo test subscription and the old token's behaviour (C-03 path 7); benchmark modes through `GET /v1/search` (C-06).
