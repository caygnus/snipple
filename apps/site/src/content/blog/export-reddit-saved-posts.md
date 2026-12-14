---
title: How to export your Reddit saved posts
description:
  Get a file of the posts and comments you saved on Reddit, see the two columns
  it holds, and know why it can take weeks.
date: 2026-12-14
updated: 2026-12-14
cluster: export
intent: task
infoGain:
  The exact two columns in Reddit's saved_posts.csv and saved_comments.csv, read
  from two open-source parsers, and the wait Reddit states against what people
  report.
---

Reddit gives you your saved posts as part of a data request. You get a zip of
CSV files, and the saved ones hold only an id and a link for each post or
comment. Reddit says it can take up to 30 days.

## Where to ask

Go to `reddit.com/settings/data-request` and send the request. It's Reddit's
form for privacy-law requests (GDPR and CCPA).

## How long it takes

Reddit says up to 30 days. People report anything from a few minutes to a few
weeks. That's far longer than most platforms: LinkedIn, for comparison, says up
to 48 hours. Ask now, then forget about it for a while.

## What's in the zip

Two files matter:

- `saved_posts.csv`, the posts you saved
- `saved_comments.csv`, the comments you saved

Both have the same two columns:

```
id,permalink
```

That's all. There's no title, no date you saved it, no subreddit column and no
folder. If you sorted your saves into categories on Reddit, the categories don't
come with them.

## Using the file

The id is Reddit's own code for the post. It tells you nothing about what the
post was about. The permalink is the part you can use, because it opens the
post.

1. Open `saved_posts.csv` in a spreadsheet.
2. Add a column called "about".
3. Open the permalinks one at a time and type a few words about each one: "pasta
   water trick", "squeaky door fix".
4. Next time you're looking for something, search the "about" column.

It's slow for a long list, but you only do it once. There's no date column, so
you can't narrow by when you saved something, and we don't know whether the rows
come in the order you saved them.

Do the same for `saved_comments.csv` if you save comments too.

## The API route

Reddit's API can return your saved posts with their title, text and subreddit.
New API access needs approval from Reddit, and the terms we found come from
third-party reports we couldn't confirm. For most people, the CSV file is the
way.

If your file comes back empty or short, see
[what to check when a saved posts export is empty](/blog/saved-posts-export-is-empty).
The
[guide to exporting saved posts from every app](/blog/export-your-saved-posts)
compares Reddit with the others, and
[exporting your LinkedIn saved posts](/blog/export-linkedin-saved-posts) is a
similar file of links with a much shorter wait.

## Where Snipple fits

Snipple doesn't read Reddit's export file, but you can share any Reddit thread
to it from the Reddit app, like any other link. It never asks for your Reddit
password. The [FAQ](/docs/faq) lists which apps it works with.

## What this is based on

We have not opened a real Reddit export. This comes from the code of two
open-source tools that read Reddit's export files, plus a third-party write-up
on API access, read for our research on 2026-12-12 and written up on 2026-12-14.
Menu names change, so if yours differ, search Reddit's settings for "data
request".

- [RLEAPP (reads `saved_posts.csv` in `scripts/artifacts/reddit.py`)](https://github.com/abrignoni/RLEAPP)
- [libreget (reads Reddit's export in `reddit/gdpr.rs`)](https://github.com/OpenSelena/libreget)
- [Activepieces: Reddit API access in 2026 (third-party, not confirmed)](https://www.activepieces.com/blog/reddit-api-access-in-2026-how-to-get-started)
