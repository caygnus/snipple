<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/logo/lockup-white.svg">
    <img src="docs/brand/logo/lockup-light.svg" alt="Snipple" width="280">
  </picture>
</p>

<h2 align="center">Find that reel. Even if you only half remember it.</h2>

<p align="center">
  Save reels, TikToks, YouTube videos and posts in one tap.<br>
  Find them later by typing whatever you remember, even something someone <i>said</i>.
</p>

<p align="center">
  <a href="https://play.google.com/store/apps/details?id=com.caygnus.snipple"><img alt="Get it on Google Play" src="https://img.shields.io/badge/Get%20it%20on-Google%20Play-1C1B18?style=for-the-badge&logo=googleplay&logoColor=FFE14D"></a>
  <a href="https://snipple.caygnus.com"><img alt="Open the web app" src="https://img.shields.io/badge/Open-the%20web%20app-FFE14D?style=for-the-badge&labelColor=1C1B18"></a>
</p>

<p align="center">
  <a href="#how-it-feels"><b>How it feels</b></a> ·
  <a href="#snipple-vs-a-saved-tab"><b>Why Snipple</b></a> ·
  <a href="#self-host-it"><b>Self-host</b></a> ·
  <a href="#questions"><b>Questions</b></a> ·
  <a href="#contribute"><b>Contribute</b></a>
</p>

<p align="center">
  <img src="docs/brand/store/readme-hero.png" alt="A search for 'that pasta place near the station' finds a Mumbai food reel by the line someone said 42 seconds in, with the matched words marked." width="760">
</p>

<br>

> Saved isn't the same as found.

You save a café, a workout, a money tip you meant to try. Each one sinks into a Saved tab with 400 others, and the only way back is scrolling. You don't remember who posted it or what the caption said. You remember a scrap: the dish, the street, one thing someone said halfway through.

**Snipple finds it from the scrap.** It listens to the videos you save, so you can search what was said, not just the caption. One search covers Instagram, TikTok, YouTube and the web. We test it against searches people wrote from memory, days after saving, and the [benchmark](#the-search-benchmark) is open.

## How it feels

<table>
  <tr>
    <td width="33%" valign="top">
      <img src="docs/brand/store/screenshot-1.png" alt="A vague search returns quote cards with the matched words marked">
      <p><b>Type what you remember.</b><br>"That pasta place near the station" finds the reel where someone said it. Results show the line someone said that matched.</p>
    </td>
    <td width="33%" valign="top">
      <img src="docs/brand/store/screenshot-2.png" alt="Snipple pinned first in Android's share sheet, and the Saved to Snipple toast">
      <p><b>Save in one tap.</b><br>Share to Snipple from Instagram, TikTok, YouTube or your browser, and keep scrolling. Snipple files it into a folder for you.</p>
    </td>
    <td width="33%" valign="top">
      <img src="docs/brand/store/screenshot-3.png" alt="A save showing the matched line between what came before and after, with timestamps">
      <p><b>See the moment it matched.</b><br>Open a save to read the line in context, then open the post in the app it came from.</p>
    </td>
  </tr>
</table>

- **Bring in years of old saves.** Instagram, TikTok, YouTube and LinkedIn let you export your data. Hand Snipple the file and your old saves become searchable.
- **Narrow it down.** Add a place, a dish, roughly when you saved it, or the app it came from.
- **Ask your saves.** "Which cafés did I save last summer?" gets an answer, with links back to the posts.
- **Keep what was said.** If a post is deleted, its summary and transcript stay with you.

Also: a Telegram bot for saving and finding from any chat, and an MCP server so Claude and ChatGPT can search your saves for you.

## Yours by design

- **No logins to your apps, ever.** Old saves arrive through each platform's official data export, never your password or cookies.
- **A link, not a copy.** Snipple keeps a link to each post with its summary and transcript. It never stores the video.
- **Private by default.** Nothing is public unless you share a folder, and a shared folder shows only your notes and our summaries, never other people's videos, captions or thumbnails.

## Snipple vs a Saved tab

| | A Saved tab | Snipple |
|---|:---:|:---:|
| Search your saves | Not on Instagram | ✓ |
| Search by something said in the video | ✗ | ✓ |
| One search across Instagram, TikTok, YouTube and the web | ✗ | ✓ |
| Files saves into folders for you | ✗ | ✓ |
| Keeps what was said after the post is deleted | ✗ | ✓ |
| Brings back what you forgot | ✗ | ✓ |
| Open source, and yours to run | ✗ | ✓ |

**And it comes back.** A weekly roundup of five things you saved and forgot, and a reminder on anything you pick.

## Self-host it

Snipple is open source under AGPL-3.0, and the whole stack runs on your own server with Docker Compose. You bring a Supabase project for the database and sign-in, and a Vercel AI Gateway key for transcripts, summaries and search. Self-hosting has no quotas; only the daily AI spend cap you set applies.

Copy [`deploy/compose.yaml`](docs/architecture.md#deployment), point it at your Supabase project and Gateway key, and run `snipple migrate` once per upgrade. Then set your server's address in the Android app or the extension. Phone notifications need the published app's Firebase project, so a self-hosted server sends your roundup and reminders through your own Telegram bot instead.

```mermaid
flowchart LR
  subgraph save["You save"]
    direction TB
    A["Android share sheet"]
    B["Browser extension"]
    C["Telegram"]
    D["Data export"]
  end
  A & B & C & D --> S["Go server"]
  S --> F["Fetcher<br/>yt-dlp · ffmpeg"]
  F -- "audio · frames · metadata" --> W["Worker"]
  W <--> G["Vercel AI Gateway<br/>transcripts · on-screen text<br/>summaries · embeddings"]
  W --> P[("Postgres + pgvector")]
  P --> O["You find<br/>Find · Ask · roundup<br/>reminders · MCP"]
  classDef ink fill:#1C1B18,stroke:#1C1B18,color:#F2F0EA
  classDef paper fill:#FAF9F6,stroke:#D9D6CE,color:#1C1B18
  classDef found fill:#FFE14D,stroke:#1C1B18,color:#1C1B18
  class S,F,W,P ink
  class A,B,C,D,G paper
  class O found
```

| Part | Built with |
|---|---|
| Server | Go · Postgres with pgvector (Supabase) |
| AI | Vercel AI Gateway: Claude, Voyage embeddings, transcription |
| Android | Kotlin · Jetpack Compose |
| Web app | SvelteKit |
| Browser extension | WXT · Svelte |
| Also | Telegram bot · MCP server |

The full design is in [docs/architecture.md](docs/architecture.md).

## Questions

**Is there an iPhone app?**<br>
Not yet. On iPhone, share links to the Snipple Telegram bot and find them in the web app.

**Does it work when Instagram hides a post?**<br>
Sometimes Instagram puts a post behind a login, and Snipple can't fetch it. It still keeps the link, any caption from your export, and anything you type as a note, so you can find it. You can also share it again from your phone.

**Will Snipple ever ask for my Instagram password?**<br>
No. Snipple never logs in to your apps. Old saves come from the data export each app gives you.

**Does it understand Hindi and Marathi?**<br>
Yes. Snipple transcribes and searches Hindi and Marathi, and shows quotes in Devanagari as they were said.

**What does it cost?**<br>
The hosted app is free to start. Snipple Plus gives you more, priced in your local currency. Self-hosting is free, with no quotas.

## Contribute

| Where | Best for |
|---|---|
| [Issues](https://github.com/caygnus/snipple/issues) | Bugs, ideas, and telling us which app you save from most |
| [docs/tickets/](docs/tickets/README.md) | The board: every piece of work, what it waits for, and when it's done |
| [docs/brand/](docs/brand/README.md) | Voice, palette, type, logo and components; every screen follows it |

**What's where**

```text
docs/product.md        what we build and why
docs/architecture.md   the source of truth, with a numbered decision log
docs/roadmap.md        the build order
docs/plans/            lane overviews the tickets link to
docs/tickets/          one folder per ticket: spec.md, plan.md
docs/brand/            the brand book
docs/research/         the evidence behind the decisions
savebench/             the research prototype (Python Telegram bot)
bench/                 the search benchmark
tests/                 prototype tests: uv run pytest
```

**How we work.** Pick a ticket whose dependencies are merged and say on an issue that you're taking it. Write its tests first, finish when its "done when" check passes, and open your pull request as a draft. If a plan and the architecture disagree, the architecture wins. Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) (`feat(android): add the share toast`). Two rules never bend: no social-media logins, and secrets never go in git. [AGENTS.md](AGENTS.md) has the full guide, written for coding agents and just as useful for people.

Good first pieces: a `snipple.post.v1` transformer, in any language, that brings in saves from an app we don't cover yet ([how](docs/architecture.md#platform-neutral-data-layer)); a Go adapter in `pkg/sources` once you know the codebase; or public posts you saved, with from-memory queries for the benchmark ([protocol](bench/PROTOCOL.md)).

<details>
<summary><b>Run the research prototype</b>: the Python Telegram bot Snipple grew from</summary>

<br>

You'll need [uv](https://docs.astral.sh/uv/), ffmpeg, and ideally [deno](https://deno.com) (YouTube blocks some fetches without a JavaScript runtime).

1. Create a bot with [@BotFather](https://t.me/BotFather) and copy its token.
2. `cp .env.example .env`, then fill in `TELEGRAM_BOT_TOKEN` and your numeric `TELEGRAM_ALLOWED_USER_ID` (a bot like @userinfobot tells you yours). The bot ignores everyone else.
3. Sign in to the Claude API with `ant auth login`, or set `ANTHROPIC_API_KEY` in `.env`.
4. From the repo root, run `uv run python -m savebench.bot`. The first run fetches the Whisper and embedding models, and saves go to `data/savebench.db`.

Forward a link and it replies with a summary. `/find <anything you remember>` returns the top three. Plain text attaches a note to your last save.

The prototype fetches Instagram, LinkedIn, X and YouTube posts with yt-dlp, transcribes videos locally with faster-whisper (up to 20 minutes), and reads other pages as text. It's single-user and handles a message's links one at a time.

</details>

<details>
<summary><b>The search benchmark</b>: which kind of search finds a half-remembered post?</summary>

<br>

It needs the prototype's setup (Claude access, ffmpeg, deno) but no Telegram token. The benchmark (still named savebench) compares keyword search, embedding search, a hybrid, and the hybrid re-ranked by Claude. It also measures how often Instagram, LinkedIn, X and YouTube let anyone reach a post's text at all.

Try it on the seed set first:

```sh
uv run python bench/run.py --posts bench/seed/posts.csv --queries bench/seed/queries.jsonl
```

To run it on your own saves, run `uv run python bench/export.py`, delete any rows that aren't public posts, and write queries into `bench/queries.jsonl` following [bench/PROTOCOL.md](bench/PROTOCOL.md). Write them from memory, at least two days after saving. The repo ships links and queries, never anyone's posts.

</details>

## License

[AGPL-3.0](LICENSE). Use it, change it and share it freely; if you run a modified version as a service, you have to publish your changes under the same license. If that doesn't work for your company, open an issue and we can talk about a commercial license.

<br>

<p align="center">
  <img src="docs/brand/logo/mark.svg" alt="" width="44"><br>
  <b>Saving is easy. Finding is Snipple.</b><br>
  <a href="https://play.google.com/store/apps/details?id=com.caygnus.snipple">Get it on Google Play</a> · <a href="https://snipple.caygnus.com">Open the web app</a><br>
  <sub>Made by <a href="https://caygnus.com">Caygnus</a>.</sub>
</p>
