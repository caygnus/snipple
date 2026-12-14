---
title: How save apps get your old Instagram, TikTok and LinkedIn saves in
description:
  The three ways save apps bring in what you already saved, what each needs from
  you and what each risks. For anyone choosing where to keep saves.
date: 2026-12-14
updated: 2026-12-14
cluster: save-once
intent: compare
infoGain:
  A sourced side-by-side of eight save tools by how they bring in old saves (an
  extension on your logged-in pages, another tool's export file, or the
  platform's own export), with vendor claims labelled and the user-reported ban
  risk of login tools cited by issue number.
---

Save apps bring in your old saves in one of three ways: a browser extension that
reads your pages while you're logged in, an import of another tool's export
file, or your platform's own data export. They differ in what they need from
you, whether you get the post's text or only its link, and what they put at
risk.

## Which route suits whom

If you want the text of your X bookmarks today, Readwise Reader's connection to
X gets it, and extensions can capture text as you browse. If you want something
free and self-hosted for links and articles, Karakeep and Linkwarden are open
source. If you don't want any tool logged in as you, your platform's own export
is the safe route, and you accept that it starts as a list of links.

## Route 1: an extension that reads your logged-in pages

You install a browser extension, and it reads your saved posts from the
platform's pages while you're logged in. ContextBolt, for example, says you
visit your bookmarks page once to start. Dewey and several LinkedIn extensions
(SavedIn, AuthoredUp and others) also work from the browser.

- **What it does well:** it can keep the post's text, not only the link.
  ContextBolt says it stores page text; that's the company's own claim.
- **What it costs:** it runs inside your logged-in account. For LinkedIn
  extensions we found no sourced report of an account ban. That's an absence of
  reports, not proof of safety.

## Route 2: a file import from another save tool

Karakeep and Linkwarden import files exported from other save tools and
browsers: Pocket, Omnivore, browser bookmark files and others. Neither has an
importer for Instagram, TikTok or LinkedIn. Both bring in links first and fetch
each page afterwards.

- **What it does well:** both are free, open source (AGPL) and can run on your
  own server.
- **What it costs:** your old social saves only get in if they were already in
  another tool. And fetching Instagram links is fragile. Users have filed issues
  about it: Karakeep
  [#3259](https://github.com/karakeep-app/karakeep/issues/3259) (still open,
  reels getting wrong tags) and Linkwarden
  [#1773](https://github.com/linkwarden/linkwarden/issues/1773) (Instagram and
  Facebook previews broke) and
  [#221](https://github.com/linkwarden/linkwarden/issues/221) ("Instagram link
  are blank"), both now closed.

## Route 3: the platform's own data export

Instagram and other platforms give you a file of your data, saves included. In
the tools we looked at, a small open-source project, ig2raindrop, reads
Instagram's `saved_posts.json` and takes the link and the save time from each
entry.

- **What it does well:** no password, no login, nothing running inside your
  account.
- **What it costs:** the file is a list of links. Captions, text and video have
  to be fetched afterwards, and some fetches will fail because the post was
  deleted, made private or blocked.

ig2raindrop also has a second mode that logs in to Instagram with your details,
which puts it back in the risk of route 1.

## Side by side

| Tool            | How saves get in                                                                            | Platforms                                                                       | Links or text                                       |
| --------------- | ------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | --------------------------------------------------- |
| Dewey           | Browser extension, account needed; how it syncs isn't documented                            | X, Bluesky, Reddit, Instagram (from its add-on permissions); LinkedIn not found | Not confirmed                                       |
| ContextBolt     | Extension reads your logged-in pages                                                        | X, Reddit, LinkedIn                                                             | Page text (vendor claim)                            |
| SavedIn         | Extension; captures a post when you press LinkedIn's Save                                   | LinkedIn                                                                        | Post text, searchable (store listing)               |
| AuthoredUp      | Extension; says it imports your full saved history                                          | LinkedIn                                                                        | Post text (vendor claim, not confirmed in practice) |
| Karakeep        | File import of other tools' exports                                                         | No social platforms                                                             | Links, then fetched                                 |
| Linkwarden      | File import of other tools' exports                                                         | No social platforms                                                             | Links, then fetched                                 |
| Readwise Reader | Connects to X's API with read and write permission; its extension backfills older bookmarks | X; others by sharing                                                            | Full post or thread                                 |
| ig2raindrop     | Instagram export file, or a live login mode                                                 | Instagram                                                                       | Links and save times                                |

None of these tools documents a way to bring in old TikTok saves.

## Where others do better

- **Karakeep and Linkwarden** are free, open source and self-hostable.
- **Readwise Reader** pulls in X bookmarks through its connection and keeps the
  full post or thread. Its backfill keeps the original dates. Its own docs call
  bookmark import experimental and dependent on X's API.
- **Extensions** can capture text as you browse, so there's nothing to fetch
  later and nothing to fail.

## The risk with tools that log in as you

Some Instagram tools ask for your login or your session cookie, such as
[gitnasr/Instagram-Saved-Posts](https://github.com/gitnasr/Instagram-Saved-Posts)
(asks for your session cookie) and
[pietrocaselani/Instagram-Saved-Posts](https://github.com/pietrocaselani/Instagram-Saved-Posts)
(your login details in a config file). A tool like that holds your account.

The tracker of Instaloader, an open-source tool for logged-in Instagram access,
has user reports of trouble: an "Account PermaBanned" report
([#2680](https://github.com/instaloader/instaloader/issues/2680)), a question
about a long-term ban
([#2681](https://github.com/instaloader/instaloader/issues/2681)) and an
Instagram warning about Instaloader activity
([#2555](https://github.com/instaloader/instaloader/issues/2555)). These are
reports from users, not statements from Instagram.

## Where Snipple sits

Snipple is built around route 3. Importing old saves from the data exports
Instagram, TikTok, YouTube and LinkedIn give you is coming, and Snipple never
asks for your password or logs in to your apps. You get the same trade-off as
any export, a list of links to start with; and when Instagram hides a post,
Snipple is being built to keep the link, any caption from your export and your
own note. Why we chose this is in
[why we use your data export, not your password](/blog/why-we-use-your-export-not-your-password).

## More on keeping your saves

- [Why a saved post stops opening, and how to keep what it said](/blog/why-a-saved-post-stops-opening):
  what survives when a post is deleted or hidden.
- [Why we use your data export, not your password](/blog/why-we-use-your-export-not-your-password):
  the reasoning behind route 3.
- [How to export your saved posts from every app](/blog/export-your-saved-posts):
  where each platform's export lives and what's in it.
- [Snipple FAQ](/docs/faq): which apps it works with and what it never asks for.

## What this is based on

We have not tried these tools or opened a real export. This comes from vendor
pages, store listings, product docs, and the code and issue trackers of the
open-source tools, read for our research on 2026-12-12 and written up on
2026-12-14; no accounts were created and nothing was logged into. Vendor claims
are marked as such. Menu names change, so if yours differ, search the app's
settings for the words used here.

- [Dewey](https://www.getdewey.co), its
  [Chrome Web Store listing](https://chromewebstore.google.com/detail/dewey/occohfgiljdagdmklhpplgmcnliljmgi)
  and [Firefox add-on](https://addons.mozilla.org/addon/dewey/)
- [ContextBolt](https://contextbolt.com), its
  [bookmarks docs](https://contextbolt.com/docs/bookmarks/) and
  [LinkedIn page](https://contextbolt.com/bookmarks/save-linkedin-posts/)
- [SavedIn on the Chrome Web Store](https://chromewebstore.google.com/detail/jmeppnbcghoinpldmikcbcdbofppenaa)
  and [AuthoredUp Saved Posts](https://authoredup.com/product/saved-posts)
- [Karakeep](https://github.com/karakeep-app/karakeep) (importers in
  `packages/shared/import-export/parsers.ts`)
- [Linkwarden](https://github.com/linkwarden/linkwarden) (importers in
  `apps/web/lib/api/controllers/migration`)
- [Readwise: importing from Twitter](https://docs.readwise.io/readwise/docs/importing-highlights/twitter)
- [ig2raindrop](https://github.com/dotWee/py-ig2raindrop-cli)
- Instaloader issues
  [#2680](https://github.com/instaloader/instaloader/issues/2680),
  [#2681](https://github.com/instaloader/instaloader/issues/2681),
  [#2555](https://github.com/instaloader/instaloader/issues/2555)
