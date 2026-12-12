# Snipple voice

Snipple talks like a friend with a good memory: plain, warm, quick, sometimes a little wry. Write for someone holding a phone with one thumb.

## Tone rules

1. **Say the thing.** Short sentences, everyday words. "Saved." beats "Your item has been successfully saved."
2. **Name real things.** Reels, TikToks, videos, posts, recipes, places. Not "content", "items", "assets" or "media".
3. **Show, don't decorate.** Show a real example query ("that pasta place reel") instead of an adjective ("powerful search").
4. **The work is invisible.** Say what Snipple does ("it listens to the video when you save it"), never what powers it. Name AI only where the law or honesty needs it: the privacy policy, the data screen, the help page.
5. **Calm, not cute.** At most one light joke per screen, never in errors. No "Oops", "Yay", "Woohoo", no exclamation marks in the UI.
6. **You and your.** The reader is "you"; Snipple is "Snipple" or "we" (the team). Never "users".
7. **Don't overpromise.** "Find it by what you remember", not "never lose anything again".
8. **Sentence case** everywhere: buttons, titles, store copy.
9. **Global English.** British or American spelling is fine, but keep one per surface; avoid idioms that don't travel. Prices show the local currency and UPI where it applies.

## Words

| Use | Avoid |
|---|---|
| save, saves, your saves | snipples (never: slang risk), bookmarks, items, content |
| find, remember, half remember, type what you remember | describe (users don't say it), search query, semantic, retrieve |
| comes back, reminder, this week's roundup | resurfacing engine, spaced repetition |
| bring in your saves, import | sync your accounts, connect your Instagram (we never log in) |
| listens to, reads, notes what was said | AI-powered, smart, magic, intelligent |
| share to Snipple | download, grab, rip, save video, HD, no watermark |
| private, yours | second brain, knowledge base, PKM, digital garden |
| folder, Auto folder (filled by Snipple) | collection, board, list (architecture decision 47) |
| Snipple Plus (paid plan) | Pro Max, Premium Elite, themed tier names |
| keeps what was said, what they said in the video | archive, backup (sounds like a downloader) |
| can't find it | lost, never lose a reel (users say "lost" when an app lost their data) |
| chronic saver, your saves pile (fondly) | graveyard, hoarder (the joke is on the habit, never the user; video hooks only) |

Puns: "snip" may appear once in a while as a verb in marketing ("snip it, find it later"), never in the product UI. No "nip" puns, ever.

## Tagline

**Keep: "Find that reel. Even if you only half remember it."**

It names the object the audience knows (a reel), the frustration (half remembering) and the outcome (find), with no tech words, and it matches how users talk (research-narrative.md). I tried to beat it and didn't.

**Never shorten it to "Find that reel".** SaveStack ("Find that reel in seconds") and DeDoom ("Find it for real") use near-copies; "half remember" is the part only Snipple says.

Other lines, and where they fit:

| Line | Use it for |
|---|---|
| Half remember it. Find it anyway. | Short slots: social bio, small banners |
| Saved it, can't find it? Type what you remember. | Ads, video end card |
| Your saves, searchable by what you remember. | Website sub-heading, store screenshot |
| You remember the vibe. Snipple finds the reel. | Video hook |
| Saved isn't the same as found. | Launch post headline |
| I saved a recipe in March. It's December. | Faceless screen-recording video opener |

Sub-line under the tagline, naming the platforms: "Save reels, TikToks, YouTube videos and posts, and search what they said."

Search field placeholder: "Type what you remember".

## Sample copy

### Google Play title (30 max)

`Snipple: find saved reels` (25)

### Google Play short description (80 max)

`Save reels and videos. Find them later by typing whatever you remember.` (71)

Keep platform names out of the title and short description: Play's metadata policy is strict about other brands' names there, and "download" in any field pulls us towards the downloader crowd.

### Google Play long description

```text
You saved it because it mattered. A recipe, a café, a workout, a money tip you meant to try. Then it sank into your Saved tab with a thousand others.

Snipple keeps the reels, videos and posts you save, and finds them again from whatever you remember, the way you'd ask a friend:

"that pasta place reel"
"the stretch for lower back pain"
"the guy explaining index funds, saved around summer"

When you save something, Snipple listens to the video, not just the caption, so it can find the one you mean from something the creator said, even if you don't remember the title or who posted it.

Find it by what you remember
Type a scrap: a place, a dish, something someone said, roughly when you saved it.

Save in one tap
Share any reel, TikTok, YouTube video or post to Snipple from your share menu. Snipple files it for you.

Bring in your old saves
Instagram, TikTok and YouTube each let you export your data. Hand that file to Snipple and your old saves are searchable in minutes. We never ask for your passwords.

It comes back when it matters
A short weekly roundup of things you saved and forgot, and a reminder on anything you want to come back to.

Still there if the post is gone
If a post is deleted, your notes about it stay: the summary and what was said.

Private by default
Your saves are yours. Nothing is public unless you choose to share a folder. Snipple keeps a link to each post, not a copy of the video.

Open source
Anyone can read how Snipple works at github.com/caygnus/snipple.

Free to start, with a free plan that's actually usable. Snipple Plus gives you more saves and more reminders, priced fairly for where you live.

Snipple is made by Caygnus, an independent studio in Bengaluru.
```

Before publishing: confirm the Plus limits, and add "Works in Hindi and Marathi" only once that feature ships.

### Play Store screenshots (first three)

| # | Caption | Shows |
|---|---|---|
| 1 | Find that reel. Even if you only half remember it. | A vague search ("that pasta place near the station") and the result, with the spoken line's matched words marked in yellow |
| 2 | Save from Instagram, TikTok or YouTube in one tap | The Android share sheet with Snipple pinned, and the "Saved to Snipple" toast |
| 3 | It listens, so search finds what was said | A result card with the transcript line that matched |

Later screenshots: bring in your old saves; the weekly roundup; open source and private.

### Onboarding (first screen)

> **Find that reel. Even if you only half remember it.**
>
> Save anything from Instagram, TikTok or YouTube. Later, type whatever you remember.
>
> [ Bring in my saves ]  
> Save one post first

Second screen, after the first save, to pin Snipple in the share sheet:

> **Keep Snipple close**
>
> Next time you see something worth keeping, tap Share and pick Snipple. Pin it so it's always at the front.
>
> [ Show me how ]  
> Later

### Empty states

Library, nothing saved yet:

> **Nothing here yet**
>
> Share a reel to Snipple, or bring in the saves you already have.
>
> [ Bring in my saves ]  [ How to share ]

Search, no match:

> **Nothing matches that yet**
>
> Try another detail: a place, a dish, something someone said.

### Share-sheet toast

| Moment | Toast |
|---|---|
| Saved | Saved to Snipple · `Add a note` |
| Already saved | You saved this on 3 March · `Open` |
| Can't reach it | Couldn't save that one. Try again in a minute. · `Retry` |
| Saved offline | Saved. Snipple will finish it when you're back online. |

### Weekly digest subject line

`5 things you saved and forgot`
