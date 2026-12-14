---
title: How to export your YouTube Watch later and playlists
description:
  Get your YouTube Watch later and playlists out through Google Takeout, and
  turn the video IDs it gives you into links you can open.
date: 2026-12-14
updated: 2026-12-14
cluster: export
intent: task
infoGain:
  The exact CSV columns Google Takeout writes for each playlist, and which saved
  lists are confirmed to be in the export and which are not.
---

Use Google Takeout: choose YouTube and YouTube Music, and include playlists. You
get one CSV file per playlist, Watch later included, with each video's ID and
when you added it, but no titles.

## Steps

1. Go to takeout.google.com.
2. Choose **YouTube and YouTube Music**, and make sure **playlists** are part of
   it.
3. Ask for the export and wait. Reports say minutes to hours, and longer for big
   accounts; we couldn't confirm a figure.

It's free.

## The files

- One CSV per playlist, named after it, like `Watch later-videos.csv`.
- A `playlists.csv` index with each playlist's title, id, visibility and
  timestamps.

Guides put these in `Takeout/YouTube and YouTube Music/playlists/`. That folder
name isn't confirmed.

## The two columns

Each playlist file starts with this header:

```
Video ID,Playlist Video Creation Timestamp
```

The timestamp is when the video was added to the playlist, in ISO 8601 format.
Google's own Data Portability schema lists the same two fields, and two
open-source tools read them this way, so we're confident here.

One tool notes that the header names may be translated in non-English exports.
That isn't confirmed. Older exports used JSON (`playlists.json`), according to
one guide; current ones are CSV.

## Turning an ID into a link

There's no title, so build the link yourself. Open the CSV in a spreadsheet.
With the IDs in column A, put this in an empty column and fill it down:

```
="https://www.youtube.com/watch?v="&A2
```

Each cell becomes a link you can open. Sort by the timestamp column to see the
videos you added around a given time.

## Which lists are in the export

| List                                  | In the export?                                                     |
| ------------------------------------- | ------------------------------------------------------------------ |
| Watch later                           | Yes, in its own file                                               |
| Playlists you created                 | Yes                                                                |
| Liked videos                          | Not confirmed; the file name is unknown                            |
| Playlists you saved from other people | Probably not; Google's schema describes "playlists you've created" |

If a list you need isn't there, see
[what to check when your export is empty](/blog/saved-posts-export-is-empty).

## Finding one video

The file can tell you when you added a video, not what it was about. To narrow a
long Watch later list down, see
[how to find a YouTube video you saved](/blog/find-a-saved-youtube-video). For
other apps, the [export guide for every platform](/blog/export-your-saved-posts)
has a table, and [TikTok Favorites](/blog/export-tiktok-favorites) works in a
similar way: links and dates only.

Importing your YouTube saves from this export is coming to Snipple, and it will
never ask for your Google password. The [FAQ](/docs/faq) lists the apps it works
with.

## What this is based on

We have not opened a real Takeout export. This comes from Google's Data
Portability schema and two open-source tools that read Takeout files, checked on
2026-12-14. Menu names change, so if yours differ, search Takeout's list for the
words used here.

- [Google Data Portability schema for YouTube](https://developers.google.com/data-portability/schema-reference/youtube)
- [patina](https://github.com/jzbz/patina) (`src/youtube/takeout.rs`)
- [omniget](https://github.com/tonhowtf/omniget)
