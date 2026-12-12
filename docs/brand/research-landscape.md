# Competitive landscape: the wider cross-platform field (2026-12-13)

Extends `docs/brand/research-narrative.md` and `docs/research/consumer-positioning.md` (the reel-saver niche). Those are not redone here.

Method: product homepages and pricing pages via fetch; Play Store listings read in the built-in browser (US store, signed out); GitHub API for stars and licences. Play "short description" = the line Play shows at the end of the About text.
[V] = seen at the linked source on 2026-12-13. [U] = unverified, third-party, or my inference.
Quotes are exact and under 15 words; where a line was longer it is cut with "...".

Corrections to the earlier docs:
- **memry is no longer iPhone-only.** It is on Play as "memry: Your Digital Memory" with 50+ installs [V](https://play.google.com/store/apps/details?id=app.memry.ai), and its site has a Google Play badge [V](https://memryai.xyz).
- **Karakeep moved to karakeep.com** (karakeep.app 301-redirects) and now sells a cloud plan at $4/mo [V](https://karakeep.com/pricing).
- **Recall moved to recall.it** (getrecall.ai 301-redirects) [V](https://www.recall.it/).

---

## 1. The field at a glance

Columns: (1) headline; (2) category frame; (3) search inside video speech / on-screen text; (4) needs your platform logins or imports official exports; (5) platforms; (6) Android app; (7) open source / self-host; (8) works in Claude/ChatGPT; (9) price.

| Product | (1) Headline | (2) Frame | (3) Speech / OCR search | (4) Logins vs exports | (5) Covers | (6) Android | (7) OSS | (8) MCP | (9) Price |
|---|---|---|---|---|---|---|---|---|---|
| Raindrop.io | "All-in-one bookmark manager" [V](https://raindrop.io) | Bookmark manager | YouTube transcripts searchable (Pro); no OCR claim [V](https://help.raindrop.io/premium-features.md) | Neither: links via share/extension; imports browser bookmarks [U] | Any web page, PDFs, YouTube | Yes, 100K+, 4.4 [V](https://play.google.com/store/apps/details?id=io.raindrop.raindropio) | Apps "open-source", service not [V](https://raindrop.io) | Yes, MCP (Pro) [V](https://raindrop.io/pro/buy) | Free unlimited; Pro ~$3/mo or $28/yr [U](https://contextbolt.com/blog/raindrop-pricing/) |
| mymind | "Remember everything. Organize nothing." [V](https://mymind.com) | AI memory / visual board | "Text Recognition" listed; no transcripts [V](https://mymind.com) | Neither | Web, images, notes | Yes, 100K+, 3.5 [V](https://play.google.com/store/apps/details?id=com.mymind.access) | No | None seen [V](https://mymind.com) | $4.99 Bookmarker, $7.99, $12.99/mo [V](https://mymind.com/pricing) |
| Karakeep | "The Bookmark Everything App" [V](https://karakeep.com/) | Bookmark manager | OCR of images yes; no video transcripts [V](https://karakeep.com/) | Neither; imports from browsers/read-later apps [V](https://play.google.com/store/apps/details?id=app.hoarder.hoardermobile) | Links, notes, images, PDFs, RSS | Yes, 10K+, 4.0 [V](https://play.google.com/store/apps/details?id=app.hoarder.hoardermobile) | AGPL-3.0, 31.2K stars, self-host [V](https://github.com/karakeep-app/karakeep) | Yes, first-party MCP [V](https://karakeep.com/) | Free 50 items; Pro $4/mo; self-host free [V](https://karakeep.com/pricing) |
| Linkwarden | "Bookmarks, Evolved" [V](https://linkwarden.app) | Bookmark manager / archiver | Full-text; no OCR or video claim [V](https://linkwarden.app/pricing) | Neither | Web pages | Yes [V](https://linkwarden.app) | AGPL-3.0, 20.7K stars [V](https://github.com/linkwarden/linkwarden) | Not mentioned [V](https://linkwarden.app) | $3/mo yearly, 14-day trial [V](https://linkwarden.app/pricing) |
| Readwise Reader | "The first read-it-later app built for power readers." [V](https://readwise.io/read) | Read-later | YouTube transcript you can highlight; whether search covers it unclear [V](https://readwise.io/read) | Neither; syncs Kindle etc. | Articles, PDFs, EPUB, YouTube, X threads, newsletters, RSS | Yes, 100K+, 4.3 [V](https://play.google.com/store/apps/details?id=com.readermobile) | No [U] | Yes, MCP [V](https://readwise.io/read) | $9.99/mo yearly; 30-day trial [V](https://readwise.io/pricing) |
| Matter | "One place for all your reading" [V](https://getmatter.com) | Read-later | Transcribes YouTube/podcasts to time-synced text; full-text search [V](https://getmatter.com) | Neither | Articles, threads, PDFs, newsletters, YouTube, podcasts | **No** (iPhone, iPad, web) [V](https://getmatter.com) | No | Not mentioned | Not on page [U] |
| Glasp | "Highlight the internet. Keep what matters." [V](https://play.google.com/store/apps/details?id=co.glasp.glaspapp) | Social highlighter / read-later | YouTube summaries "with transcripts and timestamps" [V](https://play.google.com/store/apps/details?id=co.glasp.glaspapp); search scope [U] | Neither; Kindle import [U] | Web, PDFs, YouTube, Kindle | Yes, 50K+, 3.6 [V](https://play.google.com/store/apps/details?id=co.glasp.glaspapp) | No [U] | [U] (site blocked by bot check) | Free; Pro ~$12/mo [U](https://www.g2.com/products/glasp-2022-02-10/pricing) |
| Dewey | "Save your favorite bookmarks in one place" [V](https://getdewey.co) | Bookmark manager for social | Search over bookmarks, tags, authors, notes; no video/OCR claim [V](https://getdewey.co) | **Logged-in browser extension** syncs your accounts [U](https://chromewebstore.google.com/detail/occohfgiljdagdmklhpplgmcnliljmgi) | X, LinkedIn, Bluesky, Threads, TikTok, Instagram, Reddit, Substack, Mastodon [V](https://getdewey.co) | **No app** mentioned [V](https://getdewey.co) | No | Not mentioned; RSS out [V](https://getdewey.co) | Free manual sync; Pro $10/mo or $7.5 yearly; $250 lifetime [V](https://getdewey.co/pricing) |
| Recall | "AI gave everyone the same brain" [V](https://www.recall.it/) | AI knowledge base / second brain | Summarises YouTube and podcasts; transcript search [U] | Neither | Web, YouTube, podcasts, PDFs | Yes, 100K+, 4.3 [V](https://play.google.com/store/apps/details?id=com.recall.wiki) | No | No MCP seen; chat with "GPT, Claude, Gemini" [V](https://www.recall.it/) | Free tier; paid not shown [V](https://www.recall.it/) |
| Heptabase | "AI gives you answers. Heptabase builds your worldview." [V](https://heptabase.com) | Visual knowledge base | Not claimed [V](https://heptabase.com) | Neither | Web clipper, PDFs, YouTube on whiteboards | Yes [V](https://heptabase.com) | No | Yes, MCP with 65 tools [V](https://heptabase.com) | $8.99 / $17.99 / $53.99 per mo; 7-day trial [V](https://heptabase.com/pricing) |
| Notion Web Clipper | "Save any page on the web to Notion." [V](https://notion.com/web-clipper) | Workspace / "shared brain" | No | Neither | Web pages, photos | Yes, via share sheet [V](https://www.notion.com/help/web-clipper) | No | Yes, Notion MCP [V](https://www.notion.com) | Free; Plus $10, Business $20 per seat [V](https://www.notion.com/pricing) |
| Pinterest | "Create the life you love on Pinterest" [V](https://www.pinterest.com/) | Visual board | Visual search of objects in images [V](https://www.pinterest.com/) | Neither (its own pins) | Pinterest + web pins | Yes, 1B+, 4.2 [V](https://play.google.com/store/apps/details?id=com.pinterest) | No | No [U] | Free, ads [V](https://play.google.com/store/apps/details?id=com.pinterest) |
| Google Keep | No tagline checked | Notes | "Grab image text" OCR into the note; search of it [U](https://www.techrepublic.com/article/pro-tip-transcribe-text-from-images-in-google-keep/) | Neither | Notes, links, images | Yes | No | No [U] | Free |
| Apple Notes | No tagline checked | Notes | Searches text in scans, handwriting, objects in images [V](https://support.apple.com/guide/iphone/search-notes-iphb8628c6b8/ios) | Neither | Notes, links, scans | **No** | No | No [U] | Free |
| Browser bookmarks | n/a | Bookmarks | Titles and URLs only [U] | n/a | Web | Chrome yes | Chromium/Firefox are | No | Free |
| Saved tabs (IG, X, YouTube, Reddit, LinkedIn, Medium) | n/a | In-app "Saved" | Instagram: no text search [V](https://www.kontentino.com/q-and-a/search-instagram-saved-posts/). X: keyword bookmark search on web and iOS, not Android [V, vendor blog](https://contextbolt.com/blog/search-twitter-bookmarks-without-premium/). YouTube, Reddit, LinkedIn, Medium: no useful search of saves [U] | n/a | One platform each | Yes | No | No | Free (X folders paid [U]) |

### Newer "find anything you saved" apps (not in the earlier docs)

- **Deepmark** (Chrome extension, 17 users, v0.3.2 Oct 2026): title "Search Bookmarks, X, Instagram & YouTube Saves". Claims "videos transcribed, images read", and spoken lines mid-video can match. Syncs X, Instagram and YouTube "in your own browser, as you", which means your logged-in session, while saying it never asks for passwords. Free with 50 items indexed; $10/mo or $84/yr. [V](https://chromewebstore.google.com/detail/hdlmabjgmmnjiibinocfinojajjfjdko). **This is Snipple's cross-platform speech search, on desktop, using sessions.**
- **Keepfold**: imports from "Instagram, TikTok, YouTube, Facebook and Reddit data exports", 50 per plan, packs for more [V, maker's PH page](https://www.producthunt.com/products/keepfold?launch=keepfold). **Export import is not unique to Snipple.** Search method and Android: [U].
- **magpie**: Chrome extension that syncs saved posts and collections [U](https://producthunt.com/products/magpie-14).
- **UnplugMe**: Chrome extension that reads Instagram/TikTok official exports [U](https://chromewebstore.google.com/detail/gmmigjclpkconkljpafdecolmhghmblp).
- From the earlier doc, still relevant: SavedThat (iOS, transcript search, opens "at the second it was said"), Keepster ("One search across everything you ever saved"), DeDoom ("Search the way you remember").

---

## 2. Pitch deep dive: twelve products

Format per product: 1 Hero + CTAs · 2 Section order · 3 Feature framing · 4 Proof · 5 Audience · 6 Pricing framing · 7 Play title and short description · 8 Borrow / avoid.

### 2.1 Karakeep — [V](https://karakeep.com/) unless marked

1. **Hero:** "The Bookmark Everything App". Sub: "Save links, notes, images, and PDFs in one searchable library..." then "Built for the data hoarders out there." CTAs: "Try Karakeep Cloud", "Try Demo", "View on GitHub", "Self-hosting docs".
2. **Sections:** Hero → app badges → "Save, organize, and rediscover" → "One place for all your bookmarks" → "Find it the way you remember it" → "Let AI organize your bookmarks" → "Read, highlight, and revisit" → "Automate your workflow" → "Your feeds, on autopilot" → "Curate lists together" → "Works with your AI assistant" → "Open source & self-hostable" → "Start bookmarking everything".
3. **Framing:** mostly feature-led with benefit headings. "find bookmarks by what they mean, not just the words they contain". "OCR makes text inside images and screenshots searchable".
4. **Proof:** "30k+ stars on GitHub", "150+ Contributors". GitHub API: 31,207 stars, AGPL-3.0 [V](https://github.com/karakeep-app/karakeep). No testimonials, logos or ratings on the page. Play: 4.0, 214 reviews, 10K+ [V](https://play.google.com/store/apps/details?id=app.hoarder.hoardermobile).
5. **Audience:** self-hosters and developers first: Docker command, CLI, scoped API keys, "data hoarders". A few consumer hooks (recipe search example, book-club lists). The Play package is still `app.hoarder.hoardermobile` (its old name, Hoarder).
6. **Pricing:** "Simple pricing". "Free to try in the cloud, $4 a month for serious collectors, and always free to self-host." Free 50 bookmarks; Pro $4/mo or $40/yr; self-host unlimited [V](https://karakeep.com/pricing).
7. **Play:** title "Karakeep" (Localhost Labs). Short description: "Save links, articles, notes & PDFs. AI tags them. Search everything." Long copy ends on "OPEN SOURCE, NO LOCK-IN" and "Your bookmarks should never disappear because a company shuts down." [V](https://play.google.com/store/apps/details?id=app.hoarder.hoardermobile)
8. **Borrow:** "Find it the way you remember it" as a section idea; the no-lock-in line that ties open source to a user benefit (survives a shutdown); one honest price line. **Avoid:** "hoarder" self-labelling, Docker-on-the-homepage, a 50-item free cap (a top Play complaint: "instead of limit to 50" [V]). **Blunt:** Karakeep already is an AGPL, Android, MCP, OCR, self-hostable saver. "Open source + self-host + MCP" is its pitch, not Snipple's. What it lacks: video speech, social-platform focus, everyday tone.

### 2.2 Raindrop.io — [V](https://raindrop.io) unless marked

1. **Hero:** "All-in-one bookmark manager". Sub: "Intuitive. Powerful. Runs everywhere". CTAs: "Open app", "Download app". Banner: "New: AI Assistant".
2. **Sections:** Hero → "Designed for ✐ creatives, built for {coders}" → "Organize with ease" → "See the big picture" → "Connect to your world" → "Full-text search" → "We've got your backup" → "Designed to be personal. Great for teamwork" → "Safe & secure" → "No limits. Starting from $0" → "Access even outside of the browser" → "But wait, there's more".
3. **Framing:** feature-led, short and plain. "Even if a page you've saved is taken down, you'll still have a copy of it." "Move-in or move out from Raindrop.io at any time you want."
4. **Proof:** none on the homepage (no counts, logos, reviews). Longevity only: "13 years in a business" (Play) [V](https://play.google.com/store/apps/details?id=io.raindrop.raindropio). Play: 4.4, 5.11K reviews, 100K+.
5. **Audience:** creatives and coders by name; heavy collectors (dedupe, batch edit, broken-link finder); teams. Not aimed at everyday social savers.
6. **Pricing:** "No limits. Starting from $0"; "Free to use indefinitely." Plans "Free" and "Pro" [V](https://raindrop.io/pro/buy). Pro adds AI Assistant, MCP, full-text search "including spoken words in YouTube videos", permanent copies. Price not shown to the fetcher; ~$3/mo or $28/yr [U](https://contextbolt.com/blog/raindrop-pricing/).
7. **Play:** title "Raindrop.io". Short description: "All in One Bookmark Manager". About opens "Manage bookmarks, highlights, annotations and tabs." [V](https://play.google.com/store/apps/details?id=io.raindrop.raindropio)
8. **Borrow:** the generous free tier as a message ("Starting from $0"); "move out at any time" as trust; calm, modest tone. **Avoid:** the feature-list homepage with no human moment; "bookmark manager" as a frame. **Blunt:** Raindrop already searches spoken words, but only in YouTube, only on Pro, and buried in a plan table. It also has MCP. Neither is Snipple's to claim as "first".

### 2.3 mymind — [V](https://mymind.com) unless marked

1. **Hero:** "Remember everything. Organize nothing." Sub: "All your notes bookmarks inspiration articles and images in one single, private place." CTAs: "Get the app", "SIGN UP FOR FREE", "Watch the intro".
2. **Sections:** Hero → "OUR MANIFESTO" / "The first and only extension for your real mind." → "IT JUST WORKS" / "Just save it. Artificial Intelligence takes care of the rest." → "Folders are dead. This is your personal search engine." → "YOUR PRIVATE OASIS" → feature blocks (Smart bookmarking, AI summaries, Serendipity…) → "Trusted by thinkers & doers everywhere." → "For visual minds of all kinds." → "MADE FOR DESIGNERS … MADE FOR EVERYONE".
3. **Framing:** benefit and manifesto. "No need to file it, label or even tag it." "Serendipity resurfaces forgotten things in your mind so you can keep or forget them."
4. **Proof:** no numbers or logos; review screenshots and a /reviews link. Play: 3.5, 1.14K reviews, 100K+ [V](https://play.google.com/store/apps/details?id=com.mymind.access).
5. **Audience:** "visual minds": designers, writers, marketers, researchers. Has an ADHD page. Premium creative class, not the reel crowd.
6. **Pricing:** "What kind of mind are you?" Tiers: The Bookmarker $4.99/mo; Student of Life $7.99/mo or $79/yr; Mastermind $12.99/mo or $129/yr. "We don't run ads. We don't sell your data." [V](https://mymind.com/pricing)
7. **Play:** title "mymind". Short description: "An extension for your mind." About: "Think of it like a search engine for your brain." [V](https://play.google.com/store/apps/details?id=com.mymind.access)
8. **Borrow:** the calm, opinionated voice; a two-clause headline with a twist; member-funded, no-ads line as trust. **Avoid:** "mind/brain/memory" words (users don't say them, per research-narrative §4); the luxury price; "Folders are dead" (Snipple has Auto folders). **Blunt:** "Organize nothing" and "personal search engine" are mymind's. Its 3.5 on Android shows the Android experience is a weak spot.

### 2.4 Readwise and Readwise Reader — [V](https://readwise.io), [V](https://readwise.io/read)

1. **Hero:** Readwise: "Get the most out of what you read". Sub: "Readwise makes it easy to revisit and learn from your highlights and annotations." CTA "Get Started For Free". Reader: "The first read-it-later app built for power readers." Sub: "Save everything to one place, highlight like a pro..." CTA "Get started for free".
2. **Sections (Readwise):** Books banner → hero → "Import Highlights" / "Review" / "Remember" → "Revisit your highlights" → "Remember what you read" → "Organize your ideas" → "Sync Readwise with your favorite tools" → "What our users say" → "Everything you've read, one command away" (MCP, CLI, agent skills) → "Start reading with superpowers". **Reader:** hero → "All your reading in one place." → "Powerful highlighting for power readers" → … → "Loved by founders professionals academics" → "Content overload, conquered." → FAQ.
3. **Framing:** benefit with a problem question. "what's the point if you're never going to see any of those highlights again?" Search: "Even if you only remember a single word." AI: "Every answer shows the highlights it came from."
4. **Proof:** heavy. "Rated 4.7 on the App Store"; ~14 named X testimonials (Ali Abdaal, Tiago Forte, John Carmack); Reader adds 12 named founder/professor quotes; "bootstrapped and profitable since 2017". Play: Reader 4.3, 601 reviews, 100K+ [V](https://play.google.com/store/apps/details?id=com.readermobile); Readwise Highlights 4.6, 1.3K, 100K+ [V](https://play.google.com/store/apps/details?id=com.readwise).
5. **Audience:** power readers, founders, academics, "autodidacts engineers technologists", second-brain/Obsidian users.
6. **Pricing:** Full Readwise $9.99/mo billed yearly ("Best value"); Reader only $7.99; Highlights only $7.99; Lite $5.59. 30-day free trial, no free tier [V](https://readwise.io/pricing).
7. **Play:** Reader title "Readwise Reader"; short description "Public Beta of the Readwise Reader: Save & Highlight Everything" (stale "beta" copy) [V](https://play.google.com/store/apps/details?id=com.readermobile).
8. **Borrow:** "Every answer shows the highlights it came from" is the citation idea behind Snipple's quote card, so show the source line in every result; Reader's "Even if you only remember a single word" proves the half-memory hook works in copy. **Avoid:** "power", "superpowers", founder testimonials, trial-only pricing. **Blunt:** Readwise has MCP, YouTube transcripts and a half-memory search line. It owns the reader, not the scroller.

### 2.5 Albo (website and new facts only) — [V](https://www.albo.inc)

1. **Hero:** "Actually do the things you've saved." Sub: "Turn your finds into meals, trips, and plans." CTAs: "Download Albo", "Use Albo on the web", browser extension links ("Get Albo Browse for…").
2. **Sections:** Hero (badges "Loved by 600k users", "As seen on TechCrunch") → "What Albo can do" (Bulk import, Smart collections, Snap to save, **Connect to ChatGPT & Claude**, trip/meal/book/film planners, workouts…) → "Good finds. Happy people." → "Less "saved for later." More "glad I did.""
3. **Framing:** outcome-led ("into meals, trips, and plans").
4. **Proof:** "Loved by 600k users", TechCrunch, App Store review wall. Play now 4.7, 19.7K reviews, 100K+ [V](https://play.google.com/store/apps/details?id=com.thesortdapp.sortd).
5. **Audience:** everyday savers, food/travel/lifestyle.
6. **Pricing:** not on the site. Pro roughly $14.99–$49.99/yr by region, 3-day trial [U](https://techweez.com/2026/10/09/albo-app-review/).
7. **Play:** short description "Bookmark reels & screenshots" [V].
8. **Borrow:** a single social-proof badge in the hero; a review wall in users' own words. **Avoid:** the "do the thing" frame (Albo's), the kitchen-sink feature grid. **Blunt:** Albo also connects to ChatGPT and Claude, and has a browser extension and bulk import. In our own niche, MCP and multi-surface saving are already matched by the leader.

### 2.6 Pinterest

1. **Hero:** "Create the life you love on Pinterest" [V](https://www.pinterest.com/). CTAs: "Join Pinterest for free", "I already have an account".
2. **Sections (home):** hero → "Meet the 21 biggest trends for 2027" → "Bring your favourite ideas to life" → "Search by skin tone" → "Collaborate with group boards" → "Search visually with images" → "Sign up to get your ideas" [V] (served in UK English). **About:** "Find what inspires you" → "Tune your taste" → "Bring your ideas to life" → "All in a more positive place online" [V](https://about.pinterest.com/en).
3. **Framing:** aspiration. Saving is a means: "save your favourite Pins to boards to plan your next project." Search is visual: "Search for objects within an image to find more styles you'll love."
4. **Proof:** Play 1B+, 4.2, 11.8M reviews, Editors' Choice, "#4 top free lifestyle" [V](https://play.google.com/store/apps/details?id=com.pinterest).
5. **Audience:** everyone; lifestyle, style, home, food.
6. **Pricing:** free with ads.
7. **Play:** title "Pinterest"; short description "One destination for a world of inspiration." About opens "Pinterest is a place of endless possibilities." [V]
8. **Borrow:** the verb-as-product simplicity ("save", "pin"); scene-led categories (recipes, DIY). **Avoid:** inspiration/discovery language, boards, image-first visual search, a feed. Snipple is the opposite: it finds what *you* already saw, by what was *said*, not what it looks like.

### 2.7 memry (website and new facts only)

1. **Hero:** "A memory that curates itself". Sub: "We turn your saved content into personalized memory system" (sic). CTAs: "See how it Works", App Store and Google Play badges [V](https://memryai.xyz).
2. **Sections:** Hero → "We are drowning in the saved content." → "JUST SAVE IT." (Save / Search & Share / AI summarizes / Feed evolves) → Mission ("Empower a new generation of thinkers…") → "Memry is live." [V](https://memryai.xyz)
3. **Framing:** guilt and resurfacing: "Unlike every other bookmarking tool that waits for you to come back and search, Memry comes to you." [V](https://play.google.com/store/apps/details?id=app.memry.ai)
4. **Proof:** one unsourced stat, "95% of saved content is never revisited." No reviews. Play 50+ installs; App Store 1.0 from 1 rating [V](https://apps.apple.com/us/app/id6761550397).
5. **Audience:** "a new generation of thinkers"; reel savers.
6. **Pricing:** Pro $9.99/mo or $59.99/yr [V](https://apps.apple.com/us/app/id6761550397); not on site.
7. **Play:** title "memry: Your Digital Memory"; short description "Your AI memory for saved content that actually gets revisited." Claims "transcribing video" [V](https://play.google.com/store/apps/details?id=app.memry.ai).
8. **Borrow:** nothing in tone. Note its explicit anti-search stance: it says search-based tools wait for you. That leaves "search, done right" as a clear contrast. **Avoid:** guilt, "memory", unsourced stats.

### 2.8 Dewey — [V](https://getdewey.co)

1. **Hero:** "Save your favorite bookmarks in one place". Sub: "Sync, search, and export all your bookmarks across multiple accounts". CTA "Get Started".
2. **Sections:** Hero → "All your bookmarks from any social media account" → "Order for the chaos of the web" → "Tag thousands of bookmarks in seconds" → "Export all your bookmarks" → "Automated syncing for seamless workflow" (Notion) → "Consolidate bookmarks from all your profiles" → "Send your bookmarks anywhere via RSS" → "Showcase hand-picked content collections" → "Switch between views…" → "Trusted by over 45,000 curators" → "All your social media bookmarks. All in one place".
3. **Framing:** feature-led, platform-list-led. "Lightning-fast search of every bookmark, tag, author and note."
4. **Proof:** "Trusted by over 45,000 curators"; embedded tweets; Product Hunt.
5. **Audience:** "curators", X/LinkedIn power users, ghostwriters and creators [U].
6. **Pricing:** Free (manual sync), Pro $10/mo or $7.5/mo yearly, Lifetime $250, "Export Pass" $50 for 48 hours [V](https://getdewey.co/pricing).
7. **Play:** none; no mobile app mentioned [V]. Chrome extension says X sync is capped at 800 bookmarks by the X API [U](https://chromewebstore.google.com/detail/occohfgiljdagdmklhpplgmcnliljmgi).
8. **Borrow:** the platform icon row as instant proof of "everything in one place". **Avoid:** "bookmarks", "curators", desktop-only, logged-in sync (reviews say it imported 196 of thousands [U]). **Blunt:** "All your social media bookmarks in one place" is Dewey's line. It is cross-platform text, not video.

### 2.9 Recall — [V](https://www.recall.it/)

1. **Hero:** "AI gave everyone the same brain" / "Your knowledge is your edge". Sub: "Save what matters. Write what you think..." CTA "GET STARTED".
2. **Sections:** "Why people make Recall part of their day" → "YOUR AI KNOWLEDGE BASE" → "Save anything in one click…" → "Effortlessly organized" → "Save hours every day" → "Everything you save connects to everything you already know" → "Turn your forgetting curve into a learning curve" → "The more you save, the smarter it gets" → "Install Recall on every device" → "You're safe with us".
3. **Framing:** benefit, career-edge. "Auto-tagged, connected, and visualized in a knowledge graph." "Chat with your knowledge using any model: GPT, Claude, Gemini."
4. **Proof:** "Trusted by 700,000+ professionals"; 4.7 from 464 reviews; logos (Google, NVIDIA, Stanford, Bloomberg, Microsoft); Tiago Forte, Casey Newton. Play 4.3, 419 reviews, 100K+, and says "over 500K" [V](https://play.google.com/store/apps/details?id=com.recall.wiki). The two counts differ.
5. **Audience:** professionals, students, researchers.
6. **Pricing:** free start, "No credit card required", "30 Day Refund on Paid Plans"; prices not shown.
7. **Play:** title "Recall: Save, Summarize, Chat."; short description "Answers from your knowledge in the AI model you choose. Your AI, your knowledge." [V]
8. **Borrow:** logo strip and a big user number if Snipple ever has them. **Avoid:** "brain", "knowledge", "edge", "graph". **Blunt:** "AI knowledge base" is Recall's, and it is a professional's tool.

### 2.10 Glasp (site blocked by a bot check; store pages only)

1. **Hero:** not read (glasp.co returned 403 with a challenge; not bypassed). Play hook: "Glasp turns everything you read and watch into knowledge you keep." [V](https://play.google.com/store/apps/details?id=co.glasp.glaspapp) Long-time tagline "The Social Web Highlighter" [U](https://www.capterra.com/p/250353/Glasp/).
2. **Sections:** [U].
3. **Framing:** feature bullets: "AI Summary — get the key points of any YouTube video or web page instantly" [V].
4. **Proof:** Chrome extension 500K users, 4.3 from 1K [V](https://chromewebstore.google.com/detail/glasp-pdf-web-highlighter/blillmbchncajnhkjfdnincfndboieik); Play 3.6, 306 reviews, 50K+ [V].
5. **Audience:** learners, students, readers who share highlights publicly.
6. **Pricing:** free; Pro ~$12/mo, Unlimited ~$30/mo [U](https://www.g2.com/products/glasp-2022-02-10/pricing).
7. **Play:** title "Glasp: AI Summary & Highlight"; short description "Summarize YouTube videos & articles with AI, highlight, and read later." Tagline line "Highlight the internet. Keep what matters." [V]
8. **Borrow:** little. **Avoid:** "summarize" as the lead (commodity), public/social highlighting (Snipple saves are private).

### 2.11 Heptabase (short; shows what Snipple is not) — [V](https://heptabase.com)

1. Hero "AI gives you answers. Heptabase builds your worldview." Sub "An intelligent visual knowledge base for anyone who wants to understand..." CTAs "Get started", "Start your 7-day trial".
2. Sections: Whiteboards → nested Databases → "Work with your knowledge in Claude Code, ChatGPT, Codex or Grok Bot." → "All the essentials, done right." → "Designed with the best methods for learning." → "Explore what people are making".
3. Feature-led for learners: "Break any source into cards, by hand or with AI..."
4. Proof: Product Hunt "Golden Kitty", YC and Kleiner Perkins logos; no user numbers.
5. Audience: researchers, students, founders, AI-tool users.
6. Pro $8.99, Premium $17.99, Premium+ $53.99 per month; 7-day trial [V](https://heptabase.com/pricing).
7. Play: Android app exists [V]; listing not read.
8. Shows the far end: "worldview", whiteboards, 65 MCP tools. Snipple should never sound like this.

### 2.12 Notion and its Web Clipper (short) — [V](https://www.notion.com), [V](https://notion.com/web-clipper)

1. Hero "A shared brain for your team and agents." Sub "Notion turns your team's knowledge into the context your AI is missing." CTAs "Get Notion free", "Request a demo". Clipper page: "Save any page on the web to Notion."
2. Sections: agents → "All your context, in one place." → integrations → customer logos → "Join the new way of working."
3. Benefit for teams and agents. "Second brain" is not on Notion's own homepage; it lives in creator templates ("Second Brain" category) [V](https://www.notion.com/templates/category/second-brain?page=5).
4. Proof: logos (OpenAI, Figma, Nvidia…), "token usage reduced by up to 91%" via Notion MCP.
5. Audience: teams, enterprises, developers.
6. Free; Plus $10, Business $20 per seat; Enterprise custom [V](https://www.notion.com/pricing).
7. Play: not read. Clipper works through the Android share sheet, whole pages only; tags can't be added while clipping [V](https://www.notion.com/help/web-clipper).
8. Shows: "brain" has moved to *team + AI agent* context. It is a work word now.

### 2.13 Side-by-side

| Product | Category frame | Emotional promise | Tone |
|---|---|---|---|
| Karakeep | Bookmark everything | Control; nothing lost; no lock-in | Hacker-friendly, proud hoarder |
| Raindrop | Bookmark manager | Tidy, reliable, everywhere | Modest, utilitarian |
| mymind | AI memory / private mind | Calm; no filing; serendipity | Manifesto, luxury-minimal |
| Readwise / Reader | Read-later + highlights | Get smarter from what you read | Power-user, testimonial-heavy |
| Albo | Save-to-do organiser | Finally do the things you save | Upbeat, outcome, social proof |
| Pinterest | Visual inspiration boards | Create the life you love | Aspirational, mass, positive |
| memry | AI memory feed | Relief from saver's guilt | Earnest, guilt-led, thin |
| Dewey | Social bookmark manager | Order for the chaos | Feature list, creator-pro |
| Recall | AI knowledge base | Your edge vs everyone's AI | Confident, career |
| Glasp | Social highlighter + summaries | Learn more, share it | Student, feature bullets |
| Heptabase | Visual knowledge base | Build your worldview | Intellectual |
| Notion | Shared brain for teams + agents | Give your AI context | Enterprise |

**Where Snipple can sound different from all twelve** [U, my reading]:
- **Nobody leads with a moment.** All twelve lead with a category or a lifestyle. None opens on the scene of half-remembering a line from a video ("the guy who said compound interest is…"). Snipple can lead with a typed half-memory and a quote card answering it.
- **Nobody speaks in heard words.** Their nouns are bookmarks, highlights, knowledge, mind, ideas, inspiration. Snipple's noun is what someone *said*. "Listen" and "said" appear in no headline.
- **Nobody is plain and everyday at once.** The plain ones (Raindrop, Dewey) are utilitarian and pro; the everyday ones (Albo, Pinterest) are aspirational. Snipple can be plain, warm and a little wry, without "power", "brain", "edge", "do it" or "hoard".
- **Nobody makes open source a consumer promise.** Karakeep says it to self-hosters. Snipple can say what it means to a normal person: your saves can't be taken away or locked in.

---

## 3. Answers

### (a) Crowded and worn-out frames

- **Bookmark manager: crowded and dated.** Raindrop ("All-in-one bookmark manager"), Karakeep ("The Bookmark Everything App"), Linkwarden ("Bookmarks, Evolved"), Dewey, browser bookmarks. Users of reel apps don't say "bookmark" (research-narrative §4). Avoid.
- **Second brain / knowledge base: worn out and professional.** Recall ("AI knowledge base"), Heptabase ("visual knowledge base"), Notion ("shared brain"), Fabric ("Your second brain"), and endless Notion templates. It now means work and AI agents. Avoid.
- **AI memory / mind: crowded and owned.** mymind owns the calm version; memry, Memry.AI, MemRa, Memeory and Recall crowd the rest. Users don't say "memory". Avoid.
- **Read-later: shrinking.** Pocket shut down in July 2025; Matter is iOS-only and has slowed [U](https://dev.to/fisher_shenfisher_1c32/matter-app-alternative-2026-6-read-later-apps-compared-after-matter-stopped-updating-11m0); Readwise holds the power end. Wrong for video anyway.
- **Visual board: Pinterest's, outright.**
- **"Search the way you remember": crowded in copy, not owned.** Karakeep ("Find it the way you remember it"), Readwise Reader ("Even if you only remember a single word"), DeDoom ("Search the way you remember"), mymind ("personal search engine"). A copy device, not a position.
- **"All your saves in one place": crowded.** Dewey, Keepster, Mediawallet, mymind, Matter all say "one place".

### (b) What Snipple can own, ranked

Ranked by meaning to non-technical users × defensibility. Blunt status first.

1. **Search what was said in videos, across Instagram, TikTok and YouTube, on Android.**
   Status: **contested at the margins, unowned at scale.** Raindrop does it for YouTube only, on Pro, buried in a plan table. Matter and Glasp transcribe YouTube but are reading tools (Matter has no Android). memry claims "transcribing video" (50+ installs). Deepmark does it across X, Instagram and YouTube, but as a Chrome extension with 17 users, using your session. SavedThat does it on iOS with ~1 rating.
   Meaning: **high**. It names a real moment: you remember the words, not the title.
   Defensibility: **medium**. Speech-to-text is commodity; the edge is doing it well on short social video, on Android, in a pitch no one with scale has made. It's a lead, not a moat.
2. **Show the matched spoken line (the quote card).**
   Status: **unclaimed as a hero proof.** The nearest are Readwise ("Every answer shows the highlights it came from", for text) and SavedThat (jumps to the second).
   Meaning: **high**. It is the visible proof of #1 and builds trust instantly.
   Defensibility: **low–medium**. Easy to copy, but whoever makes it the signature image first owns the memory of it. Pair it with #1 every time.
3. **Open source, as a consumer promise ("your saves can't be taken away").**
   Status: **open source is taken by Karakeep and Linkwarden, but only for self-hosters.** No consumer social-saver is open source. Albo's data-loss reviews, TikReel's "My whole collection is gone", and Pocket's shutdown make the benefit real.
   Meaning: **low as a word, medium–high as the benefit** ("can't disappear, can't be held hostage, export anytime").
   Defensibility: **high**. A closed competitor can't copy it without opening up.
4. **No logins: share sheet, extension, Telegram, official exports.**
   Status: **partly taken.** Keepfold imports five platforms' official exports; UnplugMe reads exports; Deepmark says it never asks for passwords (but rides your session); Dewey syncs through a logged-in extension.
   Meaning: **medium**. Normal people don't think about it until asked for their Instagram password; then it matters a lot.
   Defensibility: **medium**. A principle others won't adopt because session-scraping is easier. Best used as a trust line, not a headline.
5. **Find by half-memory.**
   Status: **taken in copy** (Karakeep, Readwise, DeDoom, Keepster, mymind).
   Meaning: **high**. Defensibility: **none**. Keep "half remember" in the tagline because it is the user's moment, but it only becomes Snipple's when it's tied to *spoken words* (#1).
6. **MCP (Claude and ChatGPT can search your saves).**
   Status: **taken and table stakes.** Raindrop, Readwise, Karakeep, Heptabase, Notion, and Albo ("Connect to ChatGPT & Claude").
   Meaning: **low** for everyday people. Defensibility: **none**. A footnote for the developer and self-host audience only.

Net: **#1 + #2 together** are the only claim no product with real installs makes. #3 is the most defensible support. #4–#6 are proof or footnotes.

### (c) Positioning territories

**T1. "Search what was said" (recommended lead)**
- Frame: a search box for the videos you saved. Not a bookmark manager or a memory app.
- Enemy: search that only reads titles and captions, and Saved tabs with no search at all.
- Promise: type the bit you remember hearing; the video comes back with that line.
- Proof: the quote card, a vague query with the spoken line highlighted. Works on Instagram, TikTok and YouTube saves.
- Pitch: **"Remember what they said? That's enough to find it."**
- Risk: Instagram adding search to Saved weakens "Saved has no search", not "what was said".

**T2. "One search for every Saved tab"**
- Frame: the search bar your Saved tabs never had.
- Enemy: six apps, six Saved tabs, none of them searchable (Instagram none; X keyword-only, not on Android).
- Promise: one box finds a save from any app.
- Proof: one query returning a reel, a Reddit thread and a YouTube video side by side, with platform icons.
- Pitch: **"Instagram, TikTok, YouTube, Reddit. One search box."**
- Risk: wording collides with Dewey ("All your social media bookmarks. All in one place") and Keepster ("One search across everything you ever saved"). Only works if the video speech proof is in the same frame. Best as T1's second beat.

**T3. "Your saves, yours for good"**
- Frame: an open home for your saves.
- Enemy: lock-in and loss. Apps that vanish (Pocket), apps that eat your library (Albo, TikReel reviews), and apps that ask for your Instagram password.
- Promise: nothing you save can be lost to a shutdown, a paywall or a ban; you can take it all with you.
- Proof: AGPL, export anytime, self-host option, no logins ever (share sheet and official exports).
- Pitch: **"Save from any app. We never ask for your password, and we can't lock you in."**
- Risk: Karakeep already says "Open source, no lock-in"; Raindrop says "move out at any time". Strong support, weak lead for everyday users.

**T4. "For chronic savers, no guilt"**
- Frame: a place for people who save everything.
- Enemy: productivity guilt. Apps that tell you to "actually do it" (Albo) or that you're "drowning" (memry).
- Promise: save as much as you like; when you need it, it's there, and once a week we show you what you kept.
- Proof: Auto folders with no filing, the weekly roundup, and a fair free tier.
- Pitch: **"Save all you want. Finding it is our job."**
- Risk: the calm, no-guilt voice is mymind's ("Organize nothing"); the weekly roundup is SaveStack's. Good as tone, thin as a position alone.

**Recommendation** [U]: lead with **T1**, use **T2** as the "works everywhere" beat, **T3** as the trust beat, and **T4** as the voice. MCP and self-hosting go to a separate developer page.

---

## 4. Gaps

- glasp.co, its pricing page and section order were not read (bot challenge, not bypassed).
- Prices not confirmed on official pages: Raindrop Pro, Albo, Recall, Glasp, Matter.
- Whether Readwise Reader and Recall search *inside* transcripts was not confirmed.
- Keepfold's platforms (Android?) and search method, and Dewey's sync mechanism, are unconfirmed.
- YouTube, Reddit, LinkedIn and Medium Saved-tab search behaviour is from memory [U]; check on a phone before using "no search" in copy.
- Heptabase and Notion Play listings, and Google Keep/Apple Notes taglines, not read (low priority).
