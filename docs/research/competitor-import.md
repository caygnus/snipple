# Competitor research: importing existing saved posts (2026-12-12)

Read-only web research. Vendor pages and store listings are marketing; self-reported claims are labelled. "Unverified" means I only saw it in a search snippet or a third party. No accounts were created or logged into.

## Dewey (getdewey.co)
- In: Chrome/Firefox extension; account required. Store listing and add-on permissions suggest it reads pages while you are logged in. Firefox add-on requires reddit.com and instagram.com, with optional bsky.app, x.com and substack.com. LinkedIn: not found. Exact sync mechanism is undocumented on the pages I could read.
- Content or links: vendor says bookmarks feed a dashboard, and media can be exported. Whether full text is stored is unverified.
- Problems: Chrome Web Store rating 3.1/5 from 113 ratings (Firefox 3.2/5 from 5). Review text not seen.
- Price: 7-day trial, no card (store listing). Paid price unverified; third-party sites say $149/month and a free tier, one dated 2022, so treat as unreliable.

## ContextBolt
- In: Chrome extension. Vendor says saves on X, Reddit and LinkedIn are captured automatically, and that you visit your bookmarks page once to start. LinkedIn page says it is read-only with no scraping at scale or API calls (self-reported). LinkedIn back-fill of old saves: unconfirmed.
- Content or links: vendor says it stores page text, not only the link, with a Reader view. Local-first; cloud sync is Pro and opt-in (self-reported).
- Claude: Pro includes an MCP endpoint so Claude Desktop or Cursor can search saves (vendor docs).
- Problems: none found. No independent reviews or ban reports found.
- Price: free up to 150 bookmarks, Pro about $6/month (search snippet, unverified on the pricing page; the page I fetched did not show it).

## SavedIn / AuthoredUp (LinkedIn)
- Several unrelated Chrome extensions share the name "SavedIn". The one titled "SavedIn: LinkedIn Saved Posts Search" captures posts when you use LinkedIn's own Save button, with full-text search and AI labels (store listing). Free tier 100 posts and 5 labels. Export not mentioned.
- AuthoredUp (a LinkedIn writing and analytics extension) has a Saved Posts feature. Its product page says it imports full saved history, with search by keyword or author and CSV export (vendor, unverified in practice). $19.95/month individual; $12.46 per profile per month for 3+ profiles on annual billing; free trial.
- Also exist: LinkedIn Saves Exporter (JSON, incremental, local), SavedLink (JSON/CSV), likedin.io (CSV). All page-reading extensions.
- Problems: none found for any of them. LinkedIn automation risk is the general concern, but I found no sourced ban report.

## Karakeep (code read via `gh`)
- Importers in `packages/shared/import-export/parsers.ts`: `html` (Netscape bookmarks), `pocket`, `matter`, `omnivore`, `karakeep`, `linkwarden`, `tab-session-manager`, `mymind`, `readwise-reader`, `instapaper`, `onetab`. All are file imports of another tool's export. No social-platform importer, no Instagram or X importer.
- Links only on import; page content is fetched afterwards by Karakeep's crawler. Instagram support is a recurring pain: open bug #3259 (Reels get wrong auto-tags from unrelated reader content), open #2984 (gallery-dl for galleries and multi-image posts), open #1135 (cobalt for media downloads).
- Issue #705 "Remind me of this" is open with 12 comments. Asks: a date ping or a random reminder. Maintainer asked whether push or a "reminders" page is enough; requester said push. Another user wants ntfy and "remind me in 2 days". One user wants a random bookmark like Wikipedia's random page. A community Docker app, `karakeep-random-bookmark`, exists. A contributor opened PR #1886 with UI variants; at last check it was not merged (maintainer not heard from; contributor said they were slow to finish).
- Price: free, AGPL, self-hosted.

## Linkwarden
- Importers (`apps/web/lib/api/controllers/migration/`): HTML bookmarks file, Linkwarden JSON, Omnivore, Pocket, Wallabag. All file imports; no social platforms.
- Imports create links, then archiving fetches the page. Open import bugs: description trimmed at 254 characters (#1842); XBEL, Hoarder and Hypothes.is importers requested.
- Instagram: previews of Instagram and Facebook links broke after a headless-browser switch (#1773, closed); "Instagram link are blank" (#221, closed). Evidence that archiving Instagram URLs is fragile.
- Price: free self-hosted, AGPL. Paid cloud exists; price not checked.

## Readwise / Reader
- In (X): OAuth to the Twitter API with read and write permission. Bookmark import is on by default and checks once a day. Backfill of old bookmarks runs through the Readwise browser extension and keeps original dates. Docs call bookmark import experimental and dependent on Twitter's API stability. Other routes: reply "@readwise save", or DM a tweet.
- Third-party claim, unverified: the X API only exposes about 800 most recent bookmarks, which is why backfill uses the extension.
- Content: Reader keeps the full tweet or thread.
- Resurfacing: Daily Review picks highlights by weighted odds, so large sources get more picks. Each showing sharply lowers a highlight's chance of reappearing. Email can be turned off. "Mastery" is a spaced-repetition mode: decay model with half-lives of 7, 14 and 28 days for soon, later and someday. Cards with 50% recall or lower fill the second half of the review.
- Public retention or usage numbers: none found. One third-party review says 5 to 15 highlights, 2 to 3 minutes (unverified). One Product Hunt reviewer said daily was too frequent and wanted weekly.
- Price: not checked.

## Instagram data-export importers (GitHub, Product Hunt search not completed)
- `dotWee/py-ig2raindrop-cli` (3 stars, updated Nov 2026): parses `saved_posts.json` from Instagram's data export (key `saved_saved_media`, or a legacy flat list). Reads `href` and timestamp only. Dedupes by href. Also has a live sync mode using Instagram login, with optional TOTP 2FA. Maps collections to Raindrop sub-collections.
- Implication from this parser: the export gives post URLs and save timestamps and no captions or media. Content has to be fetched separately. I did not open a real export to confirm.
- Live-page tools, not export-based: `RiaDhanani/instagram-organizer` (Chrome extension reading saved collections, then AI categorising, 1 star), `gitnasr/Instagram-Saved-Posts` (self-hosted, asks for your Instagram session cookie, backs off on rate limits, resumable), `pietrocaselani/Instagram-Saved-Posts` (93 stars, credentials in a config file), plus several store extensions ("Instagram Saved Posts Exporter", "UnplugMe", "Usefooltool").
- Ban risk: the Instaloader tracker (which handles logged-in Instagram access) has open reports of account suspension, "Account PermaBanned" (#2680), a long-term-ban question (#2681), and an Instagram warning about Instaloader activity (#2555); also broken saved-post queries (#2804). These are user reports, not Meta statements.
- No Product Hunt listing for an export-file importer was found.

## Comparison

| Tool | How saves get in | Platforms | Content or links | Price | Notable problems |
|---|---|---|---|---|---|
| Dewey | Extension, account | X, Bluesky, Reddit, Instagram (permissions); LinkedIn not found | Unclear | 7-day trial; paid unverified | Store rating 3.1/5 |
| ContextBolt | Extension reads logged-in pages | X, Reddit, LinkedIn | Page text (vendor) | Free 150 saves; Pro about $6/mo (unverified) | No independent reviews |
| SavedIn / AuthoredUp | Extension; LinkedIn Save button or saved page | LinkedIn | Post text, search | SavedIn free 100 posts; AuthoredUp $19.95/mo | Many same-name listings |
| Karakeep | File import of other tools' exports | None social | Links, then crawl | Free, AGPL | Instagram crawling fragile; reminder not shipped |
| Linkwarden | File import | None social | Links, then archive | Free self-host, AGPL | Instagram previews broke once; 254-char trim |
| Readwise / Reader | X OAuth API plus extension backfill | X; others by share | Full tweet | Not checked | Experimental, X API limits (unverified) |
| ig2raindrop | Instagram export file or live login | Instagram | Links and timestamps | Free | Live mode risks login or ban |

## Resurfacing patterns
- Daily email or app review, weighted random (Readwise Daily Review). Frequency can be tuned per source; one reviewer found daily too much.
- Spaced repetition on a decay model (Readwise Mastery). Needs the user to grade cards, so it suits highlights more than whole posts.
- Date or ping reminders ("remind me in 2 days", ntfy). Asked for in Karakeep #705, still unshipped after a long wait.
- Random item ("Wikipedia random page"). Requested in #705; community-built.
- "On this day" and related-to-what-you-are-saving-now: no tool in this set documents either. Treat as untested here.
- Evidence on retention: I found none from primary sources. Readwise publishes no open rates or usage numbers. The rest is advocacy blogs and anecdotes ("write-only" backlog, demoralising growing queues). Do not treat any pattern as proven.

## What savebench should copy / avoid
- Copy: accept the official Instagram export (`saved_saved_media` in `saved_posts.json`, with a legacy flat-list fallback) as the safe default path, since it needs no login and carries no ban risk.
- Copy: treat import as links first, fetch and transcribe afterwards in a queue (Karakeep and Linkwarden both do this), and dedupe by URL.
- Avoid: asking for Instagram credentials or session cookies. Instaloader reports show suspensions, and savebench would hold the user's account. If a live path exists later, make it an opt-in browser extension and warn about the risk.
- Plan for export files carrying no captions or media: transcription and Claude summaries need a fetch step that will fail for some posts (deleted, private, blocked). Show failed items instead of dropping them, and let the user forward the post to the bot manually.
- Copy: Readwise-style weighted random digest with per-source frequency tuning and a weekly option; start with a weekly Telegram digest and a "remind me in N days" command, which directly matches the top asks in Karakeep #705.
- Copy: expose search to Claude over MCP (ContextBolt Pro does this); it fits savebench's vague-memory search.
- Avoid: building spaced-repetition grading first. It needs per-item user effort and nothing here shows people keep doing it.
- Avoid: promising retention gains. No public data exists; log digest opens and "remind me" use ourselves and decide from that.

## Sources
- https://www.getdewey.co ; https://chromewebstore.google.com/detail/dewey/occohfgiljdagdmklhpplgmcnliljmgi ; https://addons.mozilla.org/addon/dewey/
- https://contextbolt.com ; https://contextbolt.com/docs/bookmarks/ ; https://contextbolt.com/bookmarks/save-linkedin-posts/
- https://chromewebstore.google.com/detail/jmeppnbcghoinpldmikcbcdbofppenaa (SavedIn) ; https://authoredup.com/product/saved-posts ; https://authoredup.com/pricing
- https://github.com/karakeep-app/karakeep (packages/shared/import-export/parsers.ts; issues 705, 3259, 2984, 1135; PR 1886)
- https://github.com/linkwarden/linkwarden (apps/web/lib/api/controllers/migration; issues 1773, 221, 1842)
- https://docs.readwise.io/readwise/docs/faqs/reviewing-highlights ; https://docs.readwise.io/readwise/docs/importing-highlights/twitter
- https://github.com/dotWee/py-ig2raindrop-cli ; https://github.com/gitnasr/Instagram-Saved-Posts ; https://github.com/RiaDhanani/instagram-organizer ; https://github.com/pietrocaselani/Instagram-Saved-Posts
- https://github.com/instaloader/instaloader/issues/2680 , /2681 , /2555 , /2804
- Resurfacing context (advocacy, low trust): https://www.lesswrong.com/posts/JTha96WDAdrq4MeRz/spaced-repetition-for-forgetting-an-experiment-in ; https://glasp.co/articles/save-now-read-never
