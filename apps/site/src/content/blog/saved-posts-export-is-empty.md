---
title: "Your saved posts export is empty or missing posts: what to check"
description:
  A checklist for when your Instagram, TikTok, LinkedIn, X, Reddit or YouTube
  saves file comes back empty or short, with the fix for each cause.
date: 2026-12-14
updated: 2026-12-14
cluster: export
intent: task
infoGain:
  A checklist of the documented reasons a saves export comes back empty or
  short, each tied to its source and marked as reported or from the platform's
  own help page.
---

An empty or short export usually comes from one of three things: a setting you
chose when you asked, a file layout your tool can't read, or a list the platform
doesn't export at all. Find your platform below and check each item.

Each item says where we got it: **reported** means people found it in their own
files or in open-source code, and **platform** means the platform says it
itself, on its help page or in its schema.

## Instagram

1. **Older saves are missing.** The date range defaults to the last year. In one
   person's report, the default gave 1,757 saved posts and 1 collection; All
   time gave 2,215 posts and all 15 collections. **Fix:** ask again and choose
   All time. _Reported._
2. **Your tool finds zero saves.** Instagram changed the file's layout around
   October to November 2026. Tools that only know the older keys
   (`saved_saved_media`) find nothing in newer files, and one open-source app
   has an open issue about it. **Fix:** open
   `your_instagram_activity/saved/saved_posts.json` in a text editor. If you see
   links, the file is fine and the tool is out of date. _Reported._
3. **Some posts have no save date, or aren't in `saved_posts.json`.** Posts that
   live only in a collection may have no save time, and one report says a
   collection can hold posts missing from `saved_posts.json`. In the newer
   layout, posts inside a collection carry no save time at all. **Fix:** check
   `saved_collections.json` too. _Reported._
4. **Only some of your saves are there.** The zip can arrive in several parts.
   **Fix:** wait for every part before you unzip. _Reported by one project._

The [Instagram export guide](/blog/export-instagram-saved-posts) shows both
layouts.

## TikTok

5. **Your favorites list looks wrong or far too long.** Likes and favorites sit
   side by side: favorites under `"Favorite Videos"`, likes under `"Like List"`,
   then `"ItemFavoriteList"`. **Fix:** make sure you're reading
   `"FavoriteVideoList"`. _Reported, from three open-source readers._
6. **Your collections are missing.** TikTok's favorite collections aren't in the
   export; no reader found them. **Fix:** none in the file. You get one flat
   list. _Reported._

More in the [TikTok Favorites guide](/blog/export-tiktok-favorites).

## LinkedIn

7. **The link doesn't work.** LinkedIn says the link is valid for 72 hours.
   **Fix:** ask again. _Platform._
8. **Saved Items isn't there yet.** LinkedIn lists Saved Items in the group
   that's ready "within 48 hours", though the same page also says 24 hours.
   **Fix:** wait the full 48 hours. _Platform._

## X

9. **There are no bookmarks in your archive.** Several sources say X's official
   archive doesn't include bookmarks. One open-source reader expects a bookmarks
   file, but it may be guessing. Nobody we can cite has checked a current
   archive. Your likes are in it. **Fix:** see
   [whether you can export your X bookmarks](/blog/export-x-bookmarks).
   _Reported; disputed._

## Reddit

10. **Nothing has arrived.** Reddit says a request can take up to 30 days. Users
    report anything from minutes to weeks. **Fix:** wait. _Platform for the 30
    days; reported for the rest._
11. **There are no titles, dates or categories.** The files `saved_posts.csv`
    and `saved_comments.csv` hold only an `id` and a `permalink`, and your saved
    categories aren't exported. **Fix:** nothing is broken; open the permalinks
    to see each post. _Reported, from open-source readers._

## YouTube

12. **Liked videos or playlists you saved from others are missing.** Watch later
    and playlists you created are in Takeout. Liked videos and saved playlists
    aren't confirmed, and Google's schema describes "playlists you've created".
    **Fix:** check which CSV files you got before assuming something failed.
    _Reported, plus Google's schema (platform)._

The [YouTube export guide](/blog/export-youtube-watch-later) lists the files.

## Still stuck

The [export guide for every platform](/blog/export-your-saved-posts) has where
to ask, what format to pick and how long each one takes.

Import from Instagram, TikTok, YouTube and LinkedIn exports is coming to
Snipple, and it will never ask for your password. The [FAQ](/docs/faq) has the
details.

## What this is based on

We have not opened a real export. This comes from the platforms' own help pages
where we could read them, and from open-source code that reads these files and
the issues people filed against it, checked on 2026-12-14. Menu names change, so
if yours differ, search the app's settings for the words used here.

- Instagram:
  [the All time report](https://github.com/therobyouknow/infrastructure/blob/main/media/download.md),
  [beryl issue 337](https://github.com/zalimeni/beryl/issues/337),
  [reelbox issue 39](https://github.com/fridavbg/reelbox/issues/39),
  [Chronicle's reader](https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveSavesExtractor.ts)
- TikTok: [tiktok-save](https://github.com/samirelanduk/tiktok-save),
  [ATP](https://github.com/skrepkaq/ATP),
  [RLEAPP](https://github.com/abrignoni/RLEAPP)
- [LinkedIn help: get a copy of your data](https://www.linkedin.com/help/linkedin/answer/a1339364)
- X: [tweetxvault](https://pypi.org/project/tweetxvault/0.2.1/),
  [MindWeave](https://github.com/abhid1234/MindWeave)
- Reddit: [RLEAPP](https://github.com/abrignoni/RLEAPP),
  [libreget](https://github.com/OpenSelena/libreget)
- YouTube:
  [Google Data Portability schema](https://developers.google.com/data-portability/schema-reference/youtube),
  [patina](https://github.com/jzbz/patina)
