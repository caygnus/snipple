---
title: How to export your TikTok Favorites
description:
  Get your TikTok Favorites into a file, find them inside it, and know why your
  favorite collections don't come with them.
date: 2026-12-14
updated: 2026-12-14
cluster: export
intent: task
infoGain:
  The two JSON layouts TikTok uses for Favorites, the likes list that sits next
  to them, and the fact that collections are not in the file.
---

In TikTok, go to Settings, Account, Download your data, and choose JSON. Your
Favorites come back as a list of links, each with a date. Your favorite
collections don't come with them.

## Steps

1. Open **Settings**, then **Account**, then **Download your data**.
2. Choose **JSON**.
3. Send the request and wait. Guides say it arrives within a few days; we found
   no official figure.
4. Open the file. It's usually called `user_data.json` or
   `user_data_tiktok.json`, but that name isn't confirmed.

## Where Favorites sit in the file

TikTok has used two layouts. The inner keys are the same in both.

- **Older files:** `"Likes and Favorites"`, then `"Favorite Videos"`, then
  `"FavoriteVideoList"`.
- **Newer files:** the top level is `"Your Activity"` or `"Activity"`, then the
  same `"Favorite Videos"` and `"FavoriteVideoList"`.

Each favorite has two fields:

- `Date`, written as `YYYY-MM-DD HH:MM:SS`. It's probably when you favorited the
  video, not when it was posted, but that isn't confirmed.
- `Link`, the video's share link, ending in `/video/<id>/`.

Some versions write these in lowercase, `date` and `link`. Three separate
open-source readers agree on all of this, so it's the part we're surest of.

## Don't mix up likes and favorites

Your likes sit right next to your favorites, under `"Like List"`, then
`"ItemFavoriteList"`. Despite "Favorite" in that name, it's your likes. If a
list looks far too long, check which one you're reading.

## Collections aren't in the file

If you sorted Favorites into collections inside TikTok, that sorting doesn't
come with the export. None of the readers we checked found a collection key. You
get one flat list of links and dates, with no captions.

## Finding a video in the list

- Open the file in a text editor and search for `FavoriteVideoList`.
- Search for a month, like `2026-03`, to jump to favorites from around then.
- Copy a `Link` into your browser to open the video.

If the date is all you remember, the
[guide to finding a TikTok you saved](/blog/find-a-saved-tiktok) goes further.

## The developer route

TikTok also has a Data Portability API that lists Favorite Videos with a date
and a link. It needs a developer app that TikTok has approved. We couldn't load
its documentation page, so we can't confirm the rest. For most people, the file
is the way.

## If something's missing

Check [what to do when your export is empty](/blog/saved-posts-export-is-empty).
The [export guide for every app](/blog/export-your-saved-posts) covers the
others, including
[Instagram saved posts and collections](/blog/export-instagram-saved-posts).

Importing this file as your old saves is coming to Snipple, and it will never
ask for your TikTok password. The [FAQ](/docs/faq) lists the apps it works with.

## What this is based on

We have not opened a real TikTok export. This comes from three open-source tools
that read the file, and a search result for TikTok's developer page, checked on
2026-12-14. Menu names change, so if yours differ, search TikTok's settings for
the words used here.

- [tiktok-save](https://github.com/samirelanduk/tiktok-save) (`save.py`)
- [ATP](https://github.com/skrepkaq/ATP) (`atp/video_import.py`)
- [RLEAPP](https://github.com/abrignoni/RLEAPP) (`tikTokArchiveJson.py`)
- [TikTok Data Portability data types](https://developers.tiktok.com/doc/data-portability-data-types)
  (seen only through a search result)
