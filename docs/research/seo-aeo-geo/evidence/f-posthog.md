# Track F: PostHog on the marketing site (SEO / AEO / GEO measurement)

Fetched: 2026-12-14 (all sources below unless noted). Most posthog.com docs pages show no publish or update date; where a page shows one, it is given.

Labels: **VERIFIED** = stated on the official page I fetched. **OBSERVED** = I measured it or saw it directly (shipped SDK, CDN, search listing) but no doc states it. **HYPOTHESIS** = inferred from verified facts, untested. **SPECULATION** = judgment call.

## TL;DR

- PostHog fits the free tier at the low end of the range (50k pageviews a month, about 150k events). At 500k pageviews a month it lands at about 1.05 to 1.35M events, which is over the 1M free events. That costs about $3 to $18 a month, or $0 if you set a billing limit and accept capped data.
- The **free plan stops ingesting at the free limit** (no surprise bill). Heatmap data is free to ingest. On the free plan, though, heatmaps are limited to 3 URLs and the toolbar is off. Adding a card (pay-as-you-go with $0 billing limits) removes both limits.
- Web analytics has a built-in **AI channel**. It matches `chatgpt.com`, `claude.ai`, `perplexity.ai` and `gemini.google.com` as referrers and `chatgpt`, `claude`, `gemini`, `perplexity` and `copilot` as `utm_source`. You can add custom channel rules, and they take priority over the defaults.
- `cookieless_mode: "always"` keeps the site free of cookies and storage. The tradeoffs: a daily-salted server hash inflates multi-day unique users, there is no GeoIP or bot enrichment, replay and surveys are off, and you should not call `identify()`. That **breaks automatic blog-to-signup person stitching**, so pass attribution through the CTA URL instead.
- The full `posthog-js` is about **136 KB gzip** (observed). The slim build is about **58 KB gzip** (observed, marked experimental). Recorder and surveys lazy-load separately.
- The GSC data-warehouse source **exists** (daily clicks, impressions, CTR and position tables). It is billed as "Sources" rows, with 1M rows a month free.
- Zero-JS option: **Cloudflare Web Analytics** automatic setup injects a beacon script, so it is *not* zero-script on the page. It has no UTM support and no custom events.

---

## 1. Pricing and free tiers (Dec 2026)

Source: https://posthog.com/pricing (no page date). https://posthog.com/product-analytics/pricing, https://posthog.com/web-analytics/pricing and https://posthog.com/docs/session-replay/pricing (no dates).

| Product | Free / month | First paid tier | Label |
|---|---|---|---|
| Product analytics events | 1,000,000 events | $0.0000500/event (1M to 2M), down to $0.0000090 at 250M+ | VERIFIED |
| Web analytics | Same events and price as product analytics ("Product analytics 1,000,000/mo") | same | VERIFIED |
| Session replay (web) | 5,000 recordings (mobile is separate: 2,500) | $0.0050/recording (5k to 15k), down to $0.0015 | VERIFIED |
| Heatmaps | Not priced. The heatmaps doc says "Heatmap data is free to ingest, so it doesn't contribute to your bill." | — | VERIFIED (https://posthog.com/docs/toolbar/heatmaps) |
| Surveys | 1,500 responses | $0.10/response (1,501 to 2,000) | VERIFIED |
| Feature flags (incl. experiments) | 1,000,000 requests | $0.0001/request | VERIFIED |
| Error tracking | 100,000 exceptions | $0.00037/exception | VERIFIED |
| Data warehouse "Sources" | 1M rows, plus "FREE historical" | $0.000015/row (1M to 10M) | VERIFIED |
| Marketing analytics (beta) | "Billed with sources" | — | VERIFIED |

Plans (VERIFIED, pricing page):
- **Free**: no card, 1 project, 1-year retention, community support. "Usage stops at the free tier limits, so you can't be charged by surprise."
- **Pay-as-you-go**: $0 base, the same free tier, 6 projects, 2-year retention, email support. Each product can have its own **billing limit**. At the limit PostHog stops ingesting that product, and data it doesn't ingest isn't billed. Owners get alerts at 80% and 100%.
- Replay retention: Free 1 month, pay-as-you-go 3 months (replay pricing page). VERIFIED.
- Managed reverse proxy: "2 proxies" on Free, 10 on pay-as-you-go (product pricing pages). VERIFIED.

Heatmap specifics (https://posthog.com/docs/toolbar/heatmaps, VERIFIED):
- Free plan: heatmap data is collected "for up to 3 pages that you choose". Viewing heatmaps in the toolbar needs pay-as-you-go. With "Allow all URLs" on pay-as-you-go, every page is captured.
- Capture URLs accept `*` wildcards, e.g. `https://example.com/docs/*`. HYPOTHESIS: one wildcard entry such as `/blog/*` counts as 1 of the 3 free URLs, so a free plan could cover `/`, `/pricing` and `/blog/*`. Untested.
- Heatmaps are **not tied to session replay**. They come from heatmap autocapture (clicks, mouse movement, scroll) plus `$pageview`/`$pageleave`. Replay is only an alternative way to render the page. The clickmap requires autocapture, and the scrollmap requires pageleave events. VERIFIED.

**Recommendation (SPECULATION):** add a card, set every product's billing limit to $0 (or a small cap for analytics), and turn on "Allow all URLs" for heatmaps. You get heatmaps on every page plus the toolbar at no cost, because heatmap ingest is free.

## 2. Web Analytics: what you get, channels, AI referrals, bots

Sources: https://posthog.com/docs/web-analytics, https://posthog.com/docs/data/channel-type, https://posthog.com/docs/web-analytics/bot-detection, https://posthog.com/docs/web-analytics/troubleshooting, https://posthog.com/docs/web-analytics/start-here, https://posthog.com/web-analytics. All are undated.

**Out of the box (VERIFIED):** a pre-built dashboard with visitors, pageviews, sessions, session duration, bounce rate, top paths, entry and exit paths, channels, referrers, UTMs, countries, devices, live users, Core Web Vitals and **conversion goals**. The start-here guide recommends capturing an explicit `user_signed_up` event for the signup goal rather than relying on autocapture. Pre-computed tiles cover up to 90 days, and longer ranges run live.

**Channel types (VERIFIED, /docs/data/channel-type):** there are 20 defaults: Direct, Paid Search/Social/Video/Shopping/Unknown, Cross-Network, Organic Search/Social/Video/Shopping, Affiliate, Referral, Email, Display, SMS, Audio, Push, **AI**, Unknown. Rules run in order, and the first match wins. Order: cross-network → paid (utm_medium cpc/ppc/…, `gclid`, `gad_source`) → Direct → organic types → **AI** → email/SMS/push → affiliate/display/audio → Referral → Unknown.
- The AI channel is defined as "A link from an AI assistant, e.g. ChatGPT, Claude, Gemini, Perplexity, or Copilot." It matches on a `utm_source` known AI source (examples: `chatgpt`, `claude`, `gemini`, `perplexity`, `copilot`) or a `referring_domain` known AI source (examples: `chatgpt.com`, `claude.ai`, `perplexity.ai`, `gemini.google.com`). VERIFIED.
- `copilot.microsoft.com` as a *referring domain* is not in the doc's examples. The full list lives in the linked `channel_definitions.json` in the PostHog repo, which I did not fetch. HYPOTHESIS: it is included. Check it in the UI, and add a custom rule if it isn't.
- **AI before Referral matters.** `chatgpt.com?utm_source=chatgpt.com` links (ChatGPT appends UTMs) land in AI, not Referral. HYPOTHESIS that ChatGPT's appended value matches; the doc lists `chatgpt` as an example value.
- **Custom channel types:** Project settings → Web analytics (`/settings/project-web-analytics`). "Your custom channel types will take priority over the default channel types." The doc doesn't describe the rule syntax beyond a UI screenshot. VERIFIED.
- The channel is computed per **session**, from the entry URL's UTMs, the referrer and click IDs. It is exposed as session property `$channel_type`, alongside `$entry_referring_domain`, `$entry_utm_*`, `$entry_pathname` and `$is_bounce` (https://posthog.com/docs/data/sessions). VERIFIED.
- Missing referrers become **Direct**: app-opened links, `rel=noreferrer`, privacy tools (troubleshooting page). VERIFIED. AI mobile apps often strip referrers, which is consistent with Clarity's note that hidden sources "might appear as Direct" (https://learn.microsoft.com/en-us/clarity/insights/ai-channel-group, ms.date 2025-09-23). So **add UTMs to every link you control** that AI tools might cite (llms.txt, docs, MCP outputs). SPECULATION.

**UTM and referrer properties:** events carry `$referrer`/`$referring_domain`. Sessions carry `$entry_*`, and events carry `$session_entry_url`, `$session_entry_referrer` and `$session_entry_utm_*` (sessions doc). Persons carry first-touch `$initial_referrer`, `$initial_referring_domain`, `$initial_utm_source/medium/campaign/content`, `$initial_current_url` and `$initial_pathname` (https://posthog.com/docs/product-analytics/person-properties). VERIFIED.

**Bots (VERIFIED):**
- The JS SDK **blocks known bots and crawlers client-side by default**. `opt_out_useragent_filter: true` captures them instead, and `custom_blocked_useragents` adds patterns (troubleshooting page).
- Query-time classification uses the user agent plus published crawler IP ranges (Google, OpenAI, Microsoft, Apple, Perplexity, Ahrefs). It exposes the virtual properties `$virt_is_bot`, `$virt_traffic_type`, `$virt_traffic_category`, `$virt_bot_name` and `$virt_bot_operator`, and custom bot rules live in project settings (bot-detection page).
- "Most crawlers and AI agents don't run JavaScript, so they don't send client-side pageviews." To measure AI **crawlers** (GPTBot, ClaudeBot, PerplexityBot), forward HTTP logs as `$http_log` events from an edge worker (Cloudflare Worker is named) with `$raw_user_agent`, `$current_url` and `status_code`. Use anonymous person processing for that volume.
- HYPOTHESIS: logging every crawler hit from the Worker would cost both Worker CPU and PostHog events. Sample it, or log only known AI-bot UAs. That gives a free-tier-friendly "which pages AI crawlers fetch" report.
- Bots and cookieless: in cookieless server-hash mode, bot detection and GeoIP **do not** enrich events (cookieless tutorial). VERIFIED.

## 3. Heatmaps

Source: https://posthog.com/docs/toolbar/heatmaps (undated), https://posthog.com/docs/product-analytics/autocapture (undated), https://posthog.com/docs/libraries/js/1.x.x.md (PostHogConfig reference).

- **Three views (VERIFIED):** *Heatmap* (mouse movement, clicks, dead clicks, rageclicks, by coordinates), *Scrollmap* (from `$pageview` + `$pageleave` data), *Clickmap* (element-anchored, from `$autocapture`, with a 7-day click count; rageclick = 3 clicks within 30 px in 1 s).
- **Setup:** enable heatmaps in project settings or in config. The heatmaps doc still says `enable_heatmaps`, but the JS reference marks `enable_heatmaps` **deprecated, use `capture_heatmaps`** (`boolean | HeatmapConfig`, default `undefined` = project setting). VERIFIED that the two docs disagree; use `capture_heatmaps`.
- Heatmap autocapture "No additional events are created" (autocapture doc), so heatmap data is free. Dead-click *coordinates* for heatmaps are free too. `capture_dead_clicks` creates billable events (autocapture doc). VERIFIED.
- **Scroll depth:** OBSERVED in the shipped SDK (`eu-assets.i.posthog.com/static/array.js`): `$pageleave` carries `$prev_pageview_max_scroll_percentage`, `$prev_pageview_max_content_percentage`, `$prev_pageview_duration` and related keys. Use these for a "75% scroll" insight. The official scroll-depth tutorial (https://posthog.com/tutorials/scroll-depth, dated Apr 13, 2023) shows a manual approach and predates these properties. HYPOTHESIS: the `$prev_pageview_*` properties are populated on the next `$pageview` or the `$pageleave`.
- **Rendering:** the in-app viewer iframes your page and needs `frame-ancestors 'self' https://eu.posthog.com`. If that fails, it falls back to a screenshot via Browserless (PostHog WAF IPs listed for EU: 3.75.65.221, 18.197.246.42, 3.120.223.253, 3.40.9.80/28) or to a session-recording snapshot. VERIFIED.
- **Static sites vs SPAs:** a static Astro MPA is the easy case. Each URL is a real page, and wildcards merge `/blog/*`. HYPOTHESIS: the fixed-element detection and viewport tolerance options handle sticky headers.
- **Privacy:** heatmap data is coordinates, not text. Autocapture text can be suppressed with `mask_all_text: true` and `mask_all_element_attributes: true` (VERIFIED, JS reference) and `ph-no-capture` on elements.
- **Retention:** not stated on the heatmaps page. HYPOTHESIS: it follows plan data retention (1 year free, 2 years pay-as-you-go).
- **Without replay:** yes. Replay is only one optional way to render the background. VERIFIED.

## 4. Cookieless and privacy modes

Sources: https://posthog.com/tutorials/cookieless-tracking (byline Joe Black, Robbie Coomber, Aug 27, 2025; code shows `defaults: "2026-08-30"`, so it was updated since), https://posthog.com/docs/libraries/js/1.x.x.md, https://posthog.com/docs/privacy/data-collection, https://posthog.com/docs/privacy/gdpr-compliance.

**Prerequisite:** Settings → Project → Web analytics → **Enable cookieless tracking**. VERIFIED.

| Option | What it does | Label |
|---|---|---|
| `cookieless_mode: "always"` | "PostHog never stores data in cookies or local/session storage". Ignores opt-in/out. You "should avoid calling identify()", since a persistent ID is personal data. Set `person_profiles: 'never'` to no-op identify. `alias()` is dropped. | VERIFIED |
| `cookieless_mode: "on_reject"` | No storage until consent. Consent → full tracking. Reject → cookieless hash counting. Wired via `get_explicit_consent_status()`, `opt_in_capturing()` and `opt_out_capturing()`. | VERIFIED |
| `persistence: "memory"` | One of `localStorage`, `cookie`, `memory`, `localStorage+cookie` (default) and `sessionStorage`. Memory keeps IDs for the page lifetime only. | VERIFIED (type list); behaviour per page load is HYPOTHESIS |
| `disable_persistence: true` | Stops saving to the browser and deletes earlier data. `disable_cookie` is **deprecated** in favour of this. | VERIFIED |
| `respect_dnt: true` | With `on_reject`, a DNT browser is treated as opted out, so cookieless events are captured straight away. | VERIFIED (data-collection page) |
| `ip` config | **Deprecated, no effect.** Use the project "Discard IP data" setting. EU organizations default IP capture to **disabled**. GeoIP still runs *before* the IP is dropped, unless you disable the GeoIP transformation or set `$geoip_disable`. | VERIFIED |

**How the cookieless ID works (VERIFIED):** `hash(team_id, daily_salt, ip_address, user_agent, hostname)`. The salt changes daily and is deleted after processing. Limitations listed by PostHog:
- Multi-day uniques are inflated: a 7-day visitor counts as 7.
- Hash collisions: same NAT and same browser build.
- Replay and surveys are disabled without consent.
- Flags load slower (no cache).
- No GeoIP and no bot-detection enrichment; the world map is empty.

**Vendor's position on banners (VERIFIED, and this is PostHog's position, not legal advice):**
- The cookieless tutorial says that with `"always"` you can "delete your cookie banner". It says that while IP and UA are personal data, "the hash is not considered Personal Data".
- The GDPR page says that if you use PostHog **with cookies** on logged-out pages, "you should also use a cookie banner". It recommends PostHog Cloud EU (Frankfurt). It says "This guide is not legal advice".

Third-party commentary I saw in search results disputes the "no banner" reading. That is SPECULATION territory; get counsel.

**EU cloud (VERIFIED):** ingestion at `eu.i.posthog.com`, assets at `eu-assets.i.posthog.com`, app/toolbar at `eu.posthog.com` (CSP doc and Cloudflare proxy doc). The GDPR doc names Frankfurt hosting. The managed reverse proxy routes via Cloudflare, which is listed as a subprocessor (managed proxy doc).

**Cloudflare Web Analytics as the "no PostHog" option** (https://developers.cloudflare.com/web-analytics/get-started/ updated Dec 9, 2026; FAQ updated Jul 14, 2026; data-origin page updated Apr 17, 2026):
- It is **not zero-script.** For proxied sites, automatic setup (on by default) **injects** a beacon `static.cloudflareinsights.com/beacon.min.js` into valid HTML and reports to your own `/cdn-cgi/rum`. Injection fails if responses send `Cache-Control: public, no-transform`. VERIFIED.
- Options include "Enable, excluding visitor data in the EU". VERIFIED.
- Limits: no UTM support ("Not yet"), no custom events ("Not yet"), 6-month data access, unsampled for 7 days and then aggregated to about 10%, soft limit of 10 sites. CSP needs `script-src https://static.cloudflareinsights.com/beacon.min.js` + `connect-src 'self'`. VERIFIED.
- "Cloudflare does not track individual end users". VERIFIED.
- The FAQ entry on Workers says RUM "operates exclusively on the initial client request" and cannot measure Worker subrequests. HYPOTHESIS: a Worker-served static asset HTML response on a proxied custom domain *is* the initial client request, so injection should work. Verify by checking for the injected `<script>` in production HTML.
- No funnels, no heatmaps, no AI channel. It is fine as a privacy baseline. It cannot measure blog → signup.

## 5. First-party reverse proxy through the existing Worker

Sources: https://posthog.com/docs/advanced/proxy/cloudflare (undated), https://posthog.com/docs/advanced/proxy/managed-reverse-proxy (undated), https://posthog.com/docs/advanced/content-security-policy (undated), https://developers.cloudflare.com/workers/static-assets/binding/ (updated Nov 30, 2026), https://developers.cloudflare.com/workers/platform/pricing/ (updated Dec 8, 2026).

**PostHog's Worker (VERIFIED, EU tab):**
- `API_HOST = "eu.i.posthog.com"` and `ASSET_HOST = "eu-assets.i.posthog.com"`.
- Paths starting `/static/` or `/array/` go to the asset host and are cached with `caches.default`. Everything else goes to the API host.
- It deletes `cookie`, keeps `Authorization` only if it matches `^Bearer ph[csx]_`, sets `X-Forwarded-For` from `CF-Connecting-IP`, and buffers the body with `arrayBuffer()`.
- SDK settings: `api_host: 'https://<your proxy>'`, `ui_host: 'https://eu.posthog.com'`. `ui_host` "must point to PostHog's actual domain" for the toolbar.
- Naming: "Don't use obvious path names like /analytics, /tracking, /telemetry, or /posthog". Avoid `tracking`, `analytics`, `posthog`, `telemetry` and `ph` in subdomains. `*.workers.dev` is blocked by ad blockers.
- Cloudflare free-plan limits: 10 MB request and 50 MB response. Replay messages can reach 64 MB.

**Path on the same host (`/` + `/app` Worker):** PostHog's doc only shows a **subdomain** setup.
- HYPOTHESIS: the same code works under a path prefix. Mount it at a neutral prefix (e.g. `/_r/*`, not `/ingest`, which ad-block lists commonly target; that last point is SPECULATION). Strip the prefix before forwarding, add that prefix to `assets.run_worker_first`, and set `api_host: 'https://<site>/_r'`.
- `run_worker_first` is VERIFIED to force Worker invocation for matching requests. Static-asset requests are otherwise "free and unlimited" (Workers pricing, footnote 3). Workers Free plan = **100,000 requests/day**, and the PostHog doc warns that every event batch, flag poll and SDK asset request counts.
- Estimate (HYPOTHESIS): about 3 to 5 proxied requests per pageview (config/`array` fetch, `/flags`, 1 to 3 batched event POSTs, `$pageleave` beacon). 500k pageviews a month ≈ 16.7k a day ≈ 50k to 85k Worker requests a day. That fits, but with little headroom on top of the app's own Worker traffic.
- Ways to cut requests: bundle `posthog-js` via npm (no `array.js` fetch), and set `advanced_disable_flags: true` on the marketing site (no `/flags`). The latter disables remote config, so set heatmaps, autocapture and web-vitals options explicitly (VERIFIED in the JS reference).
- **Cheaper alternative:** PostHog's **managed reverse proxy** is "free for all PostHog Cloud users" (2 proxies on Free). It needs a neutral subdomain CNAME set to **grey-cloud (DNS only)** in Cloudflare. It costs no Worker invocations, but it isn't the same origin (it's a subdomain). VERIFIED. The managed proxy doc says a proxy typically raises capture "by 10-30%".

**CSP (VERIFIED, CSP doc):**
- Direct to PostHog: `script-src 'self' https://*.posthog.com; connect-src 'self' https://*.posthog.com; worker-src 'self' blob: data:`. From posthog-js 1.451.0, config is fetched as JSON from the assets domain, so `connect-src` must allow it.
- Behind a reverse proxy: "ensure this domain is permitted rather than PostHog ones". On the same origin, `'self'` covers it.
- The toolbar needs extra `img-src`/`style-src`/`font-src`/`media-src` for `*.posthog.com`. Heatmap iframe rendering needs `frame-ancestors 'self' https://*.posthog.com` (or `https://eu.posthog.com`).
- Nonce support: `prepare_external_dependency_script`/`_stylesheet`. Bare-minimum CSP: bundle everything and allow only `connect-src`; this doesn't work with the toolbar.

## 6. Identity across `/` and `/app` (same origin)

Sources: https://posthog.com/docs/product-analytics/identify, https://posthog.com/docs/data/persons, https://posthog.com/docs/product-analytics/person-properties, https://posthog.com/docs/data/sessions (all undated).

- **With normal persistence** (`localStorage+cookie`): the anonymous ID is stored locally. `localStorage` and cookies are shared by every path on one origin. HYPOTHESIS, though standard browser behaviour: the same `distinct_id` and `$session_id` carry from `/blog/x` into `/app` if the app loads posthog-js with the same project token. On signup, `identify(userId)` merges the anonymous person (VERIFIED: "Merges the anonymous events with the identified user"). Persons keep first-touch `$initial_referring_domain`, `$initial_utm_*` and `$initial_current_url`/`$initial_pathname`, and the docs say initial UTMs/referrers are tracked "across anonymous and identified users" (VERIFIED). OBSERVED: the SDK keeps an `$initial_person_info` record and sends it with `$set_once`, which is how `person_profiles: 'identified_only'` (default) still gets first-touch data at identify.
- **Server-side signup events:** pass the browser's IDs to the server. Use `tracing_headers: ['<api host>']`, which attaches distinct ID and session ID headers, or send `posthog.get_session_id()` and set `$session_id` on the server event (VERIFIED, sessions doc). Then `signed_up` captured by the Go server joins the same person and session.
- **With `cookieless_mode: "always"`:** the browser has no stored ID, and PostHog says to avoid `identify()`. The daily hash is per hostname. HYPOTHESIS: same-day blog and app pages on one host would produce the same hashed ID *if the app were also cookieless*. The app uses identified users, so stitching is unreliable. **Recommended pattern (SPECULATION):**
  - Marketing site stays cookieless.
  - Every CTA to `/app/signup` carries `?src=<channel>&from=<pathname>`. Optionally add the session's `$channel_type`/`$entry_referring_domain`; these are available to the page only via the CTA's own context, so compute them client-side from `document.referrer` + UTMs.
  - The app stores these once as person properties at signup (`setPersonProperties({}, {signup_from_path, signup_src})`, `$set_once`).
  - You get page-level and channel-level attribution without any marketing-site storage.
- **Funnel (both modes):** step 1 `$pageview` where `$pathname` matches `/blog/%`, step 2 `cta_clicked` or `$pageview` `/app/signup`, step 3 `signed_up` (server), step 4 `item_saved`. In cookieless mode, steps 1 and 2 link within the day's hash only. Measure 1→2 on the site and 2→4 in the app keyed by `signup_from_path`. HYPOTHESIS.

## 7. SEO-specific uses

- **Google Search Console source: exists.** VERIFIED at https://posthog.com/docs/data-warehouse/sources/google-search-console (undated). Connect with a Google account that has read access to a verified property; one source per property. Tables: `search_analytics_by_date`, `_by_query`, `_by_page`, `_by_country`, `_by_device`, `_by_query_page`, `_by_search_appearance`, plus combos, hourly (Google keeps 10 days of hourly data), `sites`, `sitemaps`, `sitemap_contents`. Daily sync. Billed as Sources rows (1M free per month, "FREE historical", per the pricing page). The page doesn't state beta status or backfill depth. The search listing also showed PostHog source pages for **DataForSEO** and **Google PageSpeed Insights** (OBSERVED in search results only; not fetched).
  - Use: join `search_analytics_by_page.page` to `$pageview` `$current_url` in SQL insights to get impressions → clicks → on-site engagement → signups per URL. HYPOTHESIS.
- **Web vitals:** VERIFIED at https://posthog.com/docs/web-analytics/web-vitals. FCP, LCP, INP and CLS are sent as `$web_vitals` events. Enable them in the "Web vitals autocapture" project setting, or via `capture_performance`. You can restrict metrics with `web_vitals_allowed_metrics`. They are **billed as events, estimated at about 30% of `$pageview` volume**, and can be sampled with `sampleByEvent(['$web_vitals'], 0.5)` from `posthog-js/customizations` in `before_send`. They need posthog-js ≥ 1.141.2. The autocapture doc's summary still lists "first input delay"; the web-vitals page lists INP.
- **Pageview modes:** `capture_pageview` accepts `true` or `'history_change'`. `'history_change'` is the default with `defaults ≥ '2025-05-24'` and also captures SPA pathname changes. `capture_pageleave` defaults to `'if_capture_pageview'`. VERIFIED. For a static Astro MPA, `true` is enough. Use `'history_change'` only if Astro's client router (view transitions) is on. HYPOTHESIS.
- **Outbound links, CTAs, copy:**
  - Autocapture records clicks with element text and href, filterable by "href target" (VERIFIED). That is enough for outbound clicks and CTA CTR if autocapture is on.
  - `capture_copied_text: true` logs copy/cut as a clipboard autocapture event with `$selected_content` (VERIFIED). Keep it off; it could capture whatever text people copy.
  - Prefer explicit `posthog.capture('cta_clicked', {cta, from})`, `('waitlist_submitted')` and `('link_copied')`, which survive redesigns. PostHog itself recommends explicit events for conversion goals (VERIFIED, start-here).
- **404s:** no built-in 404 event. On the Astro 404 page, capture `page_not_found` with `{path: location.pathname, referrer: document.referrer}`. HYPOTHESIS/standard practice.
- **Templates:** a "Website traffic dashboard" template exists (https://posthog.com/templates/website-dashboard, seen in search only). I found no AI-referral or SEO-specific template. Build one and save it as a template (OBSERVED via search; the dashboards doc says any dashboard can be saved as a template).
- **Insights to create** (all HYPOTHESIS on exact UI):
  1. Organic landing pages: Trends `$pageview`, filter session `$channel_type = Organic Search`, breakdown `$entry_pathname`.
  2. AI referral sessions: Trends unique sessions, `$channel_type = AI`, breakdown `$entry_referring_domain`, then the same by `$entry_pathname`.
  3. Blog 75% scroll: Trends `$pageleave` where `$prev_pageview_pathname` matches `/blog/%` and `$prev_pageview_max_scroll_percentage ≥ 0.75` (OBSERVED property name; the value scale 0 to 1 vs 0 to 100 is unverified), as a ratio to `$pageleave` total.
  4. CTA CTR: formula `cta_clicked / $pageview` by `$pathname`.
  5. Time on page: median `$prev_pageview_duration` on `$pageleave` by `$prev_pageview_pathname`.
  6. Funnel from section 6.
  7. AI crawler hits (if logging `$http_log`): breakdown `$virt_bot_name` by `$pathname`.

## 8. Performance and bundle size

OBSERVED on 2026-12-14 (curl + `gzip -9`; latest npm `posthog-js` = **1.458.10**):

| File | Raw | gzip |
|---|---|---|
| `eu-assets…/static/array.js` (full SDK loaded by snippet) | 419 KB | **136 KB** |
| npm `dist/module.js` | 423 KB | 138 KB |
| npm `dist/module.slim.js` | 170 KB | **58 KB** |
| lazy `posthog-recorder.js` (replay) | 262 KB | 82 KB |
| lazy `surveys.js` | 157 KB | 52 KB |
| lazy `dead-clicks-autocapture.js` | 28 KB | 10 KB |
| lazy `web-vitals.js` | 11 KB | 4 KB |

- The snippet loads `array.js` with `async = true` (VERIFIED in the install snippet, https://posthog.com/docs/libraries/js). Replay and surveys are lazy-loaded from the CDN or proxy. `disable_external_dependency_loading: true` stops all lazy script loads (VERIFIED). `external_scripts_inject_target` defaults to `'head'` from `defaults '2026-01-30'` (VERIFIED).
- The slim bundle (`posthog-js/dist/module.slim` + `__extensionClasses` from `posthog-js/dist/extension-bundles`) is "currently experimental" (VERIFIED).
- **Lighthouse (SPECULATION):** a 136 KB-gzip script, even async, will likely show as "reduce unused JavaScript" and add main-thread parse time on mobile. That may drop the Performance score below 100, though LCP and CLS should be unaffected. To keep 100:
  - Load PostHog after `load` via `requestIdleCallback` (dynamic `import()` of the slim build).
  - Disable replay, surveys and web experiments (`disable_surveys`, `disable_session_recording`, `disable_web_experiments` default `true`).
  - Re-run Lighthouse on a blog page before merging.
  - Tradeoff: idle-loading can miss very fast bounces' `$pageview`.

## 9. Session replay on the marketing site

Sources: https://posthog.com/docs/session-replay/pricing, https://posthog.com/docs/session-replay/how-to-control-which-sessions-you-record, https://posthog.com/docs/session-replay/privacy (undated).

- 5,000 web recordings a month free. Retention is 1 month free and 3 months on pay-as-you-go. VERIFIED.
- Masking defaults: **all inputs masked**; general text **not** masked (use `maskTextSelector: "*"` to mask all). Masking runs in the browser, so masked data never leaves it. VERIFIED.
- Controls: "trigger groups" (posthog-js ≥ 1.369.0), each with URL triggers, event triggers, a feature flag, its own **sample rate** and **minimum duration**, and ANY/ALL matching. Billing limits stop recording at the cap. VERIFIED.
- Cookieless "always" disables replay entirely. VERIFIED.
- **Recommendation (SPECULATION):** leave replay **off** initially. Heatmaps and scrollmaps answer most marketing-page questions for free. If needed later: URL trigger `/`, `/pricing`, `/blog/*`; sample 10 to 20%; minimum 5 to 10 s; `maskTextSelector` off (public content); keep it under 5k/month. Keep it OFF in `/app`. Set `disable_session_recording: true` in the app's init so a project-level toggle can't turn it on there (VERIFIED: recording needs both config and project setting to allow it).

## 10. Recommended minimal setup

**Choose a mode (SPECULATION):**
- **A. Cookieless (keeps today's "no cookies" stance):** use `cookieless_mode: "always"`, with attribution through CTA query params. You lose replay, surveys, GeoIP/world map, bot enrichment, and true multi-day uniques.
- **B. Consent banner + `on_reject`:** this keeps full person stitching for consenting users, but it adds a banner, which goes against the current stance. A is the better fit for the current stance.

**Config (mode A, bundled slim build via same-origin proxy).** HYPOTHESIS for the slim extension names other than the two shown in docs; verify against `posthog-js/dist/extension-bundles` exports.

```js
// marketing site only; load on idle
import posthog from 'posthog-js/dist/module.slim'
import { AnalyticsExtensions } from 'posthog-js/dist/extension-bundles'

posthog.init(PUBLIC_POSTHOG_TOKEN, {
  api_host: 'https://<site>/_r',          // same-origin Worker path (or managed-proxy subdomain)
  ui_host: 'https://eu.posthog.com',
  defaults: '2026-08-30',
  cookieless_mode: 'always',              // needs project setting "Enable cookieless tracking"
  person_profiles: 'never',               // identify() becomes a no-op on the marketing site
  capture_pageview: true,                 // static MPA; 'history_change' if client router is used
  capture_pageleave: true,                // scrollmap, scroll depth, time on page
  autocapture: { url_allowlist: [/^https:\/\/<site>\/(?!app)/] },  // clickmap + CTA/outbound; excludes /app
  capture_heatmaps: true,                 // free ingest
  capture_dead_clicks: false,             // billable events; heatmap still gets dead-click coords
  capture_performance: { web_vitals: true }, // ~30% of pageviews; sample in before_send if needed
  capture_copied_text: false,
  mask_all_text: true,                    // autocapture element text off; use explicit events
  disable_session_recording: true,
  disable_surveys: true,
  advanced_disable_flags: true,           // no /flags call; remote config off, so options above are explicit
  __extensionClasses: { ...AnalyticsExtensions },
})
```

Project settings:
- EU project
- "Discard IP data" on (the EU default), or keep GeoIP and disable it with the GeoIP transformation off
- cookieless tracking on
- custom channel rule for any AI domain missing from defaults (e.g. `copilot.microsoft.com`, `chat.mistral.ai`), checked in UI
- heatmap URLs "Allow all" (pay-as-you-go, $0 limit)
- bot filters default
- billing limits on every product

Notes on the config:
- `mask_all_text: true` removes element text from autocapture, so CTA clicks show as anonymous `a` elements. If CTA labels matter, prefer explicit `cta_clicked` with a `cta` property, or leave `mask_all_text` off (public marketing copy only). SPECULATION.
- The `capture_performance` object shape `{ web_vitals: true }` is HYPOTHESIS. The reference confirms only the `boolean | PerformanceCaptureConfig` type.

**Explicit events:** `cta_clicked {cta, from}`, `waitlist_submitted {from}`, `link_copied {from}`, `page_not_found {path, referrer}`, `outbound_clicked {href}` (if autocapture off). Plus app/server: `signed_up {signup_from_path, signup_src}` ($set_once) and `item_saved`.

**Dashboard "SEO / AEO":** the 7 insights in section 7, plus the GSC-joined table (impressions, clicks, CTR, position per page next to sessions, 75% scroll and CTA CTR) and the built-in Web Analytics dashboard with a `signed_up` conversion goal.

**Volume estimate (HYPOTHESIS; per pageview ≈ 1 `$pageview` + about 0.9 `$pageleave` + 0.3 `$web_vitals` + 0.1 to 0.5 autocapture/custom ≈ 2.3 to 2.7 events):**

| Pageviews/month | Events/month | Fits 1M free? | Cost over free at $0.00005 |
|---|---|---|---|
| 50k | ≈ 115k to 135k | yes | $0 |
| 150k | ≈ 350k to 400k | yes | $0 |
| 400k | ≈ 0.9M to 1.1M | borderline | ≤ $5 |
| 500k | ≈ 1.15M to 1.35M | no | ≈ $8 to $18 |
| 500k, vitals sampled 50%, autocapture off | ≈ 1.05M | just over | ≈ $3 |

The 1,000 to 2,000 post count doesn't matter; volume tracks pageviews. Heatmaps add $0. With a $0 billing limit, ingestion stops at 1M for the rest of the month (VERIFIED behaviour). It is better to set a small cap (e.g. $25) so month-end data isn't lost. SPECULATION.

## Alternatives (brief)

| Tool | Free offer | Heatmaps / replay | AI channel | Cookies | Label / source |
|---|---|---|---|---|---|
| Cloudflare Web Analytics | Free on all plans; 10 sites soft limit; 6-month access | No | No; no UTMs, no custom events | Cookieless; injected beacon | VERIFIED: https://developers.cloudflare.com/web-analytics/faq/ (Jul 14, 2026) |
| Umami Cloud Hobby | $0: 100K events/month, 1 website, 6-month retention (Pro $20: 1M events) | No (not listed) | not checked | Cookieless (not re-verified here) | VERIFIED pricing: https://umami.is/pricing (undated) |
| Plausible CE | Free, self-hosted, AGPL; twice-yearly release; **funnels, user journeys, revenue goals, SSO, sites API not in CE** | No | not checked | "No cookies… no consent banners required" (vendor claim) | VERIFIED: https://plausible.io/self-hosted-web-analytics (modified 2026-12-13) |
| Microsoft Clarity | "free service forever", no traffic limits, no sampling; heatmaps capped at 100k pageviews per heatmap | Yes, both | **Yes**: AIPlatform / PaidAIPlatform (ChatGPT, Claude, Gemini, Copilot, Perplexity) | **Uses cookies; "explicit consent" required in EEA/UK/CH**; Azure storage; third-party script | VERIFIED: https://learn.microsoft.com/en-us/clarity/faq (2026-11-19), …/insights/ai-channel-group (2025-09-23) |
| Matomo | On-premise free download; **AI Assistant channel** (ChatGPT, Copilot, Gemini, Claude, Le Chat, Meta AI, iAsk, Perplexity) from 5.5.0 | Heatmaps are a paid add-on on-prem ("Get add-on"); cookieless supported, replay sets `_pk_hsr` | Yes | Cookieless option | VERIFIED: https://matomo.org/faq/reports/how-to-track-and-analyse-traffic-from-ai-assistants-like-chatgpt-in-matomo-reports (2026-11-16), https://matomo.org/heatmaps/ (2026-11-30) |

Verdict (SPECULATION): PostHog is the best fit. It is already in use, runs in the EU, has a built-in AI channel, free heatmaps, a GSC source, and one person graph with the app. Clarity breaks the no-cookie stance. Cloudflare Web Analytics can't do UTMs, funnels or AI channels.

## Not checked / open

- I did not fetch `channel_definitions.json`, so the full AI domain list (e.g. `copilot.microsoft.com`, `chat.mistral.ai`, `you.com`) is unverified.
- Whether cookieless mode keeps a stable `$session_id` (and so sessions and bounce rate) is not stated on the pages I read.
- Heatmap retention and the free-plan wildcard counting are not stated.
- The `capture_performance` object shape and slim extension bundle names beyond `SessionReplayExtensions`/`AnalyticsExtensions` are unverified.
- Lighthouse impact was not measured; the sizes above are measured, the score impact is a guess.
- The PostHog cookieless tutorial (dated Aug 2025, since edited) is the only official source for the "no banner" claim. It is vendor guidance, not legal advice.
