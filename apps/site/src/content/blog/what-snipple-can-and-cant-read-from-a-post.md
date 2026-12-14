---
title: What Snipple can and can't read from a saved post
description:
  Which saved posts Snipple can read, which stay a bare link, and what you still
  keep when it can't, for anyone deciding where to keep their saves.
date: 2026-12-14
updated: 2026-12-14
cluster: privacy
intent: learn
infoGain:
  A case-by-case account of which posts Snipple can read and which come back as
  a bare link, and what you keep in each case, drawn from our FAQ and plans.
---

Snipple reads what a public post shows: it listens to the video and keeps what
was said. When a post is deleted, private or behind a login, it can't read it.
Snipple is being built to keep the link and anything you added in that case.

## What Snipple gets when you share a post

When you share a post to Snipple, it gets the link and any text the app puts in
the share. It never asks for your password and never logs in to your apps. So it
sees a post the way someone without your account would.

That one fact decides most of what follows. If a stranger could open the post,
Snipple can usually read it. If only you can, because you're logged in, it
can't.

## Case by case

| The post                                            | What Snipple can read                                                             | What you keep                                                                    |
| --------------------------------------------------- | --------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| A public video, shared from any app                 | It listens and keeps what was said                                                | The link, and the line that matches your search with when it was said            |
| A post Instagram puts behind a login                | Nothing; it can't fetch the post                                                  | Planned: the link, any caption from your export and your note                    |
| A private post, or one deleted before you shared it | Nothing                                                                           | Planned: the link and your note                                                  |
| A post deleted after you saved it                   | Nothing new                                                                       | The text and transcript it kept when you saved                                   |
| An old save brought in from a data export (coming)  | Planned: at first only what the export holds, then it fetches the post afterwards | Planned: if the fetch fails, the link, anything the export carried and your note |

### Posts behind a login

Sometimes Instagram puts a post behind a login, and Snipple can't fetch it. You
can still find it by the link, any caption from your export and your note. Or,
once the Snipple browser extension is out, open the post in your browser
yourself and save it with the extension, which reads what the page shows.

### Old saves from a data export

The exports Instagram, TikTok, YouTube and LinkedIn give you are mostly lists of
links. TikTok's holds a link and a date per favorite; YouTube's a video ID and
when it was added; LinkedIn's the link and saved date. Instagram's holds the
link, author and save time, and its newer layout can add a caption.

Import is coming. The plan is that an imported save starts as a link and is
filled in afterwards. Some of those fetches will fail, because the post was
deleted, made private or put behind a login. The plan is that those saves stay
in your list with what the export gave you, rather than being dropped.

## What it never does

- It never asks for your Instagram, TikTok or LinkedIn password.
- It never logs in to your apps, so it can't see what only your account can see.

[Why we use your data export, not your password](/blog/why-we-use-your-export-not-your-password)
explains why we chose this, and what it costs.

## When a post can't be read

These help with or without Snipple:

- **Add a note in your own words** when you save. "Pasta place near the station"
  is enough to find it later.
- **Copy the part you need while it still opens.** A recipe, a place, a tip:
  paste it into your note.
- **Ask for your export with the full date range.** On Instagram, choose All
  time; the default leaves out older saves.

Why posts go dark in the first place is in
[why a saved post stops opening](/blog/why-a-saved-post-stops-opening). For the
other ways apps bring in old saves, see
[how save apps get your old saves in](/blog/how-save-apps-get-your-old-saves).

## Where Snipple fits

Snipple works with any app you can share a link from: Instagram, TikTok,
YouTube, Reddit, X, LinkedIn, Medium and any web page. It is open source
(AGPL-3.0) and free to self-host. The [FAQ](/docs/faq) has the short answers.

## What this is based on

We have not opened a real export; this comes from our FAQ, our product plans,
and our research notes (dated 2026-12-12) on what each platform's export holds,
read from the open-source code that parses those files, checked on 2026-12-14.
Menu names change, so if yours differ, search the app's settings for the words
used here.

- [Chronicle's Instagram export reader](https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveSavesExtractor.ts)
- [An Instagram export report on the All time setting](https://github.com/therobyouknow/infrastructure/blob/main/media/download.md)
- [A TikTok export reader](https://github.com/samirelanduk/tiktok-save)
- [Google's YouTube data schema](https://developers.google.com/data-portability/schema-reference/youtube)
- [LinkedIn help: get a copy of your data](https://www.linkedin.com/help/linkedin/answer/a1339364)
