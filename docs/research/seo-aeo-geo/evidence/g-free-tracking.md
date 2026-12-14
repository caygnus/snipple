# Track G: tracking SEO, AEO and GEO with free tools

Research date: 2026-12-14. Scope: a static Astro site served as Worker static assets behind a proxied custom domain on a Cloudflare Free or low-tier plan, with PostHog already in the app. This file skips what the brief already covers: GSC and its API (including the `generativeAi` scope), Bing AI Performance as a product, AI Crawl Control as a product, Ahrefs Webmaster Tools, Screaming Frog free, Lighthouse CI, Pagefind and the GA4 AI channel as a concept. Those come back only where this research adds a limit or a fact.

**How claims are labelled.** Each claim carries a label and a source tag `[S#]`. The source list at the end gives each source's URL, its own date (`src`) and the date I fetched it (`fetched`).
- **VERIFIED:** official docs or the vendor's own page.
- **OBSERVED:** a credible independent source, or a GitHub repo page or GitHub API record I read myself.
- **HYPOTHESIS:** my inference, not confirmed.
- **SPECULATION:** a guess.

GitHub "last push" means the `pushed_at` field from the GitHub API on 2026-12-14. It tracks closely with the last commit.

---

## 0. Big changes since most guides were written

1. **Cloudflare Logpush now works on the Free plan.** Since 2026-09-30, Logpush has been "available on Free, Pro, Business, and Enterprise plans with usage-based pricing". Each month the first 25 GB to Cloudflare destinations such as R2 is included, then $0.03/GB. External destinations also get 25 GB included, then $0.10/GB. VERIFIED [S3][S4]. The Logpush page lists all four plans as "Yes" [S2]. This is the cheapest way to get every raw request, user agent included, for a static-assets site, and it invokes no Worker. PostHog's docs still say Logpush needs Enterprise [S88]. That is stale.
2. **Reddit RSS was switched off on 2026-11-13.** Reddit also announced it will restrict Old Reddit. OBSERVED [S60]. Older guides recommend `reddit.com/search.rss?q=...`. Don't use it.
3. **The CrUX Dashboard in Looker Studio was retired at the end of November 2025.** Its replacement is CrUX Vis plus the CrUX History API. OBSERVED, seen in a Chrome blog search result [S74].
4. **Google's Custom Search JSON API is closed to new customers and shuts down on 2027-01-01.** Don't build a rank checker on it. OBSERVED, seen in a Google developers search result [S68].
5. **The "5,000 free grounded prompts a month" from Gemini is a paid-tier allowance.** It isn't a free-tier one. See §3.4.

---

## 1. AI-crawler and bot hits on our own site

### 1.1 What the Free plan already gives us, with no code

**GraphQL Analytics API, `httpRequestsAdaptiveGroups`**
- The dataset is available on every plan and keeps "at least 31 days of data on every plan". The default quota is "300 GraphQL queries over 5-minute window". VERIFIED [S1].
- Free plans can filter by `userAgent_like` (for example `"%GPTBot%"`), `requestSource: "eyeball"`, `edgeResponseStatus` and `clientRequestPath_like`. They can also group by `userAgent`, `datetimeHour` and `clientRequestHTTPHost`, and sum `edgeResponseBytes`. VERIFIED [S6].
- Two filters are not on Free. `clientRefererHost_like` is paid only, so you can't measure AI referrals through GraphQL on Free. `botDetectionIds_hasany`, the verified detection, needs Bot Management. VERIFIED [S6].
- The query window depends on the plan. Read `notOlderThan` and `maxDuration` from the GraphQL `settings` node rather than trusting a blog. VERIFIED [S1][S6].
- I couldn't confirm from the fetched pages whether `verifiedBotCategory` is a dimension of `httpRequestsAdaptiveGroups` on Free. HYPOTHESIS: run an introspection query to settle it.
- Verdict: **the best zero-cost starting point.** A weekly cron script (GitHub Actions, or one of the 5 Cron Triggers a Free account gets [S11]) can pull the counts per bot user agent per day and store them. That beats the 31-day horizon.

**Logpush HTTP requests to R2**
- It's available on Free (see §0). The `http_requests` dataset includes `ClientRequestUserAgent`, `VerifiedBotCategory` and `ClientIPClass` (`searchEngine` and similar values), with no plan restriction listed. `BotScore`, `BotTags`, `JA3Hash`, `JA4` and the detection IDs say "Available only for Bot Management customers". VERIFIED [S5].
- The page doesn't say outright that the dataset is on Free. HYPOTHESIS: the all-plans Logpush change covers it, because the changelog names no exceptions apart from Zero Trust and Workers Trace Events [S2]. Check it in the dashboard before relying on it.
- R2's free tier is 10 GB-month of storage, 1M Class A and 10M Class B operations a month, and free egress. VERIFIED [S12]. A small site's logs fit easily.
- HYPOTHESIS: Logpush and R2 may ask for a payment method on file even when usage stays inside the free allowances. The fetched pages don't say.
- Retention is whatever you keep in R2. Add a lifecycle rule.
- Verdict: **the best raw source.** It gives per-request user agent, path, status and verified-bot category without costing a Worker invocation.

**AI Crawl Control dashboard.** It's "available on all plans" [S6]. It's already known, and it's covered here only because its GraphQL examples are the templates for the queries above.

**Cloudflare Radar.** The API is free, under CC BY-NC 4.0. VERIFIED [S13]. Radar data is global and aggregated, not about our site. It's useful for context, such as the share of crawl by each AI bot, and for its bots directory, for example `radar.cloudflare.com/bots/directory/claude-searchbot` (OBSERVED in search results). It can't tell you anything about our own hits.

### 1.2 A tiny Worker logger, and why to skip it

- Static asset requests are "free and unlimited". With the default asset-first routing, a request that matches an asset never runs the Worker. VERIFIED [S7][S8].
- `run_worker_first` takes `true` or an array of route patterns, and negative patterns start with `!/`. Requests that match are "billed as Worker invocations", and on Free, once you exceed the limit they **return 429 instead of falling back to assets**. VERIFIED [S8]. The Workers Free plan allows 100,000 requests a day and 10 ms of CPU per invocation [S10].
- Workers Analytics Engine on Free allows 100,000 data points written and 10,000 read queries a day. VERIFIED [S9]. D1 Free allows 5M rows read and 100k rows written a day, with 5 GB of storage. VERIFIED [S10].
- **Verdict: don't do it.** Putting the Worker first on all HTML turns a crawler spike into 429s for real users. That trades availability for analytics. Logpush and GraphQL give the same data with no risk. The only case for it is a narrow pattern such as `/llms.txt` or `/robots.txt`, if you want a live counter. Even then, GraphQL `clientRequestPath_like` gets you there.

### 1.3 Sending bot hits to PostHog, which we already run

PostHog's Web Analytics has a **Bots tab** with categories `ai_crawler`, `ai_search`, `ai_assistant` and `search_crawler`. It classifies server-side `$http_log` events by `$raw_user_agent`. VERIFIED [S86][S87]. Its docs offer a pass-through Cloudflare Worker, which hits the invocation problem in §1.2, or a Logpush relay Worker [S88].

HYPOTHESIS: Logpush to an HTTP destination, through a small relay Worker that drops asset rows, could feed PostHog with one invocation per batch rather than per request. That's worth it only if we want bots and humans in one dashboard. The PostHog page doesn't say whether `$http_log` events are billed like other events. It recommends anonymous capture to avoid person-profile billing [S87].

### 1.4 Verifying that a bot is real: official IP lists

Spoofing a user agent is trivial. Match the IP before counting a hit as real.

| Operator | Bots | Official IP list | Label |
|---|---|---|---|
| OpenAI | GPTBot (training), OAI-SearchBot (search), ChatGPT-User (user fetch), OAI-AdsBot | `openai.com/gptbot.json`, `/searchbot.json`, `/chatgpt-user.json`, `/adsbot.json` | VERIFIED [S15] |
| Anthropic | ClaudeBot, Claude-SearchBot, Claude-User | `claude.com/crawling/bots.json` | VERIFIED, article updated 2026-11-04 [S16] |
| Perplexity | PerplexityBot (search), Perplexity-User ("generally ignores robots.txt") | `perplexity.ai/perplexitybot.json`, `/perplexity-user.json` | VERIFIED [S17] |
| Google | common crawlers, special-case crawlers, user-triggered fetchers and agents | `developers.google.com/static/crawling/ipranges/common-crawlers.json`, `special-crawlers.json`, `user-triggered-fetchers.json`, `user-triggered-fetchers-google.json`, `user-triggered-agents.json`, plus reverse then forward DNS | VERIFIED [S18] |
| Microsoft | Bingbot | `bing.com/toolbox/bingbot.json`, plus `bing.com/toolbox/verify-bingbot`, plus reverse DNS to `search.msn.com` | OBSERVED [S19] |

Anthropic notes that blocking by IP "may not" reliably opt a site out, and recommends robots.txt [S16].

**Open-source user-agent lists and log analysers**
- `ai-robots-txt/ai.robots.txt`: MIT, 4.3k stars, last push 2026-12-10. Its source of truth is `robots.json`, which it turns into robots.txt, nginx, Caddy and HAProxy rules plus a bot table. OBSERVED [S20]. It's the best maintained source of AI user-agent names.
- `monperrus/crawler-user-agents`: MIT, 1.4k stars, last push 2026-12-13. It's a JSON file of regex patterns with tags, shipped as npm, Go and PyPI packages. OBSERVED [S21]. Use it to classify Logpush rows.
- `allinurl/goaccess`: MIT, 21.2k stars, last push 2026-12-13. It takes any custom log format, JSON included, and "keeps AI crawlers ... in their own categories". OBSERVED [S22]. It can read Logpush NDJSON once you set a format string. HYPOTHESIS: the mapping is untested.
- `yaojingang/GEOInflow`: MIT, 903 stars, last push 2026-12-14. It's a self-hosted analytics stack for AI crawlers and referrals, needing Postgres, Redis, Docker and 6–8 GiB of RAM. OBSERVED [S23]. It's too heavy for a two-person team. Its catalogue of crawlers by purpose (training, search, user-triggered) is worth copying as a taxonomy.

---

## 2. Search Console data beyond 16 months

| Option | Facts | Label |
|---|---|---|
| **Search Analytics API pulled into D1, CSV or Sheets** | Free with a quota: 1,200 queries per minute per site and per user, 30M queries per day per project [S24]. `rowLimit` is 1 to 25,000, paged with `startRow`. The API "does not guarantee to return all data rows but rather top ones" [S25]. A blog post sets the ceiling at **50,000 rows per day per site per search type** [S26]. Anonymised queries are left out [S26]. The `generativeAi` scope has data from 2026-05-18 and works with `web`, `webMultimodal` and `discover` [S25]. A third-party README says that scope leaves out `query` and `position`. | VERIFIED; the last point OBSERVED [S33] |
| **BigQuery bulk export** | **No backfill**: export covers data from setup onward, and "use the Search Console API" for anything earlier. The first export arrives within 48h. Data accumulates "forever" unless you set an expiry of at least 14 days. "Subject to Google Cloud storage and query costs, but there is a free usage level" [S27]. It includes per-URL data and keeps the long tail that the API drops. | VERIFIED |
| **BigQuery sandbox, the "no card" path** | Tables and partitions "automatically expire after 60 days". Storage has a "lifetime limit of 10 GiB", there's 1 TiB of queries a month, and no DML, streaming or Data Transfer Service [S28]. **A 60-day expiry defeats the point of an archive.** One archiver's README says the same and requires billing [S31]. | VERIFIED |
| **Looker Studio GSC connector** | Free. It offers a Site Impression or URL Impression table, one per data source [S29]. It reads live from GSC, so **it inherits the 16-month window**. It's a viewer, not an archive. | VERIFIED; the 16-month inheritance is HYPOTHESIS (the page doesn't state it) |
| **Search Analytics for Sheets add-on** | The Free plan is $0 with "unlimited daily and monthly automated requests". The pricing table shows 10,000 Search Analytics rows per request, while another line on the same page says 25,000. URL Inspection is capped at 100 rows. Pro costs $16–19 a month [S30]. A scheduled daily pull into Sheets is a no-code archive. | VERIFIED (the page contradicts itself on rows) |

**Open-source archivers.** Few have traction, so treat these as references, not dependencies.
- `Ayresmic/search-console-bigquery`: MIT, 0 stars, last push 2026-11-09. It runs `gsc-bq backfill` for up to 16 months, plus `--gaps` and an MCP server, into BigQuery with billing on. OBSERVED [S31].
- `pdimo/consolevault`: Apache-2.0, 0 stars, last push 2026-10-17. A Cloud Shell or Terraform deploy backfills 16 months into your own BigQuery. OBSERVED [S32].
- `joshcarty/google-searchconsole`: MIT, 257 stars, last push **2025-11-15**. It's a long-standing Python wrapper that returns DataFrames. It's not maintained in 2026, though it still works for a short script. OBSERVED [S34].
- `saurabhsharma2u/search-console-mcp`: MIT, 342 stars, last push 2026-12-11, and `AminForou/mcp-gsc`: MIT, 2.4k stars, last push 2026-12-09. These are popular MCP servers for *querying* GSC. They don't archive it. OBSERVED [S33].
- dlt's `verified-sources` repo has a `bing_webmaster` source but **no Search Console source** as of today. OBSERVED, from the GitHub API listing.

**Verdict.** The smallest durable setup is a daily GitHub Action that calls the Search Analytics API for `date × page × query × country × device`, plus a second call with `scope=generativeAi`, and appends to a CSV or D1. Run one backfill of the full 16 months now. Turn on bulk export only if we accept a billing account. Ahrefs and Semrush-style tools don't help here.

---

## 3. AI citation and answer-engine visibility for free

### 3.1 Bing Webmaster AI Performance
It launched as a public preview on 2026-02-10. Its metrics are Total Citations, Average Cited Pages, grounding queries (a sample) and citations per page. It covers "Microsoft Copilot, AI-generated summaries in Bing, and select partner integrations" [S35]. The June 2026 update added Intents, Topics, Citation Share and a 30-day Compare [S36]. **Neither post mentions CSV export or an API.** VERIFIED that it isn't mentioned. A third-party MCP README says Bing "does not yet expose a public AI Performance API". OBSERVED [S33]. There are no clicks: Citation Share is not traffic share [S36]. Verdict: a monthly manual screenshot or copy into the dashboard sheet.

### 3.2 Open-source trackers I checked on GitHub

| Repo | License | Stars | Last push | How it queries | Label |
|---|---|---|---|---|---|
| `elmohq/elmo` | MIT | 869 | 2026-12-11 | Scrapes the consumer apps (ChatGPT, AI Mode, AI Overviews, Gemini, Bing AI Mode) through a paid scraper (Cloro), and calls model APIs for Claude, Perplexity, Grok and others. Docker, Postgres. Hosted version from $29/mo | OBSERVED [S38] |
| `limelit-co/open` | Apache-2.0 | 447 | 2026-11-30 | One Go binary on SQLite. `api` mode runs the vendors' APIs with web search on (OpenAI, Anthropic, Perplexity, Google, OpenRouter). `scraped` mode goes through DataForSEO, SearchApi, Bright Data and others, and labels each metric by mode | OBSERVED [S39] |
| `danishashko/geo-aeo-tracker` | MIT | 346 | 2026-11-11 | Bright Data AI Scraper API, plus OpenRouter and Gemini. Data is kept in the browser or your own Supabase. Its AEO page audit is free and needs no key | OBSERVED [S40] |
| `oneglanse/oneglanse` | MIT | 277 | 2026-11-13 | **Playwright plus Camoufox driving your own logged-in consumer accounts**, with a residential proxy for a VPS | OBSERVED [S41] |
| `aichatwatch/aicw-ai-mentions` | MIT | 25 | 2026-12-10 | A CLI and MCP server over APIs (OpenRouter, OpenAI, Anthropic, Perplexity) | OBSERVED [S43] |
| `TheCraigHewitt/namedrop` | MIT | 11 | 2026-10-29 | **One Cloudflare Worker with Cron, D1 and Access**. It uses Perplexity, Gemini and OpenAI APIs plus cloro.dev for ChatGPT, and its own README warns cloro "sits in ToS-gray territory" | OBSERVED [S42] |

Verdict: **`limelit-co/open` in `api`-only mode is the best fit.** It's one binary on SQLite, uses our own keys and labels API results apart from scraped ones. `namedrop` matches our stack (Worker, D1, Cron) but is new, has 11 stars and leans on a scraper. A 100-line script of our own, run on GitHub Actions or a Worker cron against one or two search-grounded APIs, is just as reasonable. Avoid anything built on browser automation of consumer UIs (see §3.5).

### 3.3 What paid trackers give away free, December 2026

| Tool | What's free | Label |
|---|---|---|
| Otterly | No free plan. A free trial of unstated length. Lite costs €29/mo for 16 prompts | VERIFIED [S44] |
| Peec | No free plan or trial shown. Starter costs $95/mo for 50 prompts and 3 models | VERIFIED [S45] |
| Rankscale | No free plan. A 7-day trial. Pro costs €99/mo | VERIFIED [S46] |
| Ahrefs free AI Visibility Checker | No signup, unlimited brands. A **one-time snapshot** of ChatGPT, Gemini, Perplexity, Copilot, AI Overviews and AI Mode, showing only the **top 5 per section**. Brand Radar starts at $199/mo | VERIFIED [S48] |
| Semrush AI Search Visibility Checker | No signup, **3 checks a day**, covering ChatGPT, Gemini, AI Mode and AI Overviews. Tracking needs the paid toolkit | VERIFIED [S49] |
| HubSpot AEO / AI Search Grader | Free one-time snapshot from "GPT-5.4 mini", Perplexity and Gemini, **based on training data**. Full results sit behind a form, and the page showed "Form not available". Ongoing HubSpot AEO costs $50/mo | VERIFIED [S47] |

Verdict: free tiers are snapshots. Run Ahrefs and Semrush once a month by hand, note the numbers, and don't build on them.

### 3.4 Search-grounded LLM APIs: what a prompt runner costs

| Provider | Price, as published | Free part | Label |
|---|---|---|---|
| **Gemini, Grounding with Google Search** | Gemini 3 and newer, *paid tier*: "5,000 free search requests per month (shared across all Gemini 3 and newer models)", then **$14 per 1,000**, with a cap of 1,500 a day. Gemini 2.5 Flash and Flash-Lite, *free tier*: "500 RPD free (limit shared for Flash and Flash-Lite)". On the paid tier, 1,500 RPD free, then $35 per 1,000. On the free tier, most Gemini 3.x models show grounding "Not available". The free tier's data "used to improve products" is marked **Yes** | VERIFIED [S50] |
| OpenAI web search tool | $10 per 1k calls plus search content tokens at model rates. The preview tool on non-reasoning models costs $25 per 1k with search tokens free. **No free tier** for web search | VERIFIED [S51] |
| Anthropic web search tool | **$10 per 1,000 searches** plus token costs. Failed searches aren't billed. `max_uses` caps searches per turn | VERIFIED [S52] |
| Perplexity | Search API: $5 per 1k (standard) or $1 per 1k (`fast`). The page lists no free credits. Sonar request fees run about $6–14 per 1k depending on context size, plus tokens | Search API VERIFIED [S53]; Sonar fees OBSERVED from doc search snippets [S53b] |

**On "5,000 free prompts a month": partly true.** It's 5,000 grounded *requests* a month, it's a **paid-tier** allowance (billing must be on), and it's shared across all Gemini 3+ models. On the true free tier you get 500 grounded requests a day on Gemini 2.5 Flash or Flash-Lite, but Google may use those prompts to improve its products.

Cost of a panel of 50 prompts × 4 engines × weekly = 800 runs a month:
- Gemini on the paid tier: $0, inside the 5,000.
- Claude or OpenAI: about $8 each in search fees, plus tokens.
- Perplexity Sonar: about $5–11, plus tokens.

**Total: well under $30 a month.** HYPOTHESIS, from the published rates above.

**What an API run can't tell you.** API answers are not the consumer UI's answers. One project cites a Surfer study that found 21.3–31.6% overlap in the brands named between UI-scraped answers and API answers [S41, which links the study; I didn't open the study]. Treat API panels as a *trend proxy*, not ground truth.

### 3.5 Terms-of-service trap
OpenAI's Terms of Use, effective 2026-01-01, forbid you to "Automatically or programmatically extract data or Output". VERIFIED [S54]. Google's spam policy calls "scraping results for rank-checking purposes" without permission a violation of its spam policies and Terms of Service. VERIFIED [S66]. **Don't automate the consumer UIs of ChatGPT, Gemini, Google or Perplexity**, whether ourselves or through oneglanse-style browser bots. Use the official APIs. Paying a third-party scraper (cloro, Bright Data, DataForSEO's "chatgpt" endpoint) moves the ToS risk to the vendor without removing it. SPECULATION about how enforcement would play out.

---

## 4. Brand mentions and backlinks for free

- **Bing Webmaster Tools links.** The Bing Webmaster API has `GetLinkCounts` and `GetUrlLinks` for inbound links, and `GetQueryStats`. OBSERVED in Microsoft Learn results [S37]. A Microsoft Q&A user from about mid-2026 reports that both link methods return empty for a verified site [S37]. The Backlinks report in the UI is a sample, not a full link graph (OBSERVED, older third-party sources). Verdict: check it in the UI monthly, and don't depend on the API.
- **Ahrefs Webmaster Tools** is already known. It's still the best free backlink list for a verified site.
- **Common Crawl web graph.** It's free. Host- and domain-level graphs come out roughly every quarter. The Apr–Jun 2026 release had 247.3M host nodes and 6.3B edges, and releases include host ranks (harmonic centrality and PageRank). OBSERVED [S58]. Common Crawl's statistics site only lets you search domains in the top 1,000 [S59]. Finding *our* linking domains means downloading the edge files, which are gigabytes, or using the community `pyccwebgraph` package (OBSERVED, from a PyPI search result). Verdict: a once-a-quarter curiosity. It isn't worth automating for a new site, which will probably have few in-links in Common Crawl. HYPOTHESIS.
- **Google Alerts.** Free, with frequency "As-it-happens / at most once a day / at most once a week" and sources News, Blogs, Web, Video, Discussions and others. VERIFIED [S-GA]. Delivery to an RSS feed is a long-standing option that wasn't visible on the page I fetched. HYPOTHESIS. Use quoted brand terms.
- **F5Bot.** Free forever by email. It monitors **Reddit, Hacker News and Lobsters** "every few minutes". RSS, JSON and Slack feeds need Gold at $49.99/mo. VERIFIED [S55]. Since Reddit closed RSS and its public API, this is now the easiest free Reddit monitor. HYPOTHESIS: F5Bot's Reddit coverage depends on Reddit access it has negotiated, which could change.
- **Hacker News Algolia API.** `hn.algolia.com/api/v1/search_by_date?query=...&tags=story` needs no key and allows 10,000 requests an hour per IP. OBSERVED, from the official page snippet in search results [S56]. A cron job that polls it every day is trivial.
- **Reddit.** RSS ended on 2026-11-13, and Old Reddit is restricted. OBSERVED [S60]. Use F5Bot instead.
- **YouTube.** HYPOTHESIS: the YouTube Data API v3 `search.list` call with a daily key quota is the free route. I didn't verify it this session.
- **GitHub repo traffic.** `/traffic/popular/referrers`, `/popular/paths`, `/views` and `/clones` return **14 days only, top 10 only**, and need write access. VERIFIED [S57]. Run a daily cron that appends to a file, or the data is gone.
- **Mention.com.** No free plan, a free trial, and historical data is a paid add-on. VERIFIED [S61]. Skip it.

---

## 5. Rank and position tracking for free

- **GSC average position** is free and already known. It's an impression-weighted average, and the API ceiling is 50k rows a day per type [S26]. Use the API with `query × page` filters to track a set list of target queries. That's the only ToS-clean rank data there is.
- **SERP APIs with free quotas**
  - **SerpApi:** a Free plan of **250 searches a month**, 50 an hour. Starter costs $25/mo for 1,000. VERIFIED [S62].
  - **Serper.dev:** "2,500 free queries", "No credit card required". Whether they expire isn't stated. VERIFIED [S63].
  - **DataForSEO:** a **$50 minimum top-up**, a $1 trial credit, and balances don't expire. VERIFIED [S64].
  - **Brave Search API:** **$5 of free credit every month**, then $5 per 1,000. That's about 1,000 free queries a month, but on Brave's own index, not Google's. VERIFIED [S65].
  - **Google Custom Search JSON API:** closed to new customers and ends on 2027-01-01. OBSERVED [S68].
- **Self-hosted tracker.** `towfiqi/serpbear`: MIT, 2.2k stars, last push 2026-10-30. It's a rank-tracking app that uses SerpApi, Serper, SearchApi and others, or your own proxies, and has GSC integration. Its README itself marks the ScrapingRobot free tier "Doesn't work Anymore". OBSERVED [S67].
- **The ToS caveat.** Every Google SERP API scrapes Google, and Google calls rank-checking scrapes a violation [S66]. The vendor carries the operational risk, but we're still the ones buying it.
- Verdict: **GSC position is enough for a site this size.** If we want a weekly check of about 20 keywords, Serper's 2,500 one-off credits or SerpApi's 250 a month cover it. Don't buy a rank tracker.

---

## 6. Indexing and technical monitoring for free

- **URL Inspection API:** **2,000 queries per day and 600 per minute per site**, and 10M per day per project. VERIFIED [S24]. It shows only "the version in the Google index". It can't test a live URL. VERIFIED [S76]. A small site can inspect every URL in the sitemap every day for free.
- **IndexNow:** host a key file at the root and POST up to **10,000 URLs** per request. VERIFIED [S69]. Participating engines are Bing, Yandex, Seznam, Naver, Yep, Internet Archive and Amazonbot. **Google doesn't participate.** VERIFIED [S70]. Ping it from the deploy step.
- **Sitemap submission:** do it once in GSC and BWT. Both are known.
- **Rich Results Test and Schema Markup Validator:** the Rich Results Test is "the official Google tool" for which rich results a page can produce. validator.schema.org checks generic Schema.org "without Google feature specific warnings". VERIFIED [S75]. Neither has an API I could find. HYPOTHESIS. Use them by hand per template, and lean on the Enhancements reports in GSC.
- **PageSpeed Insights API:** free with a key. The commonly cited quota is 25,000 queries a day and 400 per 100 seconds. OBSERVED [S77]; the official page didn't state it [S77b].
- **CrUX API:** free with a Google Cloud key, **150 queries per minute per project**, a 28-day rolling window updated daily around 04:00 UTC. VERIFIED [S71]. The **CrUX History API** returns 40 weekly periods, updated on Mondays, on the same quota. VERIFIED [S72]. **Low-traffic sites get no data.** "Pages and origins that don't meet the popularity threshold are not included", the threshold isn't published, and you can't submit a site. VERIFIED [S73]. Expect empty results at launch. Use Lighthouse CI lab data and PostHog web vitals until real-user data appears.
- **Broken links:** `lycheeverse/lychee`, Apache-2.0, 4.2k stars, last push 2026-12-14. OBSERVED [S78]. Run it in CI over `dist/`.
- **Lighthouse CI:** `GoogleChrome/lighthouse-ci`, Apache-2.0, 7.2k stars, last push 2026-12-10, still active. OBSERVED [S79].
- **GSC Page indexing report:** known, and checked by hand weekly. The URL Inspection API automates the per-URL part.

---

## 7. Dashboards

| Option | Free facts | Keep-alive cost |
|---|---|---|
| **Google Sheets + Apps Script or GitHub Actions** | Free. The Search Analytics for Sheets add-on schedules pulls [S30] | **Lowest.** No server, and everyone can read it |
| **Looker Studio** | Free. A native GSC connector [S29]. CrUX now needs a BigQuery custom query [S74] | Low. Good over Sheets, and over BigQuery if billing is on |
| Grafana Cloud Free | 10k series and **14-day retention** for metrics and logs, 3 active users. VERIFIED [S80] | Medium. Retention is too short for SEO trends unless you read from Sheets or JSON |
| Metabase OSS | `metabase/metabase`, 50.9k stars, active [S82] | High. You need a server and a database |
| Evidence.dev | `evidence-dev/evidence`, MIT, 7.2k stars, last push 2026-12-13 [S81]. Builds static pages from SQL | Medium. Fits our Astro and static habits, but it's another build |
| D1/R2 + a static page | D1 Free gives 5 GB and 100k writes a day [S10] | Medium. We'd be writing the charts ourselves |

**Verdict: one Google Sheet.** It needs no auth work and no server, and it survives people leaving. Have one tab per source, appended by scheduled jobs. Add Looker Studio on top only if someone wants charts. Every other option is something extra to keep running.

---

## 8. Referral traffic from AI assistants

- **GA4 "AI Assistant" channel:** the description names "ChatGPT, Gemini, Deepseek, Copilot, or Grok" and excludes Google AI Overviews and AI Mode. The rule matches medium `ai-assistant`, or a referrer on Google's own list of AI assistants. VERIFIED [S83]. Google doesn't publish the full list. OBSERVED, third-party coverage seen in search.
- **PostHog,** which we already run, has a built-in **AI channel type**. It matches `utm_source` values chatgpt, claude, gemini, perplexity and copilot, or the referring domains chatgpt.com, claude.ai, perplexity.ai and gemini.google.com. Paid rules come first. VERIFIED [S85]. This needs **no new tool**. Pin the web analytics breakdown by channel type, and add custom channel rules for any domains that are missing.
- **Cloudflare Web Analytics** is free and privacy-first [S14]. Its referrer breakdowns aren't documented on the fetched page. GraphQL referrer filters are paid only [S6]. Skip it, since PostHog covers this.
- **Plausible and Umami:** both OSS and active. `plausible/analytics` is AGPL-3.0 with 30.1k stars, and `umami-software/umami` is MIT with 40.8k stars. OBSERVED, GitHub API. Neither adds anything over PostHog here.
- **The `utm_source=chatgpt.com` convention:** ChatGPT tags cited links with `utm_source=chatgpt.com` but no medium. Around the GPT-6 launch, links lost both the tag and the referrer, so visits showed up as *direct*. A follow-up on 2026-10-15 said it was a bug and the tags were back. OBSERVED [S84].
- **Dark traffic.** Several gaps remain:
  - Desktop apps and in-app browsers often send no referrer.
  - Perplexity-User and ChatGPT-User fetch pages server-side, so they appear in logs (§1) and never in analytics.
  - Google AI Overviews and AI Mode clicks count as Google organic, and the GSC `generativeAi` scope is the only view of them.

  HYPOTHESIS: watch direct traffic landing on deep pages as a proxy for AI-referred visits that arrive with no referrer.

---

## 9. The free stack

| Need | Free tool | Setup effort | Limits | What it can't tell you |
|---|---|---|---|---|
| AI and search bot hits | Cloudflare GraphQL `httpRequestsAdaptiveGroups` plus a weekly cron into the Sheet | 1–2 h | At least 31 days of retention; 300 queries per 5 min; no referrer filter on Free | Whether a bot is genuine without the IP check; what the bot did with the page |
| Raw per-request bot log | Logpush `http_requests` to R2 | 1 h | 25 GB a month free; R2 10 GB; may need a card (HYPOTHESIS) | Bot score and JA3/JA4, which need Bot Management |
| Bot verification | Official IP JSONs (OpenAI, Anthropic, Perplexity, Google, Bing) plus `crawler-user-agents` | 1 h script | The lists change, so fetch them on every run | Unlisted or spoofed agents from residential IPs |
| GSC archive past 16 months | Search Analytics API daily into a Sheet, CSV or D1 (or the Sheets add-on) | 2 h | 50k rows a day per type; anonymised queries dropped; top rows only | The long tail of rare queries (only bulk export keeps it, and that needs billing) |
| Google AI-feature performance | GSC API `scope=generativeAi` | 15 min more on the job above | Data from 2026-05-18; no query or position (OBSERVED) | Which answer cited us, and for what prompt |
| Bing and Copilot citations | BWT AI Performance UI, monthly by hand | 10 min a month | No export or API found | Clicks |
| AI answer share | `limelit-co/open` in API mode, or our own script, with Gemini grounding on the paid tier inside 5,000 a month | 3–4 h | API answers ≠ UI answers; ToS bans scraping the UIs | What real users see in the apps |
| One-off AI snapshots | Ahrefs free checker, Semrush checker | 10 min a month | Top 5 only / 3 checks a day; snapshots | Trends, our own prompts |
| Mentions | F5Bot (Reddit, HN, Lobsters), Google Alerts, HN Algolia cron, GitHub traffic cron | 1 h | GitHub keeps 14 days and the top 10; Reddit RSS is dead | Private communities, Discord, X, podcasts |
| Backlinks | AWT, the BWT UI | 30 min | Samples | The full link graph; Common Crawl is too coarse |
| Ranks | GSC position; Serper's 2,500 one-off credits for spot checks | 0–1 h | An average position; Serper credits run out | Exact SERP position per location and device |
| Indexing | URL Inspection API daily over the sitemap; IndexNow on deploy | 2 h | 2,000 a day per site; Google ignores IndexNow | Live indexability (it reads the indexed version only) |
| Performance | Lighthouse CI, PSI API, CrUX History API | 1 h | No CrUX data until traffic passes Google's threshold | Real-user data for a low-traffic site |
| Links and broken pages | lychee in CI | 15 min | None that matters | Soft 404s |
| AI referrals | PostHog AI channel type, plus custom rules | 15 min | Depends on referrers and UTMs being present | Dark AI traffic, AI Overviews clicks |
| Dashboard | One Google Sheet (optionally Looker Studio on top) | 1 h | Sheets cell limits, years away for us | Anything nobody looks at |

### Things that look free but aren't, or carry a trap

1. **The BigQuery sandbox as a GSC archive.** Tables expire after 60 days, and the 10 GiB storage limit is lifetime [S28]. Bulk export doesn't backfill either [S27].
2. **Gemini's "5,000 free grounded prompts a month".** It's a paid-tier allowance, shared across Gemini 3+. The free tier is 500 RPD on 2.5 Flash/Flash-Lite, and that data is used to improve Google's products [S50].
3. **`run_worker_first` on HTML for logging.** Every match is a billed invocation. On Free, past 100k a day the site returns 429s rather than falling back to assets [S8][S10].
4. **PostHog's "Logpush needs Enterprise".** That's stale since 2026-09-30, but Logpush may still want a card [S3][S88].
5. **Scraping ChatGPT or Google, directly or through a "scraper API".** It's against OpenAI's terms [S54] and Google's spam policies [S66]. OSS trackers built on Camoufox and logged-in accounts [S41] share that risk.
6. **"Free AI visibility" tools.** Ahrefs, Semrush and HubSpot give one-time snapshots, top 5 only, 3 a day, or training data only. Otterly, Peec and Rankscale are trials, not free plans [S44–S49].
7. **Reddit RSS and public API monitors.** Dead since 2026-11-13 [S60].
8. **Google Custom Search JSON API for rank checks.** It's closed to new users and ends on 2027-01-01 [S68].
9. **The Looker Studio CrUX dashboard.** Retired. You now need BigQuery or CrUX Vis [S74].
10. **CrUX for a new site.** It returns nothing until traffic passes a threshold Google doesn't publish [S73].
11. **SerpBear's "zero cost".** It runs free, but its free scraper "Doesn't work Anymore", so you pay a SERP API [S67].
12. **GitHub traffic insights.** They vanish after 14 days unless you archive them every day [S57].
13. **Bing AI Performance as a data source.** It has no export or API, and the link APIs reportedly return empty [S35][S36][S37].
14. **Grafana Cloud Free for SEO trends.** Metrics are kept for only 14 days [S80].

---

## Source list

All sources were fetched or seen on 2026-12-14. "Seen" means the URL appeared in search results that I read but didn't fetch. "src n/d" means the page shows no date.

- S1 developers.cloudflare.com/analytics/graphql-api/limits/ (src 2026-11-23)
- S2 developers.cloudflare.com/logs/logpush/ (src 2026-11-20)
- S3 developers.cloudflare.com/changelog/product/logs/ (entry 2026-09-30)
- S4 blog.cloudflare.com/one-observability-platform/ (src 2026-10-02)
- S5 developers.cloudflare.com/logs/logpush/logpush-job/datasets/zone/http_requests/ (src 2026-09-14)
- S6 developers.cloudflare.com/ai-crawl-control/reference/graphql-api (src 2026-12-09)
- S7 developers.cloudflare.com/workers/static-assets/routing/worker-script/ (src 2026-11-12)
- S8 developers.cloudflare.com/workers/static-assets/billing-and-limitations/ (src 2026-11-12)
- S9 developers.cloudflare.com/analytics/analytics-engine/pricing/ (src 2026-04-23)
- S10 developers.cloudflare.com/workers/platform/pricing/ (src 2026-12-08)
- S11 developers.cloudflare.com/workers/platform/limits/ (src 2026-11-25)
- S12 developers.cloudflare.com/r2/pricing/ (src 2026-12-08)
- S13 developers.cloudflare.com/radar/ (src 2026-05-21)
- S14 developers.cloudflare.com/web-analytics/about/ (src 2026-04-17)
- S15 developers.openai.com/api/docs/bots (src n/d)
- S16 support.claude.com/en/articles/8896518-does-anthropic-crawl-data-from-the-web-and-how-can-site-owners-block-the-crawler (src 2026-11-04)
- S17 docs.perplexity.ai/guides/bots (src n/d)
- S18 developers.google.com/search/docs/crawling-indexing/verifying-googlebot (src n/d)
- S19 searchengineland.com/microsoft-list-of-bingbot-ip-addresses-released-376039 (src 2021-11; seen)
- S20 github.com/ai-robots-txt/ai.robots.txt
- S21 github.com/monperrus/crawler-user-agents
- S22 github.com/allinurl/goaccess
- S23 github.com/yaojingang/GEOInflow (README read through the GitHub API)
- S24 developers.google.com/webmaster-tools/limits (src n/d)
- S25 developers.google.com/webmaster-tools/v1/searchanalytics/query (src n/d)
- S26 developers.google.com/search/blog/2022/10/performance-data-deep-dive (src 2022-10)
- S27 support.google.com/webmasters/answer/12917675 (src n/d)
- S28 docs.cloud.google.com/bigquery/docs/sandbox (src n/d)
- S29 docs.cloud.google.com/looker/docs/studio/connect-to-search-console (src n/d)
- S30 searchanalyticsforsheets.com/pricing/ (src n/d)
- S31 github.com/Ayresmic/search-console-bigquery (README read through the API)
- S32 github.com/pdimo/consolevault (README read through the API)
- S33 github.com/saurabhsharma2u/search-console-mcp (README v2.1.5, read through the API)
- S34 github.com/joshcarty/google-searchconsole (API metadata)
- S35 blogs.bing.com/webmaster/February-2026/Introducing-AI-Performance-in-Bing-Webmaster-Tools-Public-Preview (src 2026-02-10)
- S36 blogs.bing.com/search/June-2026/New-AI-Visibility-Insights-in-Bing-Webmaster-Tools-Intents-Topics-Citation-Share-Compare (src 2026-06-16)
- S37 learn.microsoft.com/en-us/answers/questions/5939109/bing-webmaster-tools-api-getlinkcounts-and-geturll and learn.microsoft.com/en-us/dotnet/api/microsoft.bing.webmaster.api.interfaces.iwebmasterapi (both seen)
- S38 github.com/elmohq/elmo
- S39 github.com/limelit-co/open
- S40 github.com/danishashko/geo-aeo-tracker
- S41 github.com/oneglanse/oneglanse
- S42 github.com/TheCraigHewitt/namedrop
- S43 github.com/aichatwatch/aicw-ai-mentions
- S44 otterly.ai/pricing (src n/d)
- S45 peec.ai/pricing (src n/d)
- S46 rankscale.ai/pricing (src n/d)
- S47 hubspot.com/aeo-grader (src n/d)
- S48 ahrefs.com/free-ai-visibility (src n/d)
- S49 semrush.com/free-tools/ai-search-visibility-checker/ (src n/d)
- S50 aistudio.google.com/docs/pricing (redirected from ai.google.dev/gemini-api/docs/pricing; src n/d)
- S51 developers.openai.com/api/docs/pricing (src n/d)
- S52 platform.claude.com/docs/en/agents-and-tools/tool-use/web-search-tool (src n/d)
- S53 docs.perplexity.ai/getting-started/pricing (src n/d)
- S53b docs.perplexity.ai/docs/sonar/pro-search/classifier and docs.perplexity.ai/docs/getting-started/pricing (seen)
- S54 openai.com/policies/row-terms-of-use/ (effective 2026-01-01)
- S55 f5bot.com (src n/d)
- S56 hn.algolia.com/api (seen; the fetch rendered empty)
- S57 docs.github.com/en/rest/metrics/traffic (src n/d)
- S58 commoncrawl.org/blog/host--and-domain-level-web-graphs-april-may-and-june-2026 and blog.commoncrawl.org/blog/host--and-domain-level-web-graphs-february-march-and-april-2026 (seen)
- S59 commoncrawl.github.io/cc-webgraph-statistics (seen)
- S60 alternativeto.net/news/2026/10/reddit-is-killing-rss-feeds-and-restricting-access-to-old-reddit-blames-ai-scrapping-bots/ (src 2026-10-02), citing Reddit r/modnews
- S61 mention.com/en/pricing/ (src n/d)
- S62 serpapi.com/pricing (src n/d)
- S63 serper.dev (src n/d)
- S64 dataforseo.com/pricing (src n/d)
- S65 brave.com/search/api/ (src n/d)
- S66 developers.google.com/search/docs/essentials/spam-policies (src n/d)
- S67 github.com/towfiqi/serpbear (README read through the API)
- S68 developers.google.com/custom-search/v1/overview (seen)
- S69 indexnow.org/documentation (src n/d)
- S70 indexnow.org/searchengines.json
- S71 developer.chrome.com/docs/crux/api (src n/d)
- S72 developer.chrome.com/docs/crux/history-api (src 2025-04-11)
- S73 developer.chrome.com/docs/crux/methodology (src n/d)
- S74 developer.chrome.com/blog/crux-dashboard-deprecation (seen; src about late 2025)
- S75 developers.google.com/search/docs/appearance/structured-data (src n/d)
- S76 developers.google.com/webmaster-tools/v1/urlInspection.index/inspect (src n/d)
- S77 unlighthouse.dev/learn-lighthouse/pagespeed-insights-api/rate-limits (seen)
- S77b developers.google.com/speed/docs/insights/v5/get-started (fetched; no quota stated)
- S78 github.com/lycheeverse/lychee
- S79 github.com/GoogleChrome/lighthouse-ci
- S80 grafana.com/pricing/ (src n/d)
- S81 github.com/evidence-dev/evidence
- S82 github.com/metabase/metabase
- S83 support.google.com/analytics/answer/9756891?hl=EN (src n/d)
- S84 seroundtable.com/utm-parameters-missing-chatgpt-42299.html (src 2026-10-14)
- S85 posthog.com/docs/data/channel-type (src n/d)
- S86 posthog.com/docs/web-analytics/managing-bot-traffic (src n/d)
- S87 posthog.com/docs/web-analytics/bot-detection (src n/d)
- S88 posthog.com/docs/web-analytics/sending-http-logs (src n/d)
- S-GA google.com/alerts (src n/d)

Not checked: YouTube Data API quotas; whether Logpush and R2 on Free need a card; whether `verifiedBotCategory` exists in GraphQL on Free; Cloudflare Web Analytics retention; the full Surfer study.
