# Track A: how search and AI answer engines discover, index, retrieve, rank and cite

Research date: 2026-12-14. Every URL below was fetched on 2026-12-14 unless it is marked **(SR)**, which means I saw it only in search-result summaries and did not open the page. Treat SR claims as weaker.

**Labels.** VERIFIED: the engine's own docs say it. OBSERVED: a credible independent test, log study or case study. HYPOTHESIS: a reasonable inference from evidence. SPECULATION: plausible, with no evidence. "No date" means the page shows no publication or update date.

**Main finding.** The engines run on at least six different retrieval stacks: Google's index, Bing's index, OpenAI's own index plus scraped Google, Perplexity's own index, Brave's index plus at least two other providers for Claude, and smaller own indexes elsewhere. One "AI SEO" checklist cannot cover them all. What they share is ordinary crawlability and indexability. Who gets cited is decided per engine.

---

## 1. Google Search: AI Overviews (AIO), AI Mode and Discover

**Discovery and crawl**
- Googlebot discovers pages through links and sitemaps. A recrawl can be requested in the URL Inspection tool, which has a quota. "Crawling can take anywhere from a few days to a few weeks", and a request does not guarantee inclusion. VERIFIED. https://developers.google.com/search/docs/crawling-indexing/ask-google-to-recrawl (no date)
- Google does not take part in IndexNow. The live partner file lists bing, yandex, seznam, naver, yep, internetarchive and amazonbot. VERIFIED. https://www.indexnow.org/searchengines.json (live file)

**Retrieval and source selection**
- AIO and AI Mode use retrieval-augmented generation that is "rooted in our core Search ranking and quality systems". They may issue concurrent related queries ("query fan-out"). Google says it is spam (scaled content abuse) to create separate pages for each fan-out variant. VERIFIED. https://developers.google.com/search/docs/appearance/ai-features (no date)
- For AIO, Google first checks that the top-ranked results are relevant and passes snippets from them to the model. The model may then fan out with related searches, writes the response, and cites the pages that support it. Links are shown as inline icons, source cards and carousels, with a stated aim of "a diverse set of helpful sources". Responses are checked against web results, data feeds and the Knowledge Graph. AI responses are withheld for some YMYL or breaking-news queries that lack consensus. VERIFIED. https://developers.google.com/search/docs/fundamentals/gen-ai-attribution-factuality (no date; covered by seroundtable.com on 2026-11-24)
- **Eligibility:** the page must be indexed and eligible to show a snippet, and the site must be "included in Search generative AI features" in Search Console. Google says no llms.txt, special schema, chunking, AI rewrites or "inauthentic brand mentions" are needed. VERIFIED. ai-features page above.
- Google never discloses the fan-out queries. VERIFIED by absence in the docs, and OBSERVED by Ahrefs: https://ahrefs.com/blog/ai-overview-citations-top-10/ (updated 2026-03-02)
- Ahrefs reports that AIO has run on Gemini 3 since January 2026. OBSERVED, secondary. Same Ahrefs page.

**Controls (important, changed in 2026)**
- A Search Console "Search generative AI" setting, set per property, removes a site from AIO, AI Mode and Discover's generative features without removing it from Search. It takes effect in 1–2 days and does not affect training. VERIFIED through secondary coverage of Google's "Control what you share" page (updated 2026-10-21): https://ppc.land/google-lists-7-ways-to-keep-content-out-of-search-ai-opt-out-included/ (2026-10-21). A global rollout date of 2026-08-31 appears only in snippets (SR): https://www.relevantaudience.com/geo/google-ai-overviews-link-selection-generative-ai-controls/
- `nosnippet` and `data-nosnippet` also keep content out of AIO and AI Mode inputs. VERIFIED (Google documentation change of March 2025, via the same ppc.land piece).
- Google-Extended governs training and "grounding … in those Google products, aside from Search and other Search services". It "doesn't impact a site's inclusion in Google Search". Blocking it therefore does **not** remove a site from AIO or AI Mode. VERIFIED. https://developers.google.com/crawling/docs/google-extended (no date)
- Google plans to support a shared training-preference token, `user-agent: __usage_ai-training`, in early 2027. VERIFIED. https://developers.google.com/search/docs/crawling-indexing/google-common-crawlers (no date)

**Reporting**
- Search Console has a Generative AI performance report covering AIO and AI Mode traffic, plus Insights with query groups and impression share. Social profiles (YouTube, Instagram, TikTok, X) can be added as "platform properties". VERIFIED. ai-features page.

**Independent evidence**
- Only 37.1% of AIO-cited URLs rank in the organic top 10 for the same query; 36.7% rank outside the top 100 (863K SERPs, about 4M URLs). The July 2025 figure was 76%, but parsing changed in between, so the two numbers are not like-for-like. YouTube makes up 5.6% of all AIO citations and 18.2% of cited URLs that rank outside the top 100. OBSERVED. https://ahrefs.com/blog/ai-overview-citations-top-10/ (2026-03-02). Ahrefs' explanation, that citations come from fan-out SERPs, is a HYPOTHESIS.
- AI Mode versus the organic top 10: 14% exact-URL overlap and 21.9% domain overlap. AI Mode versus AIO: 10.7% URL overlap. Three runs of the same keyword on the same day shared only 9.2% of URLs. OBSERVED. https://seranking.com/blog/ai-mode-research/ (2025-08-29; **older than 12 months**)
- AI Mode picked up 36% of 81 new pages on day 1 and peaked at 59% around day 6–7. It then fell to 26% by day 30, which suggests citations decay. These pages sat on a high-authority domain (Authority Score 84). OBSERVED. https://www.semrush.com/blog/how-fast-do-ai-search-platforms-cite-new-content/ (2025-12-10)

**Limits and undocumented behaviour:** how fan-out queries are generated, how passages are chosen, and how much weight freshness carries are all undocumented. The volatility above means a single check proves nothing.

---

## 2. Gemini app and Gemini API grounding

- **Gemini API:** the model decides whether a search would help, writes one or more queries and runs them. Responses carry `url_citation` spans, with `webSearchQueries` in `groundingMetadata`. A Search Suggestions HTML snippet must be rendered under the Terms of Service. Gemini 3 and newer bill per search query: 5,000 free per month, then $14 per 1,000. VERIFIED. https://aistudio.google.com/docs/google-search (no date; API revision 2026-05-20)
- **Gemini app:** it grounds on Google Search. Its "double-check" feature uses Search to find similar or contradicting content, and Google says a green-highlight link is "not necessarily what the Gemini app used". VERIFIED (SR). https://support.google.com/gemini/answer/14143489
- Gemini app grounding is controlled by **Google-Extended**, not by the Search Console AI setting. VERIFIED (grounding is "aside from Search", per the Google-Extended page). **Consequence:** blocking Google-Extended can remove a site from Gemini-app grounding while it stays in AIO and AI Mode. This is a HYPOTHESIS that cheap test 6 below can check.
- Ahrefs' 2025 data put Gemini's citation overlap with the Google and Bing top 10 at about 8%, among the lowest of the assistants it tested. OBSERVED. https://ahrefs.com/blog/ai-search-overlap/ (2025-08-11; **old**)
- Peec's top Gemini sources (US, March 2026): Reddit, YouTube, Wikipedia, Medium, PCMag/Forbes. OBSERVED, vendor data. https://docs.peec.ai/research/most-cited-domains-by-engine (March 2026)

---

## 3. Bing, Microsoft Copilot, Copilot Search, Bing Webmaster Tools (BWT), IndexNow

- **Copilot grounding is Bing.** Copilot parses the prompt and writes a short generated query, different from the prompt, then sends it to "the Bing search service". The results are used to compose the answer. Copilot Chat shows the exact web queries in its citations. VERIFIED. https://learn.microsoft.com/en-us/microsoft-365/copilot/manage-public-web-access (updated 2026-11-19)
- The consumer Copilot "Search" mode (since November 2025) shows more prominent citations. VERIFIED (SR). https://www.microsoft.com/en-us/microsoft-copilot/blog/2025/11/07/bringing-the-best-of-ai-search-to-copilot/
- **BWT AI Performance report** (public preview since 2026-02-10) covers "Microsoft Copilot, AI-generated summaries in Bing, and select partner integrations". It reports total citations, average cited pages, page-level citations and **grounding queries**, which are a sample of the phrases the AI used to retrieve content. It has **no click data**. Bing's advice: headings, tables and FAQs, evidence, freshness, consistent entities, **IndexNow**, and Bing Places for local businesses. VERIFIED. https://blogs.bing.com/webmaster/February-2026/Introducing-AI-Performance-in-Bing-Webmaster-Tools-Public-Preview (2026-02-10)
- The June 2026 update added Intents, Topics, **Citation Share** (your share of citations for a grounding query, with competitors hidden) and Compare. Bing lists "freshness signals" among the drivers of citations. VERIFIED. https://blogs.bing.com/search/June-2026/New-AI-Visibility-Insights-in-Bing-Webmaster-Tools-Intents-Topics-Citation-Share-Compare (2026-06-16)
- Some secondary write-ups say "partner integrations" include ChatGPT. **Not documented.** Search coverage says the report does not include ChatGPT (SR). HYPOTHESIS at best.
- **IndexNow** pushes URLs to bing, yandex, seznam, naver, yep, internetarchive and amazonbot, and participants share submissions with each other. Google, OpenAI, Perplexity, Anthropic and Brave are not in the list. VERIFIED. https://www.indexnow.org/searchengines.json
- The public Bing Web Search API was retired on 2025-08-11 and replaced by "Grounding with Bing Search" for Azure AI Agents, which does not expose raw results. VERIFIED (SR). https://learn.microsoft.com/en-us/lifecycle/announcements/bing-search-api-retirement. **Consequence:** third parties that relied on the old Bing API had to move to other providers. This weakens every claim that "X uses Bing" made before 2025-08.
- Copilot had the highest top-10 overlap with Bing in Ahrefs' 2025 test, as you would expect. OBSERVED. Ahrefs, 2025-08-11 (**old**).

---

## 4. ChatGPT search (OpenAI)

**Crawlers (VERIFIED, https://developers.openai.com/api/docs/bots, no date)**
- **OAI-SearchBot** surfaces sites in ChatGPT search. Opted-out sites "will not be shown in ChatGPT search answers" but may still appear as navigational links. Changes take about 24 hours. IPs: openai.com/searchbot.json.
- **GPTBot** crawls for training and is independent of search. If both bots are allowed, OpenAI may reuse one crawl for both.
- **ChatGPT-User** makes user-initiated fetches; "robots.txt rules may not apply", and it does not control search inclusion.
- **OAI-AdsBot** checks the landing pages of ads.

**Retrieval: what OpenAI says**
- ChatGPT search "rewrites your query into one or more targeted queries" and sends them to search providers. It "sometimes partners with other search providers" and links to the Microsoft and Shopify privacy statements. "ChatGPT ranks search results using multiple factors"; "placement is not guaranteed". VERIFIED. https://help.openai.com/en/articles/9237897-chatgpt-search ("updated 2 days ago", about 2026-12-12)
- An OpenAI page for HIPAA-eligible accounts says queries are not sent to "third-party search providers (e.g., Bing)", which implies Bing is a provider in other cases. VERIFIED secondhand. https://contento.solutions/academy/does-chatgpt-use-bing (facts as of 2026-10-12)
- OpenAI documents **no** own index by name and no split between providers.

**Retrieval: what independent tests show (this replaces "ChatGPT uses Bing")**
- Between 2026-05-21 and 2026-07-21, ChatGPT's network stream tagged each result with `result_source`. The values were `labrador` (OpenAI's own index), `bright` (a scraped-Google pipeline), `oxylabs` (news) and `serp`. OBSERVED. https://docs.peec.ai/research/chatgpt-own-search-index-labrador (2026-09) and https://think.resoneo.com/chatgpt-retrieval/ (July 2026, updated August 2026)
- Shares by mode in Resoneo's July data (1,249 answers): **free/instant** was about 64% labrador and 35% Google-scraped, while **paid/thinking** was about 75% Google-scraped and 24% labrador. In August, free Think was about 75% labrador. Bing was **never observed** in Resoneo's captures, though another researcher saw it on a Team account. About a third of replayed prompts switched engines. OBSERVED, with commercial-interest caveats. Resoneo, above.
- Labrador handles licensed and unlicensed sites, including small sites, the same way. An earlier "publisher allowlist" claim was retracted on 2026-07-14. The stored snippet is about the first 200 characters, and it contained the H1 on 83.6% of cited pages. OBSERVED. https://www.searchenginejournal.com/chatgpts-search-index-serves-small-sites-too-data-shows/585388/ (2026-08-11)
- Court testimony from ChatGPT's head (2025) said OpenAI started its own index in 2023, had "significant quality issues" with non-Google API partners, and was refused a license by Google. OBSERVED, as reported by Peec above.
- In August 2025, reports said OpenAI used SerpApi to scrape Google results. OBSERVED/SR. https://searchengineland.com/openai-chatgpt-serpapi-google-search-results-461226 (2025-08; **old**)
- After 2026-07-21, OpenAI removed the tag, so attribution now depends on snippet-format fingerprints (HYPOTHESIS-grade).

**Shopping:** product results come from structured merchant feeds (with `is_eligible_search` and similar flags) and Shopify Catalog. Merchants are ranked by "availability, price, quality, and whether they are the maker or primary seller". VERIFIED (SR). https://help.openai.com/en/articles/11128490 and https://learn.chatgpt.com/commerce/specs/file-upload/products

**Independent evidence on citations**
- 2025: only about 8% of ChatGPT citations overlapped the Google or Bing top 10. OBSERVED. Ahrefs, 2025-08-11 (**old**, and from before the Labrador era).
- ChatGPT cites the freshest content of the assistants measured, with cited URLs about 393–458 days newer than organic results. OBSERVED (SR). https://ahrefs.com/blog/do-ai-assistants-prefer-to-cite-fresh-content (date unconfirmed)
- On a high-authority domain, ChatGPT cited 10% of 81 new pages on day 1 and 42% by day 30, and cited pages tended to stay cited. OBSERVED. Semrush, 2025-12-10.
- Top cited domains (Peec, US, March 2026): Wikipedia, Reddit, Forbes, TechRadar, LinkedIn. OBSERVED, vendor data.

**Referral tracking:** ChatGPT appends `utm_source=chatgpt.com`. VERIFIED (SR). OpenAI publishers FAQ, help.openai.com/en/articles/12627856. That URL now redirects to unrelated content, so I could not re-verify it.

---

## 5. Perplexity

- **PerplexityBot** surfaces and links sites in Perplexity search and is "not used to crawl content for AI foundation models". It honours robots.txt. **Perplexity-User** makes user-initiated fetches and "generally ignores robots.txt". IP JSON files are published. VERIFIED. https://docs.perplexity.ai/guides/bots (no date)
- **Own index:** "over 200 billion unique URLs". An ML model decides what to index and when to recrawl, based on predicted importance and update cadence. "Heuristics favor authoritative domains and under-covered topics." Documents are split into self-contained spans that are retrieved and ranked on their own. Ranking runs hybrid lexical plus semantic retrieval, then prefiltering that drops stale content, then lexical and embedding scoring, then cross-encoder reranking. VERIFIED. https://www.perplexity.ai/hub/blog/architecting-and-evaluating-an-ai-first-search-api (2025-09-25; **older than 12 months**)
- A secondary write-up says Perplexity also licenses third-party crawlers. HYPOTHESIS (SR). https://theaiengineer.substack.com/p/how-perplexity-built-their-search
- The Sonar Chat Completions API is now labelled legacy; the Agent API exposes a `web_search` tool with domain and recency filters. VERIFIED (SR). https://docs.perplexity.ai/docs/sonar/filters
- **Robots.txt conflict:** Cloudflare (August 2025) reported undeclared crawling: a generic Chrome user agent, IPs outside Perplexity's published ranges, and sometimes no robots.txt fetch at all. It removed Perplexity's verified-bot status. Perplexity denied this. OBSERVED, disputed. https://blog.cloudflare.com/perplexity-is-using-stealth-undeclared-crawlers-to-evade-website-no-crawl-directives/ (SR; 2025-08, **old**)
- **Independent evidence:** Perplexity had the highest overlap with the Google top 10 (28.6%) of the assistants Ahrefs tested in 2025. OBSERVED (**old**). In a March 2026 fake-brand test, new pages often reached the top spot within 1–3 days of being indexed, but the answers often cited other domains rather than the brand's own site. OBSERVED (SR). https://searchengineland.com/fake-brand-ai-search-experiment-475947 (returned 403 when fetched). Peec's top Perplexity sources: Reddit, YouTube, LinkedIn, Wikipedia, G2. Facebook blocks Perplexity, so it cannot be cited. OBSERVED.

---

## 6. Claude (Anthropic)

**Crawlers (VERIFIED, https://support.claude.com/en/articles/8896518-does-anthropic-crawl-data-from-the-web-and-how-can-site-owners-block-the-crawler, dated 2026-11-04)**
- **ClaudeBot** is for training. **Claude-User** fetches pages when users ask. **Claude-SearchBot** "navigates the web to improve search result quality for users".
- Anthropic says all three honour robots.txt, and it supports `Crawl-delay`. This makes Claude-User stricter than ChatGPT-User or Perplexity-User. IPs are published at claude.com/crawling/bots.json. Anthropic says IP blocking is unreliable as an opt-out. An AI-training preference signal took effect on 2026-10-30.

**Retrieval providers: what is documented**
- Anthropic's subprocessor list names three providers with the purpose "Web Search": **Brave Search** (all products), **TurboPuffer** and **Parallel Web Systems, Inc.** (all products except Claude for Government). VERIFIED. https://trust.anthropic.com/subprocessors (no date). TurboPuffer was reportedly added on 2026-05-06 and Parallel on 2026-10-15 (SR, third-party dates).
- The Claude Help Center says image search is "powered by Bing". It names no text-search provider. VERIFIED. https://support.claude.com/en/articles/10684626-enable-and-use-web-search ("updated over a week ago")
- The API docs for the web search tool name **no provider**. The tool returns `page_age`, encrypted content and citations with up to 150 characters of `cited_text`. Claude decides when to search, and dynamic filtering runs code over the results. VERIFIED. https://platform.claude.com/docs/en/agents-and-tools/tool-use/web-search-tool (no date)

**Retrieval providers: what is observed**
- **"Claude uses Brave" is half true.** Maintouch (2026-10-27 to 2026-11-08) measured URL overlap with Brave's top 20 of 88% for the API, 60% for "thorough" search, and only **37% for default search**. 45% of default results appeared in none of Brave, Google, Exa or Parallel, which suggests a separate index, possibly Anthropic's own (unconfirmed). Default and thorough search shared only 6% of cited pages. 72% of default results never came back through the API, and 32 of 87 major domains were refused through the API, including Reddit and the NYT. OBSERVED, small sample (8 queries plus 50 prompts), vendor author. https://maintouch.com/resources/claude-search-index (2026-11-24)
- **HYPOTHESIS:** TurboPuffer, a vector database, and Claude-SearchBot together point to Anthropic building its own index for default search, with Brave and Parallel as external providers. This is consistent with the subprocessor list and with Maintouch's data, but Anthropic has not documented it.
- Cloudflare data (2025) gave Anthropic by far the highest crawl-to-referral ratio, but Cloudflare notes that native apps often send no Referer header, so the ratio is overstated. OBSERVED (SR; **old**). https://blog.cloudflare.com/ai-search-crawl-refer-ratio-on-radar

**Implication:** to be cited by Claude, a site must allow Claude-SearchBot **and** be indexed by Brave. Brave follows Googlebot's robots.txt rules (section 7).

---

## 7. Brave Search (and the Brave Search API used by AI vendors)

- Brave runs its own crawler, partly fed by opt-in Web Discovery Project data. It "does not advertise a differentiated user agent". If Googlebot cannot crawl a page, Brave will not either. "robots.txt is not used to prevent a page from being indexed"; use `noindex`. Pages can be submitted at search.brave.com/submit-url. VERIFIED. https://search.brave.com/help/brave-search-crawler (no date)
- The API page says "every result comes from Brave's own independent index", with no fallback to Google or Bing, and calls index size "a vanity stat". It shows logos for AWS, Cohere, Mistral, Snowflake, you.com, Firecrawl and Kagi, plus an unnamed "top-3 foundation model" provider. VERIFIED. https://brave.com/search/api (no date)
- Reported index size: about 30–40 billion pages, with about 100 million added or refreshed per day. OBSERVED, conflicting figures (SR).
- Third-party directories describe a "Bravebot" token, which conflicts with Brave's own documentation. Trust Brave. Reports of publisher lawsuits against Brave's index in 2026 were seen only in SR and are unverified.
- Brave's assistant (Leo / AI answers) has no separately documented retrieval path, so I assume it runs on the same index (HYPOTHESIS).

---

## 8. DuckDuckGo, Kagi, You.com

- **DuckDuckGo:** links and images are "largely" sourced from Bing. It also runs its own crawler (DuckDuckBot) and several indexes. VERIFIED. https://duckduckgo.com/duckduckgo-help-pages/results/sources (no date). **DuckAssistBot** crawls "in real-time for our AI-assisted answers", honours robots.txt (changes take about 3 days), and its data is not used for training. Opting out does not affect rankings. VERIFIED. https://duckduckgo.com/duckduckgo-help-pages/results/duckassistbot (no date)
- **Kagi:** has its own web index ("Teclis") and news index ("TinyGem"), plus "anonymized API calls to all major search result providers worldwide" (not named). VERIFIED. https://help.kagi.com/kagi/search-details/search-sources.html (no date). Brave's API page shows Kagi as a customer. OBSERVED.
- **You.com:** YouBot is the crawler behind its search; hostnames follow the pattern `youbot-*.search.you.com`. VERIFIED (SR). https://docs.you.com/youbot. You.com also appears among Brave's API customers. OBSERVED.

---

## 9. Meta AI, Grok, Apple, Amazon, Yandex, Baidu

- **Meta:** "Meta-WebIndexer … navigates the web to improve AI search result quality". Meta-ExternalAgent crawls for training and indexing. Meta-ExternalFetcher makes user-requested fetches and may bypass robots.txt. Robots.txt is cached for up to 24 hours. No third-party search provider is named. VERIFIED. https://developers.facebook.com/docs/sharing/webmasters/web-crawlers (no date). Reported earlier SerpApi use by Meta is SR only.
- **Grok (xAI):** the API offers `web_search` and `x_search` tools, and the Live Search API is deprecated. VERIFIED (SR). https://docs.x.ai/docs/guides/live-search. xAI publishes **no** crawler user agent, IP list or provider; the "xAI-SearchBot" and "GrokBot" entries in third-party directories conflict and are unconfirmed. Treat these as SPECULATION. Peec reports that Grok heavily cites Reddit and X (SR).
- **Apple:** Applebot powers Spotlight, Siri and Safari search, and "may" provide context for AI answers that link to sources. If a site has no Applebot rules, Applebot **follows the Googlebot rules**. It ignores crawl-delay. Applebot-Extended is a usage token for training only and does not affect search. Apple names its ranking factors: user engagement, relevance, links, location and page design. VERIFIED. https://support.apple.com/en-us/119829 (2026-09-04)
- **Amazon:** Amazonbot may train Amazon models. **Amzn-SearchBot** powers "search experiences … such as Alexa" and is not used for training. Amzn-User makes user-triggered fetches (Alexa) and "may not follow all robots.txt directives". Amazon ignores crawl-delay, honours `noarchive` as a do-not-train signal, and caches robots.txt for up to 30 days. Rufus is not mentioned. VERIFIED. https://developer.amazon.com/amazonbot (modified 2026-10-26). Amazonbot is an IndexNow participant (VERIFIED, indexnow.org).
- **Yandex (Search with Alice):** answers are generated "from pages that were indexed by Yandex". A neural network picks the relevant fragments and links the sources, and "well-structured and informative" pages are favoured. Opt out with `YandexAdditional` or `YandexAdditionalBot`; the change applies after a recrawl, which takes 2–14 days. VERIFIED. https://yandex.ru/support/webmaster/en/alice (no date)
- **Baidu:** not researched in depth (no results returned). Probably not relevant unless China is a target market.

---

## 10. Cross-engine studies

**Overlap with the Google and Bing top 10**
- Across ChatGPT, Gemini, Copilot and Perplexity, about 12% of cited URLs ranked in Google's top 10 and about 10% in Bing's top 10. Perplexity had the highest overlap (28.6%) and ChatGPT about 8%. OBSERVED. https://ahrefs.com/blog/ai-search-overlap/ (2025-08-11; **old**; ChatGPT's stack has changed since)
- AIO: 37–38% of citations come from the top 10 (March 2026); AI Mode had 14% URL overlap (August 2025). OBSERVED.
- Claude default search: 21% of results appeared in Google's top 20 (Maintouch, November 2026). OBSERVED, small sample.
- **Takeaway:** ranking in the top 10 helps with AIO and Perplexity, and helps less with ChatGPT and Claude. Fan-out sub-queries, not the head query, decide most citations. HYPOTHESIS supported by Google's documentation of fan-out.

**Most-cited sources**
- Peec (about 30M sources, US, March 2026): Reddit was #1 overall and #1 or #2 on every engine, followed by YouTube, LinkedIn, Wikipedia, Forbes and G2. ChatGPT leans towards Wikipedia and editorial sites; AI Mode and AIO lean towards YouTube and Facebook. OBSERVED, vendor data. https://docs.peec.ai/research/most-cited-domains-by-engine
- YouTube is the most-cited domain in AIO (Ahrefs, March 2026). OBSERVED.
- Evertune (200M prompts) reports that even the top domain rarely exceeds 5% of an engine's citations, so concentration is lower than the headlines suggest. OBSERVED (SR).
- Percentages vary widely between studies (for example, Wikipedia at 7.8% versus 16.3% of ChatGPT citations). Trust the ordering, not the numbers.

**Freshness bias**
- Cited URLs are about 25.7% "fresher" than organic results, but the median cited page is still about 2.9 years old. ChatGPT shows the strongest freshness bias; AIO shows the weakest, sometimes citing pages older than organic results. Perplexity and ChatGPT tend to cite newer pages first. OBSERVED (SR; single vendor; date unconfirmed). https://ahrefs.com/blog/do-ai-assistants-prefer-to-cite-fresh-content
- Perplexity filters stale content before ranking, and Bing names freshness signals among its citation drivers. VERIFIED.

**How new or low-authority sites get cited**
- Branded web mentions correlate with AIO brand visibility at ρ≈0.66, versus 0.22 for backlinks (75K brands). A follow-up found 0.66–0.71 across ChatGPT and AI Mode, with YouTube mentions slightly ahead. Correlation only. OBSERVED (SR). https://ahrefs.com/blog/ai-overview-brand-correlation/ (2025-05-26, follow-up 2025-12-12)
- ChatGPT's own index (Labrador) is not limited to big publishers. OBSERVED (SEJ/Resoneo, 2026-08).
- New brands often get cited through **third-party** pages (Reddit, review sites, YouTube) before their own site is cited (fake-brand test, SR). HYPOTHESIS.
- Google says inauthentic mentions are neither needed nor helpful. VERIFIED.

**Time to index or cite a new domain**
- Google: "a few days to a few weeks". VERIFIED.
- AI Mode on a strong domain: 36% of new pages on day 1, peaking around day 6–7, then decaying. ChatGPT: 10% on day 1, 42% by day 30. OBSERVED (Semrush, 2025-12-10).
- A new domain submitted only through IndexNow: after 10 days Google had 3 pages and Bing 1–2, and ChatGPT showed 3 pages with Google-style meta descriptions. OBSERVED, n=1. https://metehan.ai/blog/what-happens-when-you-launch-a-website-without-google-or-bing-ai-citation-test/ (2025-07-18; **old**)
- Other n=1 tests (SR): Perplexity first (days to 2 weeks), AI Mode at 3–4 weeks, ChatGPT slowest; one test got 0 Claude citations after 24 days, and another site got nothing in a month. Treat these as anecdotes.

**llms.txt**
- 97% of about 38K llms.txt files got **zero** requests in a month (137K domains). SE Ranking (about 300K domains) found no link between having the file and being cited. Google says the file is not needed. OBSERVED and VERIFIED. https://ahrefs.com/blog/llmstxt-study/ (SR)

---

## Comparison table

| Engine | Retrieval stack (documented → observed) | Search crawler, does it obey robots.txt? | Opt out of AI answers without leaving search | Webmaster reporting | Push indexing |
|---|---|---|---|---|---|
| Google AIO / AI Mode | Google index plus fan-out (V) | Googlebot, yes | Search Console "Search generative AI" setting; nosnippet (V) | Search Console Generative AI report (V) | No IndexNow; sitemaps and URL Inspection |
| Gemini app / API | Google Search grounding (V) | Googlebot; Google-Extended token governs grounding (V) | Google-Extended (V) | None | Same as Google |
| Bing / Copilot | Bing index (V) | Bingbot, yes | No AI-only switch documented | BWT AI Performance: citations and grounding queries, no clicks (V) | IndexNow (V) |
| ChatGPT search | "Providers" incl. Microsoft (V) → own "Labrador" index plus scraped Google; Bing rarely seen (O) | OAI-SearchBot, yes; ChatGPT-User may ignore (V) | Block OAI-SearchBot (removes from search) (V) | None; utm_source=chatgpt.com | Not documented |
| Perplexity | Own index, 200B+ URLs (V); possibly licensed crawlers (H) | PerplexityBot, yes; Perplexity-User generally ignores (V); stealth-crawling dispute (O) | Block PerplexityBot | None | Not documented |
| Claude | Brave, TurboPuffer, Parallel listed (V); default search mostly not Brave (O) | Claude-SearchBot and Claude-User, both obey robots.txt + crawl-delay (V) | Block Claude-SearchBot (reliability questioned (O)) | None | Not documented |
| Brave | Own index plus WDP (V) | No distinct user agent; mirrors Googlebot rules; robots.txt ≠ noindex (V) | Use noindex | None | submit-url form |
| DuckDuckGo | Mostly Bing plus DuckDuckBot (V) | DuckAssistBot, yes (V) | Block DuckAssistBot | None | Via Bing (IndexNow) |
| Meta AI | Meta-WebIndexer (V); provider undocumented | Yes, except ExternalFetcher (V) | Block Meta-WebIndexer | None | No |
| Grok | Undocumented (S) | Undocumented | Unknown | None | No |
| Apple (Siri/Spotlight) | Applebot index (V) | Yes; falls back to Googlebot rules (V) | Applebot-Extended controls training only | None | No |
| Amazon (Alexa+) | Amzn-SearchBot (V) | Yes; Amzn-User may not (V) | Block Amzn-SearchBot | None | IndexNow (amazonbot) (V) |
| Yandex Alice | Yandex index (V) | Yes | YandexAdditional(Bot) (V) | Yandex Webmaster | IndexNow (V) |

V = VERIFIED, O = OBSERVED, H = HYPOTHESIS, S = SPECULATION.

---

## What is outdated or exaggerated

1. **"ChatGPT uses Bing."** Outdated. OpenAI names providers generically, and Bing appears only as an example. 2026 stream captures show an OpenAI index plus scraped Google, with Bing rarely or never seen (Resoneo/Peec, mid-2026). Bing may still serve some plans, such as Team. Submitting to Bing alone will not get a site into ChatGPT.
2. **"Claude uses Brave."** Half true. Brave is a listed provider, and the API path matches Brave about 88% of the time. Default claude.ai search matched Brave only about 37% of the time in November 2026, and two other web-search subprocessors are now listed.
3. **"Rank top 10 on Google and you will be in AI Overviews."** Weaker than in 2025: about 38% of AIO citations now come from the top 10, down from 76% (methods differ).
4. **"Block Google-Extended to get out of AI Overviews."** Wrong. It controls training and Gemini-app grounding only. Use the Search Console setting or nosnippet.
5. **"llms.txt, special schema or chunking make AI cite you."** No evidence, and Google explicitly says they are not needed. 97% of llms.txt files are never requested.
6. **"Your robots.txt block keeps you out of all AI answers."** User-triggered agents (ChatGPT-User, Perplexity-User, Meta-ExternalFetcher, Amzn-User) may ignore it, Brave ignores robots.txt for indexing, and Perplexity was accused of stealth crawling. Anthropic is the main exception: it says Claude-User obeys robots.txt.
7. **"IndexNow gets you into AI search."** Only into Bing, Copilot, Yandex, Naver, Seznam, Yep and Amazon. Google, OpenAI, Perplexity, Anthropic and Brave are not participants.
8. **"The ChatGPT index is an allowlist of big publishers."** Retracted on 2026-07-14.
9. **Single-run citation checks.** AI Mode's same-day URL overlap is about 9%, and a third of ChatGPT replays switched engines. Any one-off screenshot is anecdotal.
10. **Most-cited domain percentages.** Studies disagree by 2×. Only the ordering (Reddit, YouTube, Wikipedia, LinkedIn) is robust.
11. **Older-than-12-month sources still widely quoted:** Ahrefs' 2025 overlap study, SE Ranking's 2025 AI Mode study, Perplexity's architecture post (September 2025), Cloudflare's Perplexity report (August 2025) and the SerpApi report (August 2025). All predate major stack changes.

---

## What we can test cheaply

1. **Bot log census (free, 1 day).** Grep the access logs for OAI-SearchBot, ChatGPT-User, PerplexityBot, Perplexity-User, Claude-SearchBot, Claude-User, Meta-WebIndexer, Amzn-SearchBot, DuckAssistBot, Applebot, Bingbot and Googlebot. Verify each against its published IP JSON. This shows which engines have actually discovered the site, and how fast after publishing.
2. **Tagged canary pages.** Publish 3–5 pages, each with a unique nonsense term. Submit through IndexNow, Brave's submit-url form and Google URL Inspection. Each day, ask each engine about the term and record the first citation day per engine. This replicates the Semrush and Metehan designs on our own domain.
3. **BWT AI Performance.** Verify the site and watch citations and grounding queries. It is the only first-party citation data outside Google, and it is free.
4. **Search Console Generative AI report.** It is free. Check that the site is "included" in the Search generative AI setting.
5. **Brave index check.** Search `site:` on search.brave.com. If pages are missing, submit them. This is the cheapest lever for Claude, and for Kagi and You.com through the Brave API.
6. **Google-Extended split test (hypothesis check).** On a throwaway subpath, disallow Google-Extended, then compare Gemini-app citations with AIO and AI Mode citations over two weeks.
7. **Repeat runs.** Run each test prompt at least 3 times per engine, in free and paid or "thinking" modes, and record the citation set each time. Expect high variance.
8. **Third-party seeding.** Post one genuine, useful Reddit, YouTube or review-site item pointing to the site. Then compare how often engines cite the third-party page versus our own page.
9. **Referral tagging.** Segment analytics by `utm_source=chatgpt.com` and by referrers from perplexity.ai, copilot, gemini and claude. Expect undercounting, because native apps drop the Referer header.

---

## Gaps I could not close

- OpenAI's publishers FAQ (article 12627856) now redirects to unrelated content, so I could not re-verify the utm and noindex wording.
- Search Engine Land returned 403, so the Peec most-cited-domains coverage and the fake-brand experiment are SR only.
- I found no official documentation on how the Gemini app chooses sources, on Grok's index or crawler, on Brave Leo, on Amazon Rufus, or on Baidu.
- No 2026 replication of the Ahrefs cross-assistant overlap study exists that I could find.
