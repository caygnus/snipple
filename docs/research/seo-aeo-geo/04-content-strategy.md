# 4. Content strategy (checked 2026-12-14)

Which formats to publish, how to make each worth reading, how many posts is safe, which clusters to build, and where to keep 1,000 to 2,000 posts. Evidence: [evidence/d-content-policy.md](evidence/d-content-policy.md), [evidence/c-machine-readable.md](evidence/c-machine-readable.md). Labels: **VERIFIED** (Google's own docs), **OBSERVED** (independent study, mostly vendor and correlational), **HYPOTHESIS**, **SPECULATION**.

## 0. Bottom line

1. **Do not commit to 1,000 to 2,000 posts.** Commit to staged cohorts with go/no-go gates, and let the inventory of genuinely distinct intents set the total. For one consumer product that inventory is probably a few hundred pages, not thousands (HYPOTHESIS). Google does not penalise AI use as such, but it penalises "many pages generated for the primary purpose of manipulating search rankings and not helping users ... no matter how it's created", and since 2026-05-15 its spam policy also covers manipulating AI answers. Of 220-plus sites tied to AI content platforms, 54% lost 30% or more of peak traffic and 22% lost 75% or more, typically 3 to 6 months after content peaked. VERIFIED [Google spam policies](https://developers.google.com/search/docs/essentials/spam-policies) (updated 2026-11-23); OBSERVED [SEJ/Lily Ray](https://www.searchenginejournal.com/it-works-until-it-doesnt-ai-content-strategies-that-backfire/) (2026-05-18).
2. **Volume barely predicts AI visibility; mentions do.** Across about 75,000 brands, AI Overview brand visibility correlated 0.664 with web mentions and 0.17 with number of site pages (correlation, not cause). OBSERVED [Ahrefs](https://ahrefs.com/blog/ai-overview-brand-correlation/) (2025-05-26).
3. **Highest return on effort, in order:** product-led how-tos and troubleshooting that only we can write correctly (import, export, find, platform quirks); one original benchmark or dataset a quarter; a small set of honest comparisons; docs kept accurate; one free, on-device utility. Lowest: glossaries, "alternatives" pages, templated "best X" lists, anything programmatic without unique per-page data.
4. **Markdown, not MDX, in the repo, with a typed front-matter schema.** Rationale in [section 6](#6-markdown-or-mdx-and-where-to-store-1000-to-2000-posts).

## 1. What we have to say that nobody else does

A content plan survives only if each page has an "information gain line": one thing this page has that the top five results do not. This repo holds first-hand material that most competitors cannot copy:

| Asset in the repo                                                                                                                                                                  | Use                                                                                                                                                                                  |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Research on what each platform's official data export contains and how saved items are stored ([platform-exports.md](../platform-exports.md), [instagram-export.md](../instagram-export.md), [post-shapes-instagram-tiktok-x.md](../post-shapes-instagram-tiktok-x.md), [post-shapes-youtube-reddit-linkedin-web.md](../post-shapes-youtube-reddit-linkedin-web.md)) | "How to get your saved posts out of X" guides, with exact menu paths and file layouts, retested and dated. First-hand and updatable; platform menus change, which creates real freshness.            |
| The public retrieval benchmark ([bench/README.md](../../../bench/README.md)): keyword vs embedding vs hybrid vs reranked search, and how often platforms let anyone reach a post's text    | A citable original report: "How well does search find a saved video from a half-remembered description?" with method and raw data. This is R9 in [the playbook](02-seo-aeo-geo-playbook.md).         |
| Competitor and consumer research ([competitor-import.md](../competitor-import.md), [consumer-positioning.md](../consumer-positioning.md), [consumer-growth.md](../consumer-growth.md))   | Honest comparisons and a "where we lose" section; real user language for headings and FAQs (labelled "unverified" in those files where applicable, so check before quoting).                          |
| Open-source code, self-host guide, MCP server and architecture decisions                                                                                                              | Developer-adjacent docs and deep dives, signed by the engineers: how transcript search works, why exports instead of logins, what happens over the free limit.                                   |

The consumer audience (everyday people who save reels and posts, not developers; see [docs/product.md](../../product.md) section 6) means the blog should lean on tasks and problems, not architecture. Developer topics belong in docs and a small number of opinionated posts.

## 2. Formats, ranked by return on effort

Scale: SEO and AI potential are my synthesis (HYPOTHESIS) of the evidence named in each row; cost is writer plus review time per page.

| Rank | Format                                          | Search intent                       | Traditional SEO potential                                                                                                       | AI-citation potential                                                                                                              | Ideal depth and structure                                                                                                | Evidence that makes it credible                                                           | Cost         | Make it valuable, not filler                                                                                                      |
| ---- | ----------------------------------------------- | ----------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------- | ------------ | --------------------------------------------------------------------------------------------------------------------------------- |
| 1    | Troubleshooting and "how do I" tutorials, product-led | Task completion, high conversion    | Medium: long-tail "how do I X on Y" holds up better than generic informational queries, which AI Overviews absorb                | Medium: how-to is 6.2% of citations in one sample; strong for questions about our own product (HYPOTHESIS)                          | Exact steps, real screenshots, the error text, the fix, the date tested. 600 to 1,500 words.                              | Reproduced on the live product or platform; dated                                         | Medium       | A person must follow every step on the real product or platform and say when. Source questions from support messages and community threads. |
| 2    | Original research and benchmark reports         | Informational; press and analysts   | Medium directly; high for links and mentions, which drive AI visibility                                                          | High where the data is the canonical source; but much original data is never cited (75 of 90 primary-research citations clustered in one topic, snippet-only) | A stated method, the raw data (CSV or repo), limitations, and a plain headline number. 1,500 to 3,000 words.             | Reproducible method; open data; versioned                                                  | High         | One strong dataset a quarter beats 100 posts. Pitch it. Refresh yearly with a changelog.                                          |
| 3    | Comprehensive guides (one per cluster hub)      | Informational, top of funnel         | Medium to high if non-commodity; generic guides lost in the November 2026 core update                                            | High: guides and blogs were about half of cited pages in a 2026 sample                                                              | Answer first; cover the fan-out sub-questions in real sections; 1,500 to 3,500 words                                     | Our data, screenshots and failure cases; named author                                      | High         | Run the "logo-swap" test: if a competitor's logo could replace ours and nothing became false, rewrite.                              |
| 4    | Documentation and knowledge base                | Navigational and support            | Medium for branded and feature queries                                                                                           | High for prompts about our own product (HYPOTHESIS); coding agents read docs and Markdown                                           | Complete, accurate, versioned; one task per page                                                                         | Generated from real behaviour; dated when a feature changes, not on a schedule             | Medium, ongoing | Docs already exist for self-host and FAQ; extend to import, MCP, limits and privacy.                                          |
| 5    | FAQ and support answers                         | Support and retention               | Medium for real error messages and edge cases; "FAQ farms" are a failing template                                                  | Medium: Q&A is the dominant format of cited Reddit threads                                                                           | One issue per entry, grouped on a few pages (not one URL per question); exact error text and verified fix                | Real support tickets and community threads                                                 | Low to medium | Do not mark up as FAQPage for Google (rich results ended 2026-05-07).                                                              |
| 6    | Comparison (A vs B) for pairs users actually ask about | Commercial investigation            | Medium for real head-to-heads; the number-one failing template when generated at scale                                           | Low as a page type (2.2% of citations in one sample); comparison threads on Reddit are cited more                                     | A disclosed method, a table, and a section on where the competitor wins                                                    | First-hand testing with dates                                                              | Medium to high | Only for the few pairs real users ask about. Never template across the competitor list.                                           |
| 7    | Case studies (our own, then real users with consent) | Proof, bottom of funnel             | Low volume; high conversion                                                                                                      | Low to medium; no citation data found (HYPOTHESIS)                                                                                  | Real numbers, named people with consent                                                                                  | Real data only                                                                             | Medium       | No composite or invented customers; that breaches Google's "deceptive" guidance and trust.                                         |
| 8    | Opinionated deep dives and essays               | Thought leadership                  | Low to medium directly; earns links                                                                                               | Medium (LinkedIn posts by credible authors are heavily cited, snippet-only)                                                          | Argued, signed, with evidence; take a position a competitor would dispute                                                 | A real author with first-hand experience                                                    | Medium       | Cross-post natively (LinkedIn, newsletter, relevant communities) as the author.                                                    |
| 9    | "Best X" roundups and listicles                 | Commercial                          | Third-party roundups do well; **self-promotional ones on a new domain are high risk** (demotions around 2026-01-20; Google statement 2026-04) | Most-cited type overall (21.9%), but mostly third-party, and self-promoters were cited but not recommended 69% of the time            | 10 to 20 options, a disclosed method, external validation                                                                  | Real testing; disclosed method                                                              | High         | Get **listed** in others' roundups instead. If we publish one, do not rank ourselves first without test data.                       |
| 10   | Alternatives pages ("X alternatives")           | Switching intent                    | Low to medium; risky at scale (a failing template)                                                                               | Very low (0.29% of citations in one sample)                                                                                         | Honest and short, with a migration or import guide                                                                         | Real import tests                                                                           | Medium       | At most a handful, only for tools users actually leave. Lead with how to move their saves.                                         |
| 11   | Glossary and definition pages                   | Informational                       | Low on a new domain (failing template; "what is" impressions are moving into AI answers)                                         | Low (definitions go to Wikipedia)                                                                                                    | Shallow by nature                                                                                                         | n/a                                                                                         | Low          | Skip, or fold definitions into guides. Define only terms we coined or define uniquely.                                              |

Sources for the table: [Wix AI search lab](https://www.wix.com/studio/ai-search-lab/research/content-types-most-cited-by-llms) (2026-03-23); [Seer](https://www.seerinteractive.com/insights/study-content-recencys-impact-on-ai-visibility-in-2026) (2026-07-24); [Seer on listicles](https://www.seerinteractive.com/insights/the-listicle-window-is-closing-in-ai-search-30-decline-mom) (2026-02-25); [Lily Ray](https://lilyraynyc.substack.com/p/why-calling-yourself-the-best-could) (2026-06-17); [SEJ on the November 2026 update](https://searchenginejournal.com/november-core-update-hit-scaled-and-commodity-content-patterns-from-30-sites/600622) (2026-12-09); [Semrush Reddit study](https://www.semrush.com/blog/reddit-ai-search-visibility-study/) (2025-11-10); [Clearscope](https://www.clearscope.io/blog/bad-news-its-not-just-listicles) (2026-02-13); Google's [reviews guidance](https://developers.google.com/search/docs/specialty/ecommerce/write-high-quality-reviews). Full per-format tables: [evidence/d-content-policy.md section 5](evidence/d-content-policy.md).

**Programmatic pages** (many pages from a template) work only when each row carries unique data or a working function: Canva, Notion, QuillBot and Wise are the success cases per Ahrefs; the failures in 2026 were near-identical rows (a 1.5M-URL site, 85% programmatic, was hit sitewide in August 2026). We have two honest programmatic candidates, both later: per-platform export guides (one page each, genuinely different), and public folder pages (see [the crawler guide section 4](03-crawler-configuration-guide.md#4-public-folder-pages-c-need-a-decision)). OBSERVED [Ahrefs](https://ahrefs.com/blog/programmatic-seo) (updated 2026-09-02), [GSQI](https://gsqi.com/marketing-blog/august-2026-google-spam-update-case-studies/) (2026-08-31). Pilot about 10 rows and review after three months.

**A free utility that fits the product.** A browser-only tool where someone drops their official platform export file and gets a clean, searchable list of the links they saved, with nothing uploaded. It uses the research the repo already has, matches the "no passwords, use official exports" promise, and AI answers cannot run it. It is a HYPOTHESIS that it earns links and mentions; test as E11. It is not in the current ticket plan, so it needs a product decision before anyone builds it.

## 3. Topic clusters

A cluster is a hub page that answers the head question plus spokes that answer its sub-questions, each linking back. Start with four, only where we have first-hand material. Titles are working topics, not final keywords; check demand with Search Console and AlsoAsked before writing (see [the tool comparison](05-tool-comparison.md)).

| Cluster                                            | Hub (one page)                                                                       | Spokes (examples, each a distinct intent)                                                                                                                                                                         | First-hand asset                                         |
| -------------------------------------------------- | ------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Find something you saved                           | How to find a reel, video or post you saved (when you only remember what was said)  | Find a saved Instagram reel; find a saved TikTok; search your YouTube saved videos; why the in-app search fails (what platforms index); how searching by transcript works                                         | Benchmark data; what platforms expose                    |
| Get your saves out of an app                       | How to export your saved posts from Instagram, TikTok, YouTube and LinkedIn           | One tested guide per platform (menu path, file format, what is missing); what to do when the export is empty; keeping a copy when a post is deleted                                                               | The platform-export research, retested                   |
| Save once, find anywhere                           | Saving from several apps into one place                                               | Share-sheet saving on Android; browser extension; Telegram forwarding; folders and clean-up                                                                                                                      | Product behaviour, screenshots                           |
| Privacy and ownership                              | Why we use official exports instead of asking for your password                       | What a social login would expose; what happens over the free limit; self-hosting; what we store and what we do not                                                                                              | Architecture decisions; privacy policy                   |
| Use your saves with an AI assistant (later)        | Search your saves from Claude or ChatGPT                                               | MCP setup; limits; privacy                                                                                                                                                                                         | MCP docs                                                 |

Internal linking rule: every spoke links to its hub and two sibling spokes; every hub links to all its spokes and to the matching docs page; no page is reachable only from the sitemap. The audit for orphans is part of [the roadmap](06-implementation-roadmap.md).

## 4. Staged publishing and quality gates

### 4.1 Quality gates (every page, before it ships)

Each is a HYPOTHESIS operationalising Google's own wording (cited in the right-hand column).

1. **Distinct intent.** No other page on the site answers the same query family; the brief names the query and the one page that owns it. [Google spam policies](https://developers.google.com/search/docs/essentials/spam-policies) (doorway, scaled content).
2. **Information gain line.** One sentence in the brief naming what this page has that the top five results do not. No line, no page. [Google helpful content](https://developers.google.com/search/docs/fundamentals/creating-helpful-content).
3. **Logo-swap test.** If a competitor's logo could replace ours and nothing became false, rewrite it (a heuristic from the November 2026 core update write-ups, OBSERVED, [SEJ](https://searchenginejournal.com/november-core-update-hit-scaled-and-commodity-content-patterns-from-30-sites/600622)).
4. **Human fact-check.** A named reviewer checks every claim, number, link, title, meta description and alt text. [Google on AI content](https://developers.google.com/search/docs/fundamentals/using-gen-ai-content).
5. **Honest byline:** "The Snipple team" (owner decision 2026-12-14; no named authors or author pages), no invented persona, no AI headshot; disclose AI assistance where readers would expect it.
6. **Answer first**, in the first 150 to 200 words. No word-count target (Google has none).
7. **No self-ranking listicle** without a disclosed method, first-hand testing and third-party evidence.
8. **Date honesty.** Change `updated` only on a substantive edit; add a changelog line.
9. **Sourced numbers only.** Every statistic links to its source and date; no fake precision.

### 4.2 Staged cadence

The owner chose this staged approach over a fixed count on 2026-12-14: go to the next stage only when the indexation and impression gates in the right-hand column pass (cohorts of about 30, 100 and 300 pages, then more).

No primary source publishes a safe pages-per-week number. These thresholds are derived from observed timing (peaks at 3 to 6 months, decay around 3 months in the SE Ranking test, recovery taking 3 to 6 months or longer) and are a HYPOTHESIS to be revised with our own data. Read each cohort in its own sitemap in Search Console ([crawler guide section 6](03-crawler-configuration-guide.md#6-sitemaps-feeds-and-push-indexing)).

| Stage | Weeks   | New pages (cumulative) | What                                                                                              | Go to the next stage only if                                                                                                                                  |
| ----- | ------- | ---------------------- | ------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 0     | 0 to 8  | 20 to 30 (30)          | Flagships: one original benchmark, the four cluster hubs, product-led how-tos, 2 to 3 deep dives  | At day 28, 80% or more indexed. At day 56, 70% or more of indexed pages have at least 1 impression a week. No manual action. Server healthy.                  |
| 1     | 8 to 16 | +70 (100)              | Spokes in the clusters that earned impressions                                                    | 75% or more indexed by day 28; "Crawled" or "Discovered, currently not indexed" under 20% of submitted; stage-0 impressions at 70% or more of their 8-week peak. |
| 2     | 16 to 28 | +200 (300)            | Only clusters with proven demand. Pilot 10 programmatic rows only if each has unique data          | Stage 0 to 1 cohorts survive one core or spam update with sitewide impressions at 70% or more of the pre-update level; clicks per indexed page not falling.   |
| 3     | 28 to 52 | +300 to +700 (600 to 1,000) | Scale the formats that passed                                                              | Same gates, plus no cohort loses more than 30% from its peak within 3 months, and at least 10% of pages earn clicks each month.                              |
| 4     | 52+     | beyond 1,000           | Only if the intent inventory supports it                                                           | Same gates, plus pages with zero impressions after 120 days are improved, merged or noindexed **before** new pages ship (prune first).                         |

**Stop rules:** any manual action; a sitewide impression drop of more than 30% in or after an update; under 50% of a new cohort indexed at day 28; a sustained rise in "Crawled, currently not indexed" (Google fetched the page and declined to index it, which is a quality verdict). On a stop: freeze publishing, then improve or prune. Re-check [the Search Status Dashboard](https://status.search.google.com/summary) before each cohort; a December 2026 core update was pre-announced and not confirmed as started when the evidence was written. Basis: OBSERVED [SE Ranking experiment](https://seranking.com/blog/ai-content-experiment/) (2,000 unedited AI articles on 20 new domains: 71% indexed, then pages ranking in the top 100 fell from 28% to 3% within about three months), VERIFIED [Mueller on new sites](https://www.seroundtable.com/google-new-sites-time-value-42489.html) (2026-11-10: it takes time for systems to understand a new site's value, "quality over quantity"). Indexation alone is a weak quality signal; watch impression decay per cohort, not just index counts.

## 5. Article templates

Front matter (the typed schema is in [section 6](#6-markdown-or-mdx-and-where-to-store-1000-to-2000-posts)); the body follows the format. All templates start with the answer and end with a dated "tested on" or "last updated" line.

**How-to or troubleshooting**

```markdown
---
title: How to <do the task> on <platform>
description: <one sentence that states the result and who it is for>
date: <ISO>
cluster: <slug>
intent: task
author: <author slug>
infoGain: <what this has that the top results do not>
---

<Answer in one or two sentences: the short version of the steps.>

## Before you start
<what you need; what this does not cover>

## Steps
1. <step with exact menu text; screenshot>
2. ...

## If it does not work
<the exact error text, and the fix>

## What we tested
<platform, app version, date, and what changed since>
```

**Original research**

```markdown
<Headline finding in one sentence, with the number.>

## What we measured and why
## Method (reproducible; link to code and raw data)
## Results (table first, then prose)
## Limits (what this does not show)
## Data and how to cite it
```

**Comparison (only for pairs users ask about)**

```markdown
<Who should pick which, in two sentences, including where the other tool wins.>

## How we compared (what we tested, on what, when)
## Results table
## Where <other tool> is better
## Where <we are> better
## Moving from one to the other
```

**Hub page** answers the head question in the first paragraph, lists every spoke with one sentence each, and links to the matching docs page.

## 6. Markdown or MDX, and where to store 1,000 to 2,000 posts

### Format: plain Markdown with typed front matter; MDX only for the rare exception

Why: the site already uses Astro content collections with a `glob` loader over `src/content/blog/*.md` and a zod schema ([apps/site/src/content.config.ts](../../../apps/site/src/content.config.ts)). Plain Markdown is the cheapest format to write, review and diff, it is trivially machine-readable (the same body can feed an optional `.md` twin or a feed), and it keeps authors from writing page-level JavaScript. MDX adds a build-time dependency, lets any post import components (a risk for performance and for consistency), and makes a post harder to reuse outside Astro. Use MDX only for a post that genuinely needs an interactive component, and put the component in `src/components` so the post stays content. Astro 7's collections accept both formats side by side, so the exception costs nothing until used. The evidence for the machine-readable benefit is thin (see [the crawler guide section 7](03-crawler-configuration-guide.md#7-markdown-versions-llmstxt-and-content-negotiation)), so this is a cost argument, not a citation argument.

### Storage: keep them in the repo

| Question                  | Repo (Markdown files)                                                                                                              | Database (headless CMS or Postgres)                                                                                               |
| ------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| Build size                | 2,000 short Markdown files is routine for Astro. Content collections cache and validate them; build time grows roughly with page count (HYPOTHESIS; measure at 300 posts). | Same final HTML, plus a fetch at build time.                                                                                      |
| Cloudflare limits         | Static assets: 20,000 files per version on Free and 100,000 on Paid, 25 MiB per file. Each post is one HTML file (plus an optional `.md`), so 2,000 posts is about 2,000 to 4,000 files. VERIFIED [Cloudflare limits](https://developers.cloudflare.com/workers/platform/limits/) (2026-11-25). | Same, since the output is the same.                                                                                               |
| Review and accountability | Every change is a reviewed PR with a diff, authorship and history. The repo's rules (reuse, review before merge) apply unchanged. Fits Google's "who, how, why" accountability. | Needs its own permissions, audit trail and backups; a second system to secure.                                                    |
| Quality gates             | Enforceable in CI: required front matter, link checks, schema validation, a duplicate-intent check, a draft flag.                   | Possible but separate tooling.                                                                                                    |
| Contributors              | Writers need Git. Acceptable for a small team; use a web editor (for example GitHub's) for non-engineers.                          | Friendlier for non-technical writers.                                                                                             |
| Cost and lock-in          | Free; portable.                                                                                                                    | Vendor cost and lock-in, or a Postgres table plus an editing UI to build.                                                         |

**Recommendation: keep posts in the repo.** The real limit is not storage but editorial throughput: a human fact-check per page makes 2,000 posts a multi-year project, which is why the cadence above is staged. Revisit a database only if non-engineer writers become the bottleneck, and then prefer a Git-backed editor before a database. This is a HYPOTHESIS grounded in the file counts and review model above, not a measured build.

### Schema change (to propose in a code PR, not in this docs PR)

Extend the blog collection beyond `title`, `description` and `date`:

```ts
const blog = defineCollection({
  loader: glob({ pattern: "**/*.md", base: "./src/content/blog" }),
  schema: z.object({
    title: z.string(),
    description: z.string(),
    date: z.coerce.date(),
    updated: z.coerce.date().optional(),
    author: z.string(),
    reviewedBy: z.string().optional(),
    cluster: z.string(),
    intent: z.enum(["task", "learn", "compare", "proof", "opinion", "research"]),
    infoGain: z.string().min(20),
    aiUse: z.enum(["none", "assisted"]).default("none"),
    draft: z.boolean().default(false),
    sources: z.array(z.object({ title: z.string(), url: z.string().url() })).default([]),
  }),
});
```

`updated` feeds `dateModified` and the sitemap `lastmod`; `infoGain` makes the quality gate a build failure when empty; `draft` keeps unfinished posts out of the sitemap. Authors need pages (`/authors/<slug>`) before the first post ships.
