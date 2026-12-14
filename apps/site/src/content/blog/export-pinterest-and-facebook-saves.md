---
title: Can you export Pinterest pins and Facebook saved items?
description:
  What Pinterest and Facebook give you when you ask for your data, what's
  confirmed and what isn't, and how to fix Facebook's garbled text.
date: 2026-12-14
updated: 2026-12-14
cluster: export
intent: learn
infoGain:
  A plain split of what is confirmed and unconfirmed about Pinterest's and
  Facebook's data files for saves, including the known garbled-text problem in
  Facebook's JSON and its fix.
---

Yes, both let you ask for a copy of your data, and Pinterest's is the easier one
to use for saves. But neither file layout is confirmed: we know where to ask,
not exactly what comes back.

## Pinterest

On Pinterest, your pins and boards are your saves, and a board works like a
folder.

- **Where to ask:** "Request your data", under **Privacy and data**. It's on the
  website only, not in the app.
- **How it arrives:** Pinterest emails you a link, sent through a file-sharing
  service called SendSafely, within 48 hours according to Pinterest's help page.
- **What's in it:** a third-party guide says JSON files for your pins and
  boards, with each pin's source link, its description and its board name. The
  file names are not confirmed.

If that guide is right, the descriptions give you words to search. Open the JSON
file in a text editor, search for a word you remember from the pin, and follow
its source link.

## Facebook

- **Where to ask:** Settings, then **Your Facebook information**, then
  **Download your information**. Choose JSON.
- **What's in it:** Facebook's data portability docs list a category called
  "Saved items and collections", so your saves are in there. We couldn't find
  the file names or what each saved item holds, so we don't know whether you get
  links, titles or both.
- **How long it takes:** not confirmed.

### Garbled text in Facebook's files

Facebook's JSON is known for mangling text that isn't plain English: accented
letters and other scripts come out as strings of odd symbols. The text isn't
lost. The fix is to re-decode it: turn each piece of text back into bytes as
Latin-1, then read those bytes as UTF-8.

## What we don't know yet

- The exact file names in both downloads.
- What each Facebook saved item carries.
- How long Facebook takes.

We'll update this post when someone checks a real export.

The
[guide to exporting saved posts from every app](/blog/export-your-saved-posts)
covers the platforms with better-known files, such as
[Instagram's saved posts and collections](/blog/export-instagram-saved-posts).
If your file comes back empty, see
[what to check when a saved posts export is empty](/blog/saved-posts-export-is-empty).

## Where Snipple fits

Snipple brings in old saves from the exports Instagram, TikTok, YouTube and
LinkedIn give you, not from these two. For anything new, it works with any app
you can share a link from, and it never asks for your password. The
[FAQ](/docs/faq) has more.

## What this is based on

We have not opened a real Pinterest or Facebook export, and we rate what we
found as low confidence. This comes from Pinterest's help page, Facebook's
developer docs and one third-party guide, read for our research on 2026-12-12
and written up on 2026-12-14. Menu names change, so if yours differ, search the
app's settings for "Request your data" or "Download your information".

- [Pinterest Help: download your Pinterest data](https://help.pinterest.com/en/article/download-your-pinterest-data)
- [Takeout Day: how to export Pinterest data (third-party)](https://takeoutday.org/guides/how-to-export-pinterest-data)
- [Facebook data portability docs](https://developers.facebook.com/docs/data-portability/deep-link-params)
