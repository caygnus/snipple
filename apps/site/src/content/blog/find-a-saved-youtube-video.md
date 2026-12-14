---
title: How to find a YouTube video you saved
description:
  Find a video in your YouTube Watch later or playlists with Google Takeout,
  turn each video ID into a link, and know which lists the export covers.
date: 2026-12-14
updated: 2026-12-14
cluster: find
intent: task
infoGain:
  How to turn a Google Takeout video ID into a link, and which saved lists
  Takeout includes and which it may not.
---

Export your playlists with Google Takeout, open the file for the list you saved
it to (Watch later has its own), sort by the time each video was added, and turn
each video ID into a link. The file has no titles, so you open links to see
which video is which.

## What Takeout gives you

Takeout writes one CSV file per playlist, named after the playlist, for example
`Watch later-videos.csv`. A separate `playlists.csv` lists your playlists with
their title, id, visibility and timestamps.

Each playlist file has two columns:

```
Video ID,Playlist Video Creation Timestamp
```

The first is YouTube's id for the video. The second is when the video was added
to that playlist, written year first (ISO 8601). There is no title, no channel
name and no description.

## Which lists are in it

| List                                  | In the export?                                                            |
| ------------------------------------- | ------------------------------------------------------------------------- |
| Watch later                           | Yes, in its own file                                                      |
| Playlists you created                 | Yes, one file each                                                        |
| Liked videos                          | Not confirmed. It may come as a file named like `Liked videos-videos.csv` |
| Playlists you saved from other people | Probably not. Google's own description covers "playlists you've created"  |

If you saved the video to a list that isn't in your export, this route won't
find it.

## Steps

### 1. Ask Google Takeout for your playlists

Go to takeout.google.com, choose **YouTube and YouTube Music**, and in its
options choose **playlists**. It's free. How long it takes is not confirmed;
reports say minutes to hours, and up to days for large accounts.

### 2. Open the playlist file

Unzip the export and find the playlist files. Guides put them in a folder like
`Takeout/YouTube and YouTube Music/playlists/`, but we could not confirm the
exact name. Open the one for the list you think you saved to in a spreadsheet
app, such as Google Sheets, Excel or Numbers.

If your account isn't in English, the column names may be translated. One
open-source reader notes this, but it is not confirmed.

### 3. Turn each video ID into a link

The video ID goes at the end of YouTube's standard watch link:

`https://www.youtube.com/watch?v=` followed by the ID.

In a spreadsheet, with the IDs in column A, put this in C2 and fill it down:

`="https://www.youtube.com/watch?v="&A2`

### 4. Sort by when you added it

Sort the sheet by the timestamp column. Because the times are written year
first, sorting them as text puts them in date order too. Then look at the rows
around when you think you saved it.

### 5. Open the candidates

Click through the links in that date range until you find the video.

## If it doesn't work

- **The list you used isn't there.** Liked videos and playlists saved from
  others may not be exported. Check the table above.
- **The file is JSON, not CSV.** One guide says older exports used JSON
  (`playlists.json`). Current ones are CSV.
- **The link opens an unavailable video.** It may have been deleted or made
  private.
  [Why a saved post stops opening](/blog/why-a-saved-post-stops-opening) covers
  what is left when that happens.

## The limit

The file holds a video ID and a time, nothing else. If you remember something
said in the video, the export can narrow by date and list, and then you watch.
The [guide to finding any saved reel or video](/blog/find-a-reel-you-saved)
compares this with what Instagram and TikTok give you, and
[why an app's search can't find what was said](/blog/why-in-app-search-cant-find-what-was-said)
explains why none of them hold the spoken words. For more on the export itself,
see
[how to export your YouTube Watch later and playlists](/blog/export-youtube-watch-later).
If you saved TikToks too,
[how to find a TikTok you saved](/blog/find-a-saved-tiktok) uses the same
date-first approach.

## Where Snipple fits

Importing your YouTube export is coming to Snipple, and it will never ask for
your Google password. When you share a video to it, it listens and keeps what
was said, so later you type the line you remember and it shows the line and when
it was said. More in [the FAQ](/docs/faq).

## What this is based on

We have not opened a real Takeout export. This comes from Google's own Data
Portability schema for YouTube and the open-source code that reads Takeout
files, researched on 2026-12-12 and written up on 2026-12-14. The column names
are well supported; the Liked videos file, the folder name and the timing are
not confirmed. Menu names change, so if yours differ, search Takeout for the
words used here.

- [Google Data Portability schema for YouTube](https://developers.google.com/data-portability/schema-reference/youtube)
- [patina](https://github.com/jzbz/patina) (`src/youtube/takeout.rs`)
- [omniget](https://github.com/tonhowtf/omniget)
