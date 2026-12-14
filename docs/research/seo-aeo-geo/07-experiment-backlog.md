# 7. Experiment backlog (checked 2026-12-14)

Each experiment tests one assumption from [the playbook](02-seo-aeo-geo-playbook.md), [the crawler guide](03-crawler-configuration-guide.md) or [the content strategy](04-content-strategy.md). The point is to replace "industry assumption" with our own measurement: we have a new domain, so published numbers from high-authority sites may not transfer. Labels in the hypotheses say how much outside evidence exists (**OBSERVED**, **HYPOTHESIS**, **SPECULATION**).

Rules for every experiment:

- One variable at a time; record the start date, the cohort and the control before changing anything.
- AI answers are unstable (the same prompt returns the same brand list under 1% of the time), so no citation experiment concludes from one run. Use at least 3 runs per prompt per engine, from one country, logged out, and report a rate with a stated sample size ([measurement spec](08-measurement-dashboard-spec.md)).
- Search experiments need weeks, not days: Google says crawling takes "a few days to a few weeks", and cohorts peak and decay over months.
- Nothing here cloaks, stuffs keywords, builds doorway pages or mass-produces low-value content. Canary pages are real, labelled pages with a real purpose, few in number, and removed or merged when the test ends.
- No experiment needs a test added to the codebase. Checks are curl commands, dashboards and logs.

## Summary

| ID  | Question                                                                                 | Effort | Needs code?                    | When      |
| --- | ---------------------------------------------------------------------------------------- | ------ | ------------------------------ | --------- |
| E1  | How long until each engine indexes and first cites a new page on our domain?            | Low    | No                             | Week 1    |
| E2  | Which AI and search crawlers actually visit us, and how often?                           | Low    | No (Cloudflare toggle)         | Week 1    |
| E3  | Are we in Brave's index, and does submitting help?                                      | Low    | No                             | Week 1    |
| E4  | Does answer-first restructuring raise impressions, CTR or citations?                    | Medium | No                             | Month 2   |
| E5  | Does one original benchmark report earn mentions, links and citations?                  | High   | No (uses the repo's benchmark) | Month 2 to 3 |
| E6  | Does JSON-LD plus consistent entity data fix the brand-name ambiguity?                  | Low    | Yes (small site change)        | Month 1   |
| E7  | Does anyone fetch Markdown twins (`.md`, `llms.txt`)?                                   | Low    | Yes (docs twins)               | Month 2   |
| E8  | Does blocking `Google-Extended` remove us from Gemini-app answers but not AI Overviews? | Low    | No                             | Month 3   |
| E9  | Do staged cohorts hold up (indexation, impression decay) through a Google update?       | Medium | Yes (cohort sitemaps)          | Month 1 onward |
| E10 | Does genuine community and third-party seeding get cited before our own pages?          | Medium | No                             | Month 2  |
| E11 | Does a free on-device tool earn links and signups?                                      | High   | Yes (a product decision first) | Month 4+  |
| E12 | Should public folder pages be indexed?                                                  | Medium | Yes (API headers, sitemap)     | After the first 100 public folders |
| E13 | Does a substantive update beat leaving a page alone?                                    | Low    | No                             | Month 4+  |
| E14 | Do heatmaps and scroll depth find fixable problems on blog pages?                       | Low    | Yes (analytics snippet)        | Month 2   |
| E15 | Does IndexNow shorten time to index in Bing?                                            | Low    | Yes (deploy step)              | Month 1   |
| E16 | Which format converts best: how-to, comparison or deep dive?                            | Medium | No                             | Month 5+  |

## E1. Time to index and first citation, per engine

- **Hypothesis.** A new page on a zero-authority domain takes longer than the published figures (a high-authority domain saw AI Mode cite 36% of new pages on day 1, ChatGPT 10% on day 1 and 42% by day 30). HYPOTHESIS for our domain; OBSERVED for the reference domain ([Semrush](https://www.semrush.com/blog/how-fast-do-ai-search-platforms-cite-new-content/), 2025-12-10).
- **Steps.** Publish 3 to 5 real, useful pages (for example the first how-to guides). Each contains one distinctive, true, harmless phrase (a product-specific term, not a nonsense word that looks like spam). Submit through Search Console, Bing IndexNow and Brave's submit form. Record the publish time. Daily for 30 days, check: `site:` in Google, Bing and Brave; Search Console URL Inspection; then ask each engine a prompt that should surface the phrase, 3 runs each.
- **Success metric.** Days to first index and to first citation, per engine, median over the pages.
- **Validation.** Cross-check with the AI Crawl Control log (did the crawler fetch it before it cited it?). A citation without a logged fetch points to a third-party index.

## E2. Crawler census

- **Hypothesis.** Search crawlers (`OAI-SearchBot`, `Claude-SearchBot`, `PerplexityBot`, `Bingbot`, `Applebot`) find a new, linked site within weeks, but training crawlers visit more often than search crawlers (Cloudflare: 52% of crawler requests were for training as of June 2026, OBSERVED, [Cloudflare](https://blog.cloudflare.com/agentic-internet-bot-report/), 2026-07-01).
- **Steps.** Turn on AI Crawl Control. Export the per-crawler, per-path report weekly. Verify claimed user agents against each operator's published IP list.
- **Success metric.** For each of the ten bots: first fetch date, fetches per week, share of 404s, whether robots.txt is fetched first.
- **Validation.** Any bot that never fetches robots.txt is flagged. Compare with Search Console crawl stats for Googlebot.

## E3. Brave index

- **Hypothesis.** A site that Googlebot can reach is not necessarily in Brave's index quickly, and Brave feeds Claude's search among other providers (HYPOTHESIS; Brave is a documented provider, but one test found default claude.ai search matched Brave only about 37% of the time: [Maintouch](https://maintouch.com/resources/claude-search-index), 2026-11-24).
- **Steps.** Search `site:<web-host>` on Brave weekly. If pages are missing after two weeks, submit the URL at Brave's submit page and re-check.
- **Success metric.** Share of published pages present in Brave, by week.
- **Validation.** Ask Claude (web search on, 3 runs) for facts that appear only on those pages, before and after they appear in Brave.

## E4. Answer-first restructuring

- **Hypothesis.** Rewriting the first screen of an existing post into question-heading plus short answer raises impressions or CTR and the rate of being cited (HYPOTHESIS; ChatGPT's stored snippet is the start of the page and held the H1 on 83.6% of cited pages, OBSERVED, [SEJ](https://www.searchenginejournal.com/chatgpts-search-index-serves-small-sites-too-data-shows/585388/), 2026-08-11; no controlled study isolates the effect).
- **Steps.** Pick 12 posts with similar traffic; rewrite 6 (random choice), leave 6 untouched. Do not change anything else. Wait 6 weeks.
- **Success metric.** Change in Search Console impressions and CTR, rewritten vs control, per page; citation rate on a fixed prompt set mapped to those pages.
- **Validation.** A difference larger than the week-to-week variation of the controls. With 12 pages this will only detect a large effect; say so in the write-up.

## E5. One original benchmark report

- **Hypothesis.** A citable original dataset earns more mentions and links than the same effort in ordinary posts (HYPOTHESIS; mentions correlate 0.664 with AI visibility, OBSERVED, [Ahrefs](https://ahrefs.com/blog/ai-overview-brand-correlation/); but most original data is never cited, snippet-only).
- **Steps.** Publish the retrieval benchmark's method, data and results as a report with a plain headline number and a repo link. Announce on communities where the audience is (Hacker News, relevant subreddits, a newsletter), openly as the authors.
- **Success metric.** At 90 days: referring domains, mentions (alerts), Search Console impressions for the report, and citations of the report on the prompt set.
- **Validation.** Compare with the next-best post's first 90 days.

## E6. Entity clarity (JSON-LD and consistent profile)

- **Hypothesis.** Consistent Organization, WebSite and application markup plus matching store and repo profiles improves what searchers see for the brand name, where an unrelated animation studio ranks first today (HYPOTHESIS; schema has shown no AI citation lift, OBSERVED, [Ahrefs](https://ahrefs.com/blog/schema-ai-citations/), 2026-05-11; its value here is entity clarity, not citation).
- **Steps.** Add the JSON-LD from [the crawler guide](03-crawler-configuration-guide.md#8-structured-data-json-ld-for-this-site); align the name and description across the Play listing, GitHub and the site; validate with the Rich Results Test.
- **Success metric.** For queries `snipple`, `snipple app` and `snipple android`: position of our site, and whether the first-page results show us. Weekly from Search Console (query filter) plus a manual check logged out.
- **Validation.** Same queries before and after; no claim of causation without the before measurement.

## E7. Do bots fetch Markdown twins?

- **Hypothesis.** Coding agents fetch docs Markdown; consumer assistants do not (OBSERVED in logs for other sites: ChatGPT-User, Claude-User and Perplexity-User fetched HTML, [GoodBarber](https://www.goodbarber.com/blog/do-ai-agents-read-markdown-what-two-weeks-of-our-own-server-logs-say-a1622/), 2026-09-22).
- **Steps.** Ship `.md` twins and a short `llms.txt` for docs only, linked from the HTML. Read the AI Crawl Control path report for `.md` and `llms.txt` for 8 weeks.
- **Success metric.** Fetches of `.md` and `llms.txt` by user agent class.
- **Validation.** If the count is near zero after 8 weeks, do nothing further; if only coding agents fetch, keep for docs and skip blog twins.

## E8. `Google-Extended` split

- **Hypothesis.** Disallowing `Google-Extended` removes grounding in the Gemini app but not in AI Overviews or AI Mode (VERIFIED by Google's docs; the practical effect on citations is untested: [Google-Extended](https://developers.google.com/crawling/docs/google-extended)).
- **Steps.** Only if the owner chooses to test: on a small section, disallow `Google-Extended`; keep a comparable section open. Check Gemini-app and AI Overview citations over two weeks.
- **Success metric.** Citation rate in Gemini vs AI Overviews, per section.
- **Validation.** Needs 3 runs per prompt; skip the test if the owner would not act on the result.

## E9. Staged cohorts

- **Hypothesis.** Publishing in measured cohorts avoids the "peak then crash" pattern (OBSERVED in other sites: [SEJ](https://www.searchenginejournal.com/it-works-until-it-doesnt-ai-content-strategies-that-backfire/), 2026-05-18, [SE Ranking](https://seranking.com/blog/ai-content-experiment/), 2026-03-19).
- **Steps.** Follow [the staging table](04-content-strategy.md#42-staged-cadence). One sitemap per cohort. Review at day 28 and day 56 of each cohort and after every announced core or spam update.
- **Success metric.** Per cohort: percent indexed at day 28, percent with at least 1 impression a week at day 56, impressions versus peak at 3 months.
- **Validation.** The stop rules in the content strategy are the pass-fail line.

## E10. Third-party seeding

- **Hypothesis.** New brands are often cited through third-party pages before their own site is cited (HYPOTHESIS; one March 2026 test, snippet-only).
- **Steps.** Post one genuinely useful, non-promotional contribution (an answer, a write-up, a short video) in a community or channel where the question is asked, openly as the team. No fake accounts, no vote manipulation, no hidden promotion: Google's spam policy now covers manipulating AI answers.
- **Success metric.** Within 60 days: does an engine cite the third-party page, our page, or both, for the matching prompt; referral sessions from the community.
- **Validation.** Same prompt set, 3 runs, before and after.

## E11. Free on-device tool

**Parked (owner, 2026-12-14): not now.** Reopen only if the owner does.

- **Hypothesis.** A browser-only export-file reader earns links and repeat visits that a post cannot, and funnels into the product (HYPOTHESIS; pages with working tools gained in the November 2026 core update, OBSERVED qualitative, [SEJ](https://searchenginejournal.com/november-core-update-hit-scaled-and-commodity-content-patterns-from-30-sites/600622), 2026-12-09).
- **Steps.** Needs a product decision and a ticket before anything else. If approved: ship the tool with an explainer page; log only page views and "file read" events, never file contents.
- **Success metric.** Referring domains to the tool page, tool completions, and signups attributed to it at 90 days.
- **Validation.** Compare with the cost of the tool in engineer time.

## E12. Public folder pages

- **Hypothesis.** Indexing every public folder adds thin pages; listing only folders that meet a quality bar keeps the upside (HYPOTHESIS; scaled-content policy, VERIFIED, [Google](https://developers.google.com/search/docs/essentials/spam-policies)).
- **Steps.** After about 100 public folders, split them: half listed in the sitemap, half left to link discovery only. Measure for 8 weeks.
- **Success metric.** Indexation rate and impressions per folder in each half; any change in Search Console "Crawled, currently not indexed".
- **Validation.** Also measure load on the API from crawler traffic.

## E13. Substantive update vs untouched control

- **Hypothesis.** Pages with a real update (new facts, retested steps, a changelog line) gain more than untouched pages (HYPOTHESIS; cited pages skew toward recently updated, OBSERVED, [Seer](https://www.seerinteractive.com/insights/study-content-recencys-impact-on-ai-visibility-in-2026), 2026-07-24).
- **Steps.** After month 4, pick 10 older posts; update 5 substantively and change `updated`; leave 5 alone. Never change a date without an edit.
- **Success metric.** Impressions and clicks over the next 8 weeks, updated vs control.
- **Validation.** Report the control's variation.

## E14. Heatmaps and scroll depth on blog pages

- **Hypothesis.** Click and scroll data on the top blog pages reveals fixable problems (buried answer, ignored call to action, dead taps) that raise engagement and signups (HYPOTHESIS; setup details in [the analytics setup guide](09-analytics-and-free-tracking-setup.md)).
- **Steps.** Enable heatmaps and scroll depth on the blog template; review the 5 highest-traffic posts after 2 weeks; make one change per post; re-check.
- **Success metric.** Scroll depth to 75%, call-to-action click rate, and signups per 1,000 sessions on the changed posts.
- **Validation.** Before and after on the same pages, with the unchanged pages as a control.

## E15. IndexNow effect

- **Hypothesis.** IndexNow shortens time to index in Bing and its partners and has no effect on Google (VERIFIED partner list: [IndexNow](https://www.indexnow.org/searchengines.json); the speed-up is unmeasured here).
- **Steps.** Alternate new posts: ping IndexNow for half, not the other half.
- **Success metric.** Days from publish to first Bing index, by group.
- **Validation.** Needs 20 or more posts to say anything; fold into E9 cohorts.

## E16. Which format converts

- **Hypothesis.** Task-led how-tos and troubleshooting convert better than comparisons and deep dives for a consumer product (HYPOTHESIS).
- **Steps.** Tag every post with its format (the `intent` field); attribute signups by landing page.
- **Success metric.** Signups and installs per 1,000 sessions by format, after at least 60 days per post.
- **Validation.** Needs enough sessions per format (the measurement spec says do not report a rate below 100 sessions).
