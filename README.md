<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/logo/lockup-white.svg">
    <img src="docs/brand/logo/lockup-light.svg" alt="Snipple" width="280">
  </picture>
</p>

<h2 align="center">The search bar your Saved tab never had.</h2>

<p align="center">
  Save reels, TikToks, YouTube videos and posts in one tap.<br>
  Find them later by typing whatever you remember, even something they <i>said</i>.
</p>

<p align="center">
  <a href="#what-you-get"><b>What you get</b></a> ·
  <a href="#how-it-works"><b>How it works</b></a> ·
  <a href="#status"><b>Status</b></a> ·
  <a href="docs/roadmap.md"><b>Roadmap</b></a> ·
  <a href="docs/brand/README.md"><b>Brand</b></a> ·
  <a href="AGENTS.md"><b>Contribute</b></a>
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: AGPL-3.0" src="https://img.shields.io/badge/license-AGPL--3.0-1C1B18"></a>
  <img alt="Status: v1 in development" src="https://img.shields.io/badge/status-v1%20in%20development-FFE14D?labelColor=1C1B18">
  <img alt="Android first" src="https://img.shields.io/badge/Android-first-1C1B18">
</p>

<p align="center">
  <img src="docs/brand/store/feature-graphic.png" alt="Find that reel. Even if you only half remember it. A search for 'that pasta place near the station' finds the reel by the line someone said in it." width="860">
</p>

<br>

> I saved a recipe in March. It's December.

You save a café, a workout, a money tip you meant to try. It sinks into a Saved tab with 400 others, and the only way back is scrolling. You don't remember who posted it or what the caption said. You remember a scrap: the dish, the street, one thing someone said halfway through.

**Snipple finds it from the scrap.** It listens to every video you save, so you can search what was said, not just the caption, across every app you save from, in one place.

**Saving is easy. Finding is Snipple.**

## What you get

<table>
  <tr>
    <td width="33%" valign="top">
      <img src="docs/brand/store/screenshot-1.png" alt="A vague search returns quote cards with the matched words marked">
      <p><b>Find it by what you remember.</b><br>"That pasta place near the station" finds the reel where someone said it. Each result shows the line that matched, and when.</p>
    </td>
    <td width="33%" valign="top">
      <img src="docs/brand/store/screenshot-2.png" alt="Snipple pinned first in Android's share sheet, and the Saved to Snipple toast">
      <p><b>Save in one tap.</b><br>Share to Snipple from any app and keep scrolling. It files the save into a folder for you.</p>
    </td>
    <td width="33%" valign="top">
      <img src="docs/brand/store/screenshot-3.png" alt="An item showing the matched line between what came before and after, with timestamps">
      <p><b>It listened, so you don't have to.</b><br>Open a save to see the exact moment it matched, then jump back into the original app.</p>
    </td>
  </tr>
</table>

**Save**
- **From anywhere.** The Android share sheet, a browser extension, or a Telegram message.
- **Bring in years of old saves.** Instagram, TikTok, YouTube and LinkedIn let you export your data; hand Snipple the file and it's all searchable. We never ask for your passwords.

**Find**
- **Search by memory, not by keyword.** A place, a dish, a phrase, roughly when you saved it.
- **Ask your saves.** "Which cafés in Goa did I save?" gets an answer with links back to the posts.
- **Search from Claude or ChatGPT.** An MCP server lets your assistant look through your saves.

**Come back**
- **A weekly roundup** of five things you saved and forgot, and a reminder on anything you choose.
- **Still there when the post isn't.** If a post is deleted, its summary and what was said stay with you.

## Snipple vs a Saved tab

| | A Saved tab | Snipple |
|---|:---:|:---:|
| Search at all | Rarely | ✓ |
| Search by something said in the video | ✗ | ✓ |
| One search across Instagram, TikTok, YouTube and the web | ✗ | ✓ |
| Files saves into folders for you | ✗ | ✓ |
| Keeps what was said after the post is deleted | ✗ | ✓ |
| Brings back what you forgot | ✗ | ✓ |
| Open source, and you can run it yourself | ✗ | ✓ |

## Yours by design

- **No logins to your apps, ever.** Old saves come in through each platform's official data export, never your password or cookies.
- **A link, not a copy.** Snipple keeps a link to each post plus its summary and transcript, not the video.
- **Private by default.** Nothing is public unless you share a folder. A shared folder shows your notes and our summaries, never other people's videos, captions or thumbnails.
- **Open source under AGPL-3.0.** Read every line, or self-host the whole thing with Docker Compose. Self-hosting has no limits.
- **Free to start.** The hosted app has a free tier, and Snipple Plus gives you more, priced for where you live.

## How it works

```text
  share sheet · extension · Telegram · data export
                        │   only the link and the text you shared
                        ▼
                   Go server ───► fetcher (yt-dlp, ffmpeg)
                        │                 │
                        │                 ▼
                        │    transcript · captions · on-screen text
                        ▼                 │
           Postgres + pgvector ◄──────────┘  summary, tags, embeddings
                        │
                        ▼
  Find · Ask · weekly roundup · reminders · MCP
  on Android, the web, Telegram, Claude and ChatGPT
```

| Part | Built with |
|---|---|
| Server | Go · Postgres with pgvector (Supabase) |
| Android | Kotlin · Jetpack Compose |
| Web app | SvelteKit |
| Browser extension | WXT · Svelte |
| Also | Telegram bot · MCP server |

The full design is in [docs/architecture.md](docs/architecture.md), and the build order is in [docs/roadmap.md](docs/roadmap.md).

## Status

Snipple v1 is fully specified and being built. Everything above ships together as one release.

| | Status |
|---|---|
| Android app | In development |
| Web app and browser extension | In development |
| Search what was said, Ask, roundup, reminders | In development |
| Telegram bot: save and `/find` | **Works today** (Python prototype) |
| Retrieval benchmark | **Runs today**, results pending |

**Watch this repo → Releases only** to hear when the Android beta opens.

<details>
<summary><b>Try the prototype today</b>: a Telegram bot that saves links and finds them by vague memory</summary>

<br>

You'll need [uv](https://docs.astral.sh/uv/), ffmpeg, and ideally [deno](https://deno.com) (YouTube refuses some downloads without a JavaScript runtime).

1. Create a bot with [@BotFather](https://t.me/BotFather) and copy its token.
2. `cp .env.example .env`, then fill in `TELEGRAM_BOT_TOKEN` and your numeric `TELEGRAM_ALLOWED_USER_ID`. The bot ignores everyone else.
3. Sign in to the Claude API with `ant auth login`, or set `ANTHROPIC_API_KEY` in `.env`.
4. `uv run python -m savebench.bot`

Forward a link and it replies with a summary. `/find <anything you remember>` returns the top three. Plain text attaches a note to your last save, which helps when a post couldn't be fetched.

Under the hood, yt-dlp fetches the post, faster-whisper transcribes videos locally (capped at 20 minutes), and trafilatura falls back to page text for articles. Claude writes a title, summary and tags, and everything lands in one SQLite file with FTS5 for keywords and local `bge-small` embeddings for meaning. It's single-user and works through a message's links one at a time, and Instagram often hides content behind a login wall.

Tests: `uv run pytest` (network tests are opt-in with `-m network`).

</details>

<details>
<summary><b>The benchmark</b>: which kind of search finds a half-remembered post?</summary>

<br>

The benchmark (still named savebench) compares keyword search, embedding search, a hybrid, and the hybrid re-ranked by Claude. It also measures how often Instagram, LinkedIn, X and YouTube let you reach a post's content at all.

`uv run python bench/export.py` copies your saves into `bench/posts.csv`. Then write queries into `bench/queries.jsonl` following [bench/PROTOCOL.md](bench/PROTOCOL.md): from memory, at least two days after saving, public posts only. Run `uv run python bench/run.py`. The repo ships links and queries, never anyone's content.

Real results need about 200 saved posts and 50 queries, which are still being collected, so there are no numbers here yet, on purpose.

</details>

## Get involved

| Where | Best for |
|---|---|
| [Issues](https://github.com/caygnus/snipple/issues) | Bugs, feature ideas, and telling us which app you save from most |
| [AGENTS.md](AGENTS.md) | How the docs fit together, and how to pick up a ticket |
| [docs/brand/](docs/brand/README.md) | The brand book: voice, colour, type, logo, components |

Pull requests are welcome; open them as drafts. Any UI follows the [brand book](docs/brand/README.md).

## License

[AGPL-3.0](LICENSE). Use it, change it and share it freely; if you run a modified version as a service, you have to publish your changes under the same license. If that doesn't work for your company, open an issue and we can talk about a commercial license.

<p align="center">
  <img src="docs/brand/logo/mark.svg" alt="" width="40"><br>
  <sub>Snipple is made by <a href="https://caygnus.com">Caygnus</a>.</sub>
</p>
