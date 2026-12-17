---
name: snipple-seo
description: SEO, AEO and GEO for the Snipple site. Use when writing, editing, reviewing or planning any blog post, docs page or public page copy, or when touching page metadata, robots.txt, the sitemap, structured data, internal links, Markdown twins, analytics or crawler settings on apps/site or apps/edge.
---

# Snipple SEO, AEO and GEO

This skill is the whole rulebook. It was distilled from research checked on 2026-12-14 (evidence links in the last section). Where a rule says "recheck", the engines change monthly; see [Keeping this current](#keeping-this-current).

**The stance in one line:** every page answers one real question better than the pages already there, and every crawler, search engine and AI assistant gets the same page. Google, Bing and the AI engines reward the same thing: an indexed, fast, static page with one useful, original answer, plus other people mentioning you. There are no special files or tricks, and nobody can promise a ranking or a citation; AI answers change run to run.

Terms: **SEO** gets a page indexed and ranked. **AEO** makes one passage easy to lift as the answer. **GEO** earns citations and mentions in AI answers, which depend partly on third parties.

## What the engines actually do

Do not assume one "AI search". Each runs its own stack.

| Engine | Retrieval | Crawler tokens | What to do |
|---|---|---|---|
| Google (Search, AI Overviews, AI Mode, Gemini grounding) | Google's index; AI features run extra related searches ("fan-out") and cite supporting pages | `Googlebot`; `Google-Extended` is a control token for Gemini training and Gemini-app grounding only | Be indexed and snippet-eligible. No llms.txt, special schema, chunking or Markdown is needed. `Google-Extended` does not control AI Overviews or AI Mode; Search Console's "Search generative AI" setting and `nosnippet` do |
| Bing, Copilot | Bing's index | `Bingbot` | Bing Webmaster Tools, sitemap, IndexNow. Its AI Performance report shows citations and grounding queries (no clicks) |
| ChatGPT search | Providers not named by OpenAI; captures in 2026 show OpenAI's own index plus scraped Google, Bing rarely seen. Treat "ChatGPT uses Bing" as outdated | `OAI-SearchBot` (search), `GPTBot` (training, independent), `ChatGPT-User` (user fetch, robots.txt may not apply) | Allow `OAI-SearchBot`. Changes take about 24 hours |
| Perplexity | Own index of 200 billion or more URLs, passage-level | `PerplexityBot`, `Perplexity-User` (generally ignores robots.txt) | Allow `PerplexityBot` |
| Claude | Providers listed by Anthropic: Brave, TurboPuffer, Parallel; default search matched Brave only about 37% in one small test | `Claude-SearchBot`, `Claude-User` (obeys robots.txt), `ClaudeBot` (training) | Allow `Claude-SearchBot`; get into Brave's index (submit at its submit-url page; check `site:` there) |
| Brave, Kagi, You.com, DuckDuckGo | Brave own index (feeds several AI vendors, Kagi, You.com); DuckDuckGo mostly Bing | no separate Brave token (follows Googlebot rules; `noindex`, not robots.txt, keeps a page out); `DuckAssistBot` | Allow; submit to Brave |
| Apple, Amazon, Meta | Own indexes | `Applebot` (falls back to Googlebot rules), `Amzn-SearchBot`, `meta-webindexer` | Allow |

Shared facts that drive every decision:

- Fan-out means the page cited is often the one that answers a sub-question, not the one ranking for the head term. Only about 38% of AI Overview citations rank in the top 10 (about 76% in mid-2025; method changed).
- Reddit, YouTube, Wikipedia and LinkedIn top most citation studies. Mentions on other sites correlate far more with AI visibility (0.664) than backlinks (0.218) or number of pages (0.17); correlation, not cause.
- Most AI fetchers do not run JavaScript. Static HTML is the portable format.
- AI answers are unstable: the same prompt returned the same brand list under 1% of the time. Measure rate over many runs, never one run.
- IndexNow reaches Bing, Yandex, Naver, Seznam, Yep and Amazon, not Google, OpenAI, Perplexity, Anthropic or Brave.
- Time to be indexed on a new domain: Google says days to weeks; AI citation of new pages decays after a peak on high-authority sites and may be slower for us.

## Writing a post: steps

1. **Brief.** Four lines before any prose (the question goes in the PR; the rest is front matter): the one question this page owns (search the repo; if another page owns it, extend that one), the intent (task, learn, compare, proof, opinion, research), the cluster, and the **information gain line**. Done when the information gain line names a first-hand test, our own data, a screenshot or walkthrough from the product, a benchmark, or a named person's view. No line, no page.
2. **Draft** from the template for its format ([Templates](#templates)). Open with the answer in one or two sentences, under a heading that states the question. Done when a reader who stops after the first screen has the answer.
3. **Make it first-hand.** Run every step on the real product or platform; state the app or platform version and the date tested. Every number carries a source link and a date. Done when no claim rests on memory.
4. **Link.** Link to the cluster hub and two sibling posts with descriptive anchors; the hub links back. Done when another page links to this one (the sitemap alone does not count).
5. **Metadata** ([Page technical spec](#page-technical-spec)). Done when the page reads the same to every crawler: all facts in the static HTML, nothing only in JavaScript, markup or a bot-only file.
6. **Gates.** Run the [review checklist](#review-checklist). Done when every line passes.
7. **Ship in its cohort** ([Cadence](#cadence-and-quality-gates)). Done when the PR names its cohort and stage, `bun run format:check` passes (oxfmt checks `apps/site` content, not `docs/`; run `node_modules/.bin/oxfmt apps/site/src/content` to fix), the site builds, and commit subjects use a type from the repo's list (`style` is not one).

## Rules that hold everywhere

1. **One page, one intent.** Never a page per keyword variant, city, competitor or persona. Google calls many pages made "for the primary purpose of manipulating search rankings" scaled content abuse "no matter how it's created", names pages that exist "to rank for specific, similar search queries" doorway abuse, and says separate pages per AI fan-out variant violate policy.
2. **Byline "The Snipple team", human reviewer in the PR** (owner decision 2026-12-14): no author pages, no invented persona, no AI headshot. Disclose AI assistance where readers would expect it, and fact-check every line a model drafted, including title, description, alt text and markup.
3. **Write what only we can.** The repo holds first-hand material: research on what each platform's official data export contains, the public retrieval benchmark, product behaviour, architecture decisions. Start there, never from a keyword list.
4. **Answer first.** Heading that states the question, then a one or two sentence self-contained answer, then depth. Inside one page use real H2 and H3 sections; never split a topic into thin URLs. No word-count target (Google has none).
5. **Real statistics and quotes only where they carry the argument,** sourced and dated. The GEO paper's "+40%" holds only for a page already in the model's context on one older model; the same tricks cost top-ranked sources 20 to 30%, and later benchmarks found most generic rewrites ineffective.
6. **Honest comparisons.** State method and date, say where the other tool wins, and never rank ourselves first without test data.
7. **Dates mean something.** Change `updated` only after a substantive edit, and add a changelog line. Changing dates without edits is a Google warning sign.
8. **Structured data matches the page.** Every JSON-LD value is also visible text. Never put a fact only in markup, a `.md` file or a bot-only route.
9. **Voice** follows the `snipple-brand` skill: say the thing, name real things (reels, recipes, places); never "AI-powered", "second brain", "bookmark manager" or "snipples"; the product calls them saves; no exclamation marks.
10. **Public repo.** No real hostnames, emails, keys or private business numbers in a post or example; write `<web-host>`.
11. **No tests are added** unless a human asks (`AGENTS.md`); checks are the build, `bun run ci` and the curl checks below.

## Formats, ranked by return on effort

Ratings are judgement from the evidence. The ordering matters more than the labels.

| Rank | Format | Use it for | AI-citation and SEO notes | Anti-filler rule |
|---|---|---|---|---|
| 1 | Troubleshooting and "how do I" tutorials, product-led | Task completion, highest conversion | Long-tail how-to queries hold up; how-to is about 6% of citations; strong for questions about our own product | A person follows every step on the live product or platform and states when |
| 2 | Original research and benchmarks | Links, mentions, press | Mentions drive AI visibility; but much original data is never cited | State method, publish raw data and limits; one strong dataset a quarter beats 100 posts |
| 3 | Comprehensive guides (one hub per cluster) | Head questions | Guides and blogs were about half of cited pages in a 2026 sample; generic guides lost in the November 2026 core update | Run the logo-swap test |
| 4 | Docs and knowledge base | Branded and feature queries; coding agents | First-party source of truth about the product | Generated from real behaviour, dated when a feature changes |
| 5 | FAQ and support answers | Support, retention | Q&A is the dominant cited Reddit format; "FAQ farms" are a failing template | Real support questions; group on a few pages, not one URL per question; no FAQ markup |
| 6 | Comparisons (A vs B) | Only pairs users really ask about | Comparison pages are about 2% of citations; risky if templated | Method, table, "where they win", migration |
| 7 | Case studies | Proof | Low volume, high conversion | Real data, named people with consent; never composite or invented |
| 8 | Opinionated deep dives | Thought leadership, links | Medium; credible-author posts get cited | Take a position a competitor would dispute |
| 9 | "Best X" roundups | Only third-party ones help us | Most-cited type (about 22%), but self-promotional lists were cited without recommending the publisher 69% of the time; demotions around 2026-01-20 | Get listed in others' roundups; if we publish one, disclose method and test first-hand |
| 10 | "Alternatives" pages | Switching intent | About 0.3% of citations; failing template at scale | At most a handful, each with a real import or migration guide |
| 11 | Glossary and definition pages | n/a | Low on a new domain; definitions go to Wikipedia | Skip; fold definitions into guides |

**Programmatic pages** work only when each row carries unique data or a working function (Canva, Notion, QuillBot, Wise); near-identical rows were hit sitewide in 2026. Candidate: one page per platform export (genuinely different). Pilot about 10 rows, review at 3 months.

**Free tool idea: not now (owner decision 2026-12-14).** A browser-only reader for a platform's export file was considered; do not build or plan it into a cohort until the owner reopens it.

## Topic clusters (start with four, only where we have first-hand material)

Hub = one page answering the head question; spokes = distinct sub-intents. Every spoke links to its hub and two siblings; the hub links to all spokes and to the matching docs page.

| Cluster | Hub | Spokes (examples) |
|---|---|---|
| Find something you saved | How to find a reel, video or post you saved when you only remember what was said | Find a saved Instagram reel; a saved TikTok; saved YouTube videos; why in-app search fails; how searching by transcript works |
| Get your saves out of an app | How to export saved posts from Instagram, TikTok, YouTube, LinkedIn | One tested guide per platform (menu path, file format, what is missing); what to do when the export is empty; keeping a copy when a post is deleted |
| Save once, find anywhere | Saving from several apps into one place | Android share sheet; browser extension; Telegram; folders and clean-up |
| Privacy and ownership | Why official exports instead of your password | What a social login exposes; what happens over the free limit; self-hosting; what we store |

Later: using saves from an AI assistant (MCP). The audience is everyday people who save reels and posts, not developers; keep developer topics in docs and a few deep dives.

## Templates

**How-to or troubleshooting**

```markdown
---
title: How to <do the task> on <platform>
description: <one sentence stating the result and who it is for>
date: <ISO date>
cluster: <export, find, privacy or save-once>
intent: task
infoGain: <what only we can say here>
---

<The answer in one or two sentences: the short version of the steps.>

## Before you start
<what you need; what this does not cover>

## Steps
1. <step with exact menu text; screenshot>

## If it does not work
<the exact error text and the fix>

## What we tested
<platform, app version, date; what changed since>
```

**Original research:** headline finding with the number, then What we measured and why, Method (reproducible; link code and raw data), Results (table first), Limits, Data and how to cite it.

**Comparison (only for pairs users ask about):** who should pick which in two sentences including where the other tool wins; How we compared; Results table; Where <other> is better; Where <we> are better; Moving from one to the other.

**Hub page:** answers the head question in the first paragraph; lists every spoke with one sentence; links to the matching docs page.

## Page technical spec

**Front matter** (`apps/site/src/content.config.ts` is the schema; a missing, misspelled or unknown field fails the build): `title`, `description`, `date`, `updated` (optional date; feeds `dateModified` and sitemap `lastmod`), `cluster` (export, find, privacy, save-once), `intent` (task, learn, compare, proof, opinion, research) and `infoGain` (min 20 characters). Nothing shows `intent` or `infoGain` to readers; they are the writing brief, kept with the post. Add a field only when something reads it.

**Metadata:** unique `<title>` and meta description that state the result; one `rel=canonical` in final form (no `.html`, no trailing slash; the site uses `trailingSlash: "never"` and `build.format: "file"`); `og:type=article` and published time for posts; a per-post social image (today one `og.png` serves every page). Cloudflare's own trailing-slash redirects are 307s, a weak signal, so internal links, canonicals and the sitemap must use the final form.

**Content rules for crawlers:** all facts in the first HTML response (the five main AI fetchers do not run JavaScript); a real 404 for unknown paths; no soft 404s or 429s on marketing routes; Googlebot reads only the first 2 MB of HTML; one-hop redirects for moved URLs.

**JSON-LD** (via an optional `jsonLd` prop on `Base.astro`, rendered as `<script type="application/ld+json">`). Use Organization, WebSite, MobileApplication on the home page, BlogPosting and BreadcrumbList on posts, and BreadcrumbList on docs pages. The author is the Organization "The Snipple team". Skip FAQPage (Google stopped showing FAQ rich results on 2026-05-07) and HowTo (ended 2023). Schema is for entity clarity and rich results, not an AI citation lever: a matched-control study of 1,885 pages found no lift, and assistants ignored a fact present only in JSON-LD. The name needs extra care because an unrelated animation studio ranks first for the brand name: use `sameAs` (store listing, GitHub) and a clear `description`. Add `aggregateRating` only when real ratings are shown on the page.

```json
{
  "@context": "https://schema.org",
  "@graph": [
    {
      "@type": "BlogPosting",
      "headline": "<post title>",
      "datePublished": "<ISO date>",
      "dateModified": "<ISO date, changed only on a substantive edit>",
      "author": { "@type": "Organization", "name": "The Snipple team", "url": "https://<web-host>/" },
      "publisher": { "@id": "https://<web-host>/#org" },
      "mainEntityOfPage": "https://<web-host>/blog/<slug>",
      "image": "https://<web-host>/blog/<slug>/cover.png"
    },
    {
      "@type": "BreadcrumbList",
      "itemListElement": [
        { "@type": "ListItem", "position": 1, "name": "Blog", "item": "https://<web-host>/blog" },
        { "@type": "ListItem", "position": 2, "name": "<post title>", "item": "https://<web-host>/blog/<slug>" }
      ]
    }
  ]
}
```

Home page graph: Organization (`@id` `https://<web-host>/#org`, `name`, `url`, `logo`, `sameAs`), WebSite (`publisher` pointing at the org), MobileApplication (`operatingSystem` ANDROID, `offers` price 0). Validate with the Rich Results Test and the Schema Markup Validator.

**Sitemap** (`apps/site/src/pages/sitemap.xml.ts`): `lastmod` is the real content-change date (`updated ?? date`), never build time (Google uses `lastmod` only if consistently accurate; it ignores `priority` and `changefreq`). Emit a sitemap index with one file per publishing cohort so Search Console shows indexation per cohort. Only canonical, indexable 200 URLs; no ping endpoint (retired 2023); the `Sitemap:` line in robots.txt is enough.

**Also:** an RSS feed (`@astrojs/rss`) for readers; IndexNow (key file at `/<key>.txt`, ping changed URLs after deploy; up to 10,000 per call); Brave submit; Search Console and Bing Webmaster Tools verified with the sitemap submitted.

## robots.txt, Cloudflare and Markdown

**Stance (owner decision 2026-12-14): Recipe A.** Refuse training crawlers, allow search and retrieval crawlers, review at 6 months. `Google-Extended` does not affect Search, AI Overviews or AI Mode; refusing it drops Gemini-app grounding, which the owner accepted. No other training token also removes a search feature. Built in `apps/site/src/pages/robots.txt.ts`.

Recipe A is one group listing `Googlebot`, `Bingbot`, `OAI-SearchBot`, `ChatGPT-User`, `Claude-SearchBot`, `Claude-User`, `PerplexityBot`, `Perplexity-User`, `Applebot`, `Amzn-SearchBot`, `DuckAssistBot`, `meta-webindexer` with `Allow: /` and `Disallow: /app/`, one group listing `GPTBot`, `ClaudeBot`, `Google-Extended`, `Applebot-Extended`, `Amazonbot`, `meta-externalagent`, `CCBot`, `Bytespider`, `__usage_ai-training` with `Disallow: /`, and a `User-agent: *` group with `Allow: /` and `Disallow: /app/`, then the `Sitemap:` line. The `__usage_ai-training` token was announced 2026-10-30 by Google, Microsoft, OpenAI and Anthropic (Bing from 2027-02-01, Google "early 2027"); it states a preference, `User-agent: *` does not match it.

Rules of robots.txt: Google caches it up to 24 hours and ignores anything past 500 KiB; a 5xx or 429 pauses Google crawling; a 4xx other than 429 means "everything allowed"; Google ignores `Crawl-delay` (Anthropic honours it); a disallowed page never shows its `noindex`; user-triggered fetchers (`ChatGPT-User`, `Perplexity-User`, `Google-Agent`, `Amzn-User`, `meta-externalfetcher`) may ignore robots.txt; training and search are separate tokens at OpenAI, Anthropic, Amazon and Meta, so refusing training does not remove you from their search; Content-Signal lines are not enforced by any major operator. Keep `/app/` with the trailing slash.

**Cloudflare checklist** (verify on the zone; the managed behaviours changed in 2026): AI-crawler categories (Search, Agent, Training) default to Allow on new zones since 2026-09-15, but older zones may carry an old "block AI bots" setting, so check; Bot Fight Mode off (it cannot be bypassed and one incident reported crawlers receiving a noindex challenge page); Bot Preference Sync off so `robots.txt` in git is the single source (Cloudflare prepends its block to the origin file); AI Crawl Control on (free: per-crawler and per-path request counts, robots.txt compliance); AI Labyrinth and Pay Per Crawl off; the zone is on the Free plan (owner, 2026-12-14), where Markdown for Agents is not available, so docs `.md` twins are built by us. Keep marketing routes pure static assets: `assets.run_worker_first` lists only `/app/*`, `/c/*`, `/platform-icons/*`, so crawler hits on marketing pages are free and cannot hit the 100,000 requests a day Free-plan limit (over the limit returns 429, which Google reads as overload).

**Public folder pages (`/c/<slug>`)** are rendered by the Go API through the Worker and may be indexed (decision D13). They are the one place user-generated thin pages can scale. Owner decision (2026-12-14): keep D13, and list in the sitemap only folders that pass the quality bar in the crawler guide section 4 (an owner-written title and note, our summary, a minimum number of items). Revisit after about 100 public folders; raise the shared-cache lifetime so crawler hits do not all reach the VPS. A server ticket (sitemap feed and API headers), not a content change.

**Markdown, llms.txt and content negotiation: verdict.** No search engine documents using `llms.txt`; Google says Search ignores it and any Markdown; 97% of llms.txt files got zero requests in a 137,000-domain log study; three cross-sectional studies found no citation lift. Markdown is real for coding agents (Claude Code, Cursor and OpenCode send `Accept: text/markdown`; ChatGPT-User, Claude-User and Perplexity-User fetched HTML in log studies). So: **docs only.** Build `.md` twins of docs pages from the same collection entry in the same build (`apps/site/src/pages/docs/[...slug].md.ts` returning `entry.body`), a short `llms.txt` (under about 50 KB) linking them, `<link rel="alternate" type="text/markdown">` in the docs head, and in `apps/edge/build.ts`'s `_headers`: `Content-Type: text/markdown; charset=utf-8`, `X-Robots-Tag: noindex`, and `Link: <html-url>; rel="canonical"` on each `.md`. This copies Google's own docs pattern. Skip `.md` twins for blog posts until logs show anyone fetching them; skip `llms-full.txt`; do not negotiate by `Accept` or sniff User-Agent (cache poisoning, drift, cloaking-adjacent: Ghost and Zapier both had failures); never serve different facts to bots. Different format of the same facts at a public URL is fine; different facts per crawler is cloaking. Skip ai.txt, NLWeb, agent cards; MCP server cards only when an MCP server is public and the path has settled.

## Cadence and quality gates

**Do not commit to 1,000 to 2,000 posts.** The inventory of distinct intents sets the total; for one consumer product that is likely a few hundred pages (hypothesis). Of 220-plus sites tied to AI content platforms, 54% lost 30% or more of peak traffic, 22% lost 75% or more, usually 3 to 6 months after the content peaked; in a controlled test 2,000 unedited AI posts on new domains reached 71% indexed and then pages in the top 100 fell from 28% to 3% within about three months. Google does not penalise AI use as such; it penalises scaled low-value pages, and since 2026-05-15 its spam policy also covers manipulating AI answers.

**Per-page gates:** distinct intent; information gain line; logo-swap test (if a competitor's logo could replace ours and nothing became false, rewrite); human fact-check; byline "The Snipple team"; answer first; no self-ranking listicle; date honesty; sourced numbers only.

**Staged cohorts** (thresholds are a hypothesis; revise with our own data; read each cohort in its own sitemap):

| Stage | Weeks | New (cumulative) | What | Go on only if |
|---|---|---|---|---|
| 0 | 0 to 8 | 20 to 30 (30) | Flagships: one original benchmark, the four hubs, first how-tos and platform export guides, 2 to 3 deep dives | day 28: 80% or more indexed; day 56: 70% or more of indexed pages have at least 1 impression a week; no manual action |
| 1 | 8 to 16 | +70 (100) | Spokes in clusters that earned impressions | 75% or more indexed by day 28; "Crawled/Discovered, currently not indexed" under 20% of submitted; stage 0 impressions at 70% or more of their 8-week peak |
| 2 | 16 to 28 | +200 (300) | Only clusters with proven demand; pilot 10 programmatic rows only with unique data | Stages 0 to 1 survive one core or spam update with sitewide impressions at 70% or more of before; clicks per indexed page not falling |
| 3 | 28 to 52 | +300 to 700 (600 to 1,000) | Scale the formats that passed | Same, plus no cohort drops over 30% from peak within 3 months; at least 10% of pages earn clicks monthly |
| 4 | 52+ | beyond 1,000 | Only if the intent inventory supports it | Same, plus improve, merge or noindex pages with zero impressions after 120 days before shipping new ones (prune first) |

**Stop rules:** any manual action; a sitewide impression drop over 30% in or after an update; under 50% of a new cohort indexed at day 28; a sustained rise in "Crawled, currently not indexed" (Google fetched and declined, a quality verdict). On a stop: freeze publishing, improve or prune. Check the Google Search Status Dashboard before each cohort (2026 core updates ran in March, May and November; spam updates in March, June, August, September and December; a December 2026 core update was pre-announced).

## Storage and format

Plain Markdown in the repo (`apps/site/src/content/blog/*.md`) with typed front matter, MDX only for a rare post that needs an interactive component (put the component in `src/components/ui`). Keep posts in the repo, not a database: every change is a reviewed PR; Cloudflare static assets allow 20,000 files per version on Free and 100,000 on Paid, 25 MiB per file, so 2,000 posts is about 2,000 to 4,000 files. The real limit is editorial throughput (a human fact-check per page), not storage. Revisit a database only if non-engineer writers become the bottleneck, and prefer a Git-backed editor first.

## Measurement

**Scoreboard = first-party counts:** Search Console (impressions, clicks, CTR, position, overall and `scope=generativeAi` by page, from 2026-12-09; no query data; AI Overviews and AI Mode combined; its clicks are already inside overall totals, never add them); URL Inspection (index state, Google's canonical); Bing Webmaster Tools AI Performance (citations, sampled grounding queries, Citation Share; no clicks); Cloudflare AI Crawl Control (crawler hits by path); analytics sessions by channel with signups; the app's own events. **Directional only:** vendor "visibility scores", share of voice, estimated impressions, rank inside an AI answer, keyword volumes, optimiser scores. Never invent a universal GEO score; reject any KPI with no denominator and interval.

**Prompt panel:** 80 fixed prompts across 6 to 8 clusters, 4 runs a month per engine through APIs with web search on, one country, raw answers and cited URLs stored; report the monthly citation rate with a bootstrap interval over prompts; a change is real only above about 10 points or with non-overlapping intervals; report quarterly trends. Label it "API citation rate": the OpenAI API with web search plus Google reproduced only 26 to 28% of the pages the ChatGPT app cited. Calibrate with a monthly manual 20-prompt panel; if the two disagree for three months, consider a tracker that collects from the app interfaces. Do not script consumer chat interfaces against their terms.

**Per-article score** (monthly, posts 60 or more days old; weights are a starting point): gates first (indexed with our canonical; Lighthouse SEO at least 95, valid schema, no broken links), then search demand 25, click efficiency (CTR against our own position curve) 15, Google AI-feature presence 15, Bing citations 10, AI-crawler retrieval interest 5, prompt-set citation 10, outcome (signups and first saves per 1,000 sessions) 20. Below 20 after six months with low impressions: merge or prune; impressions high with poor CTR: rewrite title and description; AI signals high but outcome low: fix the call to action; gate failure: fix canonical, links or thin content.

**Expectations:** AI assistants send about 0.3 to 1.1% of site traffic today (Google about 50 to 130 times more); AI Overviews cut organic clicks by roughly 38 to 58% in the studies found, so judge pages on impressions and AI-feature clicks as well as CTR. Some AI traffic arrives with no referrer and lands in Direct; ChatGPT links usually carry `utm_source=chatgpt.com`. Watch Direct sessions landing on blog posts as a dark-AI proxy, annotate known incidents, and add UTMs to links we control.

**Analytics (PostHog; the app already uses it, EU cloud).** Owner decision 2026-12-14: full PostHog with cookies on the marketing site, behind a consent gate; the site README's old "no cookies, no third-party scripts" stance is retired. Nothing is stored or sent until the visitor accepts (banner shown to everyone, default off, Accept and Decline equal in weight, choice changeable); the key and host come from config, and nothing loads when the key is unset. The privacy page (`/app/privacy`, owned by `apps/web`) must name PostHog as a processor; counsel reviews the wording. With consent the persistent ID lets `identify()` stitch a visitor to their signup, and the call-to-action links to `/app` still carry `?src=<channel>&from=<path>` so those who decline are counted too. Route events through our own host or PostHog's managed proxy so ad blockers matter less; load the slim build on idle to protect the 100 Lighthouse score (the full SDK is about 136 KB gzip, the slim build about 58 KB; Lighthouse impact not measured); replay and surveys off on the site. Events: `cta_clicked {cta, from}`, `link_copied {from}`, `page_not_found {path, referrer}`; server events `signed_up`, `item_saved`. Funnel: blog pageview, call-to-action click, `signed_up`, `item_saved`. Heatmaps and scroll depth: ingestion is free; on the free plan heatmaps cover 3 chosen URLs and the toolbar view is off, while a card on file with $0 billing limits unlocks every page at no cost; scroll depth comes from `$pageleave` properties. Web Analytics has a built-in AI channel (referrers `chatgpt.com`, `claude.ai`, `perplexity.ai`, `gemini.google.com`; `utm_source` `chatgpt`, `claude`, `gemini`, `perplexity`, `copilot`; check `copilot.microsoft.com` in the UI and add a custom rule if missing). Its Search Console source joins impressions to on-site behaviour by page. Free tier: 1,000,000 events a month, about 2.3 to 2.7 events per pageview, so 50,000 to 400,000 pageviews a month fit; ingestion stops at the cap on the free plan. Do not enable `capture_copied_text`. Never log content, transcripts, notes or search text.

**Free and lean toolchain** (about $0 to $30 a month):

- **Search Console plus a daily API archive.** 2,000 URL Inspection calls a day per site; about 50,000 rows a day per search type; the UI keeps about 16 months. The BigQuery sandbox expires tables after 60 days and bulk export does not backfill, so neither is an archive.
- **Bing Webmaster Tools.** No export or API for AI Performance; copy it monthly.
- **Crawler hits.** Cloudflare AI Crawl Control, plus a weekly GraphQL pull (at least 31 days kept) or Logpush to R2 (on Free since 2026-09-30, first 25 GB a month included). Check IPs against each operator's published crawler lists. Never log crawlers from a Worker: `run_worker_first` on HTML bills every hit and returns 429 past 100,000 a day on Free.
- **PostHog** for sessions, AI referrals, heatmaps and signups; **Ahrefs Webmaster Tools** for backlinks; **Screaming Frog free** (500 URLs) for spot crawls; **Lighthouse CI** and **`lychee`** in CI; Rich Results Test and Schema Markup Validator per template; Google Trends.
- **Mentions.** F5Bot and Google Alerts (Reddit RSS ended 2026-11-13).
- **Prompt runner** on official APIs, about $5 to $30 a month. Gemini grounding's 5,000 requests a month is a paid-tier allowance (the free tier is 500 a day and Google may use those prompts), and a manual 20-prompt panel.
- **Dashboard:** one Google Sheet with a tab per source.

Add later only if data justifies: self-hosted OpenSEO (MIT; keyword research, backlinks, site audits, GSC; data from DataForSEO pay-as-you-go with a $50 minimum top-up; use its AI visibility only for Claude and Perplexity because the ChatGPT, Gemini and Google paths scrape consumer products; not yet trialled), a Screaming Frog licence (about $279 a year), AlsoAsked (from about $12 a month), one suite (Ahrefs Lite $129 or Semrush Starter $199) and one AI tracker (Peec Starter $95 or Rankscale Pro EUR 99). Skip content optimisers (Surfer, Clearscope, Frase, MarketMuse: no independent evidence a higher score raises rankings or citations) and enterprise trackers.

## Review checklist

- One question, one page; no other page owns the query.
- The information gain line is real.
- The first 150 to 200 words give the answer.
- A named human reviewer in the PR (the page byline stays "The Snipple team", owner decision 2026-12-14); the date tested or last updated is on the page.
- Every statistic links to its source and date; no fake precision.
- Hub link, two sibling links, descriptive anchors; not an orphan.
- Unique title and description that state the result; canonical in final form.
- JSON-LD valid and matching visible text.
- Works without JavaScript; all facts in the static HTML.
- No cloaking, keyword stuffing, doorway or bot-only content, purchased or fake mentions.
- Not a self-ranking "best X" list unless it has a disclosed method and first-hand tests.
- Passes the logo-swap test.
- The build and Lighthouse pass; the post belongs to a named cohort.

## Never

Cloaking or bot-only pages; Markdown or markup that differs from the visible page; doorway pages or a page per keyword variant; keyword stuffing; mass-produced posts from a keyword list; fake, purchased or astroturfed mentions or reviews; changing dates without an edit; invented authors or customers; FAQ or HowTo markup for Google; scripting consumer chat interfaces against their terms; blocking a search crawler by accident (check Cloudflare and robots.txt after every change).

## Keeping this current

Engines and policy change monthly. Monthly: read the Google Search Central updates log and Status Dashboard, Bing Webmaster blog, and the crawler pages of OpenAI, Anthropic, Perplexity, Apple, Amazon and Meta; check that robots.txt still matches Recipe A. Quarterly: rerun the crawler census, the Brave index check and the prompt panel, and re-verify the engine table above. Twice a year: reread the evidence below and the staged thresholds against our own data. When a fact changes, edit this file and the date at the top. Owner decisions of 2026-12-14 (Recipe A, PostHog with cookies, `/c/*` quality bar, team byline, staged cohorts, no free tool now, Free Cloudflare plan) are recorded in `docs/research/seo-aeo-geo/README.md`; reopen them only with the owner.

## Evidence (checked 2026-12-14)

Google: [AI optimization guide](https://developers.google.com/search/docs/fundamentals/ai-optimization-guide) (updated 2026-12-02), [spam policies](https://developers.google.com/search/docs/essentials/spam-policies) (2026-11-23), [helpful content](https://developers.google.com/search/docs/fundamentals/creating-helpful-content), [AI controls](https://developers.google.com/search/docs/fundamentals/gen-ai-controls), [Google-Extended](https://developers.google.com/crawling/docs/google-extended), [robots.txt spec](https://developers.google.com/crawling/docs/robots-txt/robots-txt-spec), [sitemaps](https://developers.google.com/search/docs/crawling-indexing/sitemaps/build-sitemap), [crawl budget](https://developers.google.com/crawling/docs/crawl-budget), [gen-AI reports](https://developers.google.com/search/blog/2026/06/gen-ai-performance-reports) (2026-06-03), [AI training control](https://developers.google.com/search/blog/2026/10/ai-training-control) (2026-10-30), [structured data gallery](https://developers.google.com/search/docs/appearance/structured-data/search-gallery). Crawlers: [OpenAI](https://developers.openai.com/api/docs/bots), [Anthropic](https://support.claude.com/en/articles/8896518-does-anthropic-crawl-data-from-the-web-and-how-can-site-owners-block-the-crawler) (2026-11-04), [Perplexity](https://docs.perplexity.ai/guides/bots), [Brave](https://search.brave.com/help/brave-search-crawler), [Bing training and grounding](https://blogs.bing.com/search/2026/10/your-content-your-choice-clearer-preferences-for-training-and-grounding/) (2026-10-30), [Bing AI Performance](https://blogs.bing.com/webmaster/February-2026/Introducing-AI-Performance-in-Bing-Webmaster-Tools-Public-Preview) (2026-02-10), [IndexNow partners](https://www.indexnow.org/searchengines.json), Cloudflare docs on [AI crawler policies](https://developers.cloudflare.com/bots/additional-configurations/block-ai-bots/), [Bot Fight Mode](https://developers.cloudflare.com/bots/get-started/bot-fight-mode/), [static asset billing](https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/), [limits](https://developers.cloudflare.com/workers/platform/limits/). Studies: [Ahrefs on AI Overview citations](https://ahrefs.com/blog/ai-overview-citations-top-10/) (2026-03-02), [Ahrefs brand correlation](https://ahrefs.com/blog/ai-overview-brand-correlation/) (2025-05-26), [Ahrefs llms.txt](https://www.ahrefs.com/blog/llmstxt-study/) (2026-06-15), [Ahrefs schema test](https://ahrefs.com/blog/schema-ai-citations/) (2026-05-11), [SparkToro via SEJ](https://www.searchenginejournal.com/ai-recommendations-change-with-nearly-every-query-sparktoro/566242/) (2026-01-30), [GEO paper](https://arxiv.org/abs/2311.09735), [C-SEO Bench](https://arxiv.org/abs/2506.11097), [SEJ on scaled AI content](https://www.searchenginejournal.com/it-works-until-it-doesnt-ai-content-strategies-that-backfire/) (2026-05-18), [SE Ranking AI content experiment](https://seranking.com/blog/ai-content-experiment/), [Wix content types study](https://www.wix.com/studio/ai-search-lab/research/content-types-most-cited-by-llms) (2026-03-23), [Seer on freshness](https://www.seerinteractive.com/insights/study-content-recencys-impact-on-ai-visibility-in-2026) (2026-07-24), [GoodBarber Markdown logs](https://www.goodbarber.com/blog/do-ai-agents-read-markdown-what-two-weeks-of-our-own-server-logs-say-a1622/) (2026-09-22), [Ahrefs AI vs search benchmark](https://ahrefs.com/benchmarks/ai-vs-search) (2026-12-13), [arXiv on API vs ChatGPT citations via SEJ](https://searchenginejournal.com/openais-api-only-partly-matched-chatgpts-citations-paper-finds/593304/) (2026-10-18). Most citation studies are vendor studies and correlational; treat percentages as direction, not fact.
