# SEO, AEO and GEO research (checked 2026-12-14)

Research for the owner on how to be found, understood, cited and recommended by search engines and AI answer engines, written for this repo's stack (Astro content collections, static HTML, one Cloudflare Worker in front). It is research, not feature work: nothing here edits site code. The condensed rulebook for writing is the [`snipple-seo` skill](../../../.claude/skills/snipple-seo/SKILL.md). Planned scale: the owner's 1,000 to 2,000 blog posts, assessed in [the content strategy](04-content-strategy.md).

Labels used throughout: **VERIFIED** (the operator's own docs), **OBSERVED** (an independent test, log study or case study; mostly vendor studies and correlational, so percentages are direction, not fact), **HYPOTHESIS** (inference, needs a test), **SPECULATION** (a guess). Every important claim links to its source with the source's date. Hostnames are written `<web-host>`; real names stay out of this public repo.

## The ten findings that matter most

1. **The planned volume is the risk, not AI.** Google allows AI content but penalises "many pages generated for the primary purpose of manipulating search rankings ... no matter how it's created", and since 2026-05-15 its spam policy also covers manipulating AI answers. Of 220-plus sites tied to AI content platforms, 54% lost 30% or more of peak traffic. Publish in staged cohorts with measured gates, not 1,000 to 2,000 posts on a calendar ([content strategy](04-content-strategy.md#4-staged-publishing-and-quality-gates)).
2. **There is no single "AI search".** The engines run at least six different retrieval stacks. "ChatGPT uses Bing" is outdated (2026 captures show OpenAI's own index plus scraped Google); "Claude uses Brave" is half true (Brave, TurboPuffer and Parallel are listed, and default search matched Brave only about 37% in one small test) ([ecosystem map](01-search-ecosystem-map.md)).
3. **Mentions beat volume.** Web mentions correlate 0.664 with AI Overview brand visibility; number of pages 0.17 (correlation only). Spend at least as much effort on communities, original data and third-party coverage as on posts.
4. **Google says no special files, schema, chunking or Markdown are needed** for its AI features. `llms.txt`: 97% of files got zero requests in a 137,000-domain study and three studies found no citation lift. Markdown is real only for coding agents, so build `.md` twins and a small `llms.txt` for docs, not the blog ([crawler guide](03-crawler-configuration-guide.md#7-markdown-versions-llmstxt-and-content-negotiation)).
5. **Static HTML is the one clear technical win.** The main AI fetchers do not run JavaScript. The site is already static; protect that.
6. **Blocking the wrong token removes you from a product.** `Google-Extended` does not control AI Overviews or AI Mode (Search Console's "Search generative AI" setting does). `GPTBot` is independent of ChatGPT search (`OAI-SearchBot`). Refusing training also drops Gemini-app grounding ([crawler guide](03-crawler-configuration-guide.md#3-robotstxt-three-choices-and-a-recommendation)).
7. **First-party counts are the scoreboard.** Search Console now reports AI Overviews and AI Mode data (clicks and CTR since 2026-12-01; API since 2026-12-09), Bing Webmaster Tools reports Copilot citations, Cloudflare reports crawler hits. Paid AI trackers run made-up prompts, and the same prompt gives the same brand list under 1% of the time ([measurement spec](08-measurement-dashboard-spec.md)).
8. **The repo has first-hand material nobody else has:** research on what each platform's export contains, a public retrieval benchmark, product behaviour. That is the information-gain line for the first cohort.
9. **PostHog is the right analytics tool,** with one owner decision first (the site README promises no cookies and no third-party scripts). Cookieless mode keeps that promise but cannot stitch a blog visitor to a signup, so carry the source on the signup link. Heatmaps are free to ingest ([setup guide](09-analytics-and-free-tracking-setup.md)).
10. **Most of the stack can be free:** Search Console with a daily API archive, Bing Webmaster Tools, PostHog, Cloudflare AI Crawl Control (and Logpush, now on Free), Lighthouse CI, and a $5 to $30 a month DIY prompt runner on official APIs ([tool comparison](05-tool-comparison.md)).

## What to do first

1. Decide the owner questions below (the training stance and analytics on the site block the rest).
2. In one afternoon: verify Search Console and Bing Webmaster Tools, submit the sitemap, submit to Brave, check the Cloudflare AI-crawler settings, switch Bot Fight Mode off, turn AI Crawl Control on ([roadmap quick wins](06-implementation-roadmap.md#quick-wins-weeks-1-to-2)).
3. Then the small code changes: robots.txt, `updated` in the sitemap, JSON-LD, an RSS feed, author pages, IndexNow.
4. Then the first cohort of 20 to 30 strong pages, measured against the gates, before any scaling.

## Deliverables

| File | What it is |
| --- | --- |
| [01-search-ecosystem-map.md](01-search-ecosystem-map.md) | How Google, Bing, ChatGPT, Perplexity, Claude, Gemini, Copilot, Brave and others find, index, retrieve and cite; which control affects which product |
| [02-seo-aeo-geo-playbook.md](02-seo-aeo-geo-playbook.md) | Where SEO, AEO and GEO overlap and differ; 20 recommendations each with why it should work, evidence and how to test it; what is outdated or unsafe |
| [03-crawler-configuration-guide.md](03-crawler-configuration-guide.md) | The repo's current state; crawler purpose table; robots.txt recipes and consequences; Cloudflare settings; sitemaps and IndexNow; Markdown, `llms.txt` and structured-data verdicts with examples; curl checks |
| [04-content-strategy.md](04-content-strategy.md) | Formats ranked by return; topic clusters; templates; quality gates; staged cadence and stop rules; Markdown vs MDX; repo vs database |
| [05-tool-comparison.md](05-tool-comparison.md) | Ranked shortlist with prices, data sources and verdicts; free and open-source trackers; lean toolchains at about $0, $100 and $500 |
| [06-implementation-roadmap.md](06-implementation-roadmap.md) | Owner decisions, quick wins, medium and long term, each with the file to change |
| [07-experiment-backlog.md](07-experiment-backlog.md) | 16 experiments with hypothesis, steps, success metric and validation |
| [08-measurement-dashboard-spec.md](08-measurement-dashboard-spec.md) | What is measurable and what is a proxy; the per-article score; the dashboard; prompt-panel design |
| [09-analytics-and-free-tracking-setup.md](09-analytics-and-free-tracking-setup.md) | PostHog setup for analytics, heatmaps and attribution, and the free pipeline for crawlers, Search Console, citations and mentions |
| [evidence/](evidence/) | The raw research notes with the full source registers, one per track (a engines, b crawlers, c machine-readable formats, d content and policy, e tools and measurement, f PostHog, g free tracking, h OpenSEO) |

## Last verified, by claim group

Everything below was checked on **2026-12-14** (the date of this research). A "last verified" date means a source was opened that day; items marked "snippet only" in the evidence files were seen in search results, not opened.

| Claim group | Last verified | Weakest evidence in the group |
| --- | --- | --- |
| Engine retrieval stacks and citation behaviour | 2026-12-14 | ChatGPT and Claude stack claims come from small independent captures by SEO firms; OpenAI's publisher FAQ redirected to unrelated content |
| Crawler purposes, robots.txt behaviour, propagation delays | 2026-12-14 | Bing's own help pages and Cloudflare Radar did not load; `Bytespider`, YouBot, Diffbot only partly sourced |
| Cloudflare defaults, Bot Fight Mode, Markdown for Agents, Workers static-asset limits | 2026-12-14 | Whether the managed robots.txt prepend and Markdown for Agents apply to Workers static assets is untested |
| Google technical SEO docs (robots, canonical, sitemaps, structured data, Core Web Vitals) | 2026-12-14 | None material; most Google pages show no date |
| `llms.txt`, Markdown twins, JSON-LD and AI citation | 2026-12-14 | No controlled before-and-after test of `.md` or `llms.txt` exists; schema evidence is one matched-control study and one live test |
| GEO research and citation studies | 2026-12-14 | Mostly vendor studies; correlational; samples and months differ |
| Google spam, scaled-content and helpful-content policy; update timeline; case studies | 2026-12-14 | The raters' guidelines PDF could not be opened (press quotes); a December 2026 core update was pre-announced and unconfirmed |
| Tool prices | 2026-12-14 | OpenSEO read from its repo, not run; Screaming Frog, Sitebulb, Mangools, Ubersuggest from third-party listings; Cloudflare paid-plan prices not checked |
| AI visibility tracker reliability; AI referral traffic; click effects | 2026-12-14 | SparkToro, Adobe and Seer reports read through coverage |
| PostHog pricing, heatmaps, cookieless mode, AI channel | 2026-12-14 | Full AI domain list, heatmap retention and Lighthouse impact unverified; "no banner" is the vendor's view, not legal advice |
| Free tracking methods, quotas, open-source trackers | 2026-12-14 | Several GitHub archivers have 0 stars; Logpush on Free may need a card; YouTube API quotas not checked |

## Open questions for the owner

1. **AI-training stance in robots.txt:** allow everything (recommended now), refuse training, or allow everything plus the shared no-training token. Refusing training also drops Gemini-app grounding.
2. **Analytics on the marketing site:** adopt PostHog in cookieless mode, which changes the README's "no cookies, no third-party scripts" promise and needs a privacy-policy update, or stay with no analytics.
3. **Public folder pages (`/c/*`):** keep decision D13 (indexable) but list only folders that pass a quality bar, make them `noindex` by default, or leave as is.
4. **Named authors and reviewers** for posts (Google asks for accurate bylines; the blog shows "The Snipple team" today).
5. **Publishing target:** staged cohorts with gates instead of a fixed 1,000 to 2,000 count.
6. **A free on-device export-file tool** as a link and signup asset (needs a product decision; not in the ticket plan).
7. **Is the zone on a paid Cloudflare plan?** It changes Markdown for Agents, referral views and the Worker request limit.

## Refresh cadence

Engines, crawler tokens, Cloudflare defaults and Google policy changed repeatedly in 2026 (Google's AI controls and shared training token in October, Cloudflare's categories in July to September, Search Console AI reporting in June to December). Treat every claim as perishable.

| When | What to recheck | Where to look |
| --- | --- | --- |
| Monthly | Google Search Central updates log and the Search Status Dashboard (core and spam updates); Bing Webmaster blog; the crawler pages of OpenAI, Anthropic, Perplexity, Apple, Amazon and Meta; that robots.txt still matches the stance; Cloudflare changelog for bot and AI settings | Vendor pages listed in the evidence files |
| Quarterly | Run the crawler census and the Brave index check; rerun the prompt panel; re-verify the engine table in the ecosystem map; check tool prices and free-tier limits | [07-experiment-backlog.md](07-experiment-backlog.md) E2, E3 |
| Before each content cohort | Search Status Dashboard for a core or spam update in progress; gates and stop rules | [04-content-strategy.md](04-content-strategy.md#4-staged-publishing-and-quality-gates) |
| Twice a year | Reread the evidence against our own data; recalibrate the cohort thresholds and the article-score weights; revisit the training stance and the Markdown decisions; refresh the `snipple-seo` skill | This directory |
| On any announced change | The shared `__usage_ai-training` token (Bing from 2027-02-01, Google "early 2027"), Search Console AI reporting, an IETF AIPREF outcome, any engine documenting `llms.txt` | Vendor announcements |

When a fact changes, edit the relevant deliverable and its row in the table above, and update the [`snipple-seo` skill](../../../.claude/skills/snipple-seo/SKILL.md), which is the one place agents read first.
