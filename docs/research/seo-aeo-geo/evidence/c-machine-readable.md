# Track C: HTML for humans, Markdown for machines?

Research date: 2026-12-14. All sources were fetched on 2026-12-14 unless the row says "search result only" (seen in a search result listing, not opened). Live HTTP probes (curl) were run on 2026-12-14 and are labelled PROBE.

Labels: **VERIFIED** = official docs or a first-party statement from the operator. **OBSERVED** = credible independent test, log study or case study (or a first-party statement relayed by trade press). **PROBE** = my own HTTP check today. **HYPOTHESIS** = reasoned inference with partial evidence. **SPECULATION** = plausible, unsupported.

## 0. Bottom line

1. **No AI search engine documents reading `llms.txt`.** Google says in its docs that Search ignores it. OpenAI, Anthropic and Perplexity publish one for their own developer docs, but none of their crawler pages say their crawlers read it. Log studies covering 137K domains find that 97% of the files get zero requests. Correlation studies covering roughly 300K and 14K domains find no citation lift.
2. **Markdown is real, but only for coding agents.** Claude Code, Cursor and OpenCode send `Accept: text/markdown`, and Anthropic documents this for Claude Code. The consumer fetchers (ChatGPT-User, Claude-User from the Claude app, Perplexity-User) request HTML in independent logs. Markdown saves around 80 to 99% of tokens, so it helps people using coding agents on docs. It does nothing measurable for AI search citation.
3. **Structured data does not raise AI citations when added to pages that are already cited.** Ahrefs ran a matched difference-in-differences test on 1,885 pages: AI Mode and ChatGPT showed no significant change, and AI Overviews fell 4.6%. In a live-fetch test, five assistants ignored facts that existed only in JSON-LD. Google says markup feeds its index and entities, not AI Mode at query time. Bing says schema helps its LLMs. Keep schema for rich results and entity clarity, never as an "AI hack".
4. **Server-rendered HTML is the one change that clearly matters.** GPTBot, ClaudeBot, PerplexityBot, OAI-SearchBot and ChatGPT-User don't run JavaScript in any published measurement. Claude Code's WebFetch doesn't run it either, and it also drops `<script>` blocks, JSON-LD included. Put every fact you care about in visible, static HTML.
5. **Cloaking risk comes from different facts, not a different format.** Google's cloaking policy and its dynamic-rendering doc turn on intent and "similar content". Google serves its own docs as `.md.txt` with `X-Robots-Tag: noindex` and `Link: rel="canonical"` back to the HTML page. That is the safe pattern to copy.

---

## 1. llms.txt and llms-full.txt

### 1.1 Spec and origin

| Claim | Label | Source | Source date |
|---|---|---|---|
| Jeremy Howard proposed `/llms.txt` on 2024-09-03 as "a proposal to standardise" a file that helps agents use a website. The H1 is the only required section. The rest is an optional blockquote summary, detail text, and H2 sections of `[name](url): notes` link lists. | VERIFIED | https://llmstxt.org/ | 2024-09-03 (v2.1 page) |
| The spec also proposes a `.md` version of each page at the same URL with `.md` appended (`index.md` for directory URLs), discoverable through `rel="alternate" type="text/markdown"` as a `<link>` element or an HTTP `Link` header. | VERIFIED | https://llmstxt.org/ | same |
| `llms-full.txt` is **not in the spec**. Mintlify shipped it alongside llms.txt in November 2024. | VERIFIED (absence) / OBSERVED | https://llmstxt.org/ ; https://mintlify.com/blog/simplifying-docs-with-llms-txt | 2024-11-20 |
| Mintlify, GitBook, Yoast, AIOSEO and Wix generate the file automatically. Mintlify caps a generated llms.txt at 100,000 characters and does not cap llms-full.txt. | OBSERVED (vendor docs, via search) | https://llmstxt.org/ ; https://www.mintlify.com/docs/ai/llmstxt.md (search result only) | 2026 |

### 1.2 Who publishes one (probed today)

| Site | /llms.txt | Label |
|---|---|---|
| docs.claude.com / platform.claude.com | 200, ~129 KB | PROBE |
| code.claude.com/docs/llms-full.txt | 200, **11.4 MB** (far beyond any context window; WebFetch reads the first 100,000 characters) | PROBE + VERIFIED (Claude Code docs) |
| docs.stripe.com | 200, `text/markdown`, ~101 KB | PROBE |
| developers.cloudflare.com, vercel.com, developers.openai.com, docs.perplexity.ai, docs.github.com, learn.microsoft.com | 200 | PROBE |
| www.anthropic.com, openai.com, google.com, ai.google.dev, developers.google.com | **404** | PROBE |

The pattern is clear. The AI companies publish llms.txt on their **developer docs** and leave it off their **marketing sites**. That matches Mueller's carve-out for developer docs.

### 1.3 What the engines say

| Claim | Label | Source | Source date |
|---|---|---|---|
| Google's guide says: "You don't need to create new machine readable files, AI text files, markup, or Markdown to appear in Google Search (including its generative AI capabilities), as Google Search itself doesn't use them." It also says creating llms.txt for other services "will neither harm nor help" Search visibility, and that Google may still crawl and index such files like any other file. | VERIFIED | https://developers.google.com/search/docs/fundamentals/ai-optimization-guide (the old `/appearance/ai-features` URL redirects here) | last updated 2026-12-02 |
| Mueller (Bluesky): "FWIW no AI system currently uses llms.txt." | OBSERVED (Google staff, informal) | https://www.seroundtable.com/google-llms-txt-39607.html | 2025-06-17/18 |
| Mueller: adding `noindex` to llms.txt "could make sense", because a linked file "could otherwise become indexed, which would be weird for users." | OBSERVED | https://www.seroundtable.com/google-noindex-llms-txt-39798.html | 2025-07-22 |
| Mueller on Search Off the Record: llms.txt "by design, can't trust what is here as a way of differentiating between different websites." He sees a narrow role once an agent is already on a site, and expects 6 to 12 months or more before agent formats settle. | OBSERVED | https://searchenginejournal.com/googles-mueller-says-llms-txt-cant-help-llms-differentiate-sites/566027/ | 2026-06-15 |
| Mueller on the claim that llms.txt saves crawl load: "it's purely speculative for now." He prefers the WebMCP approach and said the bigger issue is "don't block agents." | OBSERVED | https://searchenginejournal.com/google-says-llms-txt-is-purely-speculative-for-now/577576/ | 2026-06-02 |
| Chrome Lighthouse has an experimental "Agentic Browsing" category with an llms.txt audit. A 404 is marked N/A; only server errors fail it. The docs call llms.txt an "emerging convention". | VERIFIED | https://developer.chrome.com/docs/lighthouse/agentic-browsing/llms-txt | 2026 (Lighthouse 13.3, May 2026, per search results) |
| OpenAI's crawler page lists OAI-SearchBot, OAI-AdsBot, GPTBot and ChatGPT-User. It does **not** say any of them read llms.txt. The only mention is a docs-site banner pointing to OpenAI's own llms.txt. | VERIFIED (absence) | https://developers.openai.com/api/docs/bots | undated, fetched 2026-12-14 |
| Anthropic's crawler article covers ClaudeBot (training), Claude-User (user fetches) and Claude-SearchBot (search index), and how robots.txt applies to each. No llms.txt claim. | VERIFIED (absence; seen via search summary) | https://support.claude.com/en/articles/8896518 (search result only) | 2025–2026 |

### 1.4 Independent measurement

| Claim | Label | Source | Source date |
|---|---|---|---|
| **Ahrefs, 137,210 domains, May 2026:** 28% publish a valid llms.txt, and **97% of those got zero requests**. About 22K requests went to the other 3%: AI bots 19.5% of them, SEO audit tools 21.7%, Lighthouse about 22 requests. GPTBot was the top AI bot at 4.51% of AI requests. Claude-Code requested more than every retrieval bot. **No AI bot requested a missing (404) llms.txt.** Citation effect was not studied. | OBSERVED | https://www.ahrefs.com/blog/llmstxt-study/ | 2026-06-15 |
| **SE Ranking, about 300K domains:** 10.13% adoption, with no rise by traffic tier. Spearman, XGBoost and SHAP all found "no effect of LLMs.txt on how often a domain is cited". Dropping the variable made the model more accurate. | OBSERVED (vendor) | https://seranking.com/blog/llms-txt/ | page dated 2026-10-15 |
| **Search Atlas, 13,911 domains, 6 AI platforms:** presence gap +0.42 visibility points (r ≈ −0.02), and the sign flips in the 90-day cohort. "Premium" files looked better, but the effect disappeared within Domain Rating quartiles. The file "does not independently increase citation visibility". | OBSERVED (vendor, cross-sectional) | https://searchatlas.com/blog/limits-of-llms-txt-for-ai-search-citation-study/ | updated 2026-06-19 |
| **Reboot Online:** two UK sites put four unlinked test pages listed only in llms.txt. After 3 months, **no AI bot had visited the test pages**, while bots kept crawling the rest of both sites. | OBSERVED (small n) | https://www.rebootonline.com/geo/llms-txt-experiment/ | ~2026-07 |
| **GoodBarber, 11 sites, four months:** of 1,321 llms.txt requests, **no AI assistant fetched it on its own**. Crawlers, directories and SEO tools did. Once pages *linked* to llms.txt, OpenAI's crawlers reached it like any other URL. | OBSERVED | https://www.goodbarber.com/blog/do-ai-agents-read-markdown-what-two-weeks-of-our-own-server-logs-say-a1622/ | 2026-09-22 |
| Mueller's own test sites: "the only crawlers who claim to accept markdown are SEO tools." | OBSERVED | https://searchenginejournal.com/googles-mueller-shares-their-experience-with-markdown-for-ai-seo/587671 | 2026-08-31 |

### 1.5 Where it is actually used: coding agents and doc tools

| Claim | Label | Source | Source date |
|---|---|---|---|
| Claude-Code is the most visible agent requesting llms.txt in the Ahrefs data. These are user-directed fetches, not discovery crawls. | OBSERVED | Ahrefs (above) | 2026-06-15 |
| Context7 (a docs MCP server for coding agents) has an API endpoint that accepts an llms.txt URL for ingestion. | OBSERVED (vendor docs via search) | https://context7.com/docs/llms.txt (search result only) | 2026 |
| Mintlify advertises `llms.txt`, `llms-full.txt`, an MCP server card, an agent card and an agent-skills index in an HTTP `Link` header on every response. | PROBE | `curl -I https://www.mintlify.com/docs/ai/llmstxt` | 2026-12-14 |

### 1.6 Verdict on llms.txt

- **Official support from search engines:** none. Google explicitly ignores it, and OpenAI, Anthropic, Perplexity and Microsoft say nothing about using it.
- **Marketing site or blog:** the benefit is close to zero. Most experts treat it as a "keywords meta tag" for AI: self-declared, unverifiable and ignored. It is cheap, though, and harmless if it stays short and accurate. The real risks are maintenance drift and becoming an indexable stray URL. Ahrefs also notes prompt-injection exposure if the file is ever editable by third parties.
- **Developer docs:** worth having. Coding agents, and the people who point them at your docs, do fetch it. Docs platforms make it close to free.
- **llms-full.txt:** only if it stays under about 100K characters. Claude Code's WebFetch reads the first 100,000 characters, and an 11 MB file can't be used in one call.
- **Absence is not penalised.** Lighthouse marks a 404 as N/A. Just never return a 5xx for that path.

---

## 2. Markdown versions of pages

### 2.1 Conventions in the wild (PROBE, 2026-12-14)

| Site | How Markdown is offered | Headers on the Markdown response |
|---|---|---|
| developers.google.com | separate `…/page.md.txt` URL | `content-type: text/markdown`, **`x-robots-tag: noindex`**, **`link: <…/page>; rel="canonical"`** |
| vercel.com (blog, docs) | content negotiation at the same URL, plus `.md` URLs; HTML has `<link rel="alternate" type="text/markdown">` | `vary: Accept`, **`link: <html-url>; rel="canonical"`** (no noindex) |
| docs.stripe.com | `.md` URL (HTML links to it) and negotiation | `vary: Accept, User-Agent, Accept-Language`, `x-robots-tag: none` on `.md` |
| code.claude.com | `.md` URL | `x-robots-tag: noindex`, Link header to llms.txt and agent files |
| developers.cloudflare.com | negotiation (Cloudflare Markdown for Agents) and `index.md` alternate | `vary: accept`, `content-signal: ai-train=yes, search=yes, ai-input=yes` |
| developers.openai.com | negotiation and `.md` URL | `vary: Accept`, no canonical, no noindex |

### 2.2 Who actually asks for Markdown

| Claim | Label | Source | Source date |
|---|---|---|---|
| Anthropic's docs say Claude Code's WebFetch "sets a `User-Agent` header beginning with `Claude-User`, and an `Accept` header that prefers Markdown over HTML so servers that support content negotiation can return Markdown directly." For most pages a separate model reads the page and answers, so Claude never sees the full text. WebFetch reads the first 100,000 characters and caches for 15 minutes. | VERIFIED | https://code.claude.com/docs/en/tools-reference.md (WebFetch section) | fetched 2026-12-14 |
| httpbin test of seven agents: **Claude Code, Cursor and OpenCode** send `text/markdown` first. **OpenAI Codex (UA contains ChatGPT-User), Gemini CLI, GitHub Copilot and Windsurf do not.** | OBSERVED | https://www.checklyhq.com/blog/state-of-ai-agent-content-negotation/ | 2026-02-19 |
| Cloudflare names Claude Code and OpenCode as clients that send the header. | VERIFIED (Cloudflare) | https://blog.cloudflare.com/markdown-for-agents/ | 2026-02-12 (mod. 2026-07-15) |
| **GoodBarber logs, two weeks:** about 22K `Accept: text/markdown` requests, mostly from ShapBot, ExaSearchBot and Claude Code. Claude Code sent the header on nearly all of its ~1,400 requests. **ChatGPT-User fetched over 10,000 HTML pages and one `.md`. Claude-User (app) fetched ~2,700 HTML and 0 `.md`. Perplexity-User fetched ~900 HTML and 0 `.md`.** GPTBot and OAI-SearchBot *followed* `.md` links, and ClaudeBot fetched about 4 `.md` per 10 HTML. Googlebot fetched none. | OBSERVED | GoodBarber (above) | 2026-09-22 |
| Sentry's docs found that **ChatGPT-User and PerplexityBot send browser-style `Accept` headers that prefer HTML**. They switched to serving Markdown by **User-Agent**, and set `Vary: Accept, User-Agent`. | OBSERVED (public PR) | https://github.com/getsentry/sentry-docs/pull/20991 | 2026-11-27/28 |
| Mintlify serves Markdown for a `.md` suffix, for `Accept: text/markdown` or `text/plain`, **and** to recognised agent UAs (`ChatGPT-User`, `Claude-User`, `claude-code/`, `PerplexityBot`, `Google-Agent`) unless their `Accept` header prefers HTML. | VERIFIED (vendor docs) | https://www.mintlify.com/library/mintlify-agent-ready-docs | 2026-12-01 |

**Read-through:** the people asking for Markdown are developers in coding agents. Consumer AI answers read your HTML. Crawlers fetch `.md` only when the HTML links to it, which makes it just another URL to them.

### 2.3 Token savings

| Claim | Label | Source | Source date |
|---|---|---|---|
| Cloudflare's own post: 16,180 tokens as HTML vs 3,150 as Markdown (−80%). | VERIFIED (vendor) | https://blog.cloudflare.com/markdown-for-agents/ | 2026-02-12 |
| Vercel blog page: ~500 KB HTML vs ~3 KB Markdown ("99.37% reduction"). | VERIFIED (vendor) | https://vercel.com/blog/making-agent-friendly-pages-with-content-negotiation | 2026-02-03 |
| Checkly docs page: ~180,573 tokens as HTML vs 478 as Markdown. | OBSERVED | Checkly (above) | 2026-02-19 |
| GoodBarber: Markdown is about 80% smaller. | OBSERVED | GoodBarber (above) | 2026-09-22 |

Caveat (HYPOTHESIS): fetchers convert HTML to text before the model sees it. Claude Code uses Turndown and drops `<head>` and `<script>`, per https://www.searchviu.com/en/guides/ai-grounding/ (2026-06-11, updated 2026-10-15). So the *model-side* saving is smaller than the byte saving. The real gains are that your page stays inside the 100K-character window, and you control how it is linearised.

### 2.4 Is it cloaking?

| Claim | Label | Source | Source date |
|---|---|---|---|
| Google's policy: cloaking is "presenting different content to users and search engines with the intent to manipulate search rankings and mislead users". The examples are a different topic, or keyword text inserted only when the UA is a search engine. | VERIFIED | https://developers.google.com/search/docs/essentials/spam-policies | last updated 2026-11-23 |
| The dynamic rendering doc: "a workaround and not a recommended solution". "As long as your dynamic rendering produces similar content, Googlebot won't view dynamic rendering as cloaking." | VERIFIED | https://developers.google.com/search/docs/crawling-indexing/javascript/dynamic-rendering | last updated 2025-12-10 |
| Mueller on bot-only Markdown pages: "Why would they want to see a page that no user sees?" and "if they check for equivalence, why not use HTML?" Canel (Bing): "We'll crawl anyway to check similarity"; "Non-user versions … are often neglected, broken." | OBSERVED | https://ppc.land/google-and-bing-say-no-separate-markdown-pages-for-ai-violate-search-policies/ | 2026-02-05 |
| Mueller called Markdown-for-bots "a stupid idea", but carved out developer docs: Markdown there is "not done for search" and is "more of a temporary crutch, perhaps to save some tokens"; "Making a markdown version of a shoe's specs is not going to get you more sales." | OBSERVED | https://www.searchenginejournal.com/cloudflares-new-markdown-for-ai-bots-what-you-need-to-know/567339/ (2026-02-13); https://searchenginejournal.com/mueller-explains-why-google-uses-markdown-on-dev-docs/575465/ (2026-05-20) | 2026 |
| Google has **not** ruled on whether `Accept`-header negotiation falls under cloaking. | OBSERVED (absence) | SEJ 567339 (above) | 2026-02-13 |
| **Drift is real.** Zapier emptied an HTML page in a test, but Claude Code still received the old Markdown mirror, which listed 25 triggers, 27 actions and 11 searches. | OBSERVED | https://zapier.com/blog/what-we-learned-watching-claude-read-zapier.md | 2026-11-06 |
| **Cache poisoning is real.** Ghost 6.x negotiated Markdown on canonical post URLs but sent `Vary: Accept` only on the Markdown response, with a 3600 s TTL against ~20 s for HTML. Behind Cloudflare, which outside Enterprise ignores `Vary` beyond `Accept-Encoding`, readers were served raw Markdown. Ghost's fix (PR #30259) is titled "Stop Accept-header markdown on HTML permalinks". | OBSERVED | https://forum.ghost.org/t/markdown-content-negotiation-on-canonical-urls-poisons-shared-caches-serving-raw-markdown-to-readers/63611 | 2026-08-21/25 |

**My reading (HYPOTHESIS, well supported):**
- **Fine:** the same facts in another format, reachable by *anyone* at a stable URL or by an honest `Accept` header, advertised with `rel="alternate"`, and canonicalised to the HTML. Google does exactly this on its own docs.
- **Grey:** choosing the format by User-Agent (Sentry, Mintlify). The facts are the same, but now you are sniffing bots, and the Markdown version drifts unless the HTML and Markdown come from one source in one build. Avoid this for Googlebot and Bingbot entirely.
- **Cloaking:** any version shown only to bots that adds claims, keywords, prices, FAQs or links missing from the human page. Canel's "we'll crawl anyway to check similarity" means this gets checked.

### 2.5 Safe pattern (recommended)

Use **separate `.md` URLs, generated from the same source in the same build**. Don't negotiate on the canonical HTML URL unless your CDN respects `Vary: Accept`.

```
# HTML response (e.g. /docs/install)
Content-Type: text/html; charset=utf-8
Link: </docs/install.md>; rel="alternate"; type="text/markdown"
# and in <head>:
<link rel="alternate" type="text/markdown" href="/docs/install.md">

# Markdown response (/docs/install.md)
Content-Type: text/markdown; charset=utf-8
Link: <https://example.com/docs/install>; rel="canonical"
X-Robots-Tag: noindex
Cache-Control: <same TTL as the HTML>
```

- Google supports `rel="canonical"` in the HTTP header for non-HTML documents, and treats it as a strong signal (https://developers.google.com/search/docs/crawling-indexing/consolidate-duplicate-urls, VERIFIED). `X-Robots-Tag` is the documented way to noindex a non-HTML file (https://developers.google.com/search/docs/crawling-indexing/robots-meta-tag, VERIFIED). Google says it doesn't recommend noindex "to prevent selection of a canonical page within a single site". Here the noindex sits only on the alternate, which matches Google's own `.md.txt` setup (PROBE).
- **If you do negotiate on the same URL** (Vercel-style): send `Vary: Accept` on **both** HTML and Markdown responses, match TTLs, trigger only on `text/markdown` and never on `text/plain`, and **don't** put `X-Robots-Tag: noindex` on the negotiated response. If a cache or a bot ever stores the Markdown under the canonical URL, the noindex would land on your real page (HYPOTHESIS, following from the Ghost incident). Put only `Link: rel="canonical"` there.
- Don't serve Markdown to Googlebot or Bingbot by UA. Don't add facts to the Markdown version. Generate both outputs from the same MDX or Markdown source at build time.
- **Static-site implementation (HYPOTHESIS, the simplest option):** the build already turns `content/docs/install.mdx` into `/docs/install/index.html`. Also emit `/docs/install.md` from the same AST. That needs no server logic and gives no route to cache poisoning or drift.

---

## 3. Structured data and JSON-LD for AI

### 3.1 Official statements

| Claim | Label | Source | Source date |
|---|---|---|---|
| Google: "There's also no special schema.org structured data that you need to add" for AI features. Its docs still recommend structured data for rich results. | VERIFIED | https://developers.google.com/search/docs/fundamentals/ai-optimization-guide | 2026-12-02 |
| Google (Mueller): make sure "all the content in your markup is also visible on your web page." | VERIFIED | https://developers.google.com/search/blog/2025/05/succeeding-in-ai-search | 2025-05-21 |
| At Search Central Live Zurich, a Google slide listed "AI Mode reads raw page JSON-LD directly at query time" as a **myth**. Markup is cleaned into **indexed entities** that AI Overviews and AI Mode then use. | OBSERVED (slide relayed via Aleyda Solis / SEJ; speaker not named) | https://searchenginejournal.com/google-shows-how-structured-data-reaches-ai-mode-answers/600308 | 2026-12-04 |
| Bing (Canel, SMX Munich): schema helps Microsoft's LLMs and Copilot understand content. The evidence is David Mihm's LinkedIn report, with Canel affirming it in a comment; there is no transcript. | OBSERVED | https://www.seroundtable.com/schema-llms-copilot-bing-microsoft-39093.html | 2025-03-20 |
| Bing (Krishna Madhavan): "Schema is a type of code that helps search engines and AI systems understand your content." | VERIFIED (Microsoft blog) | https://about.ads.microsoft.com/en/blog/post/october-2025/optimizing-your-content-for-inclusion-in-ai-search-answers | 2025-10-08 |

### 3.2 Experiments

| Claim | Label | Source | Source date |
|---|---|---|---|
| **Ahrefs:** 1,885 pages added JSON-LD between Aug 2025 and Mar 2026, against 4,000 matched controls, measured with DiD over 30 days before and after. **AI Overviews −4.6% (significant, small), AI Mode +2.4% (n.s.), ChatGPT +2.2% (n.s.).** Cited pages were about 3x likelier to *have* JSON-LD, which Ahrefs reads as a quality marker, not a cause. All sample pages already had 100+ AIO citations. | OBSERVED | https://ahrefs.com/blog/schema-ai-citations/ | 2026-05-11 |
| **searchVIU live-fetch test:** one page with eight product prices, each in a single source. **No system (ChatGPT, Claude, Gemini, Perplexity, AI Mode) reported the price that existed only in JSON-LD.** ChatGPT read visible HTML only. Gemini read a JS-inserted price on direct fetch. Perplexity and AI Mode found prices only after indexing. Claude named none. The test was not repeated. | OBSERVED | https://www.searchviu.com/en/schema-markup-and-ai-in-2025-what-chatgpt-claude-perplexity-gemini-really-see/ | test 2025-10-30; updated 2026-10-15 |
| Claude Code's fetch pipeline removes `<script>`, which includes JSON-LD, during HTML-to-Markdown conversion. | OBSERVED (leak analysis, consistent with docs) | https://www.searchviu.com/en/guides/ai-grounding/ | 2026-06-11 / 2026-10-15 |

**Synthesis:** two paths exist. (a) **Index path** (Google, Bing): schema feeds entities and rich results, and may indirectly help Copilot. That is official, but there's no measured citation lift. (b) **Live-fetch path** (ChatGPT-User, Claude-User, Perplexity-User, coding agents): JSON-LD is invisible here. A fact that appears only in markup does not exist for these systems. Common advice says "add FAQ schema to get cited by ChatGPT". **That is exaggerated, and the evidence above points against it.**

### 3.3 Rich-result status in 2026

| Claim | Label | Source | Source date |
|---|---|---|---|
| The gallery lists 25 features, including Article, Breadcrumb, Dataset, Organization, Profile page, Software app, Q&A, Discussion forum and Video. FAQ and HowTo are **not listed**. | VERIFIED | https://developers.google.com/search/docs/appearance/structured-data/search-gallery | last updated 2026-10-16 |
| FAQ rich results: "no longer appear in Google Search starting May 7, 2026". The documentation was removed on 2026-06-15. | VERIFIED | https://developers.google.com/search/docs/appearance/structured-data/faqpage (changelog) | 2026-05-08 / 06-15 |
| HowTo rich results have been deprecated on mobile and desktop since September 2023. "There's no need to proactively remove" the markup. | VERIFIED | https://developers.google.com/search/blog/2023/08/howto-faq-changes | 2023-08-08 / 09-14 |
| Course info, estimated salary, learning video, special announcement and vehicle listing docs were removed in September 2025. Practice problem was removed in January 2026. | VERIFIED | faqpage changelog page (above); https://developers.google.com/search/blog/2025/11/update-on-our-efforts | 2025–2026 |
| Software app rich results require `name`, `offers.price` and **`aggregateRating` or `review`**. `MobileApplication` and `WebApplication` are supported subtypes. | VERIFIED | https://developers.google.com/search/docs/appearance/structured-data/software-app | fetched 2026-12-14 |

### 3.4 Verdict per type (blog + docs + software product)

| Type | Google feature 2026 | AI evidence | Do it? |
|---|---|---|---|
| Organization (home or about) | Yes (logo, knowledge panel details) | Entity clarity on the index path; Bing says schema helps | **Yes.** Include `name`, `url`, `logo` and `sameAs` (store listings, GitHub, socials). |
| WebSite (home) | Used for site names | Same as above | **Yes**, minimal. |
| Article / BlogPosting | Yes | No citation lift measured (Ahrefs) | **Yes**, for rich results and dates. `datePublished` and `dateModified` must match the visible text. |
| Person (author) and ProfilePage | Profile page supported | Entity and E-E-A-T plumbing only | **Yes** if real author pages exist. |
| BreadcrumbList | Yes | None measured | **Yes** for docs and blog. |
| SoftwareApplication / MobileApplication | Yes, but needs rating or review | None measured | **Yes for the entity.** Add `aggregateRating` only if real ratings show on the page. Without it, expect no rich result. |
| FAQPage | **No** (gone 2026-05-07) | No evidence; JSON-LD-only facts are ignored on live fetch | **Low priority.** Keep a visible FAQ section for humans. The markup is harmless but adds nothing. |
| HowTo | **No** (2023) | None | **Skip.** |
| DefinedTerm | No Google feature | None | **Skip** unless you run a real glossary. Even then it's optional. |
| Dataset | Dataset Search only | None for AI | **Only** for a real, downloadable dataset or benchmark page. |

---

## 4. Server-rendered vs client-rendered

| Claim | Label | Source | Source date |
|---|---|---|---|
| Vercel and MERJ found that GPTBot, ClaudeBot and PerplexityBot **don't render JS**. GPTBot's requests were 11.50% JS files and ClaudeBot's 23.84%, fetched and never executed. Gemini (through Googlebot) and AppleBot do render. Both ChatGPT and Claude crawlers had about 34% 404 rates, against 8.22% for Googlebot. Advice: server-render main content, metadata and navigation. | OBSERVED (large log study) | https://vercel.com/blog/the-rise-of-the-ai-crawler | 2024-12-17 |
| searchVIU's reference covers 39 bots and was re-checked on 2026-11-03. **Render:** Googlebot, Bingbot, Applebot, Gemini, ChatGPT agent (its own browser). **No JS:** GPTBot, ClaudeBot, OAI-SearchBot, PerplexityBot, ChatGPT-User, meta-externalagent, Bytespider, CCBot. Operators' own docs don't state rendering behaviour. | OBSERVED | https://www.searchviu.com/en/guides/ai-crawlers-javascript-rendering/ | 2025-11-12, updated 2026-11-03 |
| Claude Code's WebFetch doesn't run JS. | OBSERVED | https://www.searchviu.com/en/guides/ai-grounding/ | 2026-10-15 |
| One September 2026 anecdote suggests GPTBot may render stored HTML later. It is unconfirmed. | SPECULATION (search result only) | https://hybridranking.com/blog/most-ai-crawlers-dont-render-javascript-2026 (search result only) | 2026 |

**What it means:** prerendered or SSR HTML is the only portable format. Every fact, internal link, `<title>`, meta description, canonical and JSON-LD block must be present in the first HTML byte stream. An SPA shell with content added by hydration is invisible to every AI fetcher except Google's, Apple's, Bing's and agentic browsers. The high 404 rates mean stale URLs and redirect chains cost you more with AI crawlers than with Googlebot, so keep old URLs redirecting in one hop.

---

## 5. Sitemaps, feeds and "AI discovery" files

### 5.1 What is real

| Claim | Label | Source | Source date |
|---|---|---|---|
| Bing: `lastmod` "should reflect the true last modification time of the page content", not the sitemap generation time. `changefreq` and `priority` "are ignored by Bing". Pair sitemaps with IndexNow for real-time submission. | VERIFIED | https://blogs.bing.com/webmaster/July-2025/Keeping-Content-Discoverable-with-Sitemaps-in-AI-Powered-Search | 2025-07-31 |
| IndexNow endpoints: Amazon, Bing, Naver, Seznam, Yandex, Yep. **Google is not listed.** The key file goes at `https://host/{key}.txt`. | VERIFIED | https://www.indexnow.org/faq | fetched 2026-12-14 |
| OpenAI's crawler docs don't mention sitemaps. Practitioner logs show ClaudeBot and sometimes GPTBot fetching `sitemap.xml`, inconsistently. | VERIFIED (absence) / OBSERVED (anecdotal, search summaries) | https://developers.openai.com/api/docs/bots ; https://dev.to/sip/why-do-ai-crawlers-keep-hitting-robotstxt-instead-of-my-content-aif (search result only) | 2025–2026 |
| Crawlers follow links the HTML publishes. GoodBarber saw OpenAI's crawlers reach llms.txt and `.md` only once pages linked to them. | OBSERVED | GoodBarber (above) | 2026-09-22 |
| Cloudflare crawl mix, May 2024 to May 2025: GPTBot requests +305%, ClaudeBot −46%, ChatGPT-User +2,825%, PerplexityBot from near zero. | OBSERVED | https://blog.cloudflare.com/from-googlebot-to-gptbot-whos-crawling-your-site-in-2025/ | 2025-07-01 |

RSS and Atom: I found no AI-operator statement that they consume feeds. Keep a feed for readers and aggregators, and treat AI discovery through feeds as SPECULATION. A static snapshot (prerendered HTML) is the "snapshot" AI fetchers need. A separate snapshot format adds nothing.

### 5.2 Real vs vapourware, December 2026

| Item | Status | Label | Source |
|---|---|---|---|
| robots.txt per-bot rules (GPTBot, OAI-SearchBot, ClaudeBot, Claude-SearchBot, Claude-User, PerplexityBot) | **Real**, documented by the operators | VERIFIED | OpenAI bots page; Anthropic support article |
| Content Signals (`Content-Signal: search=yes, ai-train=no` in robots.txt) | **Real syntax**, Cloudflare's managed default. "Some companies might simply ignore them". **No AI company has committed** to honour them. | VERIFIED | https://blog.cloudflare.com/content-signals-policy (2025-09-24) |
| IETF AIPREF (standard vocabulary plus robots.txt and HTTP attachment) | **Active WG.** Milestones were due 2026-08-31; current document state not shown. The one to watch. | VERIFIED | https://datatracker.ietf.org/wg/aipref/about/ |
| ai.txt (Spawning; IETF individual draft `draft-car-ai-txt-wellknown-00`, June 2026) | **Vapour.** About 397 files tracked (Originality.ai via Lumar), and no major AI company has confirmed support. | OBSERVED | https://datatracker.ietf.org/doc/draft-car-ai-txt-wellknown/ (search result only) |
| NLWeb (`/ask`) | **Receding.** Pilots only, no tagged release, trend marked "receding" on 2026-09-15. | OBSERVED | https://agentic-readiness.lumar.io/docs/capabilities/nl-web (verified 2026-11-25) |
| MCP Server Cards (SEP-2127) | Marked **Final** as an optional extension, but the `.well-known` path is **unsettled** (`/.well-known/mcp/server-card.json` vs `/.well-known/mcp.json` vs `/.well-known/mcp-server`). Docs platforms advertise it already. | OBSERVED + PROBE | https://modelcontextprotocol.io/seps/2127-mcp-server-cards (search result only); Mintlify Link header (PROBE) |
| A2A agent card (`/.well-known/agent-card.json`) | Advertised by docs platforms. **No evidence** that AI search consumes it. | PROBE | Mintlify and code.claude.com Link headers |
| WebMCP | **Chrome early preview** (146 Canary, Feb 2026), W3C Community Group draft, API still changing. Mueller: "I like the WebMCP approach." | OBSERVED | https://developer.chrome.com/docs/ai/webmcp (search result only); SEJ 577576 |
| Cloudflare Markdown for Agents | **Real** (Pro and above, beta). Adds `content-signal: ai-train=yes, search=yes, ai-input=yes` to converted responses. **Check that this matches your policy before enabling.** | VERIFIED + PROBE | Cloudflare blog (above) |

---

## 6. Chunking, passages and "answer-first"

| Claim | Label | Source | Source date |
|---|---|---|---|
| Google's passage ranking is "an AI system we use to identify individual sections or 'passages' of a web page". | VERIFIED | https://developers.google.com/search/docs/appearance/ranking-systems-guide | fetched 2026-12-14 |
| Google: "There's no requirement to break your content into tiny pieces for AI… Google systems are able to understand the nuance of multiple topics on a page and show the relevant piece." Making content for every fan-out variation "primarily to manipulate rankings or generative AI responses" violates the scaled-content-abuse policy. | VERIFIED | https://developers.google.com/search/docs/fundamentals/ai-optimization-guide | 2026-12-02 |
| Danny Sullivan (Search Off the Record): don't make "bite-sized" chunked content for LLMs. | OBSERVED | https://www.seroundtable.com/google-content-bite-sized-chunks-40728.html (search result only) | 2026-01-08/09 |
| Bing: "AI assistants don't read a page top to bottom." Headings "define clear content slices", so "make answers snippable" with self-contained lists, Q&As and tables. | VERIFIED | Microsoft Advertising blog (above) | 2025-10-08 |
| RAG research: across 36 chunking methods, six domains and five embedders, **content-aware chunking (paragraph groups, dynamic sizing) beats fixed-length splitting** (best nDCG@5 ≈ 0.459 vs < 0.244). The best method varies by domain. | OBSERVED (preprint) | https://arxiv.org/abs/2603.06976 | 2026-03-07 |

**Reconciling Google and Bing:** they agree once you separate "structure" from "fragmenting". Don't split one topic across many thin URLs. That is useless for Google and risky as scaled content. Inside one page, use real H2 and H3 sections that each open with a self-contained answer sentence. That costs nothing for humans, helps passage ranking and header-aware RAG splitters, and survives a summariser. Claude Code's summariser quotes at most 125 characters (Zapier; searchVIU), so a clear first sentence under each heading is what gets carried forward (HYPOTHESIS). I found **no controlled study** that isolates an "answer-first" effect on AI citations. Treat it as good writing that probably helps, not as a proven ranking lever.

---

## 7. Recommended implementation (blog + docs + software product site)

### 7.1 Must do

1. **Static or SSR HTML for every public page.** All copy, links, dates and JSON-LD go in the initial HTML.
2. **robots.txt** with explicit choices per bot. A sensible default for a site that wants AI visibility:
   ```
   User-agent: *
   Allow: /
   # Search and user-fetch bots: allow (these drive citations)
   User-agent: OAI-SearchBot
   User-agent: ChatGPT-User
   User-agent: Claude-SearchBot
   User-agent: Claude-User
   User-agent: PerplexityBot
   Allow: /
   # Training bots: your policy call
   # User-agent: GPTBot
   # User-agent: ClaudeBot
   # Disallow: /
   Sitemap: https://example.com/sitemap.xml
   ```
   Don't add a `Content-Signal` line unless you mean it. Nobody has committed to honour it.
3. **`/sitemap.xml`** with a `lastmod` equal to each page's real content-modified time, taken from git or CMS, never the build time. Drop `changefreq` and `priority`.
4. **IndexNow** ping on publish (Bing, Yandex, Naver, Seznam, Yep, Amazon). Put the key file at `/{key}.txt`.
5. **One-hop redirects** for every moved URL. AI crawlers waste about a third of their fetches on 404s.

### 7.2 Should do (docs)

6. **`/docs/llms.txt`**, or `/llms.txt` if docs live at the root, generated at build time. Example:
   ```markdown
   # Example App

   > Example App saves links from video and social apps and finds them again from a vague description. Docs cover the API, MCP server, browser extension and self-hosting.

   Base URL: https://example.com

   ## Getting started
   - [Quickstart](https://example.com/docs/quickstart.md): install, sign in, save the first link
   - [Concepts](https://example.com/docs/concepts.md): items, folders, search

   ## API
   - [REST reference](https://example.com/docs/api.md): endpoints, auth, errors, rate limits
   - [MCP server](https://example.com/docs/mcp.md): tools exposed to AI assistants

   ## Self-hosting
   - [Deploy](https://example.com/docs/self-host.md): requirements, env vars, upgrades

   ## Optional
   - [Changelog](https://example.com/changelog.md)
   ```
   Serve it as `text/plain` or `text/markdown` with `X-Robots-Tag: noindex`. Link to it from the docs footer, because crawlers only find what's linked. Keep it under about 50 KB.
7. **`.md` twins for docs pages**, built from the same source, using the headers in section 2.5. Add `<link rel="alternate" type="text/markdown">` in the HTML head.
8. **`llms-full.txt`** only if the whole docs set stays under about 100K characters. Otherwise skip it.

### 7.3 Should do (all pages): JSON-LD

Home page:
```html
<script type="application/ld+json">
{
  "@context": "https://schema.org",
  "@graph": [
    {
      "@type": "Organization",
      "@id": "https://example.com/#org",
      "name": "Example App",
      "url": "https://example.com/",
      "logo": "https://example.com/logo-512.png",
      "sameAs": ["https://github.com/example/app", "https://play.google.com/store/apps/details?id=com.example.app"]
    },
    {
      "@type": "WebSite",
      "@id": "https://example.com/#website",
      "name": "Example App",
      "url": "https://example.com/",
      "publisher": { "@id": "https://example.com/#org" }
    },
    {
      "@type": ["SoftwareApplication", "MobileApplication"],
      "name": "Example App",
      "operatingSystem": "ANDROID",
      "applicationCategory": "UtilitiesApplication",
      "offers": { "@type": "Offer", "price": "0", "priceCurrency": "USD" },
      "publisher": { "@id": "https://example.com/#org" }
    }
  ]
}
</script>
```
Leave out `aggregateRating` unless real ratings are visible on the page. Without it you won't get a rich result, and that's fine.

Blog post:
```html
<script type="application/ld+json">
{
  "@context": "https://schema.org",
  "@graph": [
    {
      "@type": "BlogPosting",
      "headline": "How we built search that finds what you half remember",
      "datePublished": "2026-12-01",
      "dateModified": "2026-12-10",
      "author": { "@type": "Person", "name": "Jane Doe", "url": "https://example.com/authors/jane" },
      "publisher": { "@id": "https://example.com/#org" },
      "mainEntityOfPage": "https://example.com/blog/half-remembered-search",
      "image": "https://example.com/blog/half-remembered-search/cover.png"
    },
    {
      "@type": "BreadcrumbList",
      "itemListElement": [
        { "@type": "ListItem", "position": 1, "name": "Blog", "item": "https://example.com/blog" },
        { "@type": "ListItem", "position": 2, "name": "How we built search", "item": "https://example.com/blog/half-remembered-search" }
      ]
    }
  ]
}
</script>
```
Every value must also appear in visible text: title, dates, author and breadcrumbs.

### 7.4 Don't

- Don't build bot-only pages, UA-sniffed Markdown for Googlebot or Bingbot, or Markdown with facts the HTML lacks.
- Don't negotiate Markdown on canonical URLs behind a CDN that ignores `Vary: Accept`.
- Don't stuff llms.txt with keywords or marketing claims. "Search-optimized" files got zero citations in one analysis (search result only), and Mueller calls the file untrustworthy by design.
- Don't spend effort on FAQPage or HowTo markup, ai.txt, NLWeb, or splitting pages into chunks.

---

## 8. Verdict table

| Item | Officially supported? | Evidence of benefit | Risk | Recommendation |
|---|---|---|---|---|
| llms.txt on a marketing site or blog | No. Google says Search ignores it, and no AI engine documents reading it. | None. 97% of files got zero requests, and three cross-sectional studies found no citation effect. | Low: drift, stray indexing, injection surface | Optional. Skip, or keep it tiny with noindex. |
| llms.txt on developer docs | No engine uses it, but docs platforms and coding agents do (Claude Code, Context7) | Real usage by coding agents, measured in Ahrefs logs | Low | **Yes**, generated at build. |
| llms-full.txt | Not in the spec | Useful only if it fits in a context window | Size; an 11 MB file is unusable | Only for small docs (under ~100K characters). |
| `.md` twins of docs pages | Anthropic documents Markdown preference for Claude Code; Google ignores them for Search | 80–99% fewer tokens, requested by Claude Code, Cursor and OpenCode | Drift and duplicates, managed with canonical and noindex | **Yes for docs**, built from the same source. |
| `.md` twins of marketing or blog pages | None | Consumer assistants fetch HTML (GoodBarber logs) | Maintenance for no gain | No, or only as a free by-product of the build. |
| `Accept: text/markdown` negotiation on the canonical URL | Cloudflare and Vercel support it; Google hasn't ruled | Same as `.md` twins | **Cache poisoning** (Ghost), noindex leakage | Prefer `.md` URLs. If you negotiate, send `Vary: Accept` on both responses. |
| UA-based Markdown serving | None | Reaches ChatGPT-User and PerplexityBot (Sentry) | Cloaking-adjacent, drift | Avoid on marketing pages. Never for Googlebot or Bingbot. |
| JSON-LD Organization, WebSite, Article, Person, Breadcrumb | Google rich results and entities; Bing says it helps its LLMs | No measured AI citation lift (Ahrefs); invisible to live fetchers | None if accurate | **Yes**, for rich results and entities. |
| JSON-LD SoftwareApplication / MobileApplication | Yes, rich result needs a rating or review | None for AI | Fake ratings break policy | Yes for the entity. Ratings only if real. |
| FAQPage / HowTo | No rich result (FAQ gone 2026-05-07, HowTo 2023) | None | Wasted effort | Skip, or keep only where a visible FAQ already exists. |
| SSR / static HTML | Google JS SEO docs; Vercel and searchVIU measurements | **Strong.** Most AI fetchers don't run JS. | None | **Must do.** |
| XML sitemap with a true lastmod | Bing: yes. AI bots: undocumented. | Bing explicit | None | **Must do.** |
| IndexNow | Bing, Yandex, Naver, Seznam, Yep, Amazon (not Google) | Bing says it supports AI search freshness | None | **Do** (one ping on publish). |
| RSS / Atom | No AI statement found | None for AI | None | Keep for humans. |
| Content Signals | No AI company commitment | None | None | Optional policy statement. |
| ai.txt, NLWeb | No | None | Effort | Skip. |
| MCP server card, agent card, WebMCP | Draft or preview; paths unsettled | None for search; real for agents that connect to an MCP server | Churn | Only if you ship an MCP server, and recheck the path then. |
| Heading-structured, answer-first sections | Google passage ranking; Bing "snippable"; Google says no fragmenting | Indirect (RAG chunking research) | None | **Yes**, as good writing, one topic per URL. |

---

## 9. What's exaggerated in popular advice

1. **"llms.txt is the new robots.txt for AI search."** Nothing reads it for search. It is a docs index for agents that are already on your site.
2. **"Serve Markdown to AI bots and you'll get cited more."** The bots that cite you in consumer answers read HTML, and no citation study shows a lift. The token saving is real, but it goes to coding-agent users.
3. **"Add FAQ or schema markup to get into ChatGPT."** A matched-control study found no lift, and live fetchers ignore JSON-LD-only facts. Google retired FAQ rich results in 2026.
4. **"Chunk your content for LLMs."** Google says explicitly that it isn't required, and splitting by query variation risks scaled-content abuse. Use sections, not fragments.
5. **"Lighthouse checks llms.txt, so Google wants it."** That audit is an experimental Chrome category that passes on a 404. Google Search's own docs say Search ignores the file.
6. **Vendor numbers** ("30x more efficient", "3x more citations with schema"): one is a vendor claim and the other is unverified. Independent matched tests point the other way.

---

## 10. Open gaps

- No controlled before-and-after test exists that adds `.md` twins or llms.txt to otherwise unchanged pages and measures citations.
- Anthropic, OpenAI and Perplexity don't document JS rendering, sitemap use or feed use for their crawlers.
- I found no Google ruling on `Accept`-header negotiation. The dynamic-rendering "similar content" test is the closest precedent.
- The AIPREF drafts were due to the IESG on 2026-08-31, and their current state wasn't visible. Recheck before setting any AI-preference signals.
- The searchVIU JSON-LD test is one page tested in October 2025, so models may have changed since.
