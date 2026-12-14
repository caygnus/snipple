# 5. Tool comparison (prices checked 2026-12-14)

Ranked shortlist of tools for SEO, AEO and GEO work, with price, data source and verdict, and a lean toolchain at three budgets. Prices change often; recheck before buying. Full source registers: [evidence/e-tools-measurement.md](evidence/e-tools-measurement.md) (sources S1 to S79 there), [evidence/f-posthog.md](evidence/f-posthog.md) and [evidence/g-free-tracking.md](evidence/g-free-tracking.md) (sources S1 to S88 there). Free-tier setup steps are in [the analytics and free-tracking guide](09-analytics-and-free-tracking-setup.md).

Labels: **VERIFIED** (vendor's own pricing page or docs, fetched 2026-12-14), **OBSERVED** (independent test, third-party listing or a GitHub repo page), **HYPOTHESIS**, **SPECULATION**. Every price below is a list price on 2026-12-14, "monthly" billing unless stated.

## Short answer

1. **Start with the first-party tools, all free:** Google Search Console (plus a daily API archive), Bing Webmaster Tools (AI Performance), Cloudflare AI Crawl Control, PostHog (already in the app), Lighthouse CI. They give real counts, not samples.
2. **Paid AI-visibility trackers all run made-up prompts and disagree by multiples.** Buy one only after the free prompt runner has shown a gap it cannot fill. The cheapest that stores enough runs to compute an interval: Peec Starter ($95) or Rankscale Pro (EUR 99).
3. **Skip content optimisers** (Surfer, Clearscope, Frase, MarketMuse): their scores come from term frequencies in today's top 10 and no independent evidence shows a higher score raises rankings or AI citations (HYPOTHESIS; none found).
4. **Everything else is a convenience:** a crawler licence (Screaming Frog), keyword data (Ahrefs or Semrush), PAA research (AlsoAsked).

## Comparison table

| Tool | Purpose | Data source | Price today | Verdict |
| --- | --- | --- | --- | --- |
| **Google Search Console** | Google impressions, clicks, CTR, position; indexing; generative-AI report (clicks and CTR since 2026-12-01; API `scope=generativeAi` since 2026-12-09) | First-party Google logs | Free | **Essential.** The only first-party AI Overviews and AI Mode data. No query data in the AI report; its clicks are already inside overall totals. VERIFIED [Google](https://developers.google.com/search/blog/2026/06/gen-ai-performance-reports) (2026-06-03), OBSERVED [PPC Land](https://ppc.land/google-now-shows-websites-how-many-clicks-its-ai-answers-send/) (2026-12-01) |
| GSC API plus archive job | Beat the 16-month UI limit and the 1,000-row UI cap | First-party | Free (1,200 queries a minute per site; top rows only, about 50,000 rows a day per search type; anonymised queries dropped) | **Essential.** Daily Action into a Sheet, CSV or D1. VERIFIED [limits](https://developers.google.com/webmaster-tools/limits) |
| **Bing Webmaster Tools** | Bing data; AI Performance (citations, grounding queries, Citation Share); IndexNow; Site Scan | First-party Microsoft | Free | **Essential.** The only first-party citation report from any engine. No clicks, no export or API found. VERIFIED [Bing](https://blogs.bing.com/webmaster/February-2026/Introducing-AI-Performance-in-Bing-Webmaster-Tools-Public-Preview) (2026-02-10), [Bing](https://blogs.bing.com/search/June-2026/New-AI-Visibility-Insights-in-Bing-Webmaster-Tools-Intents-Topics-Citation-Share-Compare) (2026-06-16) |
| **PostHog** (already in the app) | Web and product analytics, AI-referral channel, heatmaps, funnels, web vitals, Search Console source | First-party JavaScript | Free: 1M events, 5,000 replays, 1,500 survey responses, 100k exceptions a month; heatmap ingest free; ingestion stops at the cap on the free plan. VERIFIED [PostHog pricing](https://posthog.com/pricing) | **Use on the blog.** One person graph with the app, no new vendor. Privacy decision first (D-2 in [the roadmap](06-implementation-roadmap.md)) |
| **Cloudflare AI Crawl Control** | AI-crawler requests by crawler and path; compliance flags | Cloudflare edge | All plans; referral views paid | **Essential.** Turn it on. VERIFIED [Cloudflare](https://developers.cloudflare.com/ai-crawl-control/) (2026-08-14) |
| Cloudflare GraphQL Analytics and Logpush | Raw per-bot request counts and logs without a Worker invocation | Cloudflare edge | GraphQL: all plans, at least 31 days. Logpush: Free, Pro, Business and Enterprise since 2026-09-30 (first 25 GB a month included to Cloudflare destinations such as R2) | **Use.** Cheapest raw source; may ask for a payment card (HYPOTHESIS). VERIFIED [Cloudflare](https://developers.cloudflare.com/logs/logpush/), [changelog](https://developers.cloudflare.com/changelog/product/logs/) (2026-09-30) |
| Google Analytics 4 | Sessions, default "AI Assistant" channel | First-party tag | Free | **Optional.** PostHog covers it. VERIFIED [Google](https://support.google.com/analytics/answer/9756891) |
| Cloudflare Web Analytics | Cookieless page views | Injected beacon | Free | **Backup only.** Not zero-script (it injects a beacon), no UTMs, no custom events. VERIFIED [Cloudflare](https://developers.cloudflare.com/web-analytics/faq/) (2026-07-14) |
| Microsoft Clarity | Free heatmaps and replay; AI channel group | Third-party script | Free | **Skip for us.** Uses cookies; explicit consent in the EEA, UK and Switzerland; third-party script. VERIFIED [Microsoft](https://learn.microsoft.com/en-us/clarity/faq) (2026-11-19) |
| Plausible CE, Umami | Privacy analytics | Own scripts | Plausible CE free self-hosted (funnels not in CE); Umami Cloud free 100k events a month | **Skip.** PostHog already covers it |
| Known Agents (formerly Dark Visitors) | Agent analytics, robots.txt generation | Events you send | Free up to 100k events a month | **Skip.** Cloudflare already sees every crawler |
| **Ahrefs Webmaster Tools** | Free site audit and backlinks for verified sites | Ahrefs crawler | Free | **Use.** Best free backlink list |
| Ahrefs paid | Keywords, rank tracking, Brand Radar | Clickstream-modelled volumes; synthetic AI prompts | Starter $29; Lite $129; Standard $249; Advanced $449; Brand Radar add-on from $199 | **Lite at the $500 tier only.** Brand Radar discloses its limits: "directional", estimated impressions "a modeling choice". VERIFIED [Ahrefs](https://ahrefs.com/pricing), [methodology](https://ahrefs.com/blog/brand-radar-methodology/) (2026-02-26) |
| Semrush | Suite; AI Visibility Toolkit | Panel data; prompt database collected from the ChatGPT interface | SEO $139; Starter $199 (50 AI prompts); AI Visibility alone $99 (annual, 25 prompts) | **Alternative to Ahrefs.** Pick one. VERIFIED [Semrush](https://www.semrush.com/prices/) |
| **OpenSEO** (self-hosted, MIT) | Keyword research, rank tracking, backlinks, site audits, Search Console and GA4 connections, AI visibility, MCP server and agent skills | DataForSEO API (third-party data you pay for per call); your own Search Console and GA4 | Software free (MIT). Self-host on Docker or Cloudflare. DataForSEO pay-as-you-go: $1 free credit, **$50 minimum top-up**. Hosted: $10 a month plus 28% on every DataForSEO request. VERIFIED [README](https://github.com/every-app/open-seo) (read 2026-12-14) | **Best candidate to replace Ahrefs or Semrush at the $100 to $500 tiers.** Not run by us; see [the OpenSEO notes](#openseo-self-hosted-suite). |
| **Screaming Frog** | Desktop crawler; JS rendering; GSC and PageSpeed APIs | Your crawl | Free up to 500 URLs; GBP 199 a year per licence (about $279) | **Buy at the $100 tier.** 500 URLs is too few for 1,000 to 2,000 posts. OBSERVED [third-party listing](https://getspike.ai/blog/screaming-frog-pricing/) (2026-08-04); the official page blocked fetching |
| Sitebulb | Crawler with prioritised hints | Your crawl | Lite about $18, Pro about $42 a month; cloud from GBP 95 | **Optional.** Pick one crawler. OBSERVED [Capterra](https://www.capterra.com/p/169089/Sitebulb/pricing/), VERIFIED [Sitebulb](https://sitebulb.com/pricing/) |
| Surfer, Clearscope, Frase, MarketMuse | Content scoring, briefs, AI trackers | SERP term statistics | Surfer $95 to $219; Clearscope $129 / $399; Frase $69; MarketMuse sold within Siteimprove (no public price) | **Skip.** No independent evidence of benefit. A free brief template does the job (AlsoAsked questions, top-10 headings, our own GSC queries) |
| **Peec AI** | AI-answer tracking | Synthetic prompts | Starter $95 (50 prompts, 3 models, daily) | **Best-value tracker** if you buy one. VERIFIED [Peec](https://peec.ai/pricing) |
| Rankscale | AI tracker | Credits | Pro EUR 99; 7-day trial | **Alternative to Peec.** VERIFIED [Rankscale](https://rankscale.ai/pricing) |
| Otterly.AI | AI-answer tracking | Synthetic prompts | Lite EUR 29 (16 prompts); Standard EUR 189 | **Cheapest paid probe;** Lite holds too few prompts to measure. VERIFIED [Otterly](https://otterly.ai/pricing) |
| Profound, Scrunch, AthenaHQ, Goodie, Evertune | Enterprise AI visibility | Synthetic prompts | Profound enterprise only; Scrunch $250; AthenaHQ $295; Goodie $295; Evertune $60 / $800 | **Skip.** Only Evertune publishes a sampling depth. VERIFIED on each vendor's pricing page |
| AlsoAsked | People Also Ask trees | Live scrape (HYPOTHESIS) | $12 / $23 / $47 a month | **Cheap and useful** for question research. VERIFIED [AlsoAsked](https://alsoasked.com/pricing) |
| AnswerThePublic, Ubersuggest, Mangools | Autocomplete questions; light suites | Own data | $20 to $199; about $29; about $29 to $30 | **Skip.** AlsoAsked plus Search Console and free autocomplete is enough |
| Keywords Everywhere | Volume and CPC in the browser | Third-party volumes | Credit packs from $80 (about $7 a month) | **Cheap volume** |
| Google Trends | Relative demand | Google | Free; API is an invite-only alpha | **Use** |
| Rich Results Test, Schema Markup Validator | Structured-data validation | Google, schema.org | Free | **Use in the template check.** No API found |
| **Lighthouse CI**, PageSpeed Insights API, CrUX History API | Speed and Core Web Vitals | Lab and field | Free; CrUX returns nothing until a site passes an unpublished traffic threshold | **Essential in CI.** The Looker Studio CrUX dashboard was retired late 2025 |
| lychee | Broken-link checker | Your build | Free, Apache-2.0 | **Use in CI** |
| Pagefind | Static on-site search | Build-time index | Free | **Use** when there are hundreds of posts |
| **DIY prompt runner** | Fixed prompt set against model APIs with web search | API, not the app | Gemini grounding: 5,000 grounded requests a month on the **paid** tier, then $14 per 1,000; Anthropic $10 per 1,000 searches; OpenAI $10 per 1,000 calls; Perplexity Search API $5 per 1,000 | **Build it.** About $5 to $30 a month. It measures API behaviour, not what users see |

Pricing sources for the last row: VERIFIED [Gemini](https://aistudio.google.com/docs/pricing) (the free tier offers only 500 grounded requests a day on Gemini 2.5 Flash and Flash-Lite and the prompts may be used to improve Google's products), [Anthropic](https://platform.claude.com/docs/en/agents-and-tools/tool-use/web-search-tool), [OpenAI](https://developers.openai.com/api/docs/pricing), [Perplexity](https://docs.perplexity.ai/getting-started/pricing).

## OpenSEO: self-hosted suite

`github.com/every-app/open-seo` (MIT licence, created 2026-02-27, last push 2026-12-09, about 30,600 stars, 92 open issues, TypeScript; all from the GitHub API on 2026-12-14) is an open-source alternative to Ahrefs and Semrush. It has keyword research, rank tracking, competitor insights, backlinks, site audits, AI visibility, Search Console and GA4 connections and an IndexNow feature, and it exposes an MCP server plus agent skills so Claude Code or another agent can drive it. Source notes: [evidence/h-openseo.md](evidence/h-openseo.md). We read its README, docs list, skills list and the cost constants in its source; we did not run it.

| Question | Answer | Label |
| --- | --- | --- |
| What does it cost? | The software is free. Data comes from DataForSEO, billed per call from a prepaid balance (minimum top-up $50, $1 free credit). Code comments give unit costs: a keyword or Labs task about $0.012 plus $0.00012 a row; a backlinks task $0.024 plus $0.000036 a row. A small site's keyword and backlink research is likely a few dollars a month (HYPOTHESIS from those constants; DataForSEO's own page not checked) | OBSERVED (source comments) |
| Where is the data from? | DataForSEO (a third-party data vendor), not Google or Bing directly. Volumes, backlinks and rank data are the vendor's estimates, like Ahrefs and Semrush. How close they are to Ahrefs was not tested | VERIFIED who; HYPOTHESIS on quality |
| What does it do that our free stack does not? | Keyword and competitor research, backlink data and a site audit in one tool, with an agent-friendly MCP. It overlaps our Search Console archive job and IndexNow ping (it has features for both) | VERIFIED features |
| How does AI visibility work? | For ChatGPT, Gemini, Google AI Overviews and AI Mode it uses DataForSEO "LLM Scraper" endpoints, which collect the answers from the consumer products. For Claude and Perplexity it uses DataForSEO's live model API at roughly $0.04 to $0.18 an answer with web search (source comments) | OBSERVED |
| Risk | The scraper path is the terms-of-service grey area in [the tool comparison above](#open-source-and-free-ai-visibility-trackers): OpenAI's terms forbid programmatic extraction of output and Google calls rank-check scraping a violation, and a vendor carrying the operational risk does not remove it. Third-party data vendor lock-in. A young project (created in 2026) with many open issues. Its skills and MCP give an agent write access to your keys and project data, so review them before installing | VERIFIED terms; HYPOTHESIS on the rest |
| Licence fit | MIT, compatible with our AGPL repo for reading, copying or adapting small parts | VERIFIED |

**Verdict (HYPOTHESIS, not tested).** Worth a trial as the paid-suite substitute: self-host it, connect our Search Console, put $50 on DataForSEO and use keyword research, backlinks and the site audit. Use its AI visibility only for the engines that go through a model API (Claude, Perplexity), or leave it off, and keep our own prompt runner as the AI scoreboard ([measurement spec](08-measurement-dashboard-spec.md)). Do not install its agent skills into the repo's skill set: our `snipple-seo` skill is deliberately self-contained, and OpenSEO's skills need its MCP server and account to work. Setting it up needs a DataForSEO account and a prepaid balance, so that step is the owner's.

## Open-source and free AI-visibility trackers

| Repo | Licence | Stars, last push (GitHub API, 2026-12-14) | How it queries | Notes |
| --- | --- | --- | --- | --- |
| `limelit-co/open` | Apache-2.0 | 447, 2026-11-30 | One Go binary on SQLite; `api` mode uses the vendors' APIs with web search on; `scraped` mode uses paid scrapers and labels metrics by mode | **Best fit** in `api`-only mode |
| `TheCraigHewitt/namedrop` | MIT | 11, 2026-10-29 | One Cloudflare Worker with Cron, D1 and Access; leans on a scraper for ChatGPT | Matches our stack but new; README warns the scraper "sits in ToS-gray territory" |
| `elmohq/elmo` | MIT | 869, 2026-12-11 | Scrapes consumer apps through a paid scraper | Heavy; terms risk |
| `danishashko/geo-aeo-tracker` | MIT | 346, 2026-11-11 | Bright Data scraper plus APIs | Terms risk |
| `oneglanse/oneglanse` | MIT | 277, 2026-11-13 | Browser automation of **logged-in consumer accounts** | **Avoid**: automating consumer UIs breaks OpenAI's terms |

Source: [evidence/g-free-tracking.md section 3.2](evidence/g-free-tracking.md). A 100-line script of our own against one or two search-grounded APIs is equally reasonable.

**Terms trap.** OpenAI's Terms of Use (effective 2026-01-01) forbid programmatic extraction of Output, and Google's spam policy calls scraping results for rank checking a violation. Do not automate the consumer chat or search interfaces, directly or through a "scraper API" (the vendor carries the operational risk, not the terms question). Use the official APIs. VERIFIED [OpenAI terms](https://openai.com/policies/row-terms-of-use/), [Google spam policies](https://developers.google.com/search/docs/essentials/spam-policies).

## Ranked shortlist

1. Google Search Console plus the daily API archive.
2. Bing Webmaster Tools (AI Performance, IndexNow).
3. PostHog on the marketing site with the AI-referral channel and a signup source on links.
4. Cloudflare AI Crawl Control plus a weekly GraphQL or Logpush pull.
5. Lighthouse CI, lychee and structured-data validation in CI.
6. The DIY prompt runner plus the 20-prompt manual panel.
7. A Screaming Frog licence.
8. Ahrefs Webmaster Tools, AlsoAsked, Google Trends, Keywords Everywhere.
9. One paid suite: Ahrefs Lite or Semrush.
10. One AI tracker (Peec or Rankscale), only after item 6 has run for three months and shown a gap only a tracker can fill.

## Lean toolchain at three budgets

| Budget | Stack | Approx. monthly cost |
| --- | --- | --- |
| **About $0** | Items 1 to 5 above; Ahrefs Webmaster Tools; Screaming Frog free for 500-URL spot crawls; Google Trends; the manual 20-prompt panel; one Google Sheet as the dashboard | **$0** (prompt runner off) to about $10 (one-engine runner) |
| **About $100** | The $0 stack plus a Screaming Frog licence (about $23 a month), a three-engine prompt runner (about $15 to $30), AlsoAsked Lite ($23), Keywords Everywhere credits (about $7) | **About $70 to $110** |
| **About $500** | The $100 stack plus Ahrefs Lite ($129) or Semrush Starter ($199), plus Peec Starter ($95) or Rankscale Pro (EUR 99), plus optionally a Cloudflare paid plan for referral views (price not verified) | **About $300 to $450**; leave the rest unspent until data justifies it |

## Things that look free but are not

1. The BigQuery sandbox as a Search Console archive: tables expire after 60 days and bulk export does not backfill.
2. Gemini's "5,000 free grounded prompts a month": a paid-tier allowance.
3. `run_worker_first` on HTML to log crawlers: every match is a billed invocation and on Free past 100,000 a day the site returns 429.
4. Free "AI visibility" checkers (Ahrefs, Semrush, HubSpot): one-time snapshots (top 5, three a day, or training data only). Otterly, Peec and Rankscale offer trials, not free plans.
5. Reddit RSS (switched off 2026-11-13) and Google's Custom Search JSON API (closed to new customers, ends 2027-01-01) as rank or mention monitors.
6. CrUX for a new site: no data until traffic passes an unpublished threshold.
7. GitHub traffic insights keep 14 days and the top 10 only unless a daily job archives them.
8. Grafana Cloud Free keeps metrics 14 days, too short for SEO trends.

The full list with sources is in [evidence/g-free-tracking.md section 9](evidence/g-free-tracking.md).

## Not verified

Official Screaming Frog, Sitebulb, Mangools and Ubersuggest pages (third-party listings only); Cloudflare paid-plan prices; Anthropic and Google search-tool prices beyond the pages cited; the URL Inspection API quota in some sources (Track G read 2,000 a day per site from Google's limits page); the original SparkToro, Adobe and Seer reports (read through coverage).
