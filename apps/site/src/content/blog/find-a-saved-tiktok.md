---
title: How to find a TikTok you saved
description:
  Find a TikTok you favorited by searching TikTok's data file by date. What the
  file holds for Favorites (a link and a date) and what it leaves out.
date: 2026-12-14
updated: 2026-12-14
cluster: find
intent: task
infoGain:
  Exactly what TikTok's data file holds for Favorites (a link and a date only)
  and how to narrow candidates by the date you favorited a video.
---

Request your data from TikTok in JSON, open the file in a text editor, find the
"Favorite Videos" list and jump to the dates when you think you saved the video.
Each entry is only a date and a link, so the date is the main thing you can
narrow by.

## What the file holds for Favorites

Going by three open-source tools that read TikTok's data file, every favorite is
two fields:

- **`Date`**, written year first, then the time: `YYYY-MM-DD HH:MM:SS`. This is
  probably when you favorited the video, not when it was posted, but that is not
  confirmed. Some versions write it in lowercase, `date`.
- **`Link`**, the video's share link, which ends in `/video/` and the video's
  id. Some versions write `link`.

That is all. There is no caption, no title and no author name. If you sorted
your Favorites into collections in the app, the collection names are not in the
file either; none of the tools that read it found them.

## Steps

### 1. Request your data

In TikTok, go to **Settings**, then **Account**, then **Download your data**,
and choose **JSON**. TikTok has no official figure for how long it takes; guides
say a few days.

### 2. Open the file in a text editor

You get one JSON file. Its exact name is not confirmed. Any plain text editor or
code editor will open it.

### 3. Find the Favorites list

Search for `Favorite Videos`. TikTok has used two layouts, and the inner names
are the same in both:

- **Older:** `Likes and Favorites`, then `Favorite Videos`, then
  `FavoriteVideoList`.
- **Newer:** the file starts with `Your Activity` or `Activity`, and inside it
  you find the same `Favorite Videos` and `FavoriteVideoList`.

Watch out for the list next to it. Your likes sit under `Like List`, in a list
called `ItemFavoriteList`. Despite the name, that one is likes, not Favorites.

### 4. Jump to the right dates

Because dates are written year first, you can search for part of one. Searching
`2026-03-` takes you to saves from March 2026. If you remember it was "around
the time of that trip", search that month and the one either side.

### 5. Open the candidates

Copy each link into a browser and watch. With no caption or author in the file,
this is the slow part, so the tighter your date range, the better.

## If it doesn't work

- **The video isn't in Favorite Videos.** You may have liked it rather than
  favorited it. Check the `Like List`.
- **You remember the collection it was in.** The file doesn't say which
  collection a video was in, so search by date instead.
- **The link opens nothing.** The video may have been deleted or made private.
  [Why a saved post stops opening](/blog/why-a-saved-post-stops-opening) covers
  what is left when that happens.

## The limit

The file is a list of links with dates. It has nothing the creator said or
wrote, so if you only remember a line from the video, you can narrow by date and
then you have to watch. The
[guide to finding any saved reel or video](/blog/find-a-reel-you-saved) compares
TikTok's file with Instagram's and YouTube's, and
[how to find a saved Instagram reel](/blog/find-a-saved-instagram-reel) shows
how much more an Instagram file lets you search. For more on the file itself,
see [how to export your TikTok Favorites](/blog/export-tiktok-favorites).

## Where Snipple fits

Importing your TikTok data file is coming to Snipple, and it will never ask for
your TikTok password. When you share a TikTok to it, it listens to the video and
keeps what was said, so later you can type the line you remember and see when it
was said. More in [the FAQ](/docs/faq).

## What this is based on

We have not opened a real TikTok export. This comes from the open-source code
that reads TikTok's data file, researched on 2026-12-12 and written up on
2026-12-14. Three separate tools agree on the field names; the timing comes from
guides, not from TikTok. Menu names change, so if yours differ, search the app's
settings for the words used here.

- [tiktok-save](https://github.com/samirelanduk/tiktok-save) (`save.py`)
- [ATP](https://github.com/skrepkaq/ATP) (`atp/video_import.py`)
- [RLEAPP](https://github.com/abrignoni/RLEAPP) (`tikTokArchiveJson.py`)
