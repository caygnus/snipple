# Track E: SEO/GEO toolchain and measurement framework

Research date: 2026-12-14. Every page in the source register was fetched or seen in search results that day. Prices change often, so recheck any price before you buy.

Context: a small team on a budget. The site is static Astro on Cloudflare, with 1,000 to 2,000 blog posts planned. The app already uses PostHog.

## How to read the labels

- **V (VERIFIED):** the vendor's own pricing page or docs, fetched today.
- **O (OBSERVED):** a credible independent test, a study, or trade-press reporting of first-party data.
- **H (HYPOTHESIS):** my inference from the evidence. It is not tested.
- **S (SPECULATION):** a guess.

`[S12]` points to the source register at the end, which gives each source's URL, publish date and fetch status. Every source was fetched or seen on 2026-12-14. "Seen" means I read it only as a search-result snippet, not as the full page.

---

## TL;DR

1. **The first-party data is now good and free, so make it the base.** Since 1 Dec 2026, Google Search Console reports clicks, impressions and CTR from AI Overviews and AI Mode by page. Since 9 Dec 2026, the API returns the same data through `scope=generativeAi` [S1–S5] (V). Bing Webmaster Tools reports Copilot and Bing citations with grounding queries and citation share [S11, S12] (V). Cloudflare AI Crawl Control shows AI-crawler hits per path on every plan [S47, S48] (V).
2. **Paid AI-visibility trackers are synthetic samplers, and samples from them are noisy.** AI recommendation lists repeat less than 1% of the time [S60] (O). The API plus Google together reproduce only about 26–28% of the pages ChatGPT's web app cites, or about 50% at site level [S63] (O). A stable citation share needs about 30–150 queries per topic, depending on the engine [S61] (O). Treat any "visibility score" as an estimate with a confidence interval, never as a KPI.
3. **AI referrals are still small.** They are about 0.3–1.1% of all site traffic, depending on the panel [S68–S70] (O). Engagement and conversion per visit look better than other channels, but most of that evidence comes from vendors [S69, S70, S72] (O). Google organic sends roughly 50–130 times more visits [S68, S69] (O).
4. **The lean stack:** GSC + Bing WMT + PostHog + Cloudflare AI Crawl Control + a few DIY scripts (GSC API pull, prompt runner, Lighthouse CI). That costs about $0–30 a month. Add a Screaming Frog licence (about $23 a month) at the $100 tier. Add one SEO suite and at most one AI tracker at the $500 tier.

---

## Topic 1: Tools

### 1.1 Comparison table

Prices are the vendor's list prices on 2026-12-14 unless the row says otherwise. "Monthly" means billed monthly.

| Tool | Purpose | Data source | Price today | Verdict |
|---|---|---|---|---|
| **Google Search Console** | Google Search impressions, clicks, CTR and position; indexing; URL Inspection; generative-AI report | First-party Google logs | Free | **Essential.** It is the only first-party AI Overviews/AI Mode data [S1–S5] (V) |
| GSC API + BigQuery bulk export | Programmatic pulls; no row cap in the export | First-party | API free. BigQuery storage and query costs apply (H) | **Essential (API).** Bulk export is optional below about 50k queries a month (H) |
| **Bing Webmaster Tools** | Bing search data, AI Performance (Copilot citations), IndexNow, Site Scan | First-party Microsoft | Free | **Essential.** It is the only first-party citation report from any engine [S11, S12] (V) |
| **Google Analytics 4** | Sessions, channels, a default "AI Assistant" channel | First-party JS tag | Free | **Optional.** Use it only if you want its AI channel. PostHog can do this with a referrer rule [S14, S15] (V) |
| **PostHog** (already on the app) | Web and product analytics; blog-to-signup funnel | First-party JS | 1M events a month free, 1-year retention on the free plan [S55] (V) | **Use it on the blog too.** One funnel, no new vendor |
| Cloudflare Web Analytics | Cookieless page views | JS beacon | Free [S51] (V) | **Backup only.** No funnels |
| Plausible / Umami | Privacy-first analytics | JS | Plausible from $9 a month [S53]. Umami free up to 100k events, Pro $20 [S54] (V) | **Skip.** PostHog covers this |
| **Cloudflare AI Crawl Control** | AI-crawler requests by crawler and path; allow/block rules; referrals | Cloudflare edge | All plans. Referral views need a paid plan [S47, S48] (V) | **Essential, free.** Turn it on |
| Cloudflare Logpush / GraphQL | Raw request logs for your own crawler analysis | Edge logs | Docs list Logpush on Free/Pro/Business/Ent. Bot-score fields need Bot Management [S49, S50] (V) | **Use it if your plan exposes HTTP Requests.** Otherwise Crawl Control is enough |
| Known Agents (formerly Dark Visitors; darkvisitors.com redirects to it) | Agent analytics, robots.txt generation | Server-side events you send | Free up to 100k events a month; $29 for 1M [S52] (V) | **Skip.** Cloudflare already sees every crawler |
| **Ahrefs Free** (formerly Webmaster Tools) | Site Audit, backlinks and keywords for verified sites | Ahrefs crawler and keyword database | Free. About 5,000 crawl credits per project a month (seen) [S20] (O) | **Use it.** Free backlink view |
| Ahrefs paid | Keyword research, rank tracking, Brand Radar | Clickstream-modelled volumes; own crawler; synthetic AI prompts | Starter $29; Lite $129; Standard $249; Brand Radar AI add-on from $199 [S18] (V) | **Lite at the $500 tier only** |
| Semrush | Suite; AI Visibility Toolkit | Clickstream/panel; prompt database collected from the ChatGPT interface [S23] (O) | Free: 10 reports a day. SEO $139 monthly; Starter (with 50 AI prompts) $199. AI Visibility standalone $99 a month, annual billing, 25 prompts [S21, S22] (V) | **Alternative to Ahrefs.** Pick one, not both |
| **Screaming Frog** | Desktop crawler; JS rendering; GSC/PSI APIs; LLM embeddings; MCP | Your own crawl | Free up to 500 URLs. £199 a year per licence (about $279) [S24 seen, S25] (O) | **Buy at the $100 tier.** 500 URLs is too few for 1–2k posts |
| Sitebulb | Crawler with prioritised hints | Your own crawl | Lite about $18, Pro about $42 a month (Capterra) [S28] (O). Cloud from £95 [S27] (V) | **Optional.** Pick one crawler |
| Surfer | Content scoring and AI tracker | SERP term statistics; synthetic prompts | AI Search Analytics $95; Standard $119; Pro $219 [S29] (V) | **Skip** (see note) |
| Clearscope | Content grading, tracking | SERP terms; ChatGPT and Gemini query tracking | $129 / $399 [S30] (V) | **Skip** |
| Frase | Briefs, AI writing, AI question tracking | SERP plus synthetic prompts | $69 monthly ($55 annual); 20 tracked AI questions [S31] (V) | **Skip.** Optional for briefs |
| MarketMuse | Topic modelling | Own NLP | Now sold inside Siteimprove; no public price [S32] (V) | **Skip** |
| Profound | Enterprise AI visibility, agent analytics | Synthetic prompts on 11 engines; method not stated | Enterprise only. Starter and Growth retired Sept 2026 [S33] (V) | **Skip** |
| Otterly.AI | AI-answer tracking | Synthetic prompts, 4 engines | Lite €29 (16 prompts); Standard €189 (120 prompts) [S34] (V) | **Cheapest paid probe.** Lite holds too few prompts to measure anything |
| Peec AI | AI-answer tracking | Synthetic prompts; choose 3 engines (UI and API) | Starter $95 (50 prompts × daily = 4,500 answers a month) [S35] (V) | **Best value tracker** if you buy one |
| AthenaHQ | AI visibility plus content agent | Credits, 1 credit = 1 answer | Free 300 credits; Starter $295 (3,600 credits) [S36] (V) | **Skip** (cost) |
| Scrunch | AI visibility plus "agent pages" | 15,000 answers a month, 8 engines | Core $250 [S37] (V) | **Skip** |
| Rankscale | AI tracker; app and API engines | Credits; app answer = 0.25 credit | Pro €99 (4,800 answers) [S38] (V) | **Alternative to Peec** |
| Goodie | AI visibility | 110 prompts, 5 engines | Core $295 a month, annual [S39] (V) | **Skip** |
| Evertune | AI brand monitoring plus AI ads | "100 samples per prompt" on Pro | Starter $60; Pro $800 annual [S40] (V) | **Skip.** The only vendor that publishes a sampling depth |
| Rich Results Test / Schema Markup Validator | Validate structured data | Google / schema.org parsers | Free | **Use them in CI.** Google keeps dropping rich-result types (FAQ ended 2026) [S79] (O) |
| AlsoAsked | People Also Ask trees | Live PAA scrape (H) | $12 / $23 / $47 a month [S41] (V) | **Cheap and useful** for question research |
| AnswerThePublic | Autocomplete question mining | Autocomplete | $20 / $99 / $199 [S42] (V) | **Skip.** AlsoAsked plus free autocomplete is enough |
| Google Trends | Relative demand | Google | Free. The API is still an invite-only alpha [S46] (O) | **Use it** |
| Keywords Everywhere | Volume and CPC in the browser | Third-party volume (source not named) | Credit packs from $80 for 200k credits, valid 1 year [S43] (V) | **Cheap volume** (about $7 a month) |
| Ubersuggest | Lightweight suite | Own data | About $29 a month or $290 lifetime, per third-party listings [S45] (O) | **Skip.** A weak data source (H) |
| Mangools | Lightweight suite | Own data | Entry about $29–30 a month (third-party; the official page renders by JS) [S44] (O) | **Skip** in favour of Ahrefs Free plus AlsoAsked |
| **Lighthouse CI** | Performance, SEO and a11y assertions per PR | Lab Lighthouse | Free, Apache-2.0 [S56] (V) | **Essential.** Put it in CI |
| Pagefind | Static on-site search | Build-time index | Free, open source [S57] (V) | **Use it.** Site search on 1–2k posts at no runtime cost |
| **DIY prompt runner** | Fixed prompt set against model APIs with web search | API (not UI) | OpenAI web search $10 per 1k calls plus tokens [S58] (V). About $5–30 a month at our scale (H) | **Build it.** Cheap and transparent, but it is an API proxy (see 2.2) |

### 1.2 Notes per tool

**Google Search Console (all V unless marked)**
- **Generative AI report.** Path: Performance › Search results › Generative AI. Announced 3 Jun 2026 for a subset of sites, and live for all properties by 31 Aug 2026. Data starts 18 May 2026 [S1, S2, S4]. Clicks and CTR were added on 1 Dec 2026 [S3] (O).
  - Dimensions: page, country, device, date. No query data: Google says it "can't expose individual queries" for privacy [S3] (O).
  - AI Overviews and AI Mode are combined and cannot be split [S2, S3].
  - Sites without enough AI impressions get no report [S2]. A new site should expect an empty report for months (H).
- **Clicks are not extra.** The default API scope `overall` "includes results from generative AI features" [S4]. AI Overviews and AI Mode clicks are already in your main Performance totals [S3] (O). Never add the two together.
- **API.** `searchanalytics.query` takes `scope: generativeAi` for `web`, `webMultimodal` and `discover`. It returns no `position`. `rowLimit` is up to 25,000 per call [S4]. The query dimension is not available with this scope [S5] (O).
- **AI query groups and impression share.** They appear in a new Insights card. Share is shown in 20-point bands and only for groups with more than 100 impressions. They are rolling out to a subset of properties [S3] (O).
- **Branded queries filter.** Announced 20 Nov 2025. Google classifies with AI, so it can be wrong. You cannot edit it, and it works only on top-level properties [S9] (seen; O). Query groups have been in Insights since Oct 2025, for high-volume properties only [S10] (seen).
- **Data caveats.**
  - Anonymized queries are omitted, and tables show at most 1,000 rows [S7]. The bulk export drops anonymized queries but has no daily row cap [S6].
  - Most reports cover a sample of URLs. Data lags 2–3 days. Dates are in Pacific time [S7].
  - Position is the topmost result. Impressions are aggregated by property in the chart and by page in the table, so the totals differ [S8].
  - Retention is 16 months in the UI (widely documented but not re-fetched today). So **start archiving through the API on day 1** (H).
- **URL Inspection and Page indexing.** Use these to check whether a page is indexed. The Page indexing report lists only up to 1,000 example URLs [S7]. For 2,000 posts, use the URL Inspection API in batches and keep within its daily quota (quota not re-verified).

**Bing Webmaster Tools (V)**
- **AI Performance** has been in public preview since 10 Feb 2026 [S11].
  - Metrics: total citations, average cited pages, grounding queries (sampled), and page-level citations.
  - Coverage: Copilot, Bing AI summaries and "select partners".
  - No clicks and no placement data [S11]. About 3 months of history; partners not named (O, trade press in search results).
- **New in Jun 2026:** Intents, Topics, Citation Share (your share of all citations for a grounding query) and Compare [S12]. Citation Share is the only first-party citation share-of-voice metric that any engine publishes.
- **Site Scan** is a free crawl, historically capped at 10k pages a month [S13] (seen; old).
- **IndexNow** is free. Push every new or updated URL from the Cloudflare build (H: a tiny build step). Quotas depend on the site [S13 area] (O).

**GA4 (V)**
- Since about 13–14 May 2026 there is a default **AI Assistant** channel, defined by medium = `ai-assistant` [S14, S15].
  - The examples Google gives: ChatGPT, Gemini, Deepseek, Copilot, Grok [S14]. SEJ's list: ChatGPT, Gemini, Claude [S15].
  - The full list is unpublished. Some guides say Perplexity and Claude can still land in Referral (O, search results).
  - AI Overviews and AI Mode count as Organic Search [S14].
- **If you build your own group:** match session source against `(^|\.)(chatgpt\.com|chat\.openai\.com|perplexity\.ai|claude\.ai|gemini\.google\.com|copilot\.microsoft\.com|deepseek\.com|grok\.com|meta\.ai)$`. Place it above Referral. Add `utm_source` values that match the same pattern, because ChatGPT citation links carry `utm_source=chatgpt.com` [S16] (O). This is my regex (H), built from the domains in the brief plus the ones GA4 names.
- **PostHog equivalent:** a cohort or breakdown on `$referring_domain` OR `utm_source` matching the same regex (H). Use this; GA4 is redundant for us.

**Cloudflare (V)**
- **AI Crawl Control** (formerly AI Audit) works on all plans without setup [S47].
  - Shows requests per crawler, operator, path and status code; a "most popular paths" table; patterns like `/blog/*`; and CSV export.
  - The Referrals overview and top referrers need a paid plan [S48].
  - The docs don't state retention, so export monthly (H).
- **Logpush** appears in the docs' availability table for Free, Pro, Business and Enterprise [S49]. This conflicts with my older understanding that it was Enterprise-only, so confirm in the dashboard.
  - `ClientRequestUserAgent` and `VerifiedBotCategory` are available.
  - `BotScore`, JA3/JA4 and similar fields need Bot Management [S50].
- **Web Analytics** is free and collects no personal data [S51].

**Ahrefs (V unless marked)**
- **Prices:** Starter $29, Lite $129, Standard $249, Advanced $449. Annual billing saves "up to 17%" [S18].
- **AI prompt checks per month:** Lite 150, Standard 300, Advanced 600 [S18].
- **Brand Radar AI add-on:** from $199 a month. Custom prompt packs cost $50 for 2,500 checks, $100 for 7,000 and $250 for 25,000 [S18].
- **Brand Radar method** (vendor's own page [S19]):
  - Prompts come from People Also Ask and Ahrefs' keyword database, plus "Fanout" sub-questions.
  - They are run in the free public web interfaces.
  - ChatGPT, Perplexity, Gemini and Copilot refresh monthly in a 90-day window.
  - Ahrefs states that hallucinated links are not filtered, that "Estimated Impressions" is "a modeling choice, not a validated relationship", and that the metrics are "directional".
  - Good disclosure, but it does not track *your* prompts beyond the paid checks.

**Semrush (V)**
- **Prices:** SEO $139 monthly ($117 annual). Starter $199 adds 50 daily AI prompts. Pro+ $299 has 100. Advanced $549 has 200 [S21].
- **AI Visibility standalone:** $99 a month on annual billing, 25 prompts, covering ChatGPT, "Google AI", Gemini and Perplexity [S22].
- **Method:** prompt-database responses come from the ChatGPT interface, not the API. Semrush calls its metrics directional [S23] (seen; O).

**Screaming Frog (O)**
- £199 a year for 1–4 licences [S24, seen], or about $279 [S25].
- Paid-only features: JS rendering, saved crawls, scheduling, and the GSC/PSI APIs [S25].
- v22 added LLM embeddings (OpenAI, Gemini, Ollama) for semantic similarity [S26] (seen). A later release added MCP support (seen; LinkedIn, unverified).
- For a static Astro site, JS rendering is rarely needed (H).

**Content optimisers (Surfer, Clearscope, Frase, MarketMuse)**
- Their "content scores" come from term frequencies in the current top 10.
- I found no independent causal evidence in this session that raising a score raises rankings or AI citations. **Verdict:** (H) skip them.
- A $0 brief template does the same job: People Also Ask from AlsoAsked, top-10 headings from a manual review, and GSC queries for the page cluster.
- Frase ($69) is the only one worth a trial, and only if writers need briefs at volume.

**AI-visibility trackers.**
- All of them run synthetic prompts. None sees real user prompts or real impressions.
- Only Evertune publishes a sampling depth ("100 samples per prompt", Pro tier) [S40] (V). Profound [S33] and most others don't say whether they collect through the API or the UI.
- An independent glossary lists the red flags [S64] (O; the page carries an affiliate box for Peec): no methodology page, metrics without denominators, no raw answers, silent edits to history.
- In one informal test, seven trackers gave seven different numbers (38–312) for the same site over the same 15 days [S67] (seen; O, low rigour).
- **Buy one only if** it exports raw answers, states the run count, and lets you fix the country. Peec Starter ($95, 4,500 answers a month) [S35] and Rankscale Pro (€99) [S38] are the cheapest that give enough runs to compute an interval.

### 1.3 DIY / open-source pieces (all H unless cited)

1. **`gsc-pull`**: a scheduled job, such as a GitHub Action or a Cloudflare Cron Worker.
   - Each day it calls `searchanalytics.query` twice: once with `scope=overall` (dims: page, query, date) and once with `scope=generativeAi` (dims: page, date).
   - It appends to a table: D1, BigQuery or CSV in R2.
   - This fixes the 16-month retention and the 1,000-row UI cap [S4, S7].
2. **`url-inspect`**: a weekly URL Inspection API sweep over posts published or updated in the last 90 days. Store coverage state and the canonical Google chose.
3. **`prompt-runner`**: a fixed set of 60–100 prompts × N runs × engines, through APIs with web search turned on.
   - Store the raw answer and the cited URLs. Compute the cited-run rate per prompt and a bootstrap CI over prompts.
   - Cost per run is OpenAI web search at $0.01 per call plus tokens [S58] (V).
   - At 100 prompts × 4 runs a month × 1 engine = 400 calls, that is about $4 for search plus a few dollars of tokens. Three engines cost about $15–30 a month. Other vendors' search-tool prices were not verified today.
   - **Caveat:** API ≠ UI (see 2.2). Label this metric "API citation rate", not "ChatGPT visibility".
4. **Manual UI panel:** 20 prompts a month, by hand, logged out, in ChatGPT, Perplexity and Google AI Mode, from one country. Record cited yes/no. This anchors the API runner to what users see.
5. **CI gates:** Lighthouse CI budgets [S56], a schema.org validation step, a broken-link check, and a sitemap/IndexNow ping on deploy.
6. **Log analysis:** if Logpush works on your plan, send HTTP request logs to R2. Then run a weekly query: hits by `ClientRequestUserAgent` class (training vs search vs user-fetch crawlers) × path.

### 1.4 Ranked shortlist

1. Google Search Console, plus a `gsc-pull` archive
2. Bing Webmaster Tools (AI Performance, IndexNow)
3. PostHog on the blog, with an AI-referrer breakdown
4. Cloudflare AI Crawl Control
5. Lighthouse CI and schema/link checks in CI
6. DIY prompt runner plus a 20-prompt manual panel
7. Screaming Frog licence
8. Ahrefs Free plus AlsoAsked, Google Trends and Keywords Everywhere
9. One paid suite: Ahrefs Lite or Semrush SEO
10. One AI tracker (Peec or Rankscale), only after 6 has run for 3 months and shown a gap only a tracker can fill

### 1.5 Lean toolchain at three budgets

| Budget | Stack | Approx. monthly cost |
|---|---|---|
| **About $0** | GSC + API archive, Bing WMT, PostHog (free 1M events [S55]), Cloudflare AI Crawl Control and Web Analytics, Ahrefs Free, Screaming Frog free (500-URL spot crawls), Lighthouse CI, Pagefind, Rich Results Test, Google Trends, AlsoAsked free credits, manual 20-prompt panel | **$0** (prompt runner off) to **about $10** (one-engine runner) |
| **About $100** | Everything above, plus a Screaming Frog licence (about $23), a prompt runner on 3 engines (about $15–30), AlsoAsked Lite ($23), Keywords Everywhere credits (about $7). Optionally a Cloudflare paid plan to unlock the referral views (price not verified today) | **About $70–110** |
| **About $500** | Everything above, plus Ahrefs Lite ($129: keyword data, 750 tracked keywords, 150 AI prompt checks [S18]) or Semrush Starter ($199: includes 50 daily AI prompts [S21]), plus Peec Starter ($95 [S35]) or Rankscale Pro (€99 [S38]) as the one tracker, plus Sitebulb Pro (about $42) if the team prefers its hints to Screaming Frog | **About $300–450**. Keep the remainder unspent until data justifies it |

---

## Topic 2: Measurement

### 2.1 How consistent are AI answers?

| Claim | Label | Source |
|---|---|---|
| Same prompt, same platform: ChatGPT and Google AI returned the same brand list less than 1% of the time, and the same list in the same order less than 0.1% of the time. 12 prompts, each run 60–100 times per platform; 2,961 runs total; Nov–Dec 2025 | O | [S60] (SEJ, 30 Jan 2026), summarising SparkToro/Gumshoe [S59] |
| The *frequency* of appearing across many runs was more stable than rank. In tight categories, the top brands appeared in most answers. Human-written prompts for the same need had semantic similarity of 0.081, yet the brand set converged: the top 4 headphone brands appeared in 55–77% of 994 answers | O | [S60] |
| Conflict noted: co-author Gumshoe sells AI tracking. Not peer reviewed | O | [S60] |
| Citation distributions are power-law shaped. Many differences between domains sit inside the noise floor. Single-run metrics are "misleadingly precise". Perplexity, SearchGPT, Gemini; 9 daily runs plus 10-minute sampling | O | [S61] (arXiv 2603.08924 v3, 26 Aug 2026) |
| To reach a citation-share CI width of 0.05: Gemini needs n≈30–50 queries, Perplexity n≈90–100, SearchGPT n≥150 (sometimes it never converged). Domains less than about 5–7 points apart often overlap. Fix the sample size in advance; don't stop when the CI "looks narrow" | O | [S61] |
| Day-to-day swings: yahoo.com's share on SearchGPT ranged 0.092–0.160 over 9 days, nearly 2× | O | [S61] |
| Measure visibility "as a distribution rather than a single-point outcome" | O | [S62] (arXiv 2604.07585, Apr 2026; abstract only) |
| Practitioner rules of thumb: 50+ prompts and 7+ runs a day over 2–4 weeks [S65], versus 60 prompts × 5 runs in 4-week waves (Switas). They disagree, and both are vendor or opinion pieces | O (weak) | [S65] (seen) |

**Run-count maths (H, standard binomial).** The 95% half-width is 1.96·√(p(1−p)/n). At p = 0.30:

| Runs (n) | Half-width |
|---|---|
| 40 | ±14 pts |
| 100 | ±9 pts |
| 250 | ±5.7 pts |
| 1,000 | ±2.8 pts |

Runs of the *same* prompt are correlated, so the effective n lies between the number of prompts and prompts × runs. Breadth (more distinct prompts) narrows the interval faster than repeats. This agrees with [S61] and [S65].

**Recommendation for us (H):**
- 80 prompts in 6–8 topic clusters, 4 runs a month per engine: 320 observations per engine per month.
- Report the monthly cited-rate with a bootstrap CI over prompts.
- Call a change only when it exceeds about 10 points or the CIs don't overlap.
- Report quarterly trends, not weekly scores.

### 2.2 Does the API match the consumer product?

| Claim | Label | Source |
|---|---|---|
| Signed-in ChatGPT web sessions (Mar–Jul 2026, 80 questions, 20 runs each) were compared with the OpenAI Responses API with web search plus Google top results. Together the two stand-ins found only 26.2–28.3% of the pages ChatGPT cited, and 48.7–50.3% of the sites. Google alone found 6–9% of pages | O | [S63] (SEJ, 18 Oct 2026, on arXiv 2610.15382) |
| ChatGPT never searched the question's exact wording. About 40–45% of distinct pages appeared in only 1 of 20 runs | O | [S63] |
| Advice: track at site level as well as page level, rerun prompts, re-baseline after model changes, and ask whether a tool uses the API or the app | O | [S63] |
| Earlier evidence: UI and API cite different sources (news-source study; OpenAI forum reports that the API search differs) | O (weak) | search results, not fetched |
| Ahrefs and Semrush say they collect from the public web interfaces, not the API. Neither says whether sessions are logged in or out | V/O | [S19], [S23] |

**Implication (H):** the DIY API runner measures "how retrievable and citable our pages are to a model with web search". It does not measure what users see. Keep the metric at **domain level**. Calibrate it monthly against the manual UI panel. If the two diverge for 3 months running, that is the moment a UI-collecting tracker becomes worth paying for.

### 2.3 Personalization and geography

- A declared location changes which sources ChatGPT cites for local questions. The differences across countries (0.28) are larger than between two US cities (0.14). With no location given, ChatGPT tends to answer for a US user [S66] (seen; O, preprint).
- ChatGPT memory and custom instructions carry inferred user traits (arXiv 2511.04706, seen; O).
- No synthetic tracker reproduces a real user's memory. Fix the country and run logged out. Treat results as "the generic user in country X" (H).

### 2.4 Real AI referral traffic

| Claim | Label | Source |
|---|---|---|
| Ahrefs Web Analytics, 126,535 sites, Nov 2026: Google 23.87% of visits, all search 26.57%, ChatGPT 0.47%, all AI assistants 0.60%. Google sent about 51× ChatGPT. ChatGPT is about 78% of AI-assistant visits | O | [S68] (updated 13 Dec 2026) |
| SE Ranking, 101,574 GA-connected sites, Jan 2025–Apr 2026: AI 0.32% of traffic; organic 42.75% (about 134×). ChatGPT 74.8% of AI, Gemini 11.6%, Perplexity 7.2%. AI visitors spend 67.7% more time, but those engagement figures come from Jan–Apr 2025 data | O | [S69] (18 Jun 2026) |
| Conductor, 13,770 domains, 3.3B sessions, May–Sep 2025, US: AI referrals 1.08% overall (IT 2.80%, Communication Services 0.25%). ChatGPT about 87% of AI referrals. GA groups AI Mode with organic | O | [S70] (updated 6 Jul 2026) |
| Similarweb: only 6.8% of US ChatGPT answers carried an external link (May 2026, up from about 1%). 95% of ChatGPT users also use Google. 58.8% of AI referral visits land on the homepage, while 65% of cited URLs are 2–3 folders deep | O | [S71] (30 Jul 2026) |
| Adobe (US retail): AI referrals +62% YoY in Jul 2026; conversion 60% above non-AI traffic; revenue per visit +53% | O (vendor panel; seen) | [S72] |
| "LLM visitors convert at twice the rate" is a single-vendor quote inside Conductor's report | O (weak) | [S70] |
| Cloudflare: crawl-to-refer in Jul 2025 was Anthropic 38,066:1, OpenAI 1,091:1, Perplexity 195:1, Google 5.4:1. AI crawling purpose: 80% training, 18% search, 2% user action (12 months) | O | [S73] (29 Aug 2025) |
| A 2026 claim that Anthropic's ratio fell to 484:1 is third-party and unverified | S | [S74] (seen) |

**Labelling and dark traffic:**
- ChatGPT citation links usually carry `utm_source=chatgpt.com` plus a referrer. ChatGPT search results pass a referrer without UTMs. Gemini, Perplexity and Claude pass a referrer only [S16] (O).
- In-app browsers and mobile apps often send neither, so those visits land in Direct [S15] (O).
- **An October 2026 incident:** around the GPT-6 rollout, ChatGPT links lost both UTM and referrer. Across about 500 pages, ChatGPT referrals fell about 31k a day while Direct rose about 26k a day. It was fixed on 15 Oct 2026 [S17] (O).
- **Lesson (H):** watch Direct to blog posts deeper than the homepage (`/blog/*`) as a dark-AI proxy, and annotate known incidents.

### 2.5 Zero-click and the CTR effects of AI Overviews

| Claim | Label | Source |
|---|---|---|
| Pew: 900 US adults, browsing in Mar 2025, 68,879 searches; 18% showed an AI summary. With a summary, users clicked a result 8% of the time, versus 15% without; they clicked links inside the summary 1% of the time. Sessions ended 26% of the time with a summary versus 16% without | O | [S76] (22 Jul 2025) |
| Ahrefs: 300k keywords, GSC aggregate data, Dec 2023 vs Dec 2025. Position-1 CTR with an AI Overview was about 58% below forecast (−34.5% in its Apr 2025 run). Effect fades by position: −19% at #10. Correlational | O | [S75] (4 Feb 2026) |
| Others cited by Ahrefs: Seer −49.4% to −65.2%; Authoritas −47.5%; Kevin Indig >50% | O (secondary) | [S75] |
| **The only randomized test:** ISB/CMU, 1,065 US desktop Chrome users, Jan–Feb 2026, pre-registered. Hiding AI Overviews raised outbound clicks from 0.38 to 0.61 per search. Organic clicks fell 38% on AI Overview queries. Zero-click went from 54% to 72%. Satisfaction showed no difference. Not peer reviewed | O | [S77] (27 Apr 2026) |
| Google's counter-claim: total organic clicks are "relatively stable" YoY, with "slightly more quality clicks". No data published. Liz Reid later framed the lost clicks as "bounce clicks" | V (claim) / unsupported | [S78] (6 Aug 2025, seen), [S77] |

**Takeaway (H):** for informational queries where an AI Overview shows, plan on 35–60% lower CTR at the top positions. Judge pages on impressions and AI-feature clicks [S3], not CTR alone. Compare a page's AI CTR with its own overall CTR, not with site averages [S3 area] (O).

### 2.6 What is measurable and what is a proxy

**Measurable (counts from first-party systems):**
- GSC clicks, impressions, CTR and position, overall and for generative AI by page [S1–S5]
- Indexing state from URL Inspection
- Bing AI citations by page, grounding queries (sampled) and citation share [S11, S12]
- Referral sessions and conversions with an identifiable AI referrer or UTM (PostHog/GA4)
- AI-crawler requests by path from the Cloudflare edge [S48]
- Citation yes/no on a **fixed** prompt set, with stated n, engine, country, date and collection method (API or UI)

**Directional proxies (use them for trend, never as targets):**
- Vendor "share of voice", "visibility score", "AI readiness score", "estimated impressions" (Ahrefs itself calls this "a modeling choice, not a validated relationship" [S19])
- Brand-mention counts in synthetic answers
- Position or rank inside an AI answer (SparkToro: "full of baloney" [S60])
- Keyword volumes from clickstream
- Content-optimizer scores

**Warning (H, grounded in [S60, S61, S63, S67]):** no universal "GEO score" exists. Every such score hides a choice of prompts, engines, run count, country, collection method and formula, and tools disagree by multiples on the same site [S67]. Reject any KPI that lacks a denominator and a confidence interval.

### 2.7 Per-article scoring rubric

Score each post monthly once it is 60+ days old. Inputs are first-party only. Weights are a starting point (H). Recalibrate after 6 months by checking which components predict signups.

| # | Component | Input (source) | Scoring | Weight |
|---|---|---|---|---|
| G1 | **Gate: indexed** | URL Inspection `coverageState` = indexed, and Google's canonical = ours | Pass/fail. A fail scores 0 and goes to the fix queue | gate |
| G2 | **Gate: tech hygiene** | Lighthouse CI SEO ≥ 95 and perf budget met; schema valid; no broken links | Pass/fail | gate |
| 1 | Search demand | GSC impressions, 28 days (scope overall) | Percentile within the post's publish-month cohort | 25 |
| 2 | Click efficiency | CTR residual = page CTR − site CTR curve at the page's average position (fit from our own GSC data) | +/− mapped to 0–100 | 15 |
| 3 | Google AI-feature presence | GSC generative-AI impressions and clicks for the page (API, page dim) | 0 if none; else percentile | 15 |
| 4 | Bing/Copilot citations | Bing AI Performance page-level citations, 30 days | 0 if none; else percentile | 10 |
| 5 | AI retrieval interest | Cloudflare search/user-fetch crawler hits to the path, 30 days (exclude training crawlers) | Percentile | 5 |
| 6 | Prompt-set citation | API runner plus manual panel: share of runs citing this URL or its cluster's domain-level answer | Only for posts mapped to a tracked prompt; else neutral 50 | 10 |
| 7 | Outcome | PostHog: signups and app installs attributed to sessions landing on the post (first touch), per 1k sessions | Percentile | 20 |

**Actions (H):**
- Below 20 after 6 months with low impressions: merge or prune.
- Impressions high but CTR residual negative: rewrite the title and description.
- Components 3, 4 or 5 high but outcome low: improve the in-post CTA.
- Fails G1: fix the canonical, internal links or thin content.

### 2.8 Dashboard spec

Owners are roles. Cadence D = daily, W = weekly, M = monthly.

| Metric | Source | Cadence | Formula | Owner | Threshold or alert |
|---|---|---|---|---|---|
| Posts indexed % | URL Inspection API sweep | W | indexed ÷ published (posts ≥ 14 days old) | SEO lead | < 90% → investigate |
| Time to index | URL Inspection plus publish date | W | median days from publish to first `indexed` | SEO lead | > 14 days |
| Organic clicks / impressions | GSC API (overall) | D pull, W review | sum over /blog/* | SEO lead | −20% WoW on a 4-week average |
| CTR residual (site) | GSC API | M | Σ clicks ÷ Σ expected clicks from the position curve | Content lead | < 0.85 |
| Google AI-feature clicks / impressions | GSC API `scope=generativeAi` | W | sum; AI share = AI clicks ÷ overall clicks | SEO lead | trend only (new data, no baseline) |
| Pages with AI-feature impressions | GSC API | M | count of distinct pages with > 0 | SEO lead | trend |
| Bing AI citations, cited pages | Bing WMT AI Performance (export) | M | total citations; distinct cited pages | SEO lead | trend; −30% MoM → check |
| Bing citation share (top grounding queries) | Bing WMT | M | as reported [S12] | SEO lead | trend |
| AI-referral sessions | PostHog (referrer/UTM regex) | W | sessions where `$referring_domain` or `utm_source` matches the AI regex | Growth | trend; sudden −50% with a Direct spike → attribution incident [S17] |
| AI-referral conversion rate | PostHog | M | signups ÷ AI sessions vs the same for organic | Growth | flag if n < 100 sessions (don't report) |
| Dark-AI proxy | PostHog | W | Direct sessions landing on /blog/* (not the homepage) | Growth | annotate only |
| AI crawler hits by class | Cloudflare AI Crawl Control / Logpush | W | requests by crawler × path pattern | Eng | sudden 0 for a search crawler → check WAF/robots |
| Prompt-set citation rate | DIY runner (API), per engine | M | mean over prompts of (cited runs ÷ runs); 95% bootstrap CI over prompts; n stated | SEO lead | report only when CI half-width ≤ 10 pts; change "real" if > 10 pts or CIs don't overlap |
| UI panel agreement | Manual 20-prompt panel vs runner | M | % of prompts where UI and API agree on cited yes/no | SEO lead | < 60% for 3 months → consider a UI-based tracker |
| Lighthouse CI pass rate | CI | per PR | % of PRs passing budgets | Eng | < 100% blocks merge |
| Article score distribution | Rubric 2.7 | M | histogram; % below 20 | Content lead | > 30% of posts aged 6 months+ below 20 → review editorial strategy |

---

## Source register

All accessed 2026-12-14. "Fetched" means I read the page; "seen" means search-result snippet only.

| ID | URL | Publisher date | Status |
|---|---|---|---|
| S1 | https://developers.google.com/search/blog/2026/06/gen-ai-performance-reports | 2026-06-03 | fetched |
| S2 | https://support.google.com/webmasters/answer/16984139 | undated help | fetched |
| S3 | https://ppc.land/google-now-shows-websites-how-many-clicks-its-ai-answers-send/ | 2026-12-01 | fetched |
| S4 | https://developers.google.com/webmaster-tools/v1/searchanalytics/query | undated ref | fetched |
| S5 | https://seroundtable.com/google-sc-ai-api-access-42726.html | 2026-12-09 | fetched |
| S6 | https://developers.google.com/search/blog/2023/02/bulk-data-export | 2023-02 | fetched |
| S7 | https://support.google.com/webmasters/answer/96568 | undated help | fetched |
| S8 | https://support.google.com/webmasters/answer/7576553 | undated help | fetched |
| S9 | https://developers.google.com/search/blog/2025/11/search-console-branded-filter | 2025-11-20 | seen |
| S10 | https://developers.google.com/search/blog/2025/10/search-console-query-groups | 2025-10-27 | seen |
| S11 | https://blogs.bing.com/webmaster/February-2026/Introducing-AI-Performance-in-Bing-Webmaster-Tools-Public-Preview | 2026-02-10 | fetched |
| S12 | https://blogs.bing.com/search/June-2026/New-AI-Visibility-Insights-in-Bing-Webmaster-Tools-Intents-Topics-Citation-Share-Compare | 2026-06-16 | fetched |
| S13 | https://www.searchenginejournal.com/bing-site-scan-tool-audits-sites-for-technical-seo-issues/371480 | c. 2020 | seen |
| S14 | https://support.google.com/analytics/answer/9756891 | undated help | fetched |
| S15 | https://www.searchenginejournal.com/google-analytics-adds-ai-assistant-as-default-channel-group/574974/ | 2026-05-14 | fetched |
| S16 | https://www.seerinteractive.com/insights/are-ai-sites-like-chatgpt-sending-your-website-traffic | 2024-12-02, upd. 2026-06-22 | fetched |
| S17 | https://www.seroundtable.com/utm-parameters-missing-chatgpt-42299.html | 2026-10-14 | fetched |
| S18 | https://ahrefs.com/pricing | live | fetched |
| S19 | https://ahrefs.com/blog/brand-radar-methodology/ | 2026-02-26 | fetched |
| S20 | https://ahrefs.com/webmaster-tools/ | live | seen |
| S21 | https://www.semrush.com/prices/ | live | fetched |
| S22 | https://www.semrush.com/pricing/ai/ | live | fetched |
| S23 | https://www.semrush.com/kb/1607-semrush-ai-visibility-data | live | seen |
| S24 | https://www.screamingfrog.co.uk/seo-spider/licence/ | live | seen (403 on fetch) |
| S25 | https://getspike.ai/blog/screaming-frog-pricing/ | 2026-08-04 | fetched |
| S26 | https://www.screamingfrog.co.uk/seo-spider-22/ | 2025 | seen |
| S27 | https://sitebulb.com/pricing/ | live | fetched |
| S28 | https://www.capterra.com/p/169089/Sitebulb/pricing/ | 2026 | seen |
| S29 | https://surfer.ai/pricing/ | live (Cyber Week promo shown) | fetched |
| S30 | https://www.clearscope.io/pricing | live | fetched |
| S31 | https://www.frase.io/pricing | live | fetched |
| S32 | https://www.siteimprove.com/marketmuse/ | live | fetched |
| S33 | https://www.tryprofound.com/pricing | live | fetched |
| S34 | https://otterly.ai/pricing | live | fetched |
| S35 | https://peec.ai/pricing | live | fetched |
| S36 | https://www.athenahq.ai/pricing | live | fetched |
| S37 | https://scrunch.com/pricing | live | fetched |
| S38 | https://rankscale.ai/pricing | live | fetched |
| S39 | https://higoodie.com/pricing | live | fetched |
| S40 | https://www.evertune.ai/pricing | live | fetched |
| S41 | https://alsoasked.com/pricing | live | fetched |
| S42 | https://answerthepublic.com/pricing | live | fetched |
| S43 | https://keywordseverywhere.com/credits.html | live | fetched |
| S44 | https://masterblogging.com/mangools-pricing/ | 2026 | seen |
| S45 | https://app.neilpatel.com/en/pricing | live | seen |
| S46 | https://developers.google.com/search/apis/trends | live | seen |
| S47 | https://developers.cloudflare.com/ai-crawl-control/ | live | fetched |
| S48 | https://developers.cloudflare.com/ai-crawl-control/features/analyze-ai-traffic/ | live | fetched |
| S49 | https://developers.cloudflare.com/logs/logpush/ | live | fetched |
| S50 | https://developers.cloudflare.com/logs/reference/log-fields/zone/http_requests/ | live | fetched |
| S51 | https://developers.cloudflare.com/web-analytics/about/ | live | fetched |
| S52 | https://knownagents.com/pricing (darkvisitors.com/pricing 301 redirects here) | live | fetched |
| S53 | https://plausible.io/ | live | fetched |
| S54 | https://umami.is/pricing | live | fetched |
| S55 | https://posthog.com/pricing | live | fetched |
| S56 | https://github.com/GoogleChrome/lighthouse-ci | live | fetched |
| S57 | https://pagefind.app/ | live | fetched |
| S58 | https://developers.openai.com/api/docs/pricing | live | fetched |
| S59 | https://sparktoro.com/blog/new-research-ais-are-highly-inconsistent-when-recommending-brands-or-products-marketers-should-take-care-when-tracking-ai-visibility/ | Jan 2026 | linked from S60, not fetched |
| S60 | https://www.searchenginejournal.com/ai-recommendations-change-with-nearly-every-query-sparktoro/566242/ | 2026-01-30 | fetched |
| S61 | https://arxiv.org/abs/2603.08924 (and /html/2603.08924v3) | v1 2026-03-09, v3 2026-08-26 | fetched |
| S62 | https://arxiv.org/abs/2604.07585 | 2026-04-08 | fetched (abstract) |
| S63 | https://searchenginejournal.com/openais-api-only-partly-matched-chatgpts-citations-paper-finds/593304/ | 2026-10-18 | fetched |
| S64 | https://metehan.ai/articles/how-ai-visibility-tools-collect-data/ | 2026-09-06 | fetched (affiliate disclosure) |
| S65 | https://www.cmswire.com/digital-experience/your-chatgpt-visibility-score-needs-a-margin-of-error/ | 2026 | seen |
| S66 | https://arxiv.org/pdf/2610.24081 | Oct 2026 | seen |
| S67 | https://dev.to/kenimo49/i-plugged-the-same-site-into-7-ai-citation-trackers-they-reported-7-different-numbers-3a42 | 2026 | seen |
| S68 | https://ahrefs.com/benchmarks/ai-vs-search | upd. 2026-12-13 | fetched |
| S69 | https://seranking.com/blog/ai-traffic-research-study/ | 2026-06-18 | fetched |
| S70 | https://www.conductor.com/academy/aeo-geo-benchmarks-report/ | upd. 2026-07-06 | fetched |
| S71 | https://www.searchenginejournal.com/ai-search-isnt-replacing-google-its-layering-on-top-similarweb-data/583378/ | 2026-07-30 | fetched |
| S72 | https://www.digitalcommerce360.com/2026/08/19/adobe-ai-referral-traffic-data-july-2026/ | 2026-08-19 | seen |
| S73 | https://blog.cloudflare.com/crawlers-click-ai-bots-training/ | 2025-08-29 | fetched |
| S74 | https://seomator.com/blog/crawl-to-refer-ratio-ai-crawlers-llm-bots | Oct 2026 | seen |
| S75 | https://ahrefs.com/blog/ai-overviews-reduce-clicks-update/ | 2026-02-04 | fetched |
| S76 | https://www.pewresearch.org/short-reads/2025/07/22/google-users-are-less-likely-to-click-on-links-when-an-ai-summary-appears-in-the-results/ | 2025-07-22 | fetched |
| S77 | https://www.searchenginejournal.com/ai-overviews-cut-organic-clicks-38-field-study-finds/573145/ | 2026-04-27 | fetched |
| S78 | https://blog.google/products/search/ai-search-driving-more-queries-higher-quality-clicks/ | 2025-08-06 | seen |
| S79 | https://developers.google.com/search/blog/2025/06/simplifying-search-results ; https://searchengineland.com/google-to-no-longer-support-faq-rich-results-476957 | 2025-06-12 ; 2026 | seen |

## Not verified in this session

- Cloudflare paid-plan prices
- Anthropic and Google search-tool API prices
- The URL Inspection API quota
- The exact GSC retention wording
- Official prices for Sitebulb Lite/Pro, Mangools and Ubersuggest (third-party listings only)
- The original SparkToro post and the Adobe PDFs (read through secondary coverage)
- Seer Interactive's original CTR study
