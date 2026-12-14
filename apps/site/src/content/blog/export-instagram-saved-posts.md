---
title: How to export your Instagram saved posts and collections
description:
  Get every Instagram save into one file, older ones included, and know what the
  file holds before you rely on it.
date: 2026-12-14
updated: 2026-12-14
cluster: export
intent: task
infoGain:
  The two file layouts Instagram has used for saves, the All time setting that
  keeps older saves, and what is and is not in the file.
---

Ask Instagram for your information, pick your saved posts, choose JSON and set
the date range to All time. You get a zip with `saved_posts.json` and
`saved_collections.json`, which list each save's link and author, and usually
when you saved it.

## Before you start

- The file is a list of links. There are no photos or videos in it, and only
  newer files have a caption.
- Instagram's help page didn't load for us, so these steps come from third-party
  guides and from code that reads the file. Button names may differ on your
  phone.

## Steps

1. In Instagram, find **Download your information**. Searching Settings for
   those words is the quickest way.
2. Pick only your saved posts, not everything. Guides say you can choose
   categories.
3. Choose **JSON**, not HTML.
4. Set the date range to **All time**. The default is the last year. In one
   person's report from November 2026, the default gave 1,757 saved posts and 1
   collection; All time gave 2,215 posts and all 15 collections.
5. Wait for the email. Third parties report anything from minutes to 72 hours.
   The zip may come in several parts, and you need all of them.
6. Unzip it and open `your_instagram_activity/saved/`.

## What's in the two files

- `saved_posts.json` holds your saves.
- `saved_collections.json` holds your collections and the posts in each. One
  report says a collection can hold posts that are missing from
  `saved_posts.json`, so check both.

Instagram has used two layouts for these files. Which one you get depends on
when you asked.

### The older layout

Seen from 2023 to about mid 2025, and still in some 2025 files. Each save looks
like this:

```json
{
  "saved_saved_media": [
    {
      "title": "<author handle>",
      "string_map_data": {
        "Saved on": {
          "href": "https://www.instagram.com/p/<shortcode>/",
          "timestamp": 1700000000
        }
      }
    }
  ]
}
```

`title` is the author's handle, `href` is the link, and `timestamp` is when you
saved it, in seconds since 1 January 1970. There's no caption. One project notes
that keys like "Saved on" may be translated in some languages; that's not
confirmed.

Collections in this layout are one flat list: an entry with the collection's
name, then its posts, each with an "Added Time".

### The newer layout (reported October to November 2026)

The file is a plain list, and each save is a set of labels. Shortened:

```json
[
  {
    "timestamp": 1700000000,
    "media": [],
    "label_values": [
      { "label": "URL", "value": "https://www.instagram.com/reel/<code>/" },
      { "label": "Caption", "value": "..." },
      {
        "title": "Owner",
        "dict": [{ "dict": [{ "label": "Username", "value": "<handle>" }] }]
      }
    ]
  }
]
```

`timestamp` is still the save time. The author sits under Owner, then Username.
There's a Caption label, but nobody has confirmed it's always filled, and
`media` was empty in the reported shape.

In `saved_collections.json`, each entry is now a whole collection: its name,
when it was last updated, and its posts nested under Media. Those posts have
**no save time of their own**. The exact nesting comes from two open-source
readers, not from a raw file.

## Reels, photos and odd links

- The link is the only way to tell a reel from a photo: `/reel/` is a reel,
  `/p/` is a post, `/tv/` is an older video. Search the file for `/reel/` to see
  only reels.
- Some exported links carry an extra 28-character tail after the post's code.
  Keep the link exactly as exported. One reader's notes say a trimmed link may
  fail for newer or private posts.

## Reading the file yourself

- Open `saved_posts.json` in a text editor and search for an author's handle, a
  caption word or `/reel/`.
- To turn a `timestamp` into a date in a spreadsheet, put it in A2 and use
  `=A2/86400+DATE(1970,1,1)`, formatted as date and time. The result is in UTC.

## If it doesn't work

- **A tool finds zero saves.** Tools written for the older layout look for
  `saved_saved_media` and return nothing on newer files. One open-source app has
  an issue saying it "fails on the new export format" (beryl, issue 337, 22
  November 2026). Use a tool updated since, or read the file by hand.
- **Some posts have no date.** Posts that are only in a collection may have no
  save time (reelbox, issue 39).
- **Older saves are missing.** The range was left on the default. Ask again with
  All time.
- **Times in the HTML version look off.** One report says HTML times are Pacific
  time labelled "UTC". Use JSON.

More causes, for every platform, are in
[what to check when your export is empty](/blog/saved-posts-export-is-empty). To
find one reel in the file, see
[how to find a saved Instagram reel](/blog/find-a-saved-instagram-reel). Other
platforms are covered in the
[export guide for every app](/blog/export-your-saved-posts), including
[TikTok Favorites](/blog/export-tiktok-favorites).

Importing this export into Snipple is coming, and it will not need your
Instagram password. Snipple is also being built to keep the link, any caption
from your export and your own note when Instagram hides a post. The
[FAQ](/docs/faq) explains more.

## What this is based on

We have not opened a real Instagram export. This comes from open-source code
that reads these files and the issues people filed against it, checked on
2026-12-14. Menu names change, so if yours differ, search Instagram's settings
for the words used here.

- [Chronicle's saves reader](https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveSavesExtractor.ts)
  and
  [archive reader](https://github.com/chronicle-app/chronicle/blob/main/plugins/instagram/src/connectors/archive/InstagramArchiveExtractor.ts)
- [therobyouknow's notes on the date range and HTML times](https://github.com/therobyouknow/infrastructure/blob/main/media/download.md)
- [beryl issue 337](https://github.com/zalimeni/beryl/issues/337) and
  [reelbox issue 39](https://github.com/fridavbg/reelbox/issues/39)
- Older-layout readers:
  [inteligir](https://github.com/kyh/inteligir/blob/main/apps/web/src/library/import/instagram-saved.ts),
  [context-use](https://github.com/onfabric/context-use/blob/main/context_use/providers/instagram/saved/schemas.py),
  [Magpie](https://github.com/mal0ware/Magpie/blob/main/src/magpie/sources/export.py)
- [Instagram's help page](https://help.instagram.com/181231772500920) (its text
  did not load for us)
