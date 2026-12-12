> **History:** this describes the Python prototype (Telegram bot + benchmark). The v1 spec is `docs/architecture.md`.

# savebench: design

## Intent

A Telegram bot you forward social posts to, which you can later search by a
vague memory. Built to earn credibility, not money: the deliverable that matters
is a public, re-runnable benchmark of how well "search by vague memory" works,
plus an honest write-up of what broke.

## Goals

- Forward a link to the bot; within about a minute it replies with a title,
  a two-line summary and tags.
- `/find <vague memory>` returns the top 3 saves with their links.
- One command runs the benchmark and prints a results table.
- Anyone can re-run the benchmark from the public post links and queries in the repo.

## Non-goals

Mobile app, web UI, multiple users, hosting, naming and branding,
screenshot/OCR input.

## Anti-goals

- Inflated scores: queries written while looking at the posts.
- Republishing other people's content: the repo ships links and queries only,
  never extracted transcripts or text.
- Tuning search on the same queries it is scored on.

## Approaches considered

| Option | Trade-off | Picked |
|---|---|---|
| Telegram bot | Free bot API, share sheet already sends to it, no app to build | Yes |
| WhatsApp bot | Where Indian users already are, but the Business API needs approval and costs money | No |
| Mobile app with share sheet | Best UX, weeks of work, adds nothing to the benchmark | No |
| Python | Best tooling for yt-dlp, Whisper, embeddings | Yes |
| Go | Your stack, but the ML pieces would be subprocess calls anyway | No |
| SQLite (FTS5 + vectors in a table) | Zero setup, one file, anyone can re-run | Yes |
| Postgres + pgvector | Production-shaped, but setup burden for anyone re-running | No |

## How it works

**Ingest** (per forwarded link):
1. Detect platform from the URL (Instagram, LinkedIn, X, YouTube, other).
2. Video posts: yt-dlp fetches metadata (caption, author) and audio, anonymously.
   faster-whisper transcribes locally.
3. Articles and text posts: trafilatura extracts page text.
4. Claude (`claude-opus-5-5`, low effort, structured output) writes title,
   two-line summary, key points and tags from whatever text was found.
5. Store row + FTS5 entry + local embedding (fastembed, `BAAI/bge-small-en-v1.5`).
6. If no usable text came back, say so in the reply, keep the link, and record
   the failure with its reason (used for the extraction table).
7. Replying with plain text to the bot attaches it as a note on your last save.

**Search** (four retrievers, same interface: query -> ranked post ids):
- `keyword`: FTS5 BM25.
- `embed`: cosine similarity over stored embeddings (brute force).
- `hybrid`: reciprocal rank fusion of keyword + embed.
- `rerank`: hybrid top 10, re-ordered by Claude.
`/find` uses `hybrid` by default; switch once the benchmark says which wins.

**Benchmark**:
- `bench/posts.csv`: id, url, platform (public posts only).
- `bench/queries.jsonl`: query, expected post id. Written from memory at least
  two days after saving; protocol in the README.
- `bench/run.py`: ingests any missing posts, runs each retriever on each query,
  prints hit@1, hit@3, MRR, median latency and cost per query, plus the
  extraction success rate per platform. Writes `bench/results.md`.
- Extracted text is cached in a gitignored `data/` folder.

**Write-up**: README with setup, the results table, and a "what broke" section;
a draft blog post from the same numbers.

## Decided by you

- Telegram bot, the four retrievers, the extraction measurement.
- Public, re-runnable test set: links and queries published, transcripts not.

## Left to the builder (my calls)

- Python 3.12 via uv; Anthropic Python SDK; Telegram via plain HTTP long polling
  (no bot framework).
- `claude-opus-5-5` with server-side refusal fallbacks. About $0.02 per save;
  switch to a cheaper model by changing one constant.
- faster-whisper `small` model, CPU int8, so it runs the same on Linux and Mac.
- Single-user: the bot only answers your Telegram user id.

## Credentials (yours to create)

- Telegram bot token from @BotFather.
- Claude: `ant auth login`, or set `ANTHROPIC_API_KEY`.
