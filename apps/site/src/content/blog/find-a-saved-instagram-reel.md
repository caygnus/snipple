---
title: How to find a saved Instagram reel
description:
  Find one saved Instagram reel in your data export by searching for the author,
  a caption word or the /reel/ link, without losing older saves.
date: 2026-12-14
updated: 2026-12-14
cluster: find
intent: task
infoGain:
  How to search an Instagram data export for one reel, including filtering to
  reels only by the /reel/ part of the link, and which export setting hides
  older saves.
---

Ask Instagram for a copy of your saves with the date range set to All time, then
search the file for `/reel/`, the author's handle or a word from the caption.
The file gives you the link, the author and when you saved it, but not what was
said in the reel.

## Before you start

- This guide uses Instagram's data export, called "Download your information".
  It does not cover the Saved screen inside the app, because we could not
  confirm those screens from Instagram's help pages.
- You need something that can search a text file: Notepad, TextEdit or any code
  editor.
- The export is not instant. Instagram emails you a link. Reports from other
  people range from minutes to 24 to 72 hours, and one report says the zip can
  arrive in several parts.

## Steps

### 1. Ask for your export, with All time

In Instagram's settings, find "Download your information". Guides say you can
pick only the categories you want (your saved posts are under your activity,
labelled "Saved"), a format, and a date range. We could not confirm the exact
menu wording.

- **Format: JSON.** One source found that the HTML version labels its times as
  UTC when they are really Pacific time. JSON is also easier to search.
- **Date range: All time.** The default is Last year, and it quietly leaves out
  older saves and older collections. One person reported in November 2026 that
  the default gave them 1,757 posts and 1 collection, while All time gave 2,215
  posts and all 15 of their collections. That is one person's report, but the
  setting is easy to miss.

### 2. Open the two saved files

Unzip the export. Your saves are in the folder `your_instagram_activity/saved/`:

- `saved_posts.json` holds your saves.
- `saved_collections.json` holds your collections and what is in them.

Search both. One issue report says a post can sit in a collection and be missing
from `saved_posts.json`.

### 3. Search for /reel/ to see only reels

Every saved link starts with `https://www.instagram.com/` and then one of these:

- `/reel/` for a reel
- `/p/` for a post, such as a photo
- `/tv/` for older videos

The link is the only place the file tells a reel from a photo. Search for
`/reel/` and step through the matches. If the video is old, search for `/tv/`
too. In the newer file layout a reel looks like this:

```json
{ "label": "URL", "value": "https://www.instagram.com/reel/<code>/" }
```

### 4. Narrow by author, caption or date

What you can search depends on which layout your file has.

- **Older layout** (2023 to about mid 2025, still seen in 2025 exports): each
  save has the author's handle, under `"title"`, and a `timestamp`. No caption.
- **Newer layout** (reported from October and November 2026): each save also has
  a `"Caption"` label, and the author sits under `Owner`, then `Username`.
  Whether the caption is always filled in is not confirmed.

If you remember who posted it, search for their handle. If your file has
captions, search for a word you remember from the text on the post. A caption is
what the creator typed, so a word they only said out loud won't be there.

The `timestamp` is a count of seconds since 1 January 1970, such as
`1700000000`. To turn it into a date in a spreadsheet, paste the number in cell
A2 and put `=A2/86400+DATE(1970,1,1)` in B2, then format B2 as a date. The
result is in UTC, so it can be a day off from your own date.

In the newer layout, a reel you saved only into a collection has no save time of
its own. The collection's file gives only the time the collection was last
updated.

### 5. Open the link as it is

Copy the whole link from the file and paste it into a browser. Some links carry
an extra 28-character string after the reel's code. Leave it there: one
open-source reader notes that a shortened link may not open for newer or private
posts.

## If it doesn't work

- **Older saves are missing.** The date range was probably left on Last year.
  Ask again with All time.
- **A tool shows 0 saves.** Issue reports say Instagram changed the file layout
  in late 2026, and tools written for the old layout return nothing on new
  files. Open the file in a text editor instead; the links are still there.
- **A reel you know you saved isn't in `saved_posts.json`.** Check
  `saved_collections.json`.
- **The link opens nothing.** The reel may have been deleted, made private or
  put behind a login.
  [Why a saved post stops opening](/blog/why-a-saved-post-stops-opening) covers
  what is left in each case.

## The limit

The export has no transcript. If the only thing you remember is a line from the
reel, the file can narrow things down by date and author, and then you have to
watch the candidates.
[Why an app's search can't find what was said](/blog/why-in-app-search-cant-find-what-was-said)
explains why, and the
[guide to finding any saved reel or video](/blog/find-a-reel-you-saved) compares
Instagram's file with TikTok's and YouTube's. For the full export walkthrough,
see
[how to export your Instagram saved posts and collections](/blog/export-instagram-saved-posts).

## Where Snipple fits

Importing this same export is coming to Snipple, and it will never ask for your
Instagram password. When you share a reel to it, it listens and keeps what was
said, so later you can type the line you remember. When Instagram hides a post,
Snipple is being built to keep the link, any caption from your export and your
own note; see [the FAQ](/docs/faq).

## What this is based on

We have not opened a real Instagram export. This comes from the open-source code
that reads these files and from issue reports by people who did, researched on
2026-12-12 and written up on 2026-12-14. Instagram's own help page would not
load as text for us, so nothing here is confirmed by Instagram. Menu names and
file layouts change, so if yours differ, search the app's settings for the words
used here.

- [Chronicle's Instagram saves reader](https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveSavesExtractor.ts)
  and
  [archive reader](https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveExtractor.ts)
- [therobyouknow/infrastructure notes on the date range](https://github.com/therobyouknow/infrastructure/blob/main/media/download.md)
- [beryl issue 337: fails on the new export format](https://github.com/zalimeni/beryl/issues/337)
- [reelbox issue 39: posts only in collections have no saved date](https://github.com/fridavbg/reelbox/issues/39)
- [inteligir's Instagram import](https://github.com/kyh/inteligir/blob/main/apps/web/src/library/import/instagram-saved.ts),
  [context-use schemas](https://github.com/onfabric/context-use/blob/main/context_use/providers/instagram/saved/schemas.py),
  [Magpie's export reader](https://github.com/mal0ware/Magpie/blob/main/src/magpie/sources/export.py)
- [Instagram Help Center](https://help.instagram.com/181231772500920) (could not
  be read; not confirmed)
