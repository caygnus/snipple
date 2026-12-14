---
title: Why an app's search can't find what was said in a saved video
description:
  Each app keeps your saves as links and dates. A platform-by-platform look at
  what the exports hold, and why none include the spoken words.
date: 2026-12-14
updated: 2026-12-14
cluster: find
intent: learn
infoGain:
  A side-by-side of what each platform's own export holds for a saved post,
  showing that none of them includes the spoken words.
---

Your saved list is a list of links, mostly with a date. The words spoken in a
video are in the video's audio, not in that list, so nothing that searches the
list can find them.

The clearest view of what an app keeps about your saves is the data export it
gives you, because that file is the app's own record of them. Here is what each
one holds.

## What each platform's export holds for a save

| Platform  | What the export holds for each save                                                     | Any written text?                                                              | What was said in a video? |
| --------- | --------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ | ------------------------- |
| Instagram | Link, author's handle, save time                                                        | Only in the newer layout (reported late 2026): a caption, not always filled in | No                        |
| TikTok    | Link and date                                                                           | No                                                                             | No                        |
| YouTube   | Video ID and the time it was added                                                      | No, not even the title                                                         | No                        |
| LinkedIn  | Link and saved date                                                                     | No                                                                             | No                        |
| Reddit    | Id and link (permalink)                                                                 | No                                                                             | No                        |
| X         | Archive: disputed whether bookmarks are in it at all. Developer API: your own bookmarks | The API returns the full text of each post                                     | No                        |

Two notes on the table:

- **X is the odd one.** Several sources say X's archive has no bookmarks; one
  open-source reader assumes it does, but may be guessing. The developer API
  does return the full text of your bookmarked posts, but it needs a developer
  app and paid, pay-per-use credits. Even then, full text means what the author
  typed, not what anyone said in a video.
- **Instagram's caption is typed, too.** It helps if you remember a word from
  the post's text. It doesn't help if you remember a line the creator only said
  out loud.

## Getting what was said takes a second step

To search what was said, something has to take each saved link, open the post,
and listen to the video or read the page, then keep the words. The export
doesn't do this, and neither does a list of links.

That second step can fail:

- **The post was deleted.** The link opens nothing, and the words are gone with
  it.
- **The post was made private.** Only people the author allows can see it.
- **The post is behind a login.** Instagram sometimes puts a post behind a
  login, and then a tool that doesn't log in can't fetch it.

So the sooner the words are kept, the more of them you get. A post that is gone
by the time you try can't be listened to.

## What this means for you

- **If you remember who posted it or roughly when,** the export can help. Search
  the file for a handle, or go to the right dates. The
  [guide to finding any saved reel or video](/blog/find-a-reel-you-saved) has
  the order to try things in.
- **If you remember a word from the caption,** try Instagram's export;
  [how to find a saved Instagram reel](/blog/find-a-saved-instagram-reel) shows
  how.
- **If you only remember a line someone said,** no export will find it. Next
  time, add a one-line note to yourself when you save, with the line in your own
  words. Keep it somewhere you can search, even a notes app.

To get these files in the first place, see
[how to export your saved posts](/blog/export-your-saved-posts). For how
matching a half-remembered line can work once the words are kept, see
[how search by what was said works](/blog/how-search-by-what-was-said-works).

## Where Snipple fits

Snipple does the second step when you share a link to it: it listens to the
video and keeps what was said, and later you type what you remember and it shows
the line and when it was said. If the original post is deleted afterwards, the
text and transcript stay. Snipple is also being built to keep the link, any
caption from your export and your own note when Instagram hides a post;
[the FAQ](/docs/faq) has the details.

## What this is based on

We have not opened a real export from any of these platforms. This comes from
each platform's own help pages where we could read them, and from the
open-source code that reads these export files, researched on 2026-12-12 and
written up on 2026-12-14. Menu names and file layouts change, so if yours
differ, search the app's settings for the words used here.

- Instagram export readers and reports:
  [Chronicle](https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveSavesExtractor.ts),
  [beryl issue 337](https://github.com/zalimeni/beryl/issues/337)
- TikTok export readers:
  [tiktok-save](https://github.com/samirelanduk/tiktok-save),
  [ATP](https://github.com/skrepkaq/ATP),
  [RLEAPP](https://github.com/abrignoni/RLEAPP)
- [LinkedIn's help page on getting a copy of your data](https://www.linkedin.com/help/linkedin/answer/a1339364)
- X: [bookmarks API guide](https://docs.x.com/x-api/posts/bookmarks/integrate),
  [pricing page](https://docs.x.com/x-api/getting-started/pricing),
  [MindWeave's archive reader](https://github.com/abhid1234/MindWeave),
  [tweetxvault on the archive](https://pypi.org/project/tweetxvault/0.2.1/)
- YouTube:
  [Google Data Portability schema](https://developers.google.com/data-portability/schema-reference/youtube),
  [patina](https://github.com/jzbz/patina)
- Reddit export readers: [RLEAPP](https://github.com/abrignoni/RLEAPP),
  [libreget](https://github.com/OpenSelena/libreget)
