---
title:
  How to find a reel or video you saved when you only remember what was said
description:
  What each app's saved list and data export can search (author, date, caption)
  and why none of them holds what was said in a video.
date: 2026-12-14
updated: 2026-12-14
cluster: find
intent: learn
infoGain:
  A plain map of what each app's saved list and data export can and cannot
  search, so readers know which route works for what they remember.
---

Each app keeps your saves as a list of links, usually with a date, and the data
export it gives you is that same list in a file. Neither one holds the words
spoken in the video, so if a spoken line is all you remember, the words have to
come from somewhere else.

What you can search is the author, roughly when you saved it, and on Instagram
sometimes the caption. Below is what each app's export holds, and the order to
try things in.

## What each export holds

Pick the column for the app you think you saved it on. Each row is something you
might remember.

| What you remember          | Instagram                                                               | TikTok                                                      | YouTube                                | LinkedIn            | Reddit                       |
| -------------------------- | ----------------------------------------------------------------------- | ----------------------------------------------------------- | -------------------------------------- | ------------------- | ---------------------------- |
| Who posted it              | Yes, the author's handle                                                | No                                                          | No                                     | No                  | No                           |
| Roughly when you saved it  | Yes, the save time                                                      | Yes, a date (probably when you favorited it, not confirmed) | Yes, when it was added to the playlist | Yes, the saved date | No                           |
| A word from the caption    | Only in the newer file layout, and not always filled in (not confirmed) | No                                                          | No, not even the title                 | No                  | No                           |
| What was said in the video | No                                                                      | No                                                          | No                                     | No                  | No                           |
| What you get to open       | A link                                                                  | A link                                                      | A video ID                             | A link              | An id and a link (permalink) |

Two notes on Instagram. The newer layout, reported from October and November
2026, adds a caption field. In that layout, a post you saved only into a
collection has no save time of its own.

## What to try, in order

1. **Start with the date.** If you remember roughly when you saved it (before a
   trip, last summer), go to that stretch of the file. TikTok, YouTube, LinkedIn
   and Instagram all give a date with each save. Reddit gives none.
2. **Search the file for a name or a word.** Open the export in a text editor
   and use Find. On Instagram, search the author's handle, or a word from the
   caption if your file has the newer layout. To see only reels, search for
   `/reel/`.
3. **Open the candidates.** Paste each link into a browser. YouTube gives you
   only an ID, so put it after `https://www.youtube.com/watch?v=` to make a
   link.
4. **If all you remember is a line someone said, the file won't help.** It does
   not contain what was said. You can only narrow by date and author, then watch
   the candidates one by one.

## Why the spoken line is the hard part

An export is the app's record that you saved something. It is not a copy of the
post. The words in a video live in its audio, and a caption is only what the
creator typed. To search what was said, something has to open each post, listen
to it and keep the words, while the post is still up. A post that has been
deleted, made private or put behind a login can't be read that way.

## Where Snipple fits

Snipple does that listening step. When you share a link to it, it listens to the
video and keeps what was said; later you type what you remember and it shows the
line, and when it was said. It can also bring in old saves from your Instagram,
TikTok, YouTube and LinkedIn exports, and it never asks for your password. More
in [the FAQ](/docs/faq).

## More on finding a save

- [How to find a saved Instagram reel](/blog/find-a-saved-instagram-reel):
  search your export for a handle, a caption word or `/reel/`.
- [How to find a TikTok you saved](/blog/find-a-saved-tiktok): what the
  Favorites list in TikTok's file holds, and how to narrow by date.
- [How to find a YouTube video you saved](/blog/find-a-saved-youtube-video):
  turn the video IDs in Google Takeout into links.
- [Why an app's search can't find what was said](/blog/why-in-app-search-cant-find-what-was-said):
  the same comparison, platform by platform, including X.
- [How search by what was said works](/blog/how-search-by-what-was-said-works):
  four ways to match a half-remembered line.
- [How we test search for half-remembered saves](/blog/how-we-test-search-for-half-remembered-saves):
  our test method, published before any results.
- [How to export your saved posts](/blog/export-your-saved-posts): where to ask
  for each app's export and how long it takes.

## What this is based on

We have not opened a real export. This comes from each platform's own help pages
where we could read them, and from the open-source code that reads these export
files, researched on 2026-12-12 and written up on 2026-12-14. Menu names and
file layouts change, so if yours differ, search the app's settings for the words
used here.

- LinkedIn's help page on getting a copy of your data:
  [linkedin.com/help](https://www.linkedin.com/help/linkedin/answer/a1339364)
- Google's Data Portability schema for YouTube:
  [developers.google.com](https://developers.google.com/data-portability/schema-reference/youtube)
- TikTok export readers:
  [tiktok-save](https://github.com/samirelanduk/tiktok-save),
  [ATP](https://github.com/skrepkaq/ATP),
  [RLEAPP](https://github.com/abrignoni/RLEAPP)
- YouTube Takeout readers: [patina](https://github.com/jzbz/patina),
  [omniget](https://github.com/tonhowtf/omniget)
- Reddit export readers: [RLEAPP](https://github.com/abrignoni/RLEAPP),
  [libreget](https://github.com/OpenSelena/libreget)
- Instagram export readers and reports:
  [Chronicle](https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveSavesExtractor.ts),
  [therobyouknow/infrastructure](https://github.com/therobyouknow/infrastructure/blob/main/media/download.md),
  [reelbox issue 39](https://github.com/fridavbg/reelbox/issues/39)
