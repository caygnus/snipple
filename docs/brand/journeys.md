# Snipple journeys and page map

Approved 2026-12-13. Positioning: "Saving is easy. Finding is Snipple." ([strategy.md](strategy.md)). This sits between positioning and the design language: the language has to serve every page listed here.

Sources for what is already planned: `docs/architecture.md`, `docs/plans/lane-4a-android.md` (L4A-03 to L4A-13), `lane-4b-web.md`, `lane-5-extension.md`, `lane-6-find-resurface.md`, `lane-7-billing.md`. Settled there: sign-in is Google or an email magic link (Supabase); sharing uses a translucent `ShareActivity`; import uses official export files; payments go through Dodo's hosted checkout; push has two channels, `digest` and `reminders`; deep links `snipple://item/<id>`, `snipple://digest/<id>`, `snipple://auth`.

Each review gives the head-of-design view (does it serve the positioning, is it clear, is it distinct) and the user view (Asha, 24, saves recipes, cafés and workouts on Instagram and YouTube, Android, India).

## Journeys

| # | Journey | Steps | Head of design | User | Fix |
|---|---|---|---|---|---|
| J1 | **First open and sign-up** | Play Store → Welcome → Sign in (Google one tap, or email link) → Start (bring in saves / save one post) → Pin Snipple → Find | Sign-in before any value is the classic drop-off; it's acceptable only because Google is one tap. The plan opens straight on a sign-in screen with a server row: no promise, no trust line. | "Why do I need an account? Will it read my Instagram?" | Add Welcome (promise plus "No passwords to your apps, ever") before sign-in; Google first, email link second, own-server link small at the bottom. |
| J2 | **Sign in again** (new phone, signed out) | Sign in → check-your-email (link) → Find | Fine. The failure case is a magic link opened on a laptop: PKCE fails. | "I clicked the link and nothing happened." | Check-your-email screen says "Open the link on this phone", with Resend after 30 s. |
| J3 | **Save from any app** (core loop) | Instagram Share → Snipple (overlay) → "Saved" toast → back to Instagram → (later) ready to find | The most frequent brand moment; must take under a second and never block. | "Did it work? Can I add why I saved it?" | Toast with the post's thumbnail and "Add a note"; no push when it becomes ready (noise). States: offline ("Saved. Snipple will finish it when you're back online"), not a link ("Snipple saves links; this share had none"), already saved ("You saved this on 3 Mar"), over the free limit ("Saved. Full transcript when your plan resets, or upgrade"). |
| J4 | **Bring in old saves** | Start or You → Import → pick app → how to request the export (Instagram: All time, JSON) → leave the app for hours → come back → upload the file → progress → searchable | Biggest drop-off risk: the export takes hours to days and nothing brings the person back. | "I asked Instagram for my data. Now what? I forgot." | A "Waiting for your Instagram file" card on Find, and a local reminder after 24 h ("Your Instagram file should be ready"). Upload accepts the zip from Files or Downloads. Copy says what happens: searchable by caption now, transcripts as you open them. |
| J5 | **Find** (core) | Find → type → results with the quote card → Item → open in Instagram | This is the positioning; it must open the app. The plan's home is the Library (browse first), which contradicts it. | "I only remember 'pasta' and 'station'." | Find is home. Example chips from the user's own saves. No-results state offers another angle ("Try a place, a dish, or something they said"). Filters (app, date, creator) as chips under the field, not a separate page. |
| J6 | **Ask your saves** | Find → "Ask" → answer with links to saves | A separate tab would be a second search and dilute the one action. | "Which of my saved cafés in Goa are open late?" | Ask is a mode inside Find: when the query is a question, offer "Ask your saves" above results. |
| J7 | **Come back** (digest and reminders) | Weekly push → Digest → Item; or Item → "Remind me" → push → Item | Right, and secondary (Albo owns resurfacing). | "Don't spam me." | Ask for notification permission after the first save, with the reason ("Once a week, the saves you forgot. Turn on?"). Digest day and time in You. Remind-me offers presets: tonight, Saturday, in a week, pick a date. |
| J8 | **Organise and share** | Library → a folder (Snipple files new saves into folders automatically, marked Auto; you can make your own) → publish → share link → public page `/c/<slug>` | Fine as a power feature; public pages show only title, our summary, the owner's note and a link (architecture). | "Can I send my Goa list to friends?" | Folders live in Library; Auto folders fill themselves. The public page carries the Snipple quote style and a "Made with Snipple" link, the one organic growth loop. |
| J9 | **Upgrade** | Hit the free limit → Plan sheet → Dodo checkout in the browser → back → saves finish | The limit must never lose a save; it only delays the transcript. | "What do I get? How much, in rupees?" | Plan sheet shows local price and what changes; the save itself is never blocked. Entry from the over-limit toast, item banner and You. |
| J10 | **Save and find on desktop** | Extension popup → Save this page; web app → Find, Import | The web app is where export zips are easiest to upload. | "My Instagram file downloaded on my laptop." | Web import upload is first-class; the extension popup shows "Saved" and the last 3 saves. |
| J11 | **Search from Claude or ChatGPT** | claude.ai → add Snipple connector → consent page (web) → search in chat | A trust moment: the consent page is ours. | "What can Claude see?" | Consent page in plain words: "Claude can search your saves and read them. It can't change or delete anything." |
| J12 | **Telegram** | You → Connect Telegram → code → bot | Legacy and power use. | — | Lives under You → Connect, with the AI assistants. |
| J13 | **Leave or take your data** | You → Export (JSON/CSV) → Delete account (also a public `/delete-account` page, a Play requirement) | Required, and a trust signal for an open-source app. | "Can I take my stuff with me?" | Export before delete in the same section; delete cancels the subscription (L7-08) and says so. |
| J14 | **Arrive on the website** | Ad, video or link → `snipple.caygnus.com` → Get it on Google Play | Missing from the plans: the domain root serves the web app's sign-in, so a curious visitor from a video sees a login wall. | "What is this?" | A one-page landing at the root for signed-out visitors: line, quote card, the three steps, Play badge, "Open source" footer. Signed-in visitors go to Find. |

## Page map

Android is the main client; web, extension and Telegram are listed after it. Each page has one job.

### Android

| Page | Its one job | Reached from | Key states | Head of design | User | Fix |
|---|---|---|---|---|---|---|
| **Welcome** | Earn the sign-in with the promise and one trust line | First open | — | Missing from the plan. Without it the first thing seen is a login. | "What is this, is it safe?" | Add. Line, one quote-card example, "No passwords to your apps, ever". |
| **Sign in** | Get you in: Google in one tap, or an email link | Welcome, signed-out deep link | Check your email; link opened on another device; own server | Good; "Using your own server?" must not compete. | "Just let me in." | Google button first; email second; server link last and small. |
| **Start** | Get first value in the first minute | After first sign-in | — | Missing. Without it new users land on an empty search. | "What do I do first?" | Two choices: Bring in my saves / Save one post (a 10-second demo of Share). |
| **Pin Snipple** | Teach the one habit: Share → Snipple | After the first save | Pinned / skipped | Missing. It's the activation step. | "Where do I find Snipple next time?" | Short animation of the share sheet, "Long-press Snipple, then Pin". Skippable. |
| **Find** (home) | Turn a memory into the right save | App open, tab | Empty (no saves), waiting for an import, normal, typing, results, no results, Ask answer | The plan makes Library home; swap. | "I only remember a bit." | Search-first: "What do you remember?", example chips, recent finds, waiting-for-import card. |
| **Item** | Everything Snipple knows about one save, and what to do with it | Results, Library, digest, push, App Link | Ready, processing, over limit, failed (retry), original deleted | Busy by nature (summary, transcript, place, recipe, note, remind, folder, delete). | "Show me why it matched and let me open it." | Order: quote card (why it matched) → Open in Instagram → summary → structured info (recipe, place) → transcript (collapsed) → note, remind, folder → delete last. |
| **Library** | Browse and tidy what you've saved | Tab | Empty, filtered, selecting | Fine as the second door. | "Show me all my food saves." | Titled thumbnails; filter chips (app, topic, date); select many → "Transcribe these", "Move to folder". |
| **Folder** | One group of saves, private or public; auto-filed or your own | Library | Private, public (with link) | Small but it's the share loop. | "Send my Goa list." | Publish shows the public link and a preview of what others see. |
| **Digest** | This week's forgotten saves | Weekly push, You | Latest, past weeks, nothing this week | Calm, not a feed: 5 items max. | "Show me 5, not 50." | Five cards with the quote card style, "Remind me" on each. |
| **Import** | Bring in saves from an export file | Start, You, waiting card | Choose app, how-to, waiting, uploading, processing, done, failed file | Long journey; each state needs its own copy. | "Which file? Where is it?" | Per-app steps with screenshots; accepts zip or json; progress in counts ("1,240 of 2,000"). |
| **You** | Account, plan, notifications, connections, data | Tab | Free, Plus, lapsed | A settings dump unless grouped. | "Where do I change the digest day?" | Groups: Plan and usage · Notifications · Connect (Telegram, AI assistants) · Your data (export, delete) · About (privacy, open source, server, version). |
| **Plan** (sheet) | Show what Plus changes and the local price | Over-limit toast, item banner, You | Free, Plus, payment pending | Must feel fair, not a wall. | "How much in rupees?" | Local price, what changes, "Your saves are never lost". |
| **Share overlay** | Save and get out of the way | Android Share | Saved, already saved, offline, no link, over limit, signed out | The most-seen screen; it's the brand in miniature. | "Quick." | Toast-sized, thumbnail, "Add a note"; signed out → "Sign in to save" opens the app. |

Tabs: **Find · Library · You**. Ask, filters and digest are not tabs.

### Web (`snipple.caygnus.com`)

| Page | Its one job | Note |
|---|---|---|
| Landing (signed out) | Explain Snipple and send people to Play | Missing from the plans (J14) |
| Sign in, auth callback | Get in | Same as Android |
| Find, Item | Search on desktop | Same structure as Android |
| Import upload | Upload big export zips from a laptop | First-class on web (J10) |
| Settings, billing | Same groups as You | — |
| Public folder `/c/<slug>` | Show a shared list to anyone | Server-rendered, no JS (architecture); carry the quote style and "Made with Snipple" |
| MCP consent | Say plainly what an AI assistant can do | Trust moment (J11) |
| `/privacy`, `/delete-account` | Play Store requirements | Plain pages |

### Extension and Telegram

| Surface | Its one job |
|---|---|
| Extension popup | Save this page; show "Saved" and the last 3 saves |
| Extension context menu | "Save link to Snipple" |
| Telegram bot | Forward a link to save; `/find` to search; reply when ready |

## How each journey stands out

Compared with Instagram's Saved, Albo (the leader, 100K+ Play installs), Sparkstr, DeDoom, SavedThat (iPhone) and memry (iPhone), from [research-narrative.md](research-narrative.md).

| Journey | What the others do | What only Snipple does |
|---|---|---|
| J1 First open | Albo, memry: sign up, then sort into folders or let AI sort. Downloaders ask for an Instagram login. | Opens on the promise and "No passwords to your apps, ever"; first value is one import or one share. Folders fill themselves; you never have to file. |
| J3 Save | Instagram: Save to a collection you must pick. Albo: save, then it sorts and plans. DeDoom: send the reel to an Instagram DM account. | One tap from Share, done; a toast with the post's thumbnail; Snipple files it into an Auto folder, so you never pick one. |
| J4 Import | memry: one-tap import (iPhone only). Albo imports, but a reviewer calls its import credits "predatory". | Official exports from Instagram, TikTok, YouTube and LinkedIn on Android, with a waiting state and a nudge so the gap of hours doesn't lose people. |
| J5 Find | Instagram Saved: no search at all. Albo: folders and categories first, search second. Sparkstr: search is its fourth screenshot. SavedThat: searches speech, iPhone only, a handful of ratings. | **Home is a question.** One search across every app, by whatever you remember, and the result **shows the line they said and when** (the quote card). Nobody shows the proof. |
| J6 Ask | None in the reel-saver space. | "Which Goa cafés did I save that are open late?" answered from your own saves, with links. |
| J7 Come back | Albo: daily nudges to "do" things. Duolingo-style streaks elsewhere. | A calm weekly five, and reminders only when you ask. Resurfacing is a courtesy, not the product. |
| J8 Share a list | Instagram collections are private; Albo shares in-app. | A public web page anyone can open, carrying the quote style and "Made with Snipple": the growth loop. |
| J9 Limit | GetReel: 25 saves then pay. Albo: "only save 5 videos a week for free" (a Play review). Mediawallet: INR 2,500 a year called "too costly". | **No save is ever lost or blocked**; over the limit only the transcript waits. Fair local pricing. |
| J11 Search from Claude or ChatGPT | Nobody. | Your saves inside the AI assistant you already use. |
| J12 Telegram | Nobody. | Save by forwarding to a bot, for people who live in Telegram. |
| J13 Leave | Closed apps; exports rare. | Open source, and export everything in one tap. Trust as a feature. |

The thread through all of it: every other app makes saving the product and adds organising. Snipple makes **finding** the product: the home screen asks, the result proves, and nothing needs sorting.

## What this changes in the plans

Approved by the owner on 2026-12-13 and sent to the session that owns `docs/plans/` (not edited here):

1. Home is Find, not Library (L4A-06a/b).
2. Add Welcome, Start and Pin Snipple to Android first run (L4A-03, L4A-04a–c).
3. Ask becomes a mode of Find, not its own screen (L4A-08).
4. Import gets a waiting state and a 24-hour local reminder (L4A-12).
5. Notification permission is asked after the first save, with the reason (L4A-11).
6. The web root gets a signed-out landing page (Lane 4b).
