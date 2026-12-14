---
title: Can you export your X bookmarks? It depends
description:
  Whether X's account archive includes your bookmarks, what the API route needs,
  and a simple way to keep the posts you care about meanwhile.
date: 2026-12-14
updated: 2026-12-14
cluster: export
intent: learn
infoGain:
  The open dispute over whether X's official archive contains bookmarks, the one
  parser that assumes it does, and what the bookmarks API returns and leaves
  out.
---

Not reliably. Several sources say X's official account archive doesn't include
bookmarks, and the one open-source tool that reads a bookmarks file from it may
be guessing. The X API can return your own bookmarks with their full text, but
it needs a developer app and paid credits.

## The archive: disputed

X lets you request an archive of your account data. Whether your bookmarks are
in it is an open question.

- **Against:** several sources, including the docs of an archive tool called
  tweetxvault, say the archive has no bookmarks.
- **For:** one open-source project, MindWeave, reads a file called
  `bookmarks.js` from the archive, expecting a post id and sometimes the post's
  text for each bookmark. Its code may have been written from a guess rather
  than from a real archive.

We found nobody who has shown a current archive with bookmarks in it. Until
someone checks a 2026 archive, treat it as unreliable for bookmarks. If you
request yours and find a `bookmarks.js` inside, you know more than the research
does.

## Likes are in the archive

Your likes are confirmed to be there, in `data/like.js`. Each like carries the
post's id, its full text and a link. So if you've been liking the posts you care
about, you have them.

## The API route

X's API has a bookmarks endpoint that returns your own bookmarks, and only
yours. To use it you need:

- a developer app on X, with prepaid credits (it's pay per use, and the prices
  change, so check X's pricing page);
- to sign in through that app as yourself.

What comes back for each bookmark is the post's id, its text and when the post
was created. What doesn't come back: when you bookmarked it, and which bookmark
folder it sits in. Older docs said the API only reaches about your 800 most
recent bookmarks; we could not confirm this.

This route is for people who are comfortable setting up a developer app. For
everyone else, the next section is more useful.

## What to do now

- **Don't keep bookmarks as your only copy.** When you bookmark something you'd
  hate to lose, also paste its link into a note or a spreadsheet with a few
  words on why you saved it. Those words are what you'll search later.
- **Likes are the confirmed part of the archive.** If you use likes to keep
  posts, check who can see your likes first. A like isn't the same as a
  bookmark.
- **If you can code,** the API is the one route confirmed to return bookmarks
  with their text.

For the other platforms, the
[guide to exporting saved posts from every app](/blog/export-your-saved-posts)
has the routes side by side. If an archive or export comes back without what you
expected, see
[what to check when a saved posts export is empty](/blog/saved-posts-export-is-empty).
[Exporting your Reddit saved posts](/blog/export-reddit-saved-posts) is the
closest case: a file exists, but it holds less than you'd hope.

## Where Snipple fits

Snipple doesn't read X archives. You can share an X post to Snipple from the X
app like any other link, and if it's a video, Snipple listens to it and keeps
what was said. It never asks for your X password; the [FAQ](/docs/faq) has more.

## What this is based on

We have not opened a real X archive or called the API. This comes from X's
developer docs, the code of one open-source archive reader and the docs of
another tool, read for our research on 2026-12-12 and written up on 2026-12-14.
X's help pages refused our reader, so we couldn't check X's own word on the
archive. Menu names change, so if yours differ, search X's settings for
"archive".

- [X API pricing](https://docs.x.com/x-api/getting-started/pricing)
- [X API bookmarks guide](https://docs.x.com/x-api/posts/bookmarks/integrate)
- [MindWeave (reads `bookmarks.js`)](https://github.com/abhid1234/MindWeave)
- [tweetxvault docs (says the archive has no bookmarks)](https://pypi.org/project/tweetxvault/0.2.1/)
