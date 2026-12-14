---
title: Why a saved post stops opening, and how to keep what it said
description:
  Why saved reels and posts stop opening (deleted, private, behind a login) and
  what you can still keep, for anyone whose saved list is all links.
date: 2026-12-14
updated: 2026-12-14
cluster: save-once
intent: learn
infoGain:
  The documented reasons a saved link goes dead or can't be read, tied to
  platform export contents and open-source issue reports, with what survives in
  each case.
---

A saved list holds a link, not the post. When the author deletes the post, makes
it private, or the app puts it behind a login, the link opens nothing, and the
words go with it unless you kept a copy somewhere else.

## What a saved list actually holds

The clearest view of what an app keeps for each save is its own data export.
Going by the open-source code that reads those files:

| App       | What the export holds for a save                                                                                      |
| --------- | --------------------------------------------------------------------------------------------------------------------- |
| Instagram | The link, the author's handle and when you saved it. A newer layout (late 2026) can add a caption, though not always. |
| TikTok    | The link and a date                                                                                                   |
| YouTube   | The video ID and when it was added to the playlist                                                                    |
| LinkedIn  | The link and the date you saved it                                                                                    |
| Reddit    | An id and a link                                                                                                      |

None of them hold the video or what was said in it. Read more in
[how to export your saved posts](/blog/export-your-saved-posts).

## Why a link stops working

### The author deleted the post

The link still points at the post, but there is nothing there. Our own search
benchmark plans for this: its protocol notes that posts get deleted or made
private, so the share of posts anyone can read drifts down over time.

### The account or post went private

Same result from the outside. The link exists, but only people the author allows
can open it.

### The app put it behind a login

Sometimes Instagram shows a post only to people who are logged in. A tool
reading the link from outside gets an empty page, even though the post still
exists.

### Tools that fetch posts break on Instagram

Apps that save a link and fetch the page later have open-source issue trackers,
and Instagram comes up again and again. These are user issue reports, not
statements from Instagram:

- In Karakeep, open issue #3259 reports reels getting the wrong automatic tags,
  taken from unrelated page content.
- In Linkwarden, issue #1773 reports that previews of Instagram and Facebook
  links broke after a change in how pages are fetched, and issue #221 is titled
  "Instagram link are blank". Both are now closed.

If a post can't be read when it is saved, its words were never kept in the first
place.

## What survives

When a post stops opening, here is what you can still have:

- **The link**, in your export or wherever you copied it. It won't open, but it
  tells you which post it was.
- **A caption, sometimes.** Only Instagram's newer export layout carries one,
  and not for every post.
- **Your own note**, if you wrote one.

What does not survive is anything you never copied: what was said, what was
shown, and the caption if your export didn't have it.

## How to keep what it said

None of this needs a special app:

1. **Write one line when you save.** Why you saved it, in your words: "pasta
   place near the station, the one with the garlic trick". Put it in a notes app
   with the link.
2. **Copy the part you care about.** If it's a recipe, a place name or a tip,
   paste the caption or type the line into your note while the post still opens.
3. **Ask for your export now and then.** It gives you the links, and on
   Instagram's newer layout, captions too. On Instagram choose All time, because
   the default date range leaves out older saves. The steps are in
   [how to export your Instagram saved posts](/blog/export-instagram-saved-posts).

## Where Snipple fits

Snipple listens to a video when you share its link and keeps what was said, so
the text and transcript stay even if the original post is deleted. Snipple is
being built so that when Instagram hides a post, it keeps the link, any caption
from your export and your own note.
[What Snipple can and can't read from a post](/blog/what-snipple-can-and-cant-read-from-a-post)
has the details, and the [FAQ](/docs/faq) answers the rest. For how other apps
handle old saves, see
[how save apps get your old saves in](/blog/how-save-apps-get-your-old-saves).

## What this is based on

We have not opened a real export or tested these apps. This comes from our
research notes (dated 2026-12-12) on what each platform's data export holds,
read from the open-source code that parses those files, plus public issue
trackers, checked on 2026-12-14. Menu names change, so if yours differ, search
the app's settings for the words used here.

- [Karakeep on GitHub](https://github.com/karakeep-app/karakeep) (issue #3259)
- [Linkwarden on GitHub](https://github.com/linkwarden/linkwarden) (issues #1773
  and #221)
- [Chronicle's Instagram export reader](https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveSavesExtractor.ts)
- [An Instagram export report on the All time setting](https://github.com/therobyouknow/infrastructure/blob/main/media/download.md)
- [LinkedIn help: get a copy of your data](https://www.linkedin.com/help/linkedin/answer/a1339364)
- [Google's YouTube data schema](https://developers.google.com/data-portability/schema-reference/youtube)
- [A TikTok export reader](https://github.com/samirelanduk/tiktok-save)
- [A Reddit export reader](https://github.com/abrignoni/RLEAPP)
