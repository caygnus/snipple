<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/logo/lockup-white.svg">
    <img src="docs/brand/logo/lockup-light.svg" alt="Snipple" width="280">
  </picture>
</p>

<h2 align="center">Remember what they said? That's enough to find it.</h2>

<p align="center">
  One search for every app you save from: reels, TikToks, YouTube videos,<br>
  Reddit threads, posts and articles. Type whatever you remember, even something someone <i>said</i>.
</p>

<p align="center">
  <a href="https://play.google.com/store/apps/details?id=com.caygnus.snipple"><img alt="Get it on Google Play" src="https://img.shields.io/badge/Get%20it%20on-Google%20Play-1C1B18?style=for-the-badge&logo=googleplay&logoColor=FFE14D"></a>
  <a href="https://snipple.caygnus.com"><img alt="Open the web app" src="https://img.shields.io/badge/Open-the%20web%20app-FFE14D?style=for-the-badge&labelColor=1C1B18"></a>
</p>

<p align="center">
  <a href="#how-it-feels"><b>How it feels</b></a> ·
  <a href="#snipple-vs-your-saved-tabs"><b>Why Snipple</b></a> ·
  <a href="#bring-your-saves-to-claude-and-chatgpt"><b>Claude &amp; ChatGPT</b></a> ·
  <a href="docs/self-host.md"><b>Self-host</b></a> ·
  <a href="docs/faq.md"><b>Questions</b></a> ·
  <a href="#find-your-way-around"><b>Docs</b></a> ·
  <a href="CONTRIBUTING.md"><b>Contribute</b></a>
</p>

<p align="center">
  <img src="docs/brand/store/readme-hero.png" alt="A search for 'that pasta place near the station' finds a saved YouTube video by the line someone said 42 seconds in, with the matched words marked." width="760">
</p>

<br>

> Saved isn't the same as found.

You save a café on Instagram, a recipe on YouTube, a fix on Reddit, a money tip on LinkedIn. Each one sinks into a different Saved tab, and none of them can find what someone said. You don't remember who posted it or what the caption said. You remember a scrap: the dish, the street, one thing someone said halfway through.

**Snipple finds it from the scrap.** It listens to the videos you save and reads the posts, so you can search what was said, not just the title. One search covers every app you save from. How we measure search is [open](bench/PROTOCOL.md): searches written from memory, at least two days after saving.

## How it feels

<table>
  <tr>
    <td width="33%" valign="top">
      <img src="docs/brand/store/screenshot-1.png" alt="A vague search returns quote cards with the matched words marked">
      <p><b>Type what you remember.</b><br>"That pasta place near the station" finds the video where someone said it, from whichever app you saved it on, with the matching words marked.</p>
    </td>
    <td width="33%" valign="top">
      <img src="docs/brand/store/screenshot-2.png" alt="Snipple pinned first in Android's share sheet, and the Saved to Snipple toast">
      <p><b>Save in one tap.</b><br>Share to Snipple from any app or your browser, and keep scrolling. Snipple files it into a folder for you.</p>
    </td>
    <td width="33%" valign="top">
      <img src="docs/brand/store/screenshot-3.png" alt="A save showing the matched line between what came before and after, with timestamps">
      <p><b>See the moment it matched.</b><br>Tap a result to read the line in context, then jump to the post in the app it came from.</p>
    </td>
  </tr>
</table>

## Yours for good

We never ask for your password, and we can't lock you in.


- **No logins to your apps, ever.** Old saves arrive through each platform's official data export, never your password or cookies.
- **A link, not a copy.** Snipple keeps a link to each post with its summary and transcript. It never stores the video.
- **Private by default.** Nothing is public unless you share a folder, and a shared folder shows only your notes and our summaries, never other people's transcripts, captions or thumbnails.
- **Take it all with you.** Export everything whenever you like, and because Snipple is open source, no shutdown or paywall can take your saves away.

## Everything else it does

**Save**
- **Bring in years of old saves.** Instagram, TikTok, YouTube and LinkedIn let you export your data. Hand Snipple the file and your old saves become searchable.
- **Forward it on Telegram.** Send a link to the Snipple bot from any chat, and `/find` from there too.

**Find**
- **Narrow it down.** Add a place, a dish, roughly when you saved it, or the app it came from.
- **Ask your saves.** "Which cafés did I save last summer?" gets an answer, with links back to the posts.
- **See what's inside.** Snipple reads on-screen text and pulls out the recipe's ingredients, the place and the product.

**Folders**
- **Folders that fill themselves.** Make your own, or let Auto folders sort new saves for you. Share any folder as a public page.
- **Clean up in minutes.** Swipe through old saves: keep, archive, remind me, or move. Every swipe can be undone.
- **Turn a folder into a plan.** A folder of recipes becomes one shopping list; a folder of places becomes a Google Maps route (Snipple Plus).

**Keep**
- **Keep what was said.** If a post is deleted, its summary and transcript stay, marked "Original deleted".
- **Take it all with you.** Export every save, note and folder whenever you like.

## Bring your saves to Claude and ChatGPT

Snipple plugs into your AI assistant, so you can ask it about everything you've saved. "Make a shopping list from the pasta reels I saved" works in Claude, ChatGPT and Claude Code.

```sh
claude mcp add --transport http snipple https://<api-host>/mcp
```

Then run `/mcp` in Claude Code and choose Snipple to sign in. In claude.ai, add it under Settings → Connectors → Add custom connector; in ChatGPT, add it as a custom connector. Either way, use `https://<api-host>/mcp` (or `https://<your-domain>/mcp` if you self-host) and sign in. The connector only reads: it can search your saves and open one, never change or delete anything.

## Snipple vs your Saved tabs

| | A Saved tab | Snipple |
|---|:---:|:---:|
| Search all your saves at once | ✗ | ✓ |
| Search by something said in the video | ✗ | ✓ |
| Files saves into folders for you | ✗ | ✓ |
| Works inside Claude and ChatGPT | ✗ | ✓ |
| Keeps what was said after the post is deleted | ✗ | ✓ |
| Brings back what you forgot | ✗ | ✓ |
| Open source, and yours to run | ✗ | ✓ |

**Save all you want. Finding it is our job.** And it comes back: a weekly roundup of up to five things you saved and forgot, and a reminder on anything you pick.

## Run it yourself

Snipple is open source under AGPL-3.0, and the whole stack runs on your own server with Docker Compose: bring a Supabase project and an AI Gateway key. [Self-hosting guide →](docs/self-host.md)

## Find your way around

Pick the line that sounds like you.

- **I want to use it.** [FAQ](docs/faq.md): what Snipple does, what it does with your data, and what it costs. [What we build and why](docs/product.md) is the longer story.
- **I want to run my own.** [Self-hosting guide](docs/self-host.md): Docker Compose, your own Supabase project and AI key. No quotas.
- **I want to help build it.** Read in this order: [CONTRIBUTING](CONTRIBUTING.md) (how we work, 2 minutes), the [ticket board](docs/tickets/README.md) (every open piece of work, with its spec and "done when" check), then the [architecture](docs/architecture.md), whose numbered decision log says why things are the way they are. Coding agents start at [AGENTS.md](AGENTS.md).
- **I run the hosted service.** [Operator guide](deploy/README.md): how it deploys, who approves production, how to roll back, where secrets live.
- **I design or write for it.** [Brand book](docs/brand/README.md): voice, colour, type and every component.
- **I want proof it works.** [Search benchmark](bench/README.md) and its [protocol](bench/PROTOCOL.md); the [research](docs/research/) behind each decision.

Calling the API? The contract is [`api/openapi.yaml`](api/openapi.yaml). Found a security problem? See [SECURITY.md](SECURITY.md).

## How it fits together

Save from anywhere, search in one place. Every app talks to one server, and the server does the slow work in the background.

```mermaid
flowchart LR
    subgraph clients["Where you save and search"]
        android["Android app"]
        web["Web app"]
        ext["Browser extension"]
        tg["Telegram bot"]
        ai["Claude, ChatGPT<br/>(MCP, read only)"]
    end

    subgraph server["Snipple server (Go)"]
        api["api<br/>one REST API"]
        worker["worker<br/>transcribes, summarises<br/>and indexes"]
        fetcher["fetcher<br/>downloads the post,<br/>kept isolated"]
    end

    db[("Supabase<br/>Postgres and sign-in")]
    sites(["The sites you<br/>save from"])

    android --> api
    web --> api
    ext --> api
    tg --> api
    ai --> api
    api --> db
    api -. queues a save .-> worker
    worker --> db
    worker --> fetcher
    fetcher -- "only exit: an egress proxy" --> sites
```

The hosted service runs the server on a VPS, and the web app and website are static pages on Cloudflare, so they stay up when the server is down. [How it deploys](deploy/README.md) · [Why it's built this way](docs/architecture.md)

## Where it stands

Snipple v1 is being built from specs: every piece of work is a [ticket](docs/tickets/README.md) with a spec, a plan and a "done when" check. Two things run today: the [Telegram bot prototype](savebench/README.md) and the [search benchmark](bench/README.md). Nothing is deployed yet; the [roadmap](docs/roadmap.md) has the order.

## Develop

```sh
mise install && bun install   # toolchains and dependencies
bun run ci                    # format, lint, generated code, types, tests
bun run up                    # the self-host stack in Docker Compose
```

`bun run ci` runs the same checks as CI, locally. [CONTRIBUTING.md](CONTRIBUTING.md) maps the repo and says how we work.

## Contribute

Pick a ticket from [the board](docs/tickets/README.md), read [CONTRIBUTING.md](CONTRIBUTING.md), and open a pull request. Snipple grew from a [research prototype](savebench/README.md) and an open [search benchmark](bench/README.md); both still run.

<br>

<p align="center">
  <img src="docs/brand/logo/mark.svg" alt="" width="44"><br>
  <b>Saving is easy. Finding is Snipple.</b><br>
  <a href="https://play.google.com/store/apps/details?id=com.caygnus.snipple">Get it on Google Play</a> · <a href="https://snipple.caygnus.com">Open the web app</a><br>
  <sub><a href="LICENSE">AGPL-3.0</a> · made by <a href="https://caygnus.com">Caygnus</a></sub>
</p>
