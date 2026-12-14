# Track B: crawlers, Cloudflare and technical SEO (checked 2026-12-14)

All pages were fetched on **2026-12-14**. "Pub/upd" gives the date the page itself shows. "n/d" means the page shows no date; for Cloudflare docs the date comes from the JSON-LD `dateModified`.

Labels:
- **VERIFIED**: the vendor's own documentation or blog says it.
- **OBSERVED**: a credible independent measurement or report.
- **HYPOTHESIS**: my inference, which needs a test.
- **SPECULATION**: a weak signal.

---

## 0. What changed since mid-2026 (read this first)

1. **A shared AI-training opt-out token is coming to robots.txt.** On 2026-10-30, Google, Microsoft, OpenAI and Anthropic each announced support for `User-agent: __usage_ai-training`, a token from an IETF individual draft written by an Anthropic author.
   - Microsoft starts honouring it on **2027-02-01**.
   - Google says "early 2027".
   - OpenAI says "the coming months".
   - Anthropic says it is "rolling out over time".

   It states a usage preference, not a crawl rule. VERIFIED (sources in §1.2).
2. **Google now has a Search Console switch for AI Overviews, AI Mode and Discover generative AI features.** It is called the "Search generative AI control", it is per property, and it rolled out worldwide by 2026-08-31. Google-Extended does *not* control those features. VERIFIED (§1.3).
3. **Cloudflare replaced "Block AI bots" and Managed robots.txt with three categories**, Search, Agent and Training, plus **Bot Preference Sync**.
   - It dropped its plan to block Googlebot on sites that refuse training.
   - New zones from 2026-09-15 default to **Allow everything**, unless the owner says the site earns money from ads.
   - So the July 2025 "block AI crawlers by default" story is **outdated**. VERIFIED (§2.1).
4. **Bing will split AI training from AI grounding.**
   - Training is set by the robots.txt token.
   - Grounding is set per page with `<meta name="Bingbot" content="ai-grounding:disallow">`.
   - NOARCHIVE and NOCACHE stop counting as AI preferences after 2027-03-01. VERIFIED (§1.4).
5. **Google keeps removing rich-result types.** FAQ rich results stopped showing on **2026-05-07**, and their documentation was removed on 2026-06-15. Google says llms.txt is ignored by Google Search, and Googlebot fetches only the first **2 MB** of HTML. VERIFIED (§3).
6. **Google's crawler docs moved** to `developers.google.com/crawling/...` (Nov–Dec 2025). Old `/search/docs/crawling-indexing/...` URLs still resolve for some pages. VERIFIED (Search Central changelog).

---

## 1. Crawlers

### 1.1 Master table: crawler, purpose, what blocking it costs

| Token (robots.txt) | Operator | Purpose | Obeys robots.txt? | Blocking it removes you from | Does NOT affect | IP list / verification | Label and source |
|---|---|---|---|---|---|---|---|
| `Googlebot` | Google | Search index: Search, Images, Video, News, Discover, **including AI Overviews and AI Mode** | Yes | Google Search entirely, and therefore AI Overviews and AI Mode | — | `common-crawlers.json`; reverse DNS `crawl-*.googlebot.com` / `geo-crawl-*.geo.googlebot.com` | VERIFIED [G-common], [G-verify] |
| `Google-Extended` | Google | **Control token only, no user agent of its own.** It covers training of future Gemini models and **grounding in non-Search Google products such as the Gemini app** | n/a (token) | Gemini training and Gemini app grounding. Google: sites that allow it "are eligible to appear in Gemini Apps responses and receive clicks via grounding" | Search inclusion, ranking, AI Overviews, AI Mode | Uses Googlebot IPs | VERIFIED [G-ext], [G-genai], [G-blog-oct26] |
| `GoogleOther` (+ `-Image`, `-Video`) | Google | One-off research and R&D crawls, no product | Yes | Nothing user-facing | Search | `common-crawlers.json` | VERIFIED [G-common], [G-genai] |
| `Google-CloudVertexBot` | Google | Crawls a site **at its owner's request** to build Vertex AI Agents | Yes | Your own Vertex AI agent's index | "no effect on Google Search or other products" | common crawlers | VERIFIED [G-common] |
| `Google-InspectionTool` | Google | Rich Results Test and URL Inspection | Yes | Search Console testing tools | Search | | VERIFIED [G-common] |
| `Google-Agent` | Google | "agents on Google infrastructure to browse the web and take actions on user request" (new) | **Generally ignores** (user-triggered) | — | — | `user-triggered-agents.json` | VERIFIED [G-utf] |
| `Google-GeminiNotebook` | Google | URLs that users add as sources in Gemini Notebook. The old token `Google-NotebookLM` was supported until Aug 2026 | Generally ignores | — | — | `user-triggered-fetchers*.json` | VERIFIED [G-utf] |
| `bingbot` | Microsoft | Bing index, which also feeds Copilot, Yahoo and DuckDuckGo results | Yes | Bing, plus everything built on it (Copilot grounding included) | — | Bing's Verify Bingbot tool (Bing help pages would not render for me; not re-verified) | VERIFIED for the AI split [Bing-oct26]. The Copilot and Yahoo reach is OBSERVED in secondary coverage |
| `OAI-SearchBot` | OpenAI | Surfacing sites in ChatGPT search | Yes. Changes take **~24 h** | ChatGPT search answers ("will not be shown in ChatGPT search answers"). You may still appear as a plain navigational link | Training | `openai.com/searchbot.json` | VERIFIED [OAI] |
| `GPTBot` | OpenAI | Training data for foundation models | Yes | Future training only | **ChatGPT search** ("Each setting is independent") | `openai.com/gptbot.json` | VERIFIED [OAI] |
| `ChatGPT-User` | OpenAI | User-initiated fetches in ChatGPT, Custom GPTs and GPT Actions | "**robots.txt rules may not apply**" | Little, by robots.txt alone | Search inclusion ("not used to determine whether content may appear in Search") | `openai.com/chatgpt-user.json` | VERIFIED [OAI] |
| `OAI-AdsBot` | OpenAI | Checks landing pages submitted as ChatGPT ads; not used for training | Not stated | Only visits pages submitted as ads | — | `openai.com/adsbot.json` | VERIFIED [OAI] |
| `ClaudeBot` | Anthropic | Training data | Yes, **and honours `Crawl-delay`** | Future training ("future materials") | Claude search and user fetches | `claude.com/crawling/bots.json` | VERIFIED [ANT] |
| `Claude-SearchBot` | Anthropic | Indexing to improve Claude's search results | Yes | "may reduce your site's visibility and accuracy in user search results" | Training | same | VERIFIED [ANT] |
| `Claude-User` | Anthropic | Fetches pages when a Claude user asks | **Yes.** Anthropic says all its bots honour robots.txt, unlike OpenAI's and Perplexity's user fetchers | Claude fetching your page for a user | Training | same | VERIFIED [ANT] |
| `PerplexityBot` | Perplexity | Surfacing and linking sites in Perplexity search; "not used to crawl content for AI foundation models" | Yes (documented). Changes take up to **24 h** | Perplexity search results | — | `perplexity.ai/perplexitybot.json` | VERIFIED [PPLX]; compliance disputed, see §1.5 |
| `Perplexity-User` | Perplexity | Fetches during user actions | "**generally ignores robots.txt rules**" | — | — | `perplexity.ai/perplexity-user.json` | VERIFIED [PPLX] |
| `Amazonbot` | Amazon | Improves Amazon products; **may train Amazon AI models** | Yes. Uses a robots.txt cache up to 30 days old; changes take ~24 h; **no Crawl-delay**; honours `noarchive` as "no model training" | Amazon training and products | — | Published IP lists | VERIFIED [AMZ], upd 2026-10-26 |
| `Amzn-SearchBot` | Amazon | Search experiences such as Alexa; not used for training. Follows other search bots' rules when it is not named | Yes | Alexa and other Amazon search answers | Training | | VERIFIED [AMZ] |
| `Amzn-User` | Amazon | Live fetch for a user query | "may not follow all robots.txt directives" | — | — | | VERIFIED [AMZ] |
| `Applebot` | Apple | Spotlight, Siri and Safari search; **data may also train Apple foundation models** | Yes. No Crawl-delay. **Falls back to your `Googlebot` rules when Applebot is not named** | Apple search features | — | `*.applebot.apple.com` reverse DNS plus a JSON CIDR list | VERIFIED [APL], pub 2026-09-04 |
| `Applebot-Extended` | Apple | Control token: "does not crawl webpages". Opts you out of training Apple foundation models | n/a | Apple model training | Apple search inclusion and ranking | — | VERIFIED [APL] |
| `meta-externalagent` | Meta | Training foundation models, or "improving products by indexing content directly" | Yes; robots.txt cached up to 24 h | Meta training | — | | VERIFIED [META] (page n/d) |
| `meta-webindexer` | Meta | Improving Meta AI search; lets Meta cite and link you | Yes | Citations in Meta AI | — | | VERIFIED [META] |
| `meta-externalfetcher` | Meta | User-requested fetches for agentic features | "may bypass robots.txt" | — | — | | VERIFIED [META] |
| `facebookexternalhit` | Meta | Link previews when a URL is shared | May bypass for security checks | **Link previews on Facebook, Instagram and WhatsApp** (HYPOTHESIS: the page only says the crawler must be able to fetch the page) | — | | VERIFIED [META] |
| `FacebookBot` | Meta | **No longer listed on Meta's page** (Cloudflare still lists it as an AI crawler) | — | — | — | | VERIFIED absence [META]; [CF-bots] |
| `Bytespider` | ByteDance | Classed by Cloudflare as an AI Crawler. **No official ByteDance documentation found** | Disputed (see §1.5) | Presumably ByteDance training | — | No official list found | [CF-bots]; compliance OBSERVED only in weak, old sources |
| `CCBot` | Common Crawl | Open web archive that many LLM training sets use | Yes (documented block example) | Future Common Crawl snapshots. Past archives are not covered by the page | — | `index.commoncrawl.org/ccbot.json`; rDNS `*.crawl.commoncrawl.org` | VERIFIED [CC] |
| `DuckAssistBot` | DuckDuckGo | Real-time fetch for DuckAssist AI answers; "not used in any way to train AI models" | Yes. Opt-out takes effect after **72 h** | DuckAssist citations | Organic DDG ranking | `duckduckgo.com/duckassistbot.json` | VERIFIED [DDG] |
| `MistralAI-User` | Mistral | User actions in Mistral's assistant (Vibe) | Governs where user requests may go | — | — | `mistral.ai/mistralai-user-ips.json` | VERIFIED [MIS] |
| `MistralAI-Index` | Mistral | Automated crawling **for indexing only**; "not used for generative AI training of any kind" | Not stated separately | Mistral search | — | `mistral.ai/mistralai-index-ips.json` | VERIFIED [MIS] (new agent) |
| `MistralAI-Training` | Mistral | Training datasets | "Webmasters can disallow this user agent" | Mistral training | — | Not published | VERIFIED [MIS] (new agent) |
| `cohere-ai` / `Coherebot` | Cohere | Cohere's own page lists **no active bot**: "We do not use Cohere bots … to train generative AI foundation models at this time" | Policy is to respect it | — | — | — | VERIFIED [COH]. Third-party lists of a `cohere-training-data-crawler` are unverified |
| `YouBot` | You.com | Search crawler; docs say it respects robots.txt and Crawl-delay | Yes (per docs) | You.com search | — | Docs cite 68.67.112.0/24 | Search snippet of docs.you.com only (page not opened): treat as HYPOTHESIS-grade |
| `Diffbot` | Diffbot | Knowledge-graph extraction; customer crawls | Follows robots.txt by default, **"can be overridden" where Diffbot has an agreement**; `Diffbot-User` is separate | Diffbot KG | — | | Search snippet of Diffbot FAQ (not opened): HYPOTHESIS-grade |

**Notes on the table:**
- **OpenAI crawl sharing.** If both GPTBot and OAI-SearchBot are allowed, OpenAI "may use the results from just one crawl for both use cases". So allowing search doesn't mean a second crawl happens. VERIFIED [OAI].
- **Robots.txt marker.** OpenAI may append `; robots.txt;` to the user agent when it fetches robots.txt. VERIFIED [OAI].
- **Anthropic and IP blocks.** Anthropic, and Cohere separately, say IP blocking "may not work correctly or persistently guarantee an opt-out", because it stops the bot from reading robots.txt. VERIFIED [ANT], [COH].

### 1.2 The new shared training token (`__usage_ai-training`)

- **What the draft is.** draft-kelley-aipref-training-preference-signal-00 (K. Kelley, Anthropic) was published on 2026-10-30, is on the Standards Track, and expires on 2027-05-03. Its example:
  ```
  User-Agent: __usage_ai-training
  Disallow: /
  Allow: /press-kit/
  ```
  - "This policy token is not a directive for crawling behavior."
  - `User-agent: *` groups do **not** count as matching the token.
  - "Specific expressions SHOULD take precedence over general ones", so a vendor may rank its own token above this one.

  VERIFIED [IETF-kelley].
- **Google.** Google will support it in early 2027. If you opt out with the token and do not name Google-Extended, Google treats that as disallowing Google-Extended. Existing company-specific controls keep working. VERIFIED [G-blog-oct26] (John Mueller, 2026-10-30) and [G-common].
- **Microsoft.** Microsoft honours it from 2027-02-01. VERIFIED [Bing-oct26].
- **OpenAI.** OpenAI will "implement the signal in the coming months". It "will not replace the controls we already provide". OpenAI does not say which wins against a GPTBot group. VERIFIED [OAI-oct26].
- **Anthropic.** Anthropic is already rolling it out, and a robots.txt group that names `ClaudeBot` wins over the general setting. VERIFIED [ANT] (help page dated 2026-11-04).
- **Practical consequence.** Today, name each training bot explicitly. Add the shared token as well; it costs nothing and will cover vendors that adopt it. HYPOTHESIS (recommendation).

### 1.3 Google: which switch controls what

Source: Google's "Control how your content is used for generative AI at Google" page [G-genai], with [G-ext] and [G-sgai].

| Control | Classic Search | AI Overviews / AI Mode | Gemini app grounding | Model training |
|---|---|---|---|---|
| `Disallow` for `Googlebot` | Removed | Removed | Effectively removed (HYPOTHESIS: grounding uses the Search index) | — |
| `Disallow` for `Google-Extended` | No effect, and "not used as a ranking signal" | **No effect** | Removed | Removed (future models) |
| `nosnippet`, `max-snippet:0`, `data-nosnippet` | Snippet removed | Content not used as "direct input" | — | — |
| Search Console → Settings → Search generative AI | No effect ("isn't used as a ranking or inclusion signal") | Removed, including links; takes 1–2 days; set per property and inherited by child properties | — | No effect |
| `GoogleOther` disallow | No effect | No effect | — | Blocks R&D crawls only |

All rows are VERIFIED [G-genai], [G-sgai], [G-robots-meta], except the one cell marked HYPOTHESIS.

- **Outdated advice:** "Block Google-Extended to stay out of AI Overviews." That was never true, and Google now documents a separate switch for it.
- **Unconfirmed:** a page-level version of that switch "until March 3, 2027". This comes from a single secondary source (ppc.land, 2026-09) and is not in Google's docs. SPECULATION.

### 1.4 Bing: training versus grounding (from 2027)

Source: the Bing blog post by Krishna Madhavan, 2026-10-30 [Bing-oct26]. VERIFIED unless marked.

- **Training.** Set site-wide with `User-agent: __usage_ai-training` in robots.txt, or per page with `ai-training:disallow`.
- **Grounding** (using your page in Copilot and Bing AI answers) is set **per page only**:
  - meta tag: `<meta name="Bingbot" content="ai-grounding:disallow">`
  - HTTP header: `X-Robots-Tag: Bingbot: ai-grounding:disallow`
  - a further value, `ai-grounding:disallowextended`
  - a "Limited Grounding" option covers Microsoft's own products but not third-party grounding services (seroundtable summary).
- **Dates:**
  - 2026-12-15: temporary grounding settings open in Bing Webmaster Tools for sites that use NoArchive or NoCache.
  - 2027-02-01: Bing starts honouring the new preferences as it crawls.
  - 2027-03-01: NoArchive and NoCache "will no longer be read as a preference for training or grounding".
  - 2027-09-30: the temporary settings expire.
- **Interim behaviour.** Until then, Bing's guidelines (updated Feb 2026) say NOARCHIVE keeps content out of Copilot answers and grounding, and NOCACHE limits Copilot to the URL, title and snippet. OBSERVED (SEJ summary of the guidelines; Bing's own help pages would not render for me).
- **Allow does not override a block.** An Allow preference "does not override a robots.txt rule blocking Bingbot".

### 1.5 Who ignores robots.txt: independent evidence

- **Cloudflare on Perplexity (2025-08-04)** [CF-pplx]. OBSERVED; Cloudflare is a vendor with a commercial stake.
  - **Method.** Cloudflare registered fresh domains that were not indexed and had robots.txt set to `Disallow: /`. Perplexity still answered questions about their content.
  - **What it saw.** When blocked, Perplexity switched to an undeclared Chrome-on-macOS user agent, used IPs outside its published ranges, and rotated across ASNs.
  - **Volume.** The declared crawler made ~20–25M requests a day and the stealth crawler ~3–6M, across "tens of thousands of domains".
  - **Cloudflare's response.** It **delisted Perplexity as a verified bot**. It also added the stealth crawler's signatures to the managed AI-crawler block rule, which is available on free plans too.
  - **Control case.** ChatGPT-User fetched robots.txt, stopped when disallowed, and did not evade a block page.
  - **Perplexity's reply.** Perplexity said the bot in Cloudflare's image wasn't theirs, and that AI assistants "work fundamentally differently from traditional web crawling" (TechCrunch, 2025-08-04, per search summary).
  - **What happened after.** I found **no** official source saying Perplexity was relisted as verified. Cloudflare's Radar directory returned 403 to my fetch, and Cloudflare's one-year-on post (2026-07-01) does not mention Perplexity. Status is **unknown**; check `radar.cloudflare.com/bots/directory` by hand.
- **Academic study.** "Scrapers selectively respect robots.txt directives", Kim et al., arXiv:2505.21733 (v2 2025-10-23). It covers 130 self-declared bots over 40 days. Bots were less likely to comply with stricter directives, and AI search crawlers "rarely check robots.txt at all". OBSERVED [ARX].
- **By design, these do not promise to obey robots.txt:** user-triggered fetchers from OpenAI, Perplexity, Google, Amazon and Meta. Anthropic's Claude-User is the exception: it documents compliance. VERIFIED per vendor docs above.
- **Bytespider.** The "ignores robots.txt" claim traces mostly to 2023–2024 reporting (Fortune, Oct 2024). I found no controlled study from 2025–26. Weak OBSERVED; treat as unsettled.
- **Crawl volume, Cloudflare Radar 2025 Year in Review** [CF-yir]. OBSERVED.
  - Googlebot made 4.5% of HTML requests; all AI bots together made 4.2%.
  - Crawl-to-referral ratios:
    - Anthropic: up to 500,000:1, then ~25k–100k:1 after May.
    - OpenAI: peaked at 3,700:1.
    - Perplexity: under 200:1 from September.
    - Google: 3–30:1.
  - Training is the "overwhelming majority" of AI crawling. User-action crawling grew more than 21× during 2025.
  - Cloudflare's July 2026 post says "52% of crawler requests are now for AI training as of June 2026" [CF-1yr].
- **Propagation delays.** Vendor-documented times for a robots.txt change to take effect:

  | Vendor | Delay | Label and source |
  |---|---|---|
  | OpenAI | ~24 h | VERIFIED [OAI] |
  | Perplexity | up to 24 h | VERIFIED [PPLX] |
  | Amazon | ~24 h (cache up to 30 days) | VERIFIED [AMZ] |
  | Meta | up to 24 h | VERIFIED [META] |
  | DuckDuckGo | 72 h | VERIFIED [DDG] |
  | Google | cache "up to 24 hours", adjusted by `Cache-Control: max-age` | VERIFIED [G-rspec] |

---

## 2. Cloudflare (Worker plus static assets, proxied custom domain)

### 2.1 How the AI-crawler defaults changed

| Date | What happened | Source and label |
|---|---|---|
| 2025-07-01 | "Content Independence Day". Cloudflare said it was the first infrastructure provider to block AI crawlers by default, with new domains asked at sign-up whether to allow them. Pay Per Crawl was announced | [CF-cid25]; press release seen in search. VERIFIED |
| 2025-09-24 | Content Signals Policy: `search`, `ai-input` and `ai-train` in robots.txt comments and directives. Managed robots.txt defaults to `search=yes, ai-train=no` and leaves `ai-input` blank | [CF-csp] via search summary. VERIFIED |
| 2026-07-01 | "Your site, your rules". New **Search / Agent / Training** categories, available on Free. Plan: from 2026-09-15, block Training and Agent on ad pages for new domains, and block Googlebot, Applebot and Bingbot on sites that block training | [CF-rules]. VERIFIED |
| 2026-08-21 | **Bot Preference Sync** writes your category choices into robots.txt between `# BEGIN/END Cloudflare Bot Preference Sync` markers, **prepended** to your file. On by default for new customers; available Free to Enterprise. Works per category, not per bot | [CF-bps]. VERIFIED |
| 2026-09-15 | Googlebot block dropped. New **Disallow AI Training** option. "Accountable" mixed-use crawlers (Google, Apple, Microsoft) "remain allowed for search", and only **Block** removes them. Amazon, Anthropic, Meta and OpenAI are also "Accountable" because they split search from training. **Block AI Bots and Managed robots.txt are being deprecated** | [CF-mixed]. VERIFIED |
| today (doc 2026-11-02) | New domains: "Search, Agents, and Training use Allow (do not block) by default". Ad-supported sites, if they say so at onboarding, get Training=Disallow and Agent=Block on ad pages | [CF-policies], [CF-mixed]. VERIFIED |

- **Outdated:** "Cloudflare blocks AI crawlers by default on new sites." That is not true for a site that does not declare ad monetisation.
- **What to check on this zone.** Existing zones carry their old settings over:
  - Zones that had Block AI Bots on became Search=Allow, Training=Disallow AI Training, Agent=Block on pages with ads.
  - Zones that had it off became Allow everywhere.

  So look at Security → Settings on **this** zone. HYPOTHESIS that our zone matches either case.
- **Bing caveat.** Until Bing supports the token, "selecting Disallow AI Training will not automatically convey a no-training preference to Bing". VERIFIED [CF-mixed].

### 2.2 Managed robots.txt, Bot Preference Sync and Workers static assets

- **Cloudflare prepends; it does not replace.** If the origin answers `/robots.txt` with 200, Cloudflare prepends its managed block "combining both into a single response". If there is no file, it creates one. Content is added **only when at least one policy is set to Block, Block on pages with ads, or Disallow**. With everything on Allow, nothing is injected. VERIFIED [CF-mrt] (dateModified 2026-11-02).
- **The managed `User-Agent: *` line** in the doc example reads `Content-signal: search=yes, ai-train=no, use=reference`. The example also disallows Amazonbot, Applebot-Extended, Bytespider, CCBot, ClaudeBot, Google-Extended, GPTBot and meta-externalagent. VERIFIED [CF-mrt]. I could not find `use=reference` defined anywhere else; the 2025 policy used `ai-input`. Treat that vocabulary as unstable.
- **Static assets.** The docs never mention Workers static assets. HYPOTHESIS: the prepend happens at the zone edge after the Worker or assets layer answers, so a `robots.txt` in the assets directory will be prepended to like any origin file. **Test it:** `curl -s https://<domain>/robots.txt | head -40` after every settings change, because a prepended `Disallow` for a bot you meant to allow is easy to miss.
- **Group merging.** A prepended block can create two groups for the same user agent, for example Cloudflare's `GPTBot` group plus yours. Google merges groups with the same user agent (spec), but other parsers may take only the first group. HYPOTHESIS. Safer: either turn Sync off and own the file, or leave it on and do not repeat those user agents.
- **Content-Signal.** Content-Signal lines are parsed by nobody major as a directive. Google's robots.txt spec supports only `user-agent`, `allow`, `disallow` and `sitemap` and ignores other fields [G-rspec]. Use them as a declaration, not an enforcement. VERIFIED for Google's handling; the rest is HYPOTHESIS.

### 2.3 Bot Fight Mode, Super Bot Fight Mode and verified bots on Free

- **Bot Fight Mode (Free) cannot be skipped.** It "cannot bypass or skip Bot Fight Mode using WAF custom rules or Page Rules" because it does not run on the Ruleset Engine. It "may challenge API or mobile app traffic". VERIFIED [CF-bfm] (2026-08-03).
- **Verified bots** are historically "excluded from default bot configurations across all plans". To be verified, a bot must be transparent, behave well, **obey robots.txt**, and validate by IP or Web Bot Auth. Since 2026-07-01 **signed agents are part of Verified**, with Direct and Intermediary subtypes. The "AI Search" category is now folded into "Search". VERIFIED [CF-vb] (2026-11-12).
- **Bot Fight Mode can still hurt search crawling.** One documented incident (Aug 2026) reports Bot Fight Mode serving a `cf-mitigated: challenge` interstitial with `noindex,nofollow` to crawlers. Impressions fell from 1,153 to 16, and a control site without Bot Fight Mode was unaffected. OBSERVED, single source, method partly unclear [daily.dev summary of theinfinity.dev].
  - **Recommendation for a marketing site: leave Bot Fight Mode OFF.** Static pages gain little from it, and it is the one bot product you cannot carve exceptions into.
- **Super Bot Fight Mode** needs Pro or higher. VERIFIED [CF-sbfm].
- **OAI-SearchBot, Claude-SearchBot and PerplexityBot are not blocked by default** on a new zone, because Search is Allow. They are categorised as AI Search, which is now Search. VERIFIED [CF-policies], [CF-bots]. PerplexityBot's *verified* status is unknown since the 2025 delisting, so a rule keyed on "verified bot" may treat it differently. HYPOTHESIS.
- **AI Labyrinth** adds hidden `nofollow` honeypot links that are "only seen by bots". Cloudflare says they "do not impact your SEO". It logs crawlers that ignore no-crawl rules and does not block them. Plan is not stated. VERIFIED [CF-lab] (2026-09-17).
- **AI Crawl Control** (formerly AI Audit) is "Available on all plans". It covers monitoring, per-crawler allow/block and **robots.txt compliance tracking**, which flags crawlers violating your directives. Pay Per Crawl is in **closed beta**: an HTTP 402 with a price, or a 200 when the request carries payment intent. VERIFIED [CF-acc] (2026-08-14), [CF-ppc] (2026-07-28).
- **Web Bot Auth** signs requests per RFC 9421: Ed25519 keys, a `Signature-Agent` header, and keys at `/.well-known/http-message-signatures-directory` (drafts `draft-meunier-web-bot-auth-architecture-02`, `-http-message-signatures-directory-03`). It is one of two ways to become Verified. VERIFIED [CF-wba] (2026-10-08). The page does not say which AI vendors sign today.

### 2.4 Markdown for Agents

- **How it works.** With `Accept: text/markdown`, Cloudflare converts **HTML** responses to Markdown at the edge.
- **Plans.** "available to Pro, Business and Enterprise plans, and SSL for SaaS customers". **Free is not listed.**
- **Turning it on.** Dashboard → Agent Readiness → Markdown for Agents, or a Configuration Rule per path or host, or `PATCH .../settings/content_converter`.
- **Headers.**
  - Adds `Vary: Accept`.
  - Keeps the origin's headers, but drops `ETag` and `Last-Modified`.
  - Limit: 6 MiB of decompressed HTML.
  - If the origin sends no `Content-Signal`, Cloudflare **adds `Content-Signal: ai-train=yes, search=yes, ai-input=yes`**. That opts you *in* to training by default, so set your own header if you don't want it.

VERIFIED [CF-md] (2026-11-25).

- **Older figures.** Secondary coverage and older doc versions mention an `x-markdown-tokens` header and a 2 MB limit. The live page mentions neither, so treat `x-markdown-tokens` as **unconfirmed or removed**. OBSERVED (search summaries, Feb 2026) versus VERIFIED (live doc).
- **On our stack (HYPOTHESIS).**
  - It is a zone feature, so on a Pro zone it should convert HTML served by Workers static assets, since they are just the origin response. The doc does not say so.
  - On a **Free** zone it is unavailable. The free equivalent is to ship `.md` twins as static assets and advertise them with a `Link: <…>; rel="alternate"; type="text/markdown"` header via `_headers`.
  - Content negotiation on the same URL would need the Worker (see below), which costs invocations.

### 2.5 Workers static assets: routing, cost, headers and trailing slashes

- **Cost.** "Requests to static assets are free and unlimited." Requests that miss assets, or that match `run_worker_first`, invoke the Worker and are billed as Worker requests. On Free, requests over the limit get a **429 instead of the asset**. VERIFIED [CF-billing] (2026-11-12).
- **Free plan limit.** 100,000 requests a day, reset at 00:00 UTC. When it is exceeded, error 1027, with fail-open or fail-closed per route. Static-asset limits: 20,000 files per version on Free and 100,000 on Paid, 25 MiB per file. VERIFIED [CF-limits] (2026-11-25).
- **`run_worker_first`** takes `true`/`false` or an **array of globs, with `!` negative patterns**:
  - "Negative patterns have precedence over non-negative patterns."
  - Order does not matter.
  - At most 100 entries.
  - Example: `["/api/*", "!/api/docs/*"]`.

  VERIFIED [CF-binding] (2026-11-30). So you can run the Worker only on, say, `/app/*` and keep every marketing page Worker-free.
- **`_headers`** applies **only to static-asset responses**, never to Worker-generated ones. Limits: up to 100 rules, 2,000 characters per line. Default `Cache-Control: public, max-age=0, must-revalidate`; the `ETag` is a hash of the file. `Content-Type` comes from Wrangler's extension-based MIME detection. VERIFIED [CF-headers] (2026-11-12).
  - HYPOTHESIS: `.md` maps to `text/markdown` and `.txt` to `text/plain`, but the doc does not list them, so `curl -I` both after deploy and force them in `_headers` if needed.
  - `Vary: Accept` matters only if the same URL returns different bodies. For static `.md` twins on separate URLs, do **not** add `Vary: Accept`; it only fragments caches.
- **Trailing slashes.** `html_handling` defaults to `auto-trailing-slash` (files without a slash, folders with one). The other modes are `force-`, `drop-` and `none`. **All of these redirects are 307**. VERIFIED [CF-html] (2026-11-30). Google treats 307 like 302, a **weak** canonical signal [G-http].
  - Consequence: point internal links, sitemaps and `rel=canonical` at the final URL form, so Google never depends on the 307. HYPOTHESIS (recommendation).

```
# public/_headers  (applies to static assets only)
/robots.txt
  Content-Type: text/plain; charset=utf-8
  Cache-Control: public, max-age=3600
/llms.txt
  Content-Type: text/plain; charset=utf-8
/*.md
  Content-Type: text/markdown; charset=utf-8
  X-Robots-Tag: noindex
/pricing
  Link: </pricing.md>; rel="alternate"; type="text/markdown"
```

Why `noindex` on the `.md` twins: otherwise Google may index a duplicate of the HTML page. The HTML page should stay canonical. HYPOTHESIS, though Google does honour `X-Robots-Tag` on non-HTML resources [G-robots-meta].

---

## 3. Technical SEO from Google Search Central

All rows below are VERIFIED unless marked; sources are in the last column.

| Topic | What Google says | Source |
|---|---|---|
| robots.txt size | **500 KiB**; content after that is ignored | [G-rspec] |
| robots.txt caching | "generally caches … for up to 24 hours"; may adjust for `Cache-Control: max-age` | [G-rspec] |
| robots.txt 3xx | Follows ≥5 hops, then treats it as 404 | [G-rspec] |
| robots.txt 4xx | Any 4xx **except 429** means no robots.txt, so **everything is allowed** | [G-rspec] |
| robots.txt 5xx (and 429) | Crawling pauses for the first 12 h while Google retries. It may use the last good copy for up to 30 days; after that it depends on whether the site is up | [G-rspec] |
| robots.txt directives | `user-agent`, `allow`, `disallow`, `sitemap` only. **`crawl-delay` is ignored by Google** (Anthropic, You.com and Diffbot honour it; Apple and Amazon do not) | [G-rspec], vendor docs |
| robots.txt matching | One group per crawler: the most specific user agent wins. The longest path rule wins. Ties go to the **least restrictive**. `*` and `$` are supported | [G-rspec] |
| noindex vs robots.txt | A URL disallowed in robots.txt **never shows its noindex**. Keep noindexed pages crawlable | [G-robots-meta] |
| Robots meta | noindex, nofollow, none, nosnippet, max-snippet, max-image-preview, max-video-preview, notranslate, noimageindex, unavailable_after, indexifembedded. **noarchive, nocache and nositelinkssearchbox are ignored**. Meta tags in `<body>` are honoured. In X-Robots-Tag conflicts, the more restrictive rule wins | [G-robots-meta] |
| Snippets and AI | `nosnippet` also blocks use as direct input to AI Overviews and AI Mode | [G-robots-meta], [G-genai] |
| Googlebot fetch size | **First 2 MB** per URL, HTTP response headers included. PDFs get 64 MB. Other crawlers default to 15 MB. Each CSS and JS file has its own counter | [G-2mb] (Gary Illyes, 2026-03-31, updated 2026-10-29) |
| Redirects | 301 and 308 are strong signals; 302 and 307 are weak. Google follows up to 10 hops | [G-http] |
| 4xx | Not indexed, and already-indexed URLs are dropped. **429 is treated like a 5xx** | [G-http] |
| 5xx | Crawling slows; indexed URLs are kept, then "eventually dropped" | [G-http] |
| Soft 404 | A 200 response whose content is an error or empty page. In single-page apps, use a JavaScript redirect to a real 404 URL, or add noindex with JavaScript | [G-http], [G-js] |
| Canonicalization | Redirect (strong), then `rel=canonical` (strong), then sitemap (weak). Use absolute URLs. Prefer HTTPS. **Never canonicalize with robots.txt; avoid noindex for it** | [G-canon] |
| Trailing slash | `/a` and `/a/` are **separate URLs**. Pick one, redirect or canonical the other. A trailing slash is conventional for directories | [G-slash] (2010 post, still live) |
| URLs | Readable words; hyphens not underscores; no `#` fragments for content (use the History API); **paths are case-sensitive**; drop parameters that don't change content | [G-url] |
| Sitemaps | **50,000 URLs or 50 MB** uncompressed per file; use an index file for more. Absolute URLs, UTF-8. **`<priority>` and `<changefreq>` are ignored.** `<lastmod>` is used only if "consistently and verifiably" accurate | [G-sitemap] |
| Sitemap ping | Endpoint deprecated 2023-06-26; it now returns 404. Submit via robots.txt `Sitemap:` or Search Console | [G-ping] |
| Crawl budget | Advanced guide only for sites with **1M+ unique pages changing about weekly**, **10k+ pages changing daily**, or many URLs in "Discovered – currently not indexed". Otherwise an up-to-date sitemap and the Page Indexing report are "adequate". The numbers are "a rough estimate" | [G-budget] |
| JavaScript | Three phases: crawl, render, index. Every 200 page is queued for rendering. SSR or prerender is recommended because "not all bots can run JavaScript". A `noindex` in the initial HTML can stop rendering entirely | [G-js] |
| Links | Only `<a href>` links are reliably crawled. "Every page you care about should have a link from at least one other page". Descriptive anchor text; `rel` values `nofollow`, `ugc`, `sponsored` | [G-links] |
| Pagination | `<a href>` to the next page. **rel=next/prev is no longer used by Google**. Each page canonicalizes to itself, not to page 1. Use `?page=n`, not `#`. Crawlers don't click "load more" | [G-pag] |
| Faceted navigation | Disallow facet URLs in robots.txt, or use fragments. Keep parameter order consistent. Return **404 for empty combinations**. canonical and nofollow are "generally less effective in the long term" | [G-facet] |
| hreflang | HTML, HTTP header or sitemap, treated as equal. **Return links are required** (otherwise ignored). Self-reference; fully-qualified URLs; ISO 639-1 plus optional ISO 3166-1; `x-default`. Google detects language itself, not from `lang` or `hreflang` | [G-hreflang] |
| Helpful content | People-first; Who, How and Why ("Why" may be the most important); trust is the most important part of E-E-A-T; mass AI text "without manual oversight" is low effort; **no preferred word count** | [G-helpful] |
| AI features | Eligibility: indexed, snippet-eligible, and the site included under the Search generative AI setting. "You don't need to create new machine readable files, AI text files, markup, or Markdown"; Google Search ignores llms.txt; no special schema; no need to "break your content into tiny pieces"; "no ideal page length" | [G-aio], changelog 2026-06-15 |

### 3.1 Structured data status, December 2026

- **Rich-result features still in Google's gallery (25):** Article, Breadcrumb, Carousel, Course list, Dataset, Discussion forum, Education Q&A, Employer aggregate rating, Event, Image metadata, Job posting, Local business, Math solver, Movie, Organization, Product, Profile page, Q&A, Recipe, Review snippet, **Software app**, Speakable, Subscription/paywalled content, Vacation rental, Video. VERIFIED [G-gallery].
- **Gone:**
  - **FAQ**: limited to government and health sites in Aug 2023; stopped showing **2026-05-07**; docs removed 2026-06-15. VERIFIED, changelog.
  - **HowTo**: removed in 2023. Absent from the gallery. VERIFIED by absence; the 2023 date is from memory.
  - **Sitelinks search box**: removed 2024-11-29.
  - **Practice problem**: removed 2026-01-06.
  - **Course info, Estimated salary, Learning video, Special announcement, Vehicle listing**: docs removed 2025-09-09.
  - **ClaimReview**: phased out from June 2025.
  - **Dataset**: now only for Dataset Search.

  VERIFIED [G-updates]. Book actions were un-deprecated (Search Engine Land, Nov 2025). OBSERVED.
- **Types that appear inside other features:** BreadcrumbList, Organization, SoftwareApplication ("Software app"), Product and Article/BlogPosting are live. Person appears inside Profile page and Article author. `WebSite` is still used for **site names** (a separate doc, not in the gallery). HYPOTHESIS, as I did not fetch the site-names page.
- **Outdated advice:**
  - "Add FAQ schema for rich results." Dead in Google since May 2026. The markup is harmless, and other engines and AI systems may still read it.
  - "Add schema to get into AI Overviews." Google says there is no special schema for that [G-aio].

### 3.2 Core Web Vitals

- **Thresholds:** LCP within 2.5 s, INP under 200 ms, CLS under 0.1. VERIFIED [G-cwv]. The page I fetched does not mention the 75th-percentile rule. It is still standard in web.dev and CrUX, which I did not fetch.
- **How much they weigh:** "Core Web Vitals are used by our ranking systems", but "There is no single signal". Good scores don't "guarantee that your pages will rank at the top". "Google Search always seeks to show the most relevant content, even if the page experience is sub-par". Chasing "a perfect score just for SEO reasons may not be the best use of your time". Other page-experience aspects "don't directly help your website rank higher". VERIFIED [G-px]. In practice CWV mostly breaks ties.

### 3.3 IndexNow and Bing

- **IndexNow participants:** Amazon, Bing, Naver, Seznam.cz, Yandex and Yep. One submission is shared with all. Up to 10,000 URLs per POST. VERIFIED [INX].
- **Google is not a participant.** Multiple 2026 secondary sources say so, and Google appears nowhere on indexnow.org. OBSERVED and VERIFIED by absence.
- **Bing guidelines (Feb 2026)** added a GEO section ("doesn't guarantee citations"), a "Prompt Injection and AI Manipulation" abuse category, and anti-"artificially engineered language" rules. OBSERVED (SEJ summary; Bing help pages did not render for me).
- Bing's `crawl-delay` support was **not re-verified** in this pass.

---

## 4. Copy-paste robots.txt recipes

All of these assume Cloudflare Bot Preference Sync is **off**, or set so it injects nothing. Otherwise Cloudflare prepends its own groups (§2.2).

**A. Maximum AI visibility while opting out of training.** This is the usual choice for a product that wants AI citations.
```
# Search and answer engines: allowed
User-agent: Googlebot
User-agent: Bingbot
User-agent: OAI-SearchBot
User-agent: ChatGPT-User
User-agent: Claude-SearchBot
User-agent: Claude-User
User-agent: PerplexityBot
User-agent: Perplexity-User
User-agent: Applebot
User-agent: Amzn-SearchBot
User-agent: DuckAssistBot
User-agent: MistralAI-Index
User-agent: MistralAI-User
User-agent: meta-webindexer
Allow: /
Disallow: /app/

# Training: refused
User-agent: GPTBot
User-agent: ClaudeBot
User-agent: Google-Extended
User-agent: Applebot-Extended
User-agent: Amazonbot
User-agent: meta-externalagent
User-agent: CCBot
User-agent: Bytespider
User-agent: MistralAI-Training
User-agent: __usage_ai-training
Disallow: /

User-agent: *
Allow: /
Disallow: /app/

Sitemap: https://<domain>/sitemap.xml
```
What this does:
- You stay in Google and Bing, including AI Overviews, AI Mode and Copilot, and in ChatGPT search, Claude, Perplexity, Apple Siri and Spotlight, Alexa and DuckAssist answers.
- You leave future training sets at OpenAI, Anthropic, Google (Gemini), Apple, Amazon, Meta, Common Crawl, ByteDance and Mistral, plus anyone who adopts the shared token in 2027.
- **Cost: you also leave Gemini app grounding** (Google-Extended), and **Amazonbot-fed** Amazon features.
- Because Applebot falls back to Googlebot rules, naming Applebot explicitly is belt-and-braces.
- Groups with several `User-agent` lines are valid in Google's spec.
- `Disallow: /app/` only works for crawlers that obey it; user fetchers may ignore it.

**B. Allow everything.** This maximises presence in model knowledge as well.
```
User-agent: *
Allow: /
Sitemap: https://<domain>/sitemap.xml
```
What this does: every crawler that obeys robots.txt may index and train. For a young brand that wants models to "know" it, this is defensible. Being in training data is the only way to appear in answers that don't use search. HYPOTHESIS; this is a strategy call, not a fact.

**C. Out of Google's AI answers but still in Google Search.** robots.txt cannot do this. Use Search Console → Settings → Search generative AI, or `nosnippet` and `max-snippet` (which also kills normal snippets). VERIFIED [G-sgai], [G-genai].

**D. Out of Gemini app answers only.**
```
User-agent: Google-Extended
Disallow: /
```
What this does: no Gemini training and no Gemini app grounding. Search, AI Overviews and AI Mode are unchanged.

**E. Out of ChatGPT search, but OpenAI may still train.**
```
User-agent: OAI-SearchBot
Disallow: /
```
What this does: not shown in ChatGPT search answers, apart from possible bare navigational links. ChatGPT-User may still fetch your page when a user pastes the URL. Takes effect in about 24 h.

**F. Slow down a heavy crawler without blocking it.** Example: `User-agent: ClaudeBot` with `Crawl-delay: 5`. Works for Anthropic, You.com and Diffbot. Ignored by Google, Apple and Amazon. VERIFIED per vendor docs.

**Never do these:**
- Return a 5xx or a 429 for robots.txt. Google stops crawling.
- Put `Disallow` on pages you want de-indexed. Google can't see the `noindex`.
- Rely on robots.txt against Perplexity-User, ChatGPT-User, Google-Agent or meta-externalfetcher. These are documented as possibly ignoring it, so use a WAF rule if it matters.

---

## 5. Recommendations for our stack (HYPOTHESIS unless stated)

1. Keep marketing routes pure static assets. Use `run_worker_first` as an **allow-list** (for example `["/api/*", "/app/*"]`). Every crawler hit on a marketing page is then free and cannot hit the 100k/day limit. With `run_worker_first`, requests over the limit get a 429 instead of the asset, and **Google reads 429 as an overload signal** [CF-billing], [G-http]. That would be a self-inflicted crawl slowdown.
2. Serve `robots.txt`, `sitemap.xml`, `llms.txt` and `*.md` as static files. Pin their Content-Type in `_headers`. Verify with `curl -I` once Cloudflare's prepend behaviour is known (§2.2).
3. Settle Cloudflare zone settings on purpose:
   - Bot Fight Mode **off**.
   - Bot Preference Sync **off**, so robots.txt in git is the single source of truth; or on, with no duplicate groups.
   - AI Crawl Control for analytics (free).
4. Markdown for Agents is not available on Free. Static `.md` twins plus a `Link rel=alternate` header give most of the benefit for no Worker cost. Google says this does nothing for Google Search [G-aio], so its value is only for other agents. That benefit is SPECULATION.
5. Pick one URL form for trailing slashes, and make every internal link, canonical and sitemap entry use it. Cloudflare's own normalisation redirects are 307, a weak signal [CF-html], [G-http].
6. Use `lastmod` only from real content changes, for example git commit time per page, never build time. VERIFIED rationale [G-sitemap].
7. Add Organization, WebSite, BreadcrumbList, SoftwareApplication and Article markup. Skip FAQ and HowTo for Google. They don't help.

---

## Sources (all fetched 2026-12-14 unless marked "search result only")

- **[G-common]** https://developers.google.com/search/docs/crawling-indexing/google-common-crawlers (n/d)
- **[G-ext]** https://developers.google.com/crawling/docs/google-extended (n/d)
- **[G-genai]** https://developers.google.com/search/docs/fundamentals/gen-ai-controls (added 2026-11-24 per changelog)
- **[G-sgai]** https://support.google.com/webmasters/answer/16908024 (worldwide rollout 2026-08-31)
- **[G-blog-oct26]** https://developers.google.com/search/blog/2026/10/ai-training-control (2026-10-30)
- **[G-utf]** https://developers.google.com/crawling/docs/crawlers-fetchers/google-user-triggered-fetchers (n/d)
- **[G-verify]** https://developers.google.com/crawling/docs/crawlers-fetchers/verify-google-requests (n/d)
- **[G-rspec]** https://developers.google.com/crawling/docs/robots-txt/robots-txt-spec (n/d)
- **[G-sitemap]** https://developers.google.com/search/docs/crawling-indexing/sitemaps/build-sitemap (n/d)
- **[G-ping]** https://developers.google.com/search/blog/2023/06/sitemaps-lastmod-ping (2023-06-26; search result only)
- **[G-budget]** https://developers.google.com/crawling/docs/crawl-budget (n/d)
- **[G-http]** https://developers.google.com/search/docs/crawling-indexing/http-network-errors (n/d)
- **[G-canon]** https://developers.google.com/search/docs/crawling-indexing/consolidate-duplicate-urls (n/d)
- **[G-robots-meta]** https://developers.google.com/search/docs/crawling-indexing/robots-meta-tag (n/d; body-tag note 2026-03-24 per changelog)
- **[G-facet]** https://developers.google.com/search/docs/crawling-indexing/crawling-managing-faceted-navigation (n/d)
- **[G-js]** https://developers.google.com/search/docs/crawling-indexing/javascript/javascript-seo-basics (n/d)
- **[G-url]** https://developers.google.com/search/docs/crawling-indexing/url-structure (n/d)
- **[G-slash]** https://developers.google.com/search/blog/2010/04/to-slash-or-not-to-slash (2010; search result only)
- **[G-links]** https://developers.google.com/search/docs/crawling-indexing/links-crawlable (n/d)
- **[G-pag]** https://developers.google.com/search/docs/specialty/ecommerce/pagination-and-incremental-page-loading (n/d)
- **[G-hreflang]** https://developers.google.com/search/docs/specialty/international/localized-versions (n/d)
- **[G-helpful]** https://developers.google.com/search/docs/fundamentals/creating-helpful-content (n/d)
- **[G-aio]** https://developers.google.com/search/docs/fundamentals/ai-optimization-guide (new 2026-05-15; llms.txt note 2026-06-15)
- **[G-gallery]** https://developers.google.com/search/docs/appearance/structured-data/search-gallery (n/d)
- **[G-updates]** https://developers.google.com/search/updates (changelog, read 2026-12-14)
- **[G-nov25]** https://developers.google.com/search/blog/2025/11/update-on-our-efforts (2025-11-05)
- **[G-cwv]** https://developers.google.com/search/docs/appearance/core-web-vitals (n/d)
- **[G-px]** https://developers.google.com/search/docs/appearance/page-experience (n/d)
- **[G-2mb]** https://developers.google.com/search/blog/2026/03/crawler-blog-post (2026-03-31, updated 2026-10-29)
- **[OAI]** https://developers.openai.com/api/docs/bots (n/d; redirected from platform.openai.com/docs/bots)
- **[OAI-oct26]** https://openai.com/index/helping-websites-express-ai-training-preferences/ (2026-10-30)
- **[ANT]** https://support.claude.com/en/articles/8896518-does-anthropic-crawl-data-from-the-web-and-how-can-site-owners-block-the-crawler (2026-11-04)
- **[IETF-kelley]** https://www.ietf.org/archive/id/draft-kelley-aipref-training-preference-signal-00.html (2026-10-30)
- **[PPLX]** https://docs.perplexity.ai/guides/bots (n/d)
- **[APL]** https://support.apple.com/en-us/119829 (2026-09-04)
- **[AMZ]** https://developer.amazon.com/amazonbot (2026-10-26)
- **[META]** https://developers.facebook.com/docs/sharing/webmasters/web-crawlers/ (n/d)
- **[CC]** https://commoncrawl.org/ccbot (n/d)
- **[DDG]** https://duckduckgo.com/duckduckgo-help-pages/results/duckassistbot (n/d)
- **[MIS]** https://docs.mistral.ai/robots (n/d)
- **[COH]** https://docs.cohere.com/docs/cohere-web-crawlers (n/d)
- **[Bing-oct26]** https://blogs.bing.com/search/2026/10/your-content-your-choice-clearer-preferences-for-training-and-grounding/ (2026-10-30)
- Bing secondary sources:
  - https://seroundtable.com/microsoft-bing-ai-controls-42429.html
  - https://searchenginejournal.com/bing-adds-geo-to-official-guidelines-expands-ai-abuse-definitions/568442/ (2026-02-27)
- **[INX]** https://www.indexnow.org/faq (n/d)
- **[CF-pplx]** https://blog.cloudflare.com/perplexity-is-using-stealth-undeclared-crawlers-to-evade-website-no-crawl-directives/ (2025-08-04)
- **[CF-yir]** https://blog.cloudflare.com/radar-2025-year-in-review/ (Dec 2025)
- **[CF-1yr]** https://blog.cloudflare.com/agentic-internet-bot-report/ (2026-07-01)
- **[CF-cid25]** https://blog.cloudflare.com/content-independence-day-no-ai-crawl-without-compensation/ (2025-07-01)
- **[CF-csp]** https://blog.cloudflare.com/content-signals-policy/ (Sept 2025; search result only)
- **[CF-rules]** https://blog.cloudflare.com/content-independence-day-ai-options/ (2026-07-01)
- **[CF-bps]** https://blog.cloudflare.com/bot-preference-sync/ (2026-08-21, updated 2026-09-15)
- **[CF-mixed]** https://blog.cloudflare.com/accountable-mixed-use-ai-crawlers/ (2026-09-15)
- **[CF-policies]** https://developers.cloudflare.com/bots/additional-configurations/block-ai-bots/ (2026-11-02)
- **[CF-mrt]** https://developers.cloudflare.com/bots/additional-configurations/managed-robots-txt/ (2026-11-02)
- **[CF-vb]** https://developers.cloudflare.com/bots/concepts/bot/verified-bots/ (2026-11-12)
- **[CF-bots]** https://developers.cloudflare.com/ai-crawl-control/reference/bots (2026-04-23)
- **[CF-acc]** https://developers.cloudflare.com/ai-crawl-control/ (2026-08-14)
- **[CF-ppc]** https://developers.cloudflare.com/ai-crawl-control/features/pay-per-crawl/what-is-pay-per-crawl/ (2026-07-28)
- **[CF-bfm]** https://developers.cloudflare.com/bots/get-started/bot-fight-mode/ (2026-08-03)
- **[CF-sbfm]** https://developers.cloudflare.com/bots/get-started/super-bot-fight-mode/ (2026-08-03)
- **[CF-lab]** https://developers.cloudflare.com/bots/additional-configurations/ai-labyrinth/ (2026-09-17)
- **[CF-wba]** https://developers.cloudflare.com/bots/reference/bot-verification/web-bot-auth/ (2026-10-08)
- **[CF-md]** https://developers.cloudflare.com/fundamentals/reference/markdown-for-agents/ (2026-11-25)
- **[CF-binding]** https://developers.cloudflare.com/workers/static-assets/binding/ (2026-11-30)
- **[CF-html]** https://developers.cloudflare.com/workers/static-assets/routing/advanced/html-handling/ (2026-11-30)
- **[CF-billing]** https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/ (2026-11-12)
- **[CF-headers]** https://developers.cloudflare.com/workers/static-assets/headers/ (2026-11-12)
- **[CF-limits]** https://developers.cloudflare.com/workers/platform/limits/ (2026-11-25)
- **[ARX]** https://arxiv.org/abs/2505.21733 (v2 2025-10-23)
- Bot Fight Mode incident: https://daily.dev/posts/how-cloudflare-bot-fight-mode-quietly-killed-our-google-rankings-lbdhmurms (2026-08-13)
- Cloudflare's dropped Googlebot plan: https://ppc.land/cloudflare-drops-planned-googlebot-block-for-sites-refusing-ai-training/ (secondary)

**Not verified this pass:**
- Bing help pages (would not render)
- Cloudflare Radar bot directory (403)
- the 75th-percentile CWV rule
- Bytespider official docs (none found)
- YouBot and Diffbot pages (seen only in search snippets)
- whether Markdown for Agents and Managed robots.txt apply to Workers static-asset responses (needs a live curl test)
