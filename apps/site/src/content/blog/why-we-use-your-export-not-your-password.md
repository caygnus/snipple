---
title: Why we use your data export, not your password
description:
  Why Snipple is built to bring in old saves from each app's own data export
  instead of logging in as you, and what that choice costs you.
date: 2026-12-14
updated: 2026-12-14
cluster: privacy
intent: opinion
infoGain:
  Our reasoning for official data exports over logins, with the
  account-suspension reports in an open-source login tool's tracker as the risk,
  and the export route's own costs stated plainly.
---

We never ask for your Instagram, TikTok or LinkedIn password. A tool that logs
in as you holds your account, and the data export every one of these apps
already gives you is a safer way to bring in your old saves.

## Two ways to get old saves out of an app

There are two broad routes.

**Log in as you.** The tool takes your password, your session cookie, or reads
your pages through a browser extension while you're logged in. Our research
turned up open-source tools that do each: one self-hosted Instagram tool asks
for your session cookie, another keeps your login in a config file, and one
export importer also offers a live mode that signs in to Instagram with your
login.

**Use the official export.** You ask the app for a copy of your data, and it
sends you a file. Instagram, TikTok, YouTube and LinkedIn all offer one.

## The risk of logging in as you

Whoever holds your login holds your account. Everything you can see, they can
see, and the app sees them acting as you.

That last part has a cost. Instaloader, an open-source tool that handles
logged-in Instagram access, has open issues from people reporting trouble: one
titled "Account PermaBanned" (#2680), a question about long-term bans (#2681),
and an Instagram warning about Instaloader activity (#2555). These are reports
from users, not statements from Instagram, and we can't say how common this is.
But we don't want to put your account anywhere near that question.

## What the export route costs

The export is safer, not better in every way. Here is what you give up:

- **It's mostly links.** Instagram's file holds the link, the author's handle
  and when you saved it; a newer layout can add a caption, not always. TikTok's
  holds a link and a date. LinkedIn's holds the link and the date you saved it.
  No videos, no images, nothing that was said.
- **It takes time.** For Instagram, people report anywhere from minutes to 72
  hours. LinkedIn's help page gives both 24 and 48 hours for saved items, and
  the link to your file lasts 72 hours. Reddit says up to 30 days.
- **The defaults can hide saves.** Instagram's date range starts at "Last year".
  One person reported 1,757 posts and 1 collection on the default, and 2,215
  posts and all 15 collections with "All time". Choose All time.
- **Formats change.** In October or November 2026, by user reports, Instagram
  switched its saved-posts file to a new layout. Tools written for the old one
  found nothing in new exports; one open-source project's bug report says it
  "fails on the new export format".

So the file is a starting point, not the finished thing. Snipple is being built
to fetch what it can afterwards, and for posts it can't reach, to keep the link,
any caption from your export and your own note.

## Where the other route is better

To be fair to the tools that log in or read your pages:

- An extension that reads pages as you browse can keep a post's text, which most
  exports don't have. One such tool, ContextBolt, says it stores page text, not
  only the link (its own claim).
- Readwise Reader brings in X bookmarks through X's own sign-in, which is not
  the same as handing over your password.
- Snipple is building its own browser extension for this: if a post is behind a
  login, you will be able to open it yourself and save it, and the extension
  will read what the page shows.

## We can't lock you in

Our trust line is simple: we never ask for your password, and we can't lock you
in. Snipple is open source (AGPL-3.0), so anyone can read how it handles your
saves. And it's free to self-host, so if you'd rather not trust us with your
saves, run it yourself. The [self-host guide](/docs/self-host) has the steps.

## More on this

- [What Snipple can and can't read from a saved post](/blog/what-snipple-can-and-cant-read-from-a-post):
  which posts come back as a bare link, and what you still keep.
- [How to export your saved posts](/blog/export-your-saved-posts): where each
  app's export lives and what it holds.
- [How save apps get your old saves in](/blog/how-save-apps-get-your-old-saves):
  the routes other tools use, side by side.
- [Why a saved post stops opening](/blog/why-a-saved-post-stops-opening):
  deleted, private and login-only posts.

## Where Snipple fits

Snipple listens to a video when you share its link and keeps what was said, and
it is adding import for the exports Instagram, TikTok, YouTube and LinkedIn give
you. The [FAQ](/docs/faq) answers the rest.

The Snipple team

## What this is based on

We have not opened a real export or used any of these tools. This comes from our
research notes (dated 2026-12-12) on platform exports and on how other tools
import saves, read from help pages, store listings and open-source code, checked
on 2026-12-14. Menu names change, so if yours differ, search the app's settings
for the words used here.

- Instaloader issues
  [#2680](https://github.com/instaloader/instaloader/issues/2680),
  [#2681](https://github.com/instaloader/instaloader/issues/2681) and
  [#2555](https://github.com/instaloader/instaloader/issues/2555)
- [An Instagram export report on the All time setting](https://github.com/therobyouknow/infrastructure/blob/main/media/download.md)
- [Bug report on the new Instagram export format](https://github.com/zalimeni/beryl/issues/337)
- [Chronicle's Instagram export reader](https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveSavesExtractor.ts)
- [LinkedIn help: get a copy of your data](https://www.linkedin.com/help/linkedin/answer/a1339364)
- [A TikTok export reader](https://github.com/samirelanduk/tiktok-save)
- Tools that log in:
  [Instagram-Saved-Posts (session cookie)](https://github.com/gitnasr/Instagram-Saved-Posts),
  [Instagram-Saved-Posts (config file)](https://github.com/pietrocaselani/Instagram-Saved-Posts),
  [py-ig2raindrop-cli](https://github.com/dotWee/py-ig2raindrop-cli)
- [ContextBolt](https://contextbolt.com) and
  [Readwise's X import docs](https://docs.readwise.io/readwise/docs/importing-highlights/twitter)
