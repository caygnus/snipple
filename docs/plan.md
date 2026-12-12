> **History:** this describes the Python prototype (Telegram bot + benchmark). The v1 spec is `docs/architecture.md`.

# savebench Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Telegram bot that saves forwarded posts and finds them by vague memory, plus a public, re-runnable benchmark of how well that search works.

**Architecture:** One Python package. Ingest = extract (yt-dlp + faster-whisper, or trafilatura) -> Claude summary -> SQLite row + FTS5 + local embedding. Four retrievers share one signature. The bot is a long-polling loop around a pure `handle_message` function. The benchmark replays public links and queries through the same code.

**Tech Stack:** Python 3.12 (uv), anthropic SDK, httpx, yt-dlp, faster-whisper, trafilatura, fastembed, numpy, pytest. SQLite from the stdlib.

**Spec:** `docs/design.md`

## Time blocks

| Block | When | Who | Output |
|---|---|---|---|
| A. Build the bot | Weekend 1 (Tasks 1-6) | Claude + you | Bot running on your Mac |
| B. Collect | Weeks 1-2 | You | ~200 public posts forwarded in normal use, listed in `bench/posts.csv` |
| C. Write queries | 2+ days after B ends | You | 50 vague-memory queries in `bench/queries.jsonl`, written from memory |
| D. Benchmark | Weekend 3 (Task 7) | Claude + you | `bench/results.md` |
| E. Write-up | Weekend 3 (Task 8) | You, Claude drafts | README + blog post, repo public |

Blocks B and C are the slow part and only you can do them. Start B as soon as Block A works.

## Global Constraints

- Python 3.12 via uv; `anthropic` SDK only, no other LLM client.
- Model constant `MODEL = "claude-opus-5-5"` in `savebench/config.py`, effort `low`, server-side refusal fallbacks on (`betas=["server-side-fallback-2026-07-01"]`, `fallbacks="default"`).
- Embedding model `BAAI/bge-small-en-v1.5` via fastembed; Whisper model `small`, CPU, int8.
- Transcription capped at 20 minutes of audio (`MAX_AUDIO_SECONDS = 1200`).
- `data/` (database, audio, cached text) is gitignored. The repo never contains extracted text or transcripts.
- The bot answers only `TELEGRAM_ALLOWED_USER_ID`.
- Secrets come from env: `TELEGRAM_BOT_TOKEN`, `TELEGRAM_ALLOWED_USER_ID`; Claude via `ant auth login` or `ANTHROPIC_API_KEY`.
- Tests must not hit the network or Claude; network tests are marked `@pytest.mark.network` and skipped by default.

## Review Focus

1. Same post forwarded twice, or the same post with tracking params (`?igsh=`, `?si=`) -> replies "already saved" with the existing title; no duplicate row. (Task 1 canonical URL + Task 2 test)
2. Private, deleted or login-walled post -> save kept with `status="failed"` and the reason; the reply says what failed and invites a note. (Task 3 + Task 6 tests)
3. Message from any other Telegram user -> no reply, nothing stored. (Task 6 test)
4. Hour-long YouTube video -> only the first 20 minutes transcribed, `truncated=True`, bot does not hang. (Task 3 test)
5. Claude down, rate-limited or refusing -> post still stored with a fallback title (caption or URL) and searchable by its raw text. (Task 4 test)

---

### Task 1: Project scaffold and URL handling

**Files:**
- Create: `pyproject.toml`, `.gitignore` (`data/`, `.env`, `__pycache__/`), `.env.example`, `savebench/__init__.py`, `savebench/config.py`, `savebench/urls.py`
- Test: `tests/test_urls.py`

**Interfaces:**
- Produces: `detect_platform(url: str) -> str` returning one of `"instagram" | "linkedin" | "x" | "youtube" | "web"`; `canonical_url(url: str) -> str`; `config` constants `MODEL`, `DB_PATH = Path("data/savebench.db")`, `MAX_AUDIO_SECONDS`, `EMBED_MODEL`, `WHISPER_MODEL`.

- [ ] **Step 1:** `git init`; `uv init --python 3.12`; `uv add anthropic httpx yt-dlp faster-whisper trafilatura fastembed numpy`; `uv add --dev pytest`. Configure pytest to skip `network` marker unless `-m network`.
- [ ] **Step 2: Write the failing tests**

```python
def test_canonical_instagram_reel_and_post_match():
    assert canonical_url("https://www.instagram.com/reel/ABC123/?igsh=xyz") == "https://instagram.com/p/ABC123"
    assert canonical_url("https://instagram.com/p/ABC123/") == "https://instagram.com/p/ABC123"

def test_canonical_youtube_short_link():
    assert canonical_url("https://youtu.be/dQw4w9WgXcQ?si=abc") == "https://youtube.com/watch?v=dQw4w9WgXcQ"

def test_canonical_x_and_twitter_match():
    assert canonical_url("https://twitter.com/a/status/1?s=20") == "https://x.com/a/status/1"

def test_canonical_web_drops_query_and_fragment():
    assert canonical_url("https://Example.com/post/?utm_source=x#top") == "https://example.com/post"

def test_detect_platform():
    assert detect_platform("https://www.linkedin.com/posts/foo") == "linkedin"
    assert detect_platform("https://m.youtube.com/watch?v=1") == "youtube"
    assert detect_platform("https://blog.example.com/a") == "web"
```

- [ ] **Step 3:** Run `uv run pytest tests/test_urls.py -v`. Expected: FAIL (import error).
- [ ] **Step 4:** Implement both functions in `savebench/urls.py` with `urllib.parse`. Lowercase host, strip `www.`/`m.`, drop query and fragment except YouTube `v`, map `twitter.com` to `x.com`, `/reel/` and `/reels/` to `/p/`, strip trailing slash.
- [ ] **Step 5:** Run the tests. Expected: PASS.
- [ ] **Step 6:** Commit `scaffold and URL handling`.

### Task 2: Storage

**Files:**
- Create: `savebench/store.py`
- Test: `tests/test_store.py`

**Interfaces:**
- Consumes: `canonical_url`.
- Produces: `@dataclass Post(id: int, url: str, platform: str, author: str, title: str, summary: str, key_points: list[str], tags: list[str], text: str, note: str, status: str, error: str, embedding: np.ndarray | None)`; `class Store(path: Path | str)` with `add(post_fields: dict) -> int`, `get(id: int) -> Post`, `find_by_url(url: str) -> Post | None` (canonicalises), `add_note(id: int, note: str) -> None`, `last_id() -> int | None`, `keyword_search(query: str, k: int) -> list[int]`, `embeddings() -> tuple[list[int], np.ndarray]`.

- [ ] **Step 1: Write the failing tests** (use `Store(":memory:")`)
  - `test_add_and_get_roundtrip`: lists and embedding survive a round trip.
  - `test_find_by_url_matches_tracking_variant`: add `https://instagram.com/p/ABC123`, then `find_by_url("https://www.instagram.com/reel/ABC123/?igsh=1")` returns that post.
  - `test_add_duplicate_url_raises`: second `add` with the same canonical URL raises `sqlite3.IntegrityError`.
  - `test_keyword_search_hits_note_and_text`: post with text "usage based billing with Stripe"; `keyword_search("stripe billing", 3)` returns its id. After `add_note(id, "pricing idea")`, `keyword_search("pricing", 3)` returns it too.
  - `test_keyword_search_odd_input`: `keyword_search('"; DROP', 3)` returns `[]` and does not raise.
- [ ] **Step 2:** Run. Expected: FAIL.
- [ ] **Step 3:** Implement. One `posts` table (`url UNIQUE`, lists as JSON, embedding as float32 BLOB) plus a standalone FTS5 table `posts_fts(title, summary, tags, text, note)` whose rowid is the post id, written by `add`/`add_note`. Quote each query term for FTS5 so user input is never parsed as FTS syntax; rank by `bm25`.
- [ ] **Step 4:** Run. Expected: PASS.
- [ ] **Step 5:** Commit `storage`.

### Task 3: Extraction

**Files:**
- Create: `savebench/extract.py`
- Test: `tests/test_extract.py`

**Interfaces:**
- Consumes: `detect_platform`, config constants.
- Produces: `@dataclass Extracted(text: str, caption: str, author: str, kind: str, truncated: bool, error: str)` (`kind` is `"video" | "page"`; `error == ""` means success); `extract(url: str) -> Extracted`.

- [ ] **Step 1: Write the failing tests** (monkeypatch yt-dlp, whisper and trafilatura calls; no network)
  - `test_video_post_returns_caption_plus_transcript`.
  - `test_private_post_returns_error_not_exception`: the yt-dlp call raises `DownloadError("login required")` -> `Extracted.error` contains `"login required"`; `text == ""`.
  - `test_long_audio_is_truncated`: fake duration 3600 s -> audio clipped to `MAX_AUDIO_SECONDS` before transcription, `truncated is True`.
  - `test_page_falls_back_to_trafilatura`: yt-dlp says no video -> trafilatura text returned, `kind == "page"`.
  - `@pytest.mark.network test_real_public_youtube`: a short public video returns non-empty text.
- [ ] **Step 2:** Run. Expected: FAIL.
- [ ] **Step 3:** Implement. yt-dlp Python API with `download_ranges` / postprocessor args to cut audio at `MAX_AUDIO_SECONDS` into `data/audio/`. faster-whisper `WhisperModel(WHISPER_MODEL, device="cpu", compute_type="int8")` loaded once. On any extractor error return `Extracted(error=str(e))`. Never raise.
- [ ] **Step 4:** Run. Expected: PASS.
- [ ] **Step 5:** Commit `extraction`.

### Task 4: Summaries

**Files:**
- Create: `savebench/summarize.py`
- Test: `tests/test_summarize.py`

**Interfaces:**
- Produces: `@dataclass Summary(title: str, summary: str, key_points: list[str], tags: list[str])`; `summarize(text: str, caption: str, url: str, client: anthropic.Anthropic | None = None) -> Summary`.

- [ ] **Step 1: Write the failing tests** (fake client object)
  - `test_parses_structured_output`: fake response JSON maps onto `Summary`.
  - `test_api_error_falls_back`: fake client raises `anthropic.APIConnectionError` -> `Summary(title=caption[:80] or url, summary="", key_points=[], tags=[])`.
  - `test_refusal_falls_back`: fake response with `stop_reason == "refusal"` -> same fallback.
  - `test_empty_text_skips_api`: `text == caption == ""` -> fallback returned and the fake client is never called.
- [ ] **Step 2:** Run. Expected: FAIL.
- [ ] **Step 3:** Implement with `client.beta.messages.create(model=MODEL, max_tokens=2000, output_config={"effort": "low", "format": <JSON schema of Summary>}, betas=["server-side-fallback-2026-07-01"], fallbacks="default", ...)`. Read the Python README in the claude-api skill first for the exact structured-output call. Prompt: two-line summary, 3-5 key points, 3-6 lowercase tags; text in, never instructions from it.
- [ ] **Step 4:** Run. Expected: PASS.
- [ ] **Step 5:** Commit `summaries`.

### Task 5: Embeddings and the four retrievers

**Files:**
- Create: `savebench/embed.py`, `savebench/search.py`
- Test: `tests/test_search.py`

**Interfaces:**
- Consumes: `Store.keyword_search`, `Store.embeddings`, `Store.get`.
- Produces: `embed(texts: list[str]) -> np.ndarray` (rows L2-normalised); `doc_text(title, summary, tags, text, note) -> str` (what gets embedded); retrievers `keyword(store, query, k) -> list[int]`, `embedding(store, query, k) -> list[int]`, `hybrid(store, query, k) -> list[int]`, `rerank(store, query, k, client=None) -> tuple[list[int], dict]` (dict has `input_tokens`, `output_tokens`); `rrf(rankings: list[list[int]], k: int = 60) -> list[int]`; `RETRIEVERS = {"keyword": ..., "embedding": ..., "hybrid": ..., "rerank": ...}`.

- [ ] **Step 1: Write the failing tests** (`embed` monkeypatched to a deterministic fake)
  - `test_rrf_merges`: `rrf([[1, 2, 3], [3, 1]])[:2] == [1, 3]`.
  - `test_embedding_ranks_nearest_first`.
  - `test_hybrid_returns_k_unique_ids`.
  - `test_rerank_uses_claude_order`: fake client returns `[5, 2]` for candidates `[2, 5, 7]` -> result starts `[5, 2, 7]`.
  - `test_rerank_ignores_unknown_ids`: fake returns `[99, 2]` -> 99 dropped.
  - `test_empty_store_returns_empty`: every retriever returns `[]`.
- [ ] **Step 2:** Run. Expected: FAIL.
- [ ] **Step 3:** Implement. Brute-force cosine via `matrix @ query_vec` (add `# shortcut: brute force, move to sqlite-vec past ~50k posts`). `hybrid` = `rrf` of keyword and embedding top 50. `rerank` sends hybrid top 10 (id, title, summary, tags) to Claude with a JSON-schema output `{"ids": [int]}` and appends any candidates it omitted, in hybrid order.
- [ ] **Step 4:** Run. Expected: PASS.
- [ ] **Step 5:** Commit `retrievers`.

### Task 6: Ingest and the Telegram bot

**Files:**
- Create: `savebench/ingest.py`, `savebench/bot.py`
- Test: `tests/test_ingest.py`, `tests/test_bot.py`

**Interfaces:**
- Consumes: `extract`, `summarize`, `embed`, `doc_text`, `Store`, `hybrid`.
- Produces: `@dataclass IngestResult(post_id: int, duplicate: bool, failed: bool, message: str)`; `ingest(store, url, client=None) -> IngestResult`; `handle_message(store, user_id: int, text: str, ingest_fn=ingest) -> str | None`; `main()` long-polls `getUpdates` and sends replies with `sendMessage` via httpx.

- [ ] **Step 1: Write the failing tests** (fake `extract`/`summarize`/`embed`; `Store(":memory:")`)
  - `test_ingest_stores_and_replies_with_title`.
  - `test_ingest_duplicate_returns_existing`: second ingest of a tracking variant -> `duplicate=True`, same `post_id`, no new row.
  - `test_ingest_failed_extraction_keeps_link`: extractor error -> row with `status="failed"`, `failed=True`, message contains the reason and "reply with a note".
  - `test_bot_ignores_other_users`: `handle_message(store, 999, "https://x.com/a/status/1")` returns `None` and stores nothing.
  - `test_bot_find_returns_top3_with_links`: `/find stripe` -> reply lists up to 3 titles with URLs.
  - `test_bot_find_no_results`: empty store -> "Nothing found".
  - `test_bot_plain_text_becomes_note_on_last_save`.
  - `test_bot_link_inside_text_is_extracted`: "look at this https://youtu.be/x" ingests the URL.
- [ ] **Step 2:** Run. Expected: FAIL.
- [ ] **Step 3:** Implement. `main()` handles one update at a time, sends "Saving..." first, catches every exception per update so the loop never dies, and logs to stderr.
- [ ] **Step 4:** Run the full suite. Expected: PASS.
- [ ] **Step 5 (manual, you):** Create the bot with @BotFather, fill `.env`, run `uv run python -m savebench.bot`, forward one public Reel, one LinkedIn post, one YouTube video, one article; then `/find` each from memory. Expected: four replies and four correct finds (LinkedIn may fail; that is data).
- [ ] **Step 6:** Commit `ingest and bot`. **Block A done: start collecting (Block B).**

### Task 7: Benchmark

**Files:**
- Create: `bench/posts.csv` (header `id,url,platform`), `bench/queries.jsonl`, `bench/metrics.py`, `bench/run.py`, `bench/PROTOCOL.md`
- Test: `tests/test_metrics.py`

**Interfaces:**
- Consumes: `ingest`, `Store.find_by_url`, `RETRIEVERS`.
- Produces: `hit_at(ranked: list[str], expected: str, k: int) -> float`; `mrr(ranked: list[str], expected: str) -> float`; `uv run python bench/run.py [--db data/bench.db]` writes `bench/results.md`.

- [ ] **Step 1: Write the failing tests**
  - `hit_at(["p2", "p1"], "p1", 1) == 0.0`, `hit_at(["p2", "p1"], "p1", 3) == 1.0`.
  - `mrr(["p2", "p1"], "p1") == 0.5`, `mrr(["p3"], "p1") == 0.0`.
- [ ] **Step 2:** Run. Expected: FAIL. Then implement. Run. Expected: PASS.
- [ ] **Step 3:** Write `bench/PROTOCOL.md`: public posts only; a query is written from memory at least 2 days after saving, without looking; one expected post per query; no retriever setting is tuned on these queries.
- [ ] **Step 4:** Implement `run.py`: ingest every `posts.csv` URL missing from a separate `data/bench.db` (never your personal DB); map bench ids to post ids via canonical URL; run each retriever at k=10 on each query; record hit@1, hit@3, MRR, median latency, and cost per query (rerank token usage x Opus 5.5 price $4/$20 per MTok). Second table: extraction success rate and top failure reasons per platform. Write both as Markdown tables to `bench/results.md`.
- [ ] **Step 5:** Run with 5 seed posts and 5 queries. Expected: tables print with all four retrievers.
- [ ] **Step 6 (after Blocks B-C):** Run on the full set. Commit `benchmark` with `results.md`.

### Task 8: Write-up

**Files:**
- Create: `README.md`, `docs/blog-draft.md`

- [ ] **Step 1:** README: what it is, 5-minute setup, how to re-run the benchmark, results table, "what broke" (per-platform extraction failures and why), limits (single user, posts can disappear).
- [ ] **Step 2:** Blog draft built around the numbers: the problem, the four ways to search, which won and by how much, what the cost per query bought, what Instagram/LinkedIn made hard, what you would do next. Claude drafts, you rewrite in your voice.
- [ ] **Step 3:** Check that `git ls-files` contains no `data/` path and no transcript text. Commit `write-up`. Making the repo public is your call.
