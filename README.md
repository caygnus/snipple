<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/logo/lockup-white.svg">
    <img src="docs/brand/logo/lockup-light.svg" alt="Snipple" width="300">
  </picture>
</p>

<h3 align="center">Saving is easy. Finding is Snipple.</h3>

<p align="center">
  Save reels, TikToks, YouTube videos and posts in one tap.<br>
  Find them later by typing whatever you remember, even something they said.
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: AGPL-3.0" src="https://img.shields.io/badge/license-AGPL--3.0-1C1B18"></a>
  <img alt="Status: v1 in development" src="https://img.shields.io/badge/status-v1%20in%20development-FFE14D?labelColor=1C1B18">
  <img alt="Android first" src="https://img.shields.io/badge/Android-first-1C1B18">
</p>

<p align="center">
  <a href="#what-snipple-does">What it does</a> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#status">Status</a> ·
  <a href="#try-the-prototype">Try the prototype</a> ·
  <a href="docs/brand/README.md">Brand</a> ·
  <a href="AGENTS.md">Contribute</a>
</p>

<p align="center">
  <img src="docs/brand/store/feature-graphic.png" alt="Find that reel. Even if you only half remember it. A search for 'that pasta place near the station' finds a reel by the line someone said in it." width="820">
</p>

## Your Saved tab has no search

You save a recipe, a café, a workout, a money tip you meant to try. Then it sinks into a Saved tab with 400 others, and the only way back is scrolling. You don't remember the creator or the caption. You remember a scrap: the dish, the street, one thing someone said.

Snipple finds it from that scrap. It listens to the video when you save it, so you can search what was said, not just the caption, across every app you save from.

## What Snipple does

<p align="center">
  <img src="docs/brand/store/screenshot-1.png" alt="Find: a vague search returns quote cards with the matched words marked" width="250">
  &nbsp;
  <img src="docs/brand/store/screenshot-2.png" alt="Save: Snipple pinned in Android's share sheet, and the Saved toast" width="250">
  &nbsp;
  <img src="docs/brand/store/screenshot-3.png" alt="It listens: the item shows the matched line between what came before and after" width="250">
</p>

- **Find it by what you remember.** "That pasta place near the station" finds the reel where someone said it. Each result shows the line that matched, marked, and when it was said.
- **Save in one tap.** Share any reel, TikTok, YouTube video or post to Snipple from your phone's share menu, the browser extension or Telegram. Snipple files it into a folder for you.
- **Bring in your old saves.** Instagram, TikTok, YouTube and LinkedIn let you export your data. Hand Snipple that file and years of saves become searchable. We never ask for your passwords.
- **Ask your saves.** "Which cafés in Goa did I save?" gets an answer with links back to the posts.
- **It comes back when it matters.** A short weekly roundup of things you saved and forgot, and a reminder on anything you pick.
- **Still there if the post is gone.** If a post is deleted, the summary and what was said stay with you.
- **Search from Claude or ChatGPT.** An MCP server lets your assistant look through your saves.
- **Yours, and open.** Nothing is public unless you share a folder. Use the hosted app, or run it all yourself with Docker Compose.

## How it works

```text
 Share sheet · extension · Telegram · data export
                        │  link + shared text only
                        ▼
              Go server ──► fetcher (yt-dlp, ffmpeg)
                 │              │
                 │              ▼
                 │     transcript · captions · on-screen text
                 │              │
                 ▼              ▼
       Postgres + pgvector ◄── summary, tags, embeddings
                 │
                 ▼
 Find · Ask · digest · reminders · MCP     on Android, web, Telegram, Claude
```

Clients send only the link and the text you shared; the server fetches the post, transcribes it and stores a summary, tags and embeddings next to the link. It keeps a link to each post, not a copy of the video. The full design is in [docs/architecture.md](docs/architecture.md), and the build plan in [docs/roadmap.md](docs/roadmap.md).

| Part | Built with |
|---|---|
| Server | Go, Postgres with pgvector (Supabase) |
| Android app | Kotlin, Jetpack Compose |
| Web app | SvelteKit |
| Browser extension | WXT, Svelte |
| Also | Telegram bot, MCP server |

## Status

**v1 is fully specified and being built.** Every feature above is planned for v1, which ships as one release. The decisions are in [docs/architecture.md](docs/architecture.md), and [docs/plans/](docs/plans/README.md) maps every feature to a build lane and ticket.

**Working today:** a Python prototype. It's a Telegram bot that saves links, transcribes them and finds them by vague memory, plus a public benchmark of how well each way of searching finds a half-remembered post. It's the spec for v1.

## Try the prototype

You'll need [uv](https://docs.astral.sh/uv/), ffmpeg, and ideally [deno](https://deno.com) (YouTube refuses some downloads without a JavaScript runtime).

1. Create a bot with [@BotFather](https://t.me/BotFather) and copy its token.
2. `cp .env.example .env`, then fill in `TELEGRAM_BOT_TOKEN` and your numeric `TELEGRAM_ALLOWED_USER_ID`. The bot ignores everyone else.
3. Sign in to the Claude API with `ant auth login`, or set `ANTHROPIC_API_KEY` in `.env`.
4. `uv run python -m savebench.bot`

Forward a link and it replies with a summary. `/find <anything you remember>` returns the top three. Plain text attaches a note to your last save, which helps when a post couldn't be fetched.

The prototype sends videos through yt-dlp and transcribes them locally with faster-whisper (capped at 20 minutes); articles and text posts fall back to page text via trafilatura. Claude writes a title, summary and tags, and everything lands in one SQLite file with FTS5 for keywords and local `bge-small` embeddings for meaning. It's single-user and works through a message's links one at a time, and Instagram often hides content behind a login wall.

Tests: `uv run pytest` (network tests are opt-in with `-m network`).

### The benchmark

When you only vaguely remember a post, which way of searching finds it? The benchmark (still called savebench) compares keyword search, embedding search, a hybrid, and the hybrid re-ranked by Claude. It also measures how often Instagram, LinkedIn, X and YouTube let you reach a post's content at all.

`uv run python bench/export.py` copies your saves into `bench/posts.csv`. Then write queries into `bench/queries.jsonl` following [bench/PROTOCOL.md](bench/PROTOCOL.md): from memory, at least two days after saving, public posts only. Run `uv run python bench/run.py`. The repo ships links and queries, never anyone's content. Real results need about 200 saved posts and 50 queries, which are still being collected, so there are no numbers here yet, on purpose.

## Contributing

Start with [AGENTS.md](AGENTS.md): where the truth lives, how to pick up a ticket, and the rules (no social logins, secrets stay out of git, draft PRs). Any UI follows the [brand book](docs/brand/README.md).

## License

[AGPL-3.0](LICENSE). Use it, change it and share it freely; if you run a modified version as a service, you have to publish your changes under the same license. If that doesn't work for your company, open an issue and we can talk about a commercial license.

<p align="center"><sub>Snipple is made by <a href="https://caygnus.com">Caygnus</a>.</sub></p>
