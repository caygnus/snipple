---
title:
  How to export your saved posts from Instagram, TikTok, YouTube, LinkedIn and
  Reddit
description:
  Where to ask each app for a file of your saves, what format it comes in, what
  it holds and how long it takes.
date: 2026-12-14
updated: 2026-12-14
cluster: export
intent: task
infoGain:
  One table of where each platform's export lives, its format, what it holds and
  how long it takes, with how sure we are of each fact.
---

All five apps will give you a file of your saved posts for free. Each file is a
list of links with a date or an id, not the posts themselves, and some take days
to arrive.

## The five exports side by side

| Platform  | Where to ask                                                       | File                                  | What it holds                                                                 | Wait                                          |
| --------- | ------------------------------------------------------------------ | ------------------------------------- | ----------------------------------------------------------------------------- | --------------------------------------------- |
| Instagram | "Download your information" (exact menu path not confirmed)        | Zip of JSON or HTML                   | Link, author handle, save time; newer files also a caption, not always filled | Emailed link; reported as minutes to 72 hours |
| TikTok    | Settings > Account > Download your data                            | JSON                                  | Link and date for each favorite; likes in a separate list                     | "A few days" per guides; not confirmed        |
| YouTube   | takeout.google.com, then YouTube and YouTube Music, then playlists | One CSV per playlist                  | Video ID and the time it was added; no title                                  | Minutes to hours; not confirmed               |
| LinkedIn  | Me > Settings & Privacy > Data privacy > Get a copy of your data   | CSV in a zip; file name not confirmed | URL and saved date                                                            | 24 or 48 hours (LinkedIn's page says both)    |
| Reddit    | reddit.com/settings/data-request                                   | Zip of CSVs                           | `id` and `permalink` only                                                     | Up to 30 days, per Reddit                     |

None of these files include what was said in a video. For that you have to open
each link.

## How sure we are

- **Instagram: medium.** Instagram doesn't document the file, and its help page
  didn't load for us. Everything here comes from open-source code that reads the
  file, and delivery times come from third-party reports.
- **TikTok: high on the file's layout,** because three separate open-source
  readers agree. Medium on timing.
- **YouTube: high on the two columns.** Medium on coverage: Watch later and
  playlists you made are in; Liked videos and playlists you saved from other
  people are not confirmed.
- **LinkedIn: high that a "Saved Items" category exists** and holds a URL and a
  date, because LinkedIn's own help page says so. Low on the file name and
  column headers.
- **Reddit: high on the two columns.** Users report waits anywhere from minutes
  to weeks.

## Before you ask

- **Instagram: choose All time.** The default range is the last year. In one
  person's report, the default gave 1,757 saved posts and 1 collection; All time
  gave 2,215 posts and all 15 collections.
- **Instagram and TikTok: choose JSON.** It's what the open-source readers
  expect. One report also says Instagram's HTML version labels Pacific times as
  UTC.
- **Instagram: wait for every part.** The zip can arrive in several pieces.
- **LinkedIn: open the link within 72 hours.** It expires after that.
- **Reddit: ask early.** It can take up to 30 days.

## X, Pinterest and Facebook

X is the odd one. Several sources say its official archive does not include
bookmarks, and one open-source reader that expects them may be guessing. X's API
can return your own bookmarks with their text, but it needs a developer app and
paid credits.

Pinterest and Facebook both offer a data download. We know much less about
what's inside either file.

## Guides for each platform

- [Export your Instagram saved posts and collections](/blog/export-instagram-saved-posts):
  the two file layouts and the All time setting.
- [Export your TikTok Favorites](/blog/export-tiktok-favorites): where favorites
  sit in the file, and why collections are missing.
- [Export your YouTube Watch later and playlists](/blog/export-youtube-watch-later):
  the CSV columns, and how to turn an ID into a link.
- [Export your LinkedIn saved posts](/blog/export-linkedin-saved-posts):
  LinkedIn's own description of Saved Items, and the 72-hour link.
- [Export your Reddit saved posts](/blog/export-reddit-saved-posts): the
  two-column file and the long wait.
- [Can you export your X bookmarks?](/blog/export-x-bookmarks): the archive
  dispute and the API route.
- [Pinterest pins and Facebook saved items](/blog/export-pinterest-and-facebook-saves):
  what is known and what isn't.
- [Your export is empty or missing posts](/blog/saved-posts-export-is-empty): a
  checklist of the documented causes.

If you remember what was said in a video but not who posted it or when, start
with [how to find a reel you saved](/blog/find-a-reel-you-saved) instead.

Snipple can bring in your old saves from the Instagram, TikTok, YouTube and
LinkedIn exports above. It starts from these files and never asks for your
password. The [FAQ](/docs/faq) lists the apps it works with.

## What this is based on

We have not opened a real export. This comes from the platforms' own help pages
where we could read them, and from the open-source code that reads these files,
checked on 2026-12-14. Menu names change, so if yours differ, search the app's
settings for the words used here.

- TikTok readers: [tiktok-save](https://github.com/samirelanduk/tiktok-save),
  [ATP](https://github.com/skrepkaq/ATP),
  [RLEAPP](https://github.com/abrignoni/RLEAPP)
- [LinkedIn help: get a copy of your data](https://www.linkedin.com/help/linkedin/answer/a1339364)
- [Google Data Portability schema for YouTube](https://developers.google.com/data-portability/schema-reference/youtube);
  readers: [patina](https://github.com/jzbz/patina),
  [omniget](https://github.com/tonhowtf/omniget)
- Reddit reader: [libreget](https://github.com/OpenSelena/libreget)
- X: [bookmarks API guide](https://docs.x.com/x-api/posts/bookmarks/integrate),
  [tweetxvault](https://pypi.org/project/tweetxvault/0.2.1/),
  [MindWeave](https://github.com/abhid1234/MindWeave)
- Instagram:
  [Chronicle's reader](https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveSavesExtractor.ts),
  [the All time report](https://github.com/therobyouknow/infrastructure/blob/main/media/download.md),
  [Instagram help page](https://help.instagram.com/181231772500920) (its text
  did not load for us)
- [Pinterest help: download your data](https://help.pinterest.com/en/article/download-your-pinterest-data);
  [Facebook data portability docs](https://developers.facebook.com/docs/data-portability/deep-link-params)
