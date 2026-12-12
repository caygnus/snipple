# savebench

You forward a Reel, a LinkedIn post or a YouTube link to a Telegram bot, and weeks later you find it again by typing whatever you half-remember: `/find that reel about usage-based billing with Stripe`.

The bot is half of the project. The other half is a benchmark that asks a question I haven't seen any save-it-later app publish numbers for: when you only vaguely remember a post, which way of searching actually finds it? It compares keyword search, embedding search, a hybrid of the two, and the hybrid re-ranked by Claude, and it also measures how often Instagram, LinkedIn, X and YouTube let you get at a post's content at all.

**Status (December 2026):** the bot works and the benchmark runs end to end. Real results need about 200 saved posts and 50 queries written from memory, which I'm collecting now. Until then there are no numbers here, on purpose.

## How it works

A forwarded link goes through yt-dlp, and videos get transcribed locally with faster-whisper (capped at 20 minutes); articles and text posts fall back to page text via trafilatura. Claude (`claude-opus-5-5`) writes a title, summary and tags, and everything lands in one SQLite file with FTS5 for keywords and local `bge-small` embeddings for meaning. Nothing runs in the cloud except the Claude calls.

## Run it

You'll need [uv](https://docs.astral.sh/uv/), ffmpeg, and ideally [deno](https://deno.com) (YouTube refuses some downloads without a JavaScript runtime).

1. Create a bot with [@BotFather](https://t.me/BotFather) and copy its token.
2. `cp .env.example .env`, then fill in `TELEGRAM_BOT_TOKEN` and your numeric `TELEGRAM_ALLOWED_USER_ID`. The bot ignores everyone else.
3. Sign in to the Claude API with `ant auth login`, or set `ANTHROPIC_API_KEY` in `.env`.
4. `uv run python -m savebench.bot`

Forward a link and it replies with a summary. `/find <anything you remember>` returns the top three. Plain text attaches a note to your last save, which helps when a post couldn't be fetched.

## Run the benchmark

`uv run python bench/export.py` copies your saves into `bench/posts.csv`; then you write queries into `bench/queries.jsonl` following [bench/PROTOCOL.md](bench/PROTOCOL.md) (from memory, at least two days after saving, public posts only) and run `uv run python bench/run.py`. The repo ships links and queries, never anyone's content, so you can re-run it yourself. Expect some drift: posts get deleted and summaries aren't deterministic.

## Limits

It's single-user, and it works through a message's links one at a time, so a message with ten videos takes a while. Instagram often hides content behind a login wall, and those failures show up in the results rather than getting quietly dropped.

Tests: `uv run pytest` (network tests are opt-in with `-m network`).

## License

[AGPL-3.0](LICENSE). Use it, change it and share it freely; if you run a modified version as a service, you have to publish your changes under the same license. If that doesn't work for your company, open an issue and we can talk about a commercial license.
