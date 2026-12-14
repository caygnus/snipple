# Track D: content policy, GEO evidence and formats for a 1,000-2,000 post plan

Research date: 2026-12-14. Every URL below was fetched on 2026-12-14 unless the row says **[snippet]**, which means I saw it only as a search result and did not open the page. Treat [snippet] rows as weaker.

Labels:
- **VERIFIED**: Google's own documentation or an official Google statement.
- **OBSERVED**: a credible independent test, dataset or case study. Most of these are vendor or agency studies, so they are correlational unless the row says otherwise.
- **HYPOTHESIS**: a reasonable inference that no test has confirmed.
- **SPECULATION**: an opinion with little evidence behind it.

---

## 0. Bottom line

1. **The plan's number is the risk, not AI.** Google doesn't penalise AI as such (VERIFIED). It does penalise "many pages generated for the primary purpose of manipulating search rankings ... no matter how it's created" (VERIFIED). In 2025 and 2026 the sites that published 1,000+ templated posts mostly peaked and then crashed. Of 220+ sites tied to AI content platforms, 54% lost 30% or more of peak traffic and 22% lost 75% or more (OBSERVED, Lily Ray, May 2026).
2. **Page count barely predicts AI visibility. Off-site mentions do.** Across 75K brands, AI Overview visibility correlated with brand web mentions at 0.664 and with number of site pages at 0.17 (OBSERVED, Ahrefs, May 2025). Brands own only about 2% of the content LLMs cite (OBSERVED, Seer, Jul 2026).
3. **The GEO paper's "+40%" is real but narrow.** It measures how a page that has already been retrieved gets used in a GPT-3.5 answer. It doesn't measure whether the page gets retrieved at all. Later benchmarks (C-SEO Bench, NeurIPS 2025) find most such rewrites ineffective or harmful. The gains are also zero-sum: they shrink as more sites adopt the same tricks.
4. **Recommendation (HYPOTHESIS, built from the evidence above).** Don't commit to 1,000-2,000 posts. Commit to staged cohorts of 20, then 80, then 200, then 300+, with go/no-go gates on indexation, impressions per page and cohort decay. Let the inventory of genuinely distinct intents set the total; for one product that is likely a few hundred pages, not thousands. Spend at least as much effort on earned mentions (community, PR, original data, an open-source presence) as on publishing.

---

## 1. GEO evidence

### 1.1 The original paper: Aggarwal et al., "GEO: Generative Engine Optimization" (KDD 2024)

Source: https://arxiv.org/abs/2311.09735 and https://arxiv.org/html/2311.09735v3. v1 is dated 2023-11-16 and v3 2024-06-28.

| Claim | Label |
|---|---|
| The paper tested nine methods: Authoritative, Statistics Addition, Keyword Stuffing, Cite Sources, Quotation Addition, Easy-to-Understand, Fluency Optimization, Unique Words and Technical Terms. | OBSERVED (peer-reviewed) |
| GEO-bench holds about 10K queries (8K train, 1K validation, 1K test) drawn from MS MARCO, ORCAS-I, NQ, AllSouls, LIMA, Davinci-Debate, Perplexity Discover, ELI5 and GPT-4-generated queries. About 80% are informational, and they span 25 domains. | OBSERVED |
| **Test engine:** the top 5 Google results are fed to gpt-3.5-turbo at temperature 0.7, with 5 samples and 5 seeds. In other words, the source is already in the context. | OBSERVED |
| Position-adjusted word count (baseline 19.5): Quotation 27.8, Statistics 25.9, Fluency 25.1, Cite Sources 24.9, Technical Terms 23.1, Easy-to-Understand 22.2, Authoritative 21.8, Unique Words 20.7, **Keyword Stuffing 17.8 (below baseline)**. The best method gains about 41% on position-adjusted word count and about 28% on subjective impression. | OBSERVED |
| **The rank effect is lopsided.** Cite Sources gives -30.3% to a rank-1 source and +115.1% to a rank-5 source. Quotation gives -22.9% and +99.7%; Statistics gives -20.6% and +97.9%. The tricks help low-ranked sources and *hurt* top-ranked ones. | OBSERVED |
| The best pair is Fluency plus Statistics, which beats any single method by more than 5.5% on a 200-example subset. | OBSERVED |
| **Real-engine test:** 200 queries on Perplexity. Quotation scores 29.1 against a 24.1 baseline (about +22%). Statistics gains up to 37% on subjective impression. Keyword stuffing is about 10% below baseline. | OBSERVED (small n) |
| The authors' own limitations: only two engines were tested; queries drift over time; ranking effects weren't measured; tagging may be noisy. | OBSERVED |

### 1.2 Follow-ups and critiques, 2025-2026

| Claim | Label | Source (date) |
|---|---|---|
| C-SEO Bench covers QA and product recommendation in 3 domains each. "Most current C-SEO methods are not only largely ineffective but also frequently have a negative impact on document ranking." Traditional SEO, which gets the source ranked into the LLM's context, is "significantly more effective". Gains shrink as more actors adopt the methods: "congested and zero-sum". | OBSERVED (NeurIPS D&B 2025) | https://arxiv.org/abs/2506.11097 (v1 2025-06-06, v3 2025-10-20) |
| A critical survey of 45 GEO studies (Nov 2023-Jul 2026) finds no technique with "a stable, longitudinal, cross-platform causal effect" on organic discoverability. The "up to 40%" figure measures P(citation given retrieval), not overall citation. Learned rewriters fail to generalise when the engine changes. Citation-oriented rewrites can hurt retrieval. | OBSERVED (survey, preprint) | https://www.alphaxiv.org/abs/2607.14035 (2026-07-15) |
| AI search engines (ChatGPT, Perplexity, Gemini) show "a strong bias toward earned media" (third-party sources) over brand-owned and social content. Google's mix is more balanced. The engines also differ in freshness and in sensitivity to phrasing. | OBSERVED (preprint) | https://arxiv.org/abs/2509.08919 (2025-09-10) |
| Targeted, diagnosed repairs reach +15-40% relative citation rate while editing about 5% of a document. "Generic optimization can harm long-tail content." | OBSERVED (preprint) | https://arxiv.org/abs/2603.09296 (v1 2026-03-10, v2 2026-11-23) |
| A position paper found that paraphrasing a query changed the cited domains across 7 OpenAI and Gemini models, and changed them for every query pair on Gemini. Of 5 academic GEO frameworks, only 1 was tested on deployed engines. | OBSERVED (small test) | https://arxiv.org/html/2606.12439 (2026-05-18) |

### 1.3 Independent industry studies: what gets cited

**Non-determinism**

| Claim | Label | Source (date) |
|---|---|---|
| SparkToro and Gumshoe ran 2,961 runs of 12 brand-recommendation prompts on ChatGPT, Claude and Google AI (Nov-Dec 2025). The same brand list came back **less than 1%** of the time, and the same list in the same order less than 0.1%. "Visibility %" across many runs is stable; rank position is not. Ahrefs data quoted in the same piece: AI Mode and AI Overviews cite different sources for the same query 87% of the time. The study is not peer-reviewed and was co-sponsored by a tracking vendor. | OBSERVED | https://www.searchenginejournal.com/ai-recommendations-change-with-nearly-every-query-sparktoro/566242/ (2026-01-30) |

**Ranking versus citation (query fan-out)**

| Claim | Label | Source (date) |
|---|---|---|
| Only **about 38%** of AI Overview citations rank in the organic top 10 for the query: 37.1% top 10, 26.2% positions 11-100, 36.7% outside the top 100. That's down from about 76% in July 2025. Ahrefs attributes the drop to fan-out sub-queries and Gemini 3. YouTube is 5.6% of all cited URLs and 18.2% of the non-ranking citations. The dataset is 863K SERPs and about 4M cited URLs. | OBSERVED | https://ahrefs.com/blog/ai-overview-citations-top-10/ (2026-03-02) |
| Google describes fan-out as "A set of concurrent, related queries generated by the model". | VERIFIED | https://developers.google.com/search/docs/appearance/ai-features (no date shown) |

**Brand authority versus links versus volume**

| Claim | Label | Source (date) |
|---|---|---|
| Spearman correlation with AI Overview brand visibility across about 75K brands: web mentions 0.664, branded anchors 0.527, branded search 0.392, DR 0.326, referring domains 0.295, backlinks 0.218, **site page count 0.17**. Brands in the top mention quartile averaged 169 AIO mentions, more than 10x the next quartile. | OBSERVED (correlational) | https://ahrefs.com/blog/ai-overview-brand-correlation/ (2025-05-26) |
| Across 100 B2B "best X software" queries, AI Overviews cited self-promoting listicles but left the publishing brand out of the recommendation in **69%** of cases (224 of 323). Brands that did get recommended had more referring domains and more mentions. | OBSERVED | https://lilyraynyc.substack.com/p/why-calling-yourself-the-best-could (2026-06-17) |

**Content types**

| Claim | Label | Source (date) |
|---|---|---|
| Content-type shares of 1.06M citations (ChatGPT, AI Mode and Perplexity, collected via Peec): listicle 21.9%, article 16.7%, product 13.7%, category 11.3%, discussion 7.5%, how-to 6.2%, **comparison 2.2%, alternatives 0.29%**. Commercial queries: listicles 40.9%. Informational queries: articles 45.5%. In professional services, 80.9% of cited listicles are third-party. Perplexity takes 17% of its citations from discussions. "Query intent predicts citation type better than industry or model." | OBSERVED | https://www.wix.com/studio/ai-search-lab/research/content-types-most-cited-by-llms (2026-03-23) |
| Of ChatGPT's top 1,000 cited pages (Sep 2025): Wikipedia 29.7%, homepages 23.8%, educational guides 19.4%, reviews 5.8%, blog posts 1.9%, forums 0.9%. Types were labelled by an LLM, so the split is directional. 28% of the cited pages had zero organic keywords. | OBSERVED | https://ahrefs.com/blog/chatgpts-most-cited-pages/ (2025-10-28) |
| ChatGPT listicle citations fell 30% from December 2025 to January 2026, against a 22.7% fall in overall citations. Growing listicles had fresh content, 10-20 options, external validation or a disclosed method, and a consistent numbered structure. Lists of 5-8 options declined. Wikipedia's share rose from 3.6% to 5.9% and Reddit's nearly tripled. | OBSERVED | https://www.seerinteractive.com/insights/the-listicle-window-is-closing-in-ai-search-30-decline-mom (2026-02-25) |

**Community and forums**

| Claim | Label | Source (date) |
|---|---|---|
| Reddit is the #1 cited domain on Perplexity, #2 on ChatGPT Search and #3 on AI Mode (217K prompts). Cited posts have median upvotes of 5-8, and 80% have fewer than 20 upvotes, so engagement does not predict citation. Q&A threads are more than half of Reddit citations, followed by comparison threads. Average post age is about 900 days. | OBSERVED | https://www.semrush.com/blog/reddit-ai-search-visibility-study/ (2025-11-10) |
| LinkedIn was #2 in AI citations, appearing in 11% of responses across 325K prompts (Jan-Feb 2026). | OBSERVED **[snippet]** | https://www.semrush.com/blog/linkedin-ai-visibility-study/ |
| Profound (mid-2025): Wikipedia was ChatGPT's top source, and Reddit was top for AIO and Perplexity. | OBSERVED **[snippet]** | https://pressgazette.co.uk/news/reddit-claims-top-spot-as-most-cited-domain-in-ai-generated-answers/ |

**Freshness**

| Claim | Label | Source (date) |
|---|---|---|
| Across 17M citations, AI assistants cite pages that are on average 1,064 days old, against 1,432 for organic results (25.7% fresher). ChatGPT is the freshest; **AI Overviews cite slightly older pages than organic**. The average cited page is still about 2.9 years old. | OBSERVED | https://ahrefs.com/blog/do-ai-assistants-prefer-to-cite-fresh-content/ (2025-07-28) |
| Of 7,683 cited pages (47K citations, Mar-Jun 2026), 75% were updated within a year. On pages with both dates, 72% looked fresh by update date and only 42% by publish date. Freshness comes from **maintaining** pages, not publishing new ones. Blogs and guides were 50% of cited pages and comparison or review pages 20%. Brands owned about 2%. | OBSERVED (4 brands, an agency selling GEO) | https://www.seerinteractive.com/insights/study-content-recencys-impact-on-ai-visibility-in-2026 (2026-07-24) |

**Answer-first and page position**

| Claim | Label | Source (date) |
|---|---|---|
| 55% of cited AIO passages came from the first 30% of the page (n=100). In Kevin Indig's analysis of 18K ChatGPT citations, 44.2% came from the first 30%. | OBSERVED **[snippet]**, small n | https://cxl.com/blog/google-ai-overview-citation-sources/ |
| In the November 2026 core update, the winners put answers near the top. Losers buried their main content under long background sections. | OBSERVED (qualitative, 30 sites) | https://searchenginejournal.com/november-core-update-hit-scaled-and-commodity-content-patterns-from-30-sites/600622 (2026-12-09) |

### 1.4 What is exaggerated in GEO advice

| Popular advice | Verdict | Why |
|---|---|---|
| "Add statistics and quotes to everything: +40%" | **Exaggerated** | The effect holds only once a page is retrieved, on GPT-3.5 with a fixed top-5 context. Top-ranked sources *lose* 20-30%. C-SEO Bench finds generic rewrites mostly ineffective, and the gains are zero-sum. Use real statistics where they carry the argument, not as garnish. |
| "Write for LLMs / chunk your content / add llms.txt" | **Contradicted by Google for Google** | "There's no requirement to break your content into tiny pieces". "You don't need to create new machine readable files, AI text files, markup, or Markdown". "optimizing for generative AI search is ... still SEO" (VERIFIED, https://developers.google.com/search/docs/fundamentals/ai-optimization-guide, published by 2026-05-15 per https://www.searchenginejournal.com/googles-new-ai-search-guide-calls-aeo-and-geo-still-seo/). There is no evidence for llms.txt on other engines either (HYPOTHESIS: harmless, low value). |
| "Track your AI rank position" | **Misleading** | Lists repeat less than 1% of the time (SparkToro). Measure share-of-answers over many runs and paraphrases. |
| "Rank top 10 and you'll be cited" | **Outdated** | True for about 76% of AIO citations in July 2025, about 38% in March 2026. |
| "Self-promotional 'best X' lists get you recommended" | **Mostly false for small brands** | The page gets cited but the brand isn't recommended (69%). Organic demotions around 2026-01-20. Google: "aware of the low-quality listicle content" (see section 2.6). |
| "Freshness: bump dates" | **Half-true, risky** | LLM-cited pages skew recently *updated* (Seer). Google warns against changing dates without substantive change, and sites hit in January 2026 used "artificial refreshing" (section 4). |
| "Domain authority is everything" | **Overstated** | Mentions (0.664) beat DR (0.326) and backlinks (0.218) for AIO brand visibility (correlational). |

---

## 2. Google policy

### 2.1 Spam policies (current text)

Source: https://developers.google.com/search/docs/essentials/spam-policies. No last-updated date is shown. The intro was changed on 2026-05-15 per https://www.seroundtable.com/google-spam-policies-apply-ai-responses-41331.html. All rows are VERIFIED.

| Policy | Verbatim wording |
|---|---|
| Scope (since 2026-05-15) | Spam includes "attempting to manipulate Search systems into ranking content highly ... or attempting to manipulate generative AI responses in Google Search." Coverage says the June 2026 spam update enforced this (OBSERVED [snippet], https://www.techwyse.com/news/search-news/google-june-2026-spam-update-ai-search). |
| **Scaled content abuse** | "when many pages are generated for the primary purpose of manipulating search rankings and not helping users ... large amounts of unoriginal content that provides little to no value to users, no matter how it's created." Examples: "Using generative AI tools or other similar tools to generate many pages without adding value for users"; scraping feeds or search results; "Stitching or combining content from different web pages without adding value"; "Creating multiple sites with the intent of hiding the scaled nature of the content"; pages that make "little or no sense to a reader but contains search keywords". |
| Site reputation abuse | "third-party content is published on a host site mainly because of that host's already-established ranking signals". Editorial columns, UGC and syndication are listed as not violating. |
| Expired domain abuse | "an expired domain name is purchased and repurposed primarily to manipulate search rankings by hosting content that provides little to no value". |
| **Doorway abuse** | "sites or pages are created to rank for specific, similar search queries". Example: "Creating substantially similar pages that are closer to search results than a clearly defined, browseable hierarchy". |
| Keyword stuffing | "filling a web page with keywords or numbers in an attempt to manipulate rankings", including "Blocks of text that list cities and regions". |
| Cloaking | "presenting different content to users and search engines with the intent to manipulate search rankings". |
| Thin affiliation | affiliate content "copied directly from the original merchant without any original content or added value". |

**Implication for this plan.** Google's AI-optimisation guide says that creating separate pages for query variations "primarily to manipulate rankings or generative AI responses in Google Search violates" policy (VERIFIED, ai-optimization-guide). A 1,000-2,000 post calendar built from keyword variants ("X for Y", "best X for Z", "X vs every competitor") is exactly the doorway and scaled pattern the policy describes.

### 2.2 Google on AI-generated content

| Claim | Label | Source (date) |
|---|---|---|
| "Appropriate use of AI or automation is not against our guidelines." Automation "with the primary purpose of manipulating ranking" is spam. Giving the AI an author byline is "probably not the best way" to disclose it. | VERIFIED | https://developers.google.com/search/blog/2023/02/google-search-and-ai-content (2023-02-08) |
| "Generative AI can be particularly useful when researching a topic, and to add structure to original content." "It is critical to manually factcheck and review all AI-generated content for accuracy". The same review applies to titles, meta descriptions, structured data and alt text. Consider adding "information on how your content was created". | VERIFIED | https://developers.google.com/search/docs/fundamentals/using-gen-ai-content (no date shown) |
| "Don't just recycle what others on the internet have already said, or could easily be produced by a generative AI model." | VERIFIED | https://developers.google.com/search/docs/fundamentals/ai-optimization-guide |
| Mueller's blog post asks for "unique, non-commodity content". It also says clicks from AIO pages are "higher quality". | VERIFIED | https://developers.google.com/search/blog/2025/05/succeeding-in-ai-search (2025-05-21) |

### 2.3 "Creating helpful, reliable, people-first content" (current text)

Source: https://developers.google.com/search/docs/fundamentals/creating-helpful-content (no date shown). All rows are VERIFIED.

- **Self-assessment questions:** "Does the content provide original information, reporting, research, or analysis?" "Does the content provide substantial value when compared to other pages in search results?" "Is this content written or reviewed by an expert or enthusiast who demonstrably knows the topic well?" "Does your content clearly demonstrate first-hand expertise".
- **Search-engine-first warning signs:** writing "to a particular word count" (Google has no preferred count). "changing the date of pages to make them seem fresh when the content has not substantially changed". Adding or removing large amounts of content to seem fresh.
- **E-E-A-T:** "trust is most important". E-E-A-T "itself isn't a specific ranking factor". It carries more weight on YMYL topics.
- **Who, How, Why.** *Who:* use accurate bylines and link to the author's background, but "avoid using deceptive authorship information". Fabricated profiles, such as AI headshots or false credentials, are deception. *How:* "Is the use of automation, including AI-generation, self-evident to visitors through disclosures". *Why:* "creating content primarily to help people". Using automation to manipulate rankings violates spam policy.

### 2.4 Quality Rater Guidelines (QRG)

| Claim | Label | Source (date) |
|---|---|---|
| Jan 2025 QRG quotes: "the use of Generative AI tools alone does not determine the level of effort or Page Quality rating". It is "possible to use Generative AI tools to create Lowest quality content with little to no effort". Lowest also covers "Using automated tools (generative AI or otherwise) as a low-effort way to produce many pages", and raters "should still use the Lowest rating when you strongly suspect scaled content abuse". | VERIFIED via verbatim press quotes | https://www.seroundtable.com/google-search-quality-rater-guidelines-generative-ai-38842.html (2025-02-04) |
| The Sep 2025 QRG keeps "little to no effort, little to no originality, and little to no added value" as Lowest criteria and names gen-AI output as a source of scaled content. | VERIFIED via press | https://www.semrush.com/blog/google-expands-rules-on-low-value-content (2025-09-16) |
| QRG revised 2026-12-10 (189 pages, up from 182). Google: "This update makes no change to our rating guidance". It adds Page Quality notes on outdated content and on mildly misleading main content. | VERIFIED (Google quote) / OBSERVED (change list) | https://seroundtable.com/google-search-quality-raters-guidelines-updated-42734.html (2026-12-10) |

I couldn't parse the QRG PDF itself (over 10 MB), so the wording above comes through the press.

### 2.5 Updates timeline and the helpful content system

| Event | Label | Source (date) |
|---|---|---|
| March 2024: core update plus new spam policies (scaled content, expired domain, site reputation). Scaled content now applies "no matter how it's created". | VERIFIED | https://developers.google.com/search/blog/2024/03/core-update-spam-policies (2024-03-05) |
| Google projected a 40% cut in "low-quality, unoriginal content". At completion on 2024-04-19 it reported **45%**. The figure comes from Google's own evaluation, with no published method. | VERIFIED (claim) | https://blog.google/products/search/google-search-update-march-2024/ (2024-03-05, updated 2024-04-26) |
| The helpful content system is listed under "Retired systems". In March 2024 it "became part of" the core ranking systems. The reviews system is still live. | VERIFIED | https://developers.google.com/search/docs/appearance/ranking-systems-guide |
| 2025 updates: March core (from 03-13), June core (06-30 to 07-17), August spam (08-26 to 09-22), December core (12-11 to 12-29). | OBSERVED **[snippet]** (SEL, SEJ). Dec 2025 confirmed on the dashboard. | https://status.search.google.com/summary |
| **2026, from Google's Search Status Dashboard:** Feb Discover update (from 02-05); March spam (03-24); March core (03-27, about 12 days); May core (05-21, about 12 days); June spam (06-24); August spam (08-18); September spam (09-24, about 14 days); November core (11-10 to 11-24); December spam (12-08 to 12-09). A **December 2026 core update was pre-announced** on 11-24 and had not been confirmed as started by 12-09. | VERIFIED (dashboard) / OBSERVED | https://status.search.google.com/summary; https://www.seroundtable.com/google-december-2026-spam-update-done-42721.html |
| An unconfirmed demotion began around **2026-01-20** and hit SaaS blogs heavy in self-promotional listicles. Drops ran -29% to -49% across 7 sites. The hit sites also used programmatic templates, AI-scaled content, "artificial refreshing" of dates and misused AggregateRating. | OBSERVED (no control group) | https://lilyraynyc.substack.com/p/is-google-finally-cracking-down-on (2026-02-03) |
| Counterpoint: self-promotional listicles explained only about 55% of one site's January decline. The decline was broad and is attributed to Gemini 3 AIOs resolving intent on the results page, especially for "what is", how-to and listicle queries. | OBSERVED (one company) | https://www.clearscope.io/blog/bad-news-its-not-just-listicles (2026-02-13) |
| A Google spokesperson said Google is "aware of the low-quality listicle content" and "works to combat that kind of abuse". | VERIFIED (statement via press) | https://www.seroundtable.com/google-warns-against-trying-to-manipulate-llms-41156.html (2026-04-14) |

### 2.6 Penalised and devalued: case studies

| Case | Label | Source (date) |
|---|---|---|
| **220+ sites tied to AI content platforms:** 54% lost 30% or more of peak traffic, 39% lost 50% or more, and 22% lost 75% or more. Traffic typically **peaked 3-6 months after the content peak**, then fell within a year. In January-April 2026, 40+ sites dropped 40-95%. Lily Ray names 8 failing templates: comparison pages at scale, "What is X" glossary pages, "Best X for Y" listicles, self-promotional listicles, competitor-vs and alternatives pages, programmatic location and language scaling, FAQ farms, and off-topic content at scale. | OBSERVED | https://www.searchenginejournal.com/it-works-until-it-doesnt-ai-content-strategies-that-backfire/ (2026-05-18) |
| **SE Ranking experiment:** 2,000 unedited AI articles on 20 new domains (Nov 2024), with no links. 71% were indexed by day 36. Pages ranking in the top 100 fell **from 28% to 3%** around 2025-02-03, although the pages stayed indexed. The 16-month total was 1.09M impressions and 1,381 clicks across 20 sites. Six human-edited AI-assisted posts on the established blog earned 555K impressions and 2,300+ clicks, and 4 were cited in AIOs. | OBSERVED (controlled-ish) | https://seranking.com/blog/ai-content-experiment/ (page dated 2026-03-19) |
| **NationalToday "Mt. AI":** 850K+ AI local-news URLs got a manual action for scaled content abuse in 2026 and the section was removed from the index. Its citations in AIO, AI Mode and **ChatGPT** disappeared soon after. | OBSERVED | https://www.gsqi.com/marketing-blog/when-mt-ai-crumbles-chatgpt-follows/ (2026-04-20) |
| **August 2026 spam update:** a YMYL programmatic-plus-AI site lost rankings for 200K+ queries. An Amazon-affiliate programmatic site lost 14K+ queries. A 1.5M-URL programmatic site (85% programmatic) was hit domain-wide. | OBSERVED | https://gsqi.com/marketing-blog/august-2026-google-spam-update-case-studies/ (2026-08-31) |
| **November 2026 core update:** losers included commodity content (failed the "logo-swap" test), scaled variation pages, and buried or outdated content. Winners included real practitioners, answer-first pages, and pages with calculators or tools. Recovery "often takes three to six months or longer". | OBSERVED (qualitative) | https://searchenginejournal.com/november-core-update-hit-scaled-and-commodity-content-patterns-from-30-sites/600622 (2026-12-09) |
| May 2026 core update: AI-translated scaled content was hit. Sites hit in January 2026 showed no recovery. | OBSERVED | https://www.gsqi.com/marketing-blog/core-roars-back-google-may-2026-core-update-analysis/ (update ran 2026-05-21 to 06-02) |
| About 50K AI programmatic pages were deindexed with no manual action. The founder's diagnosis: "thin content and probably duplicated". Recovery came via a new domain and "Less pages + more quality". | OBSERVED (anecdote) | https://www.searchenginejournal.com/why-website-deindexed-by-google-for-programmatic-seo-bounced-back/552179/ (2025-07-26) |

### 2.7 Scaled safely: case studies

| Case | Label | Source (date) |
|---|---|---|
| Canva has about 310 feature pages and about 13M visits/month (it started with 23 pages in 2022). Notion has about 600 template-category pages and about 204K visits. QuillBot has about 130 tool pages and about 464K visits. NutriScan grew from about 100 to 4K pages and about 182K visits. Ahrefs: pages win when each pulls **distinct data or a working tool** into a template. Mueller is quoted calling programmatic SEO "a fancy banner for spam". Ahrefs' advice: test about 10 rows first, then review after 3 months. | OBSERVED (Ahrefs traffic estimates) | https://ahrefs.com/blog/programmatic-seo (updated 2026-09-02) |
| Wise has about 14.9K currency-pair pages and about 4.67M visits per Ahrefs. Each page carries a live rate, a chart and a converter. Zapier has about 800K app-directory pages, and long-tail combinations get no traffic. | OBSERVED **[snippet]** (an older Ahrefs version; not on the current page) | https://ahrefs.com/blog/programmatic-seo |
| Ahrefs (Jun 2026 data): 82.2% of top-3 results are under 50% AI-written, and 5.3% are 100% AI. Indexation falls from 49.3% (low AI) to 40.4% (very high AI). Low and moderate AI pages get **2-3x the impressions** of high-AI pages. That is a correlation, not a penalty. | OBSERVED | https://ahrefs.com/blog/google-doesnt-punish-ai-content/ (2026-07-27) |
| Ahrefs 2025: across 600K URLs, 86.5% of top-20 pages contain some AI text. The correlation between AI share and rank is 0.011. | OBSERVED **[snippet]** | https://www.ahrefs.com/blog/ai-generated-content-does-not-hurt-your-google-rankings |

Note that the safe cases scale **pages that carry data or tools**, and their counts run in the hundreds to low thousands, built on brands that already had demand. None of them is "1,000 blog posts from a keyword list".

### 2.8 Publishing cadence and indexing on a new domain

| Claim | Label | Source (date) |
|---|---|---|
| "Content is generally not considered spam just from the way that you publish it". Bulk release is fine if quality is high. | VERIFIED (Mueller) | https://www.seroundtable.com/google-publishing-content-in-bulk-spam-37077.html (2024-03-19) |
| On a new site with 644 URLs: "it can take time for the systems to understand the unique value of it all ... (quality over quantity)". | VERIFIED (Mueller) | https://www.seroundtable.com/google-new-sites-time-value-42489.html (2026-11-10) |
| "Discovered - currently not indexed" has two causes: server capacity, and overall site quality. "Significant portions" of low quality can drag the whole site. Judging a new site can take months. | VERIFIED (Mueller, via SEJ) | https://www.searchenginejournal.com/fixing-discovered-currently-not-indexed/491432/ (2023-07-11) |
| Crawl demand depends on "site size, update frequency, page quality, and relevance". Duplicates and soft 404s waste crawling. The guide targets sites with 1M+ pages, or many URLs stuck in "Discovered - currently not indexed". | VERIFIED | https://developers.google.com/search/docs/crawling-indexing/large-site-managing-crawl-budget |
| In a 16M-page vendor dataset, 61.9% of pages were not indexed, 93.2% of indexed pages were indexed within 6 months, and 21.3% were later deindexed. The sample is biased toward sites with indexing problems. | OBSERVED **[snippet]** | https://indexcheckr.com/resources/google-indexing |
| **No primary source gives a "safe pages per week" number.** Google says cadence itself isn't the signal. The evidence (SE Ranking, Lily Ray) shows that **indexation is a weak quality signal**: pure-AI pages got 71% indexed and then fell out of the rankings at about 3 months. Watch impression decay by cohort, not just index counts. | HYPOTHESIS (synthesis) | n/a |

### 2.9 "Information gain"

| Claim | Label | Source (date) |
|---|---|---|
| US12013887B2, "Contextual estimation of link information gain" (filed 2018, granted June 2024), scores how much new information a document adds beyond what *this user* has already seen. Its context is mainly automated assistants and chatbots. Roger Montti says it is "not about ranking pages in the organic search results" and not about being longer or more comprehensive. | OBSERVED (patent analysis) | https://www.searchenginejournal.com/googles-information-gain-patent-for-ranking-web-pages/524464/ (updated 2026-11-30) |
| Deployment is unconfirmed by Google. The idea is consistent with Google's own guidance ("original information", "non-commodity", "Don't just recycle"). | Documented intent: VERIFIED. Patent-in-production: HYPOTHESIS. | see 2.2 and 2.3 |

---

## 3. Assessment of the 1,000-2,000 post plan, with quality gates and staged cadence

### 3.1 Risk assessment against the policies (HYPOTHESIS, grounded in sections 2.1-2.8)

- **Highest risk:** a keyword-list calendar of "best X", "X vs Y", "X alternatives", "what is X" and "X for [persona/city/language]". Each of these is one of the 8 failing templates (Lily Ray, May 2026). Many near-duplicate intents trigger doorway and scaled-content patterns. Google's AI-optimisation guide explicitly bans variation pages built to manipulate generative AI responses.
- **The new domain has no trust buffer.** In the SE Ranking test, new domains with unedited AI content got a brief window and then near-zero visibility. Established domains did fine with edited AI-assisted posts.
- **Site-wide contagion.** Mueller says low-quality portions affect the whole site. The GSQI cases show spam updates hitting whole domains. Penalties also flow into AIO, AI Mode and ChatGPT citations (NationalToday).
- **Weak upside from volume.** Page count correlates at 0.17 with AIO brand visibility, against 0.664 for mentions. Brands own about 2% of what LLMs cite. Fan-out means coverage of *angles* matters, but that argues for depth per topic, not 2,000 URLs.
- **AI is acceptable if** each page passes the Google self-assessment questions, with a human fact-check and visible authorship.

### 3.2 Quality gates (every page, before publish)

Each gate is a HYPOTHESIS, operationalising the VERIFIED Google text cited next to it.

1. **Distinct intent.** No other page on the site answers the same query family, checked against a cannibalisation and overlap test. This answers the doorway and variation-page wording.
2. **Information gain line.** One sentence in the brief: "what this page has that the top 5 results don't". It must name a first-hand test, a proprietary data point, a screenshot or walkthrough from our product, a measured benchmark, or a named expert's view. No line means no page. This answers "original information ... substantial value compared to other pages".
3. **Logo-swap test.** If a competitor's logo could replace ours without anything becoming false, rewrite the page (Haynes, November 2026).
4. **Human fact-check and edit.** A named reviewer checks every claim, statistic and link, including the title, meta, alt text and schema. This follows "manually factcheck and review all AI-generated content".
5. **Real byline.** A real person with an author page linked through `author.url`. No invented personas or AI headshots. Add an AI-use disclosure where readers would expect one. This follows Who/How/Why and the article structured-data guidance.
6. **Answer first.** The core answer sits in the first 150-200 words. Use statistics and quotes only where they are real and sourced. No word-count targets.
7. **No self-ranking listicles** unless the page has a disclosed method, first-hand testing and third-party evidence, per the reviews guidance.
8. **Date honesty.** Change `dateModified` only on substantive edits, and keep a changelog line on the page.

### 3.3 Staged cadence with go/no-go thresholds

All thresholds are HYPOTHESIS. No source publishes safe numbers. These are derived from the observed timing above: peaks at 3-6 months, decay around 3 months in the SE Ranking test, and recovery taking 3-6+ months. Measure each cohort separately in Search Console using a sitemap per cohort.

| Stage | Weeks | New pages (cumulative) | What | Go to next stage only if... |
|---|---|---|---|---|
| 0 | 0-8 | 20-30 (30) | Flagship pieces: original data or benchmark, product-led tutorials, docs, 2-3 opinionated deep dives | At day 28, 80% or more indexed. At day 56, 70% or more of indexed pages have at least 1 impression/week. No manual action. Server healthy. |
| 1 | 8-16 | +70 (100) | Expand the topic clusters that earned impressions in stage 0 | Cohort 1 at 75% or more indexed by day 28. "Crawled/Discovered - currently not indexed" under 20% of submitted. Stage-0 impressions still at or above 70% of their 8-week peak. |
| 2 | 16-28 | +200 (300) | Only clusters with proven demand. Pilot 10 programmatic rows *if* each row has unique data | Stage 0-1 cohorts survive one core or spam update with sitewide impressions at or above 70% of the pre-update level. Median position improving. Clicks per indexed page not falling. |
| 3 | 28-52 | +300 to +700 (600-1,000) | Scale the formats that pass. Programmatic only where the row-level data is unique | Same gates, plus no cohort shows "Mt. AI" decay (more than 30% drop from peak within 3 months). At least 10% of pages each earn clicks every month. |
| 4 | 52+ | beyond 1,000 | Only if the intent inventory supports it | Same gates, plus pages with 0 impressions after 120 days are improved, merged or noindexed before new pages ship (prune first). |

**Stop rules:**
- Any manual action.
- A sitewide impression drop of more than 30% in or after an update.
- Under 50% of a new cohort indexed at day 28.
- A sustained rise in "Crawled - currently not indexed". This means Google crawled the page and chose not to index it, so treat it as a quality verdict.

When a stop rule fires, freeze publishing, then improve or prune.

**AI-visibility gate (OBSERVED method, HYPOTHESIS thresholds).** Track a fixed set of 50-100 prompts across 3+ engines, with 5+ runs and paraphrases per prompt. Report share-of-answers, not position (SparkToro). Expect it to move with off-site mentions more than with page count.

---

## 4. Human factors

| Claim | Label | Source (date) |
|---|---|---|
| Bylines and author pages are for readers. Google doesn't check credentials or bylines for ranking (Sullivan, Jan 2024), and Mueller says the author is not a direct ranking factor. | VERIFIED **[snippet]** (via SEJ/SER) | https://www.searchenginejournal.com/google-author-bylines-not-a-ranking-factor/505218/ |
| Google *does* ask for accurate bylines linking to the author's background. Deceptive authorship (fake profiles, AI headshots) is "a sign of low quality". | VERIFIED | creating-helpful-content (section 2.3) |
| Article markup: `author.url` should be "A link to a web page that uniquely identifies the author" (or use `sameAs`). List each author separately. Use `datePublished` and `dateModified` in ISO 8601 with a timezone. | VERIFIED | https://developers.google.com/search/docs/appearance/structured-data/article |
| Label visible dates "Publish" or "Last updated", keep them consistent with the markup, and use no future dates. | VERIFIED | https://developers.google.com/search/docs/appearance/publication-dates |
| **Fake freshness:** Google lists "changing the date of pages to make them seem fresh when the content has not substantially changed" as a warning sign, and says adding or removing content to seem fresh "won't help". | VERIFIED | creating-helpful-content |
| LLM citations skew toward recently *updated* pages (75% updated within a year), so real maintenance pays. Sites hit in January 2026 used "artificial refreshing". The practical line: update substantively, then change the date. | OBSERVED | Seer 2026-07-24; Lily Ray 2026-02-03 |
| Reviews guidance: "Provide evidence such as visuals, audio, or other links of your own experience". "Share quantitative measurements". Ranked lists must have "enough useful content ... to stand on their own". Explain why a pick is "best" with first-hand evidence. | VERIFIED | https://developers.google.com/search/docs/specialty/ecommerce/write-high-quality-reviews |
| E-E-A-T is not itself a ranking factor. Trust matters most. | VERIFIED | creating-helpful-content |
| About, editorial policy and AI-use pages: I found no test showing a direct ranking effect. They support the "Who/How" questions and the raters' trust judgements. | HYPOTHESIS | n/a |
| First-hand experience distinguished the November 2026 winners (real practitioners, tools). | OBSERVED (qualitative) | SEJ, 2026-12-09 |

---

## 5. Content formats: one table each

In these tables, "SEO" means classic Google organic and "AI" means citation or recommendation in AIO, AI Mode, ChatGPT and Perplexity. Ratings are my synthesis (HYPOTHESIS) of the evidence named in each row.

### 5.1 Comprehensive guides
| | |
|---|---|
| SEO | Medium-high, if non-commodity. Generic guides lost in the November 2026 core update, and "what is" and how-to impressions are eroding to AIOs (Clearscope). |
| AI | High: guides and blogs are 50% of cited pages (Seer 2026), educational pages 19.4% of ChatGPT top pages (Ahrefs), articles 45.5% of informational-query citations (Wix). |
| Intent | Informational, top of funnel. |
| Depth | Deep, but answer first. Cover the fan-out sub-questions on one page. |
| Evidence | OBSERVED (Seer, Ahrefs, Wix). |
| Effort | High. |
| Anti-slop | It must contain something AI can't regenerate: our data, screenshots and failure cases. Run the logo-swap test. |

### 5.2 Tutorials and how-tos (product-led)
| | |
|---|---|
| SEO | Medium. Steps get pulled into AIOs, but long-tail "how do I X in tool Y" queries hold up. |
| AI | Medium: how-to is 6.2% of citations (Wix). Strong for branded prompts about our own product (HYPOTHESIS). |
| Intent | Task completion, mid to bottom of funnel. |
| Depth | Exact steps, real screenshots, edge cases. |
| Evidence | OBSERVED (Wix), HYPOTHESIS for branded prompts. |
| Effort | Medium. |
| Anti-slop | Every step must be reproduced by a human on the live product, with the date tested stated. |

### 5.3 Comparison (A vs B)
| | |
|---|---|
| SEO | Medium for real head-to-heads. High risk when generated "at scale" (the #1 failing template). |
| AI | Low as a page type: 2.2% of citations (Wix). But comparison threads are the #2 type of cited Reddit post (Semrush), and comparison and review pages are 20% of Seer's cited set. |
| Intent | Commercial investigation. |
| Depth | Hands-on, with a stated method and the cases where the competitor wins. |
| Evidence | OBSERVED (conflicting by dataset). |
| Effort | Medium-high. |
| Anti-slop | Only for pairs real users ask about (check sales calls and Reddit). Include where we lose. Never template the whole competitor list. |

### 5.4 Alternatives pages ("X alternatives")
| | |
|---|---|
| SEO | Low to medium, and risky at scale (a failing template). |
| AI | Very low: 0.29% of citations (Wix). |
| Intent | Switching, bottom of funnel. |
| Depth | Honest, with migration help. |
| Evidence | OBSERVED. |
| Effort | Medium. |
| Anti-slop | At most a handful, for the 2-3 incumbents users actually leave. Add a real migration or import guide instead of a list. |

### 5.5 Best-X roundups and listicles
| | |
|---|---|
| SEO | Third-party roundups do fine. **Self-promotional ones on a new domain are high risk** (January 2026 demotions; Google statement 2026-04). |
| AI | Highest-cited type overall (21.9%; 40.9% of commercial queries), but mostly third-party (80.9% in professional services). Self-promoters get cited but not recommended 69% of the time. ChatGPT listicle citations fell 30% from December 2025 to January 2026. |
| Intent | Commercial. |
| Depth | 10-20 options, a disclosed method, external validation (Seer's growing-listicle traits). |
| Evidence | OBSERVED. VERIFIED for the reviews guidance. |
| Effort | High, if done with testing. |
| Anti-slop | Better to **get listed in others' roundups** (digital PR) than to rank ourselves #1. If we publish one, don't rank ourselves first without published test data. |

### 5.6 Original research and benchmarks
| | |
|---|---|
| SEO | Medium for direct traffic. High for links and mentions, which feed both channels. |
| AI | High where the data is the canonical source. GEO shows statistics and quotes raise use once retrieved. But SEL reports most original data never gets cited: 75 of 90 primary-research citations clustered in one topic [snippet, https://searchengineland.com/why-most-original-data-never-gets-cited-481676]. |
| Intent | Informational, journalist and analyst. |
| Depth | A reproducible method, with open data (CSV or GitHub). |
| Evidence | OBSERVED (GEO paper, Ahrefs mentions 0.664). Vendor claims on link uplift are [snippet]. |
| Effort | High. |
| Anti-slop | One strong dataset a quarter beats 100 posts. Publish the method and the raw data. Pitch it. Refresh it yearly with an honest changelog. |

### 5.7 Case studies (customer or own)
| | |
|---|---|
| SEO | Low search volume. Conversion value is high. |
| AI | Low to medium. No citation data found (HYPOTHESIS). |
| Intent | Proof, bottom of funnel. |
| Depth | Real numbers, named people (with consent). |
| Evidence | VERIFIED for the first-hand evidence guidance. Citation data: HYPOTHESIS. |
| Effort | Medium. |
| Anti-slop | No composite or fictional customers. Fabricated case studies breach the "deceptive" guidance and trust. |

### 5.8 FAQ and troubleshooting
| | |
|---|---|
| SEO | Medium for real error messages and edge cases. "FAQ farms" are a failing template. |
| AI | Medium: Q&A is the dominant cited Reddit format, and answers in the first sentence get extracted (CXL [snippet]). |
| Intent | Support, retention. |
| Depth | One issue per entry, exact error text, a verified fix. |
| Evidence | OBSERVED. |
| Effort | Low to medium. |
| Anti-slop | Source questions from real support tickets and community threads, not keyword tools. Group them on a few pages rather than 1 URL per question. |

### 5.9 Opinionated deep dives and essays
| | |
|---|---|
| SEO | Low to medium for direct search. Can earn links. |
| AI | Medium: LinkedIn posts from credible authors are heavily cited [snippet]. Distinct viewpoints pass the information-gain bar (HYPOTHESIS). |
| Intent | Thought leadership. |
| Depth | Argued, signed, with the evidence behind it. |
| Evidence | HYPOTHESIS, plus OBSERVED [snippet]. |
| Effort | Medium. |
| Anti-slop | It must take a position a competitor would disagree with. Signed by a real person, cross-posted natively (LinkedIn, newsletter). |

### 5.10 Docs and knowledge base
| | |
|---|---|
| SEO | Medium for branded and long-tail feature queries. |
| AI | High for prompts about our own product. Assistants need a first-party source of truth (HYPOTHESIS; dev-tool vendor data [snippet]). |
| Intent | Navigational, support. |
| Depth | Complete, accurate, versioned. |
| Evidence | HYPOTHESIS. |
| Effort | Medium, ongoing. |
| Anti-slop | Generate from the product's real behaviour. Date each page when its feature changes, not on a schedule. |

### 5.11 Glossary and definition pages
| | |
|---|---|
| SEO | **Low for a new domain.** "What is X" glossary pages are a failing template, and "what is" impressions are moving into AIOs (Clearscope). |
| AI | Low: definitions go to Wikipedia, which is 29.7% of ChatGPT's top pages. |
| Intent | Informational. |
| Depth | Shallow by nature. |
| Evidence | OBSERVED. |
| Effort | Low, which is why it gets mass-produced. |
| Anti-slop | Skip it, or fold definitions into the guides. Only define terms we coined or define uniquely. |

### 5.12 Programmatic pages
| | |
|---|---|
| SEO | High **only with unique per-row data or a tool** (Wise, Canva, Notion, QuillBot). Near-identical rows: a spam-update target (GSQI, August 2026). |
| AI | Medium for data pages. Low for templated text. |
| Intent | Long-tail transactional or utility. |
| Depth | The data *is* the page. |
| Evidence | OBSERVED (Ahrefs, GSQI). |
| Effort | High engineering, low per page. |
| Anti-slop | Each page needs at least one fact or function that exists nowhere else. Pilot about 10 rows, review at 3 months, prune losers. |

### 5.13 Free tools and calculators
| | |
|---|---|
| SEO | Medium-high. Pages with prominent tools gained in the November 2026 core update (Haynes, qualitative). |
| AI | Low to medium. AIs describe tools but can't run them, so the value is in links and mentions (HYPOTHESIS). |
| Intent | Utility, with repeat use. |
| Depth | Functional, plus a short explainer. |
| Evidence | OBSERVED (weak). I found no rigorous link-magnet study. |
| Effort | Medium-high. |
| Anti-slop | It has to work better than a ChatGPT prompt. Otherwise the AI answer replaces it. |

---

## 6. Distribution beyond the blog

| Channel | Claim | Label | Source |
|---|---|---|---|
| Earned mentions and digital PR | The strongest correlate of AIO brand visibility (0.664). AI engines are biased toward earned media. Recommended brands have more mentions and referring domains. | OBSERVED | Ahrefs 2025-05-26; arXiv 2509.08919; Lily Ray 2026-06-17 |
| | Google: seeking inauthentic mentions "isn't as helpful as it might seem". Spam policy now covers manipulating generative AI responses. | VERIFIED | SEJ 2026-05-15; spam policies |
| Reddit and forums | Reddit is a top-3 cited domain on every engine. Low-upvote Q&A and comparison threads get cited for years. Reddit's share nearly tripled as listicles declined. | OBSERVED | Semrush 2025-11-10; Seer 2026-02-25 |
| | Astroturfing risks community bans and now falls within Google's "manipulate generative AI responses" scope. Participate openly as the company. | HYPOTHESIS, plus the VERIFIED policy text | n/a |
| YouTube | The most-cited domain in AIOs per Ahrefs Brand Radar, up 34% in 6 months. 18.2% of non-ranking AIO citations are YouTube. Relevant for a product about saving videos. | OBSERVED | Ahrefs 2026-03-02 |
| LinkedIn | #2 cited domain in Semrush's 2026 sample. Original posts by active, credible authors. | OBSERVED [snippet] | Semrush (snippet) |
| Wikipedia | ChatGPT's top source in 2025 data. Its share rose as listicles fell. A new product can't buy its way in: notability rules apply (HYPOTHESIS). | OBSERVED | Ahrefs 2025-10-28; Seer 2026-02-25 |
| GitHub, HN, Stack Overflow, dev.to | Vendor claims put GitHub and Stack Overflow in the top 10 cited domains for developer queries. There is no rigorous study. An open-source repo and dataset are plausible discovery and mention generators for a technical audience. | HYPOTHESIS / [snippet] | https://maxaeo.ai/blog/github-stackoverflow-ai-citations/ [snippet] |

---

## 7. Challenged popular claims

| Claim | Verdict | Evidence |
|---|---|---|
| "AI content is penalised" | **False as stated.** | Google: "Appropriate use of AI ... is not against our guidelines". Ahrefs: 0.011 rank correlation (2025), and 5.3% of top-3 results are 100% AI (2026). |
| "AI content is fine" | **False as a strategy.** | High-AI pages get 2-3x fewer impressions and lower indexation (Ahrefs 2026). 54% of AI-platform sites lost 30% or more from peak (Ray 2026). SE Ranking's new-domain AI pages collapsed at about 3 months. The QRG rates low-effort AI as Lowest. |
| "Volume wins / topical authority via 1,000 posts" | **Unsupported.** | Page count correlates at 0.17. Mueller: "quality over quantity". The scaled-content policy exists for exactly this. |
| "Add statistics everywhere" | **Narrowly true, broadly overstated.** | See section 1.4. Use real, sourced numbers that do work in the argument. Fake precision hurts trust and fails fact-checks. |
| "Write for LLMs, chunk, add llms.txt" | **Not needed for Google.** | Google's AI-optimisation guide, VERIFIED. |
| "Update the date to look fresh" | **Harmful.** | Google warning sign; seen among the January 2026 losers. Real updates do correlate with LLM citation (Seer). |
| "Rank #1 to be cited" | **Weakening.** | 38% of AIO citations come from the top 10 (2026). Fan-out rewards breadth of angles. |
| "E-E-A-T, author boxes and schema are ranking factors" | **Indirect at most.** | Google says E-E-A-T and bylines are not direct factors. They serve trust and raters. Deceptive ones hurt. |

---

## 8. Gaps and caveats

- **I could not read the QRG PDF directly** (over 10 MB). The QRG wording comes from verbatim press quotes.
- I could not open Search Engine Land (403) or Axios. The Graphite figures (about 14% of Google-ranking articles and 18% of chatbot-cited articles are AI-written) are **[snippet]** only.
- Nearly all citation studies come from vendors (Ahrefs, Semrush, Seer, Peec/Wix) and are correlational. Their samples, engines and months differ, so their shares are not comparable with each other.
- No source gives a safe publishing rate. The cadence in section 3.3 is my HYPOTHESIS.
- The December 2026 core update was pre-announced but had not been confirmed as started at the time of writing. Re-check https://status.search.google.com/summary before launch.
