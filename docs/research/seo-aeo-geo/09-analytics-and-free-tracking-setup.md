# 9. Analytics, heatmaps and free tracking: how to set it up (checked 2026-12-14)

How to track organic search, AI-assistant referrals, AI-crawler visits, on-page behaviour (heatmaps, scroll) and signups, mostly with free tools. Two parts: PostHog on the marketing site, then the free pipeline for everything PostHog cannot see. Source registers: [evidence/f-posthog.md](evidence/f-posthog.md) (PostHog docs, fetched 2026-12-14; its `$prev_pageview_*` scroll properties and SDK sizes were read from the shipped SDK, not the docs) and [evidence/g-free-tracking.md](evidence/g-free-tracking.md). What each metric means and its thresholds: [the dashboard specification](08-measurement-dashboard-spec.md).

Labels: **VERIFIED** (vendor docs), **OBSERVED** (independent source or something we read in shipped code), **HYPOTHESIS**, **SPECULATION**. Nothing here has been built or run against our project.

## 1. Should PostHog be the tool? Yes, with one decision first

PostHog is already the product-analytics, error and feature-flag tool for the app and server (`docs/architecture.md`, "Product analytics, errors and flags"), in the EU cloud region, with session replay off in the app because screens show private saved content. For the marketing site it gives, on the free tier: web analytics with a built-in **AI channel**, heatmaps and scroll maps (free to ingest), funnels into the app, web vitals, and a Search Console source. It beats the alternatives for us: Cloudflare Web Analytics has no UTMs, custom events or heatmaps (and injects a beacon, so it is not zero-script); Microsoft Clarity gives free heatmaps but uses cookies and needs consent in the EEA, UK and Switzerland; Plausible CE has no heatmaps or funnels; Umami's free cloud caps at 100,000 events; Matomo's heatmaps are a paid add-on. VERIFIED on each vendor's page (sources in the evidence file).

**The decision (D-2, answered 2026-12-14): full PostHog with cookies on the marketing site, behind consent.** The site README used to promise no cookies and no third-party scripts; that stance is retired (the README is updated in the code PR). The options that were weighed:

| Option | What it does | Trade-off |
| --- | --- | --- |
| A. Cookieless | `cookieless_mode: "always"`: nothing stored; a daily-salted server hash counts visitors | Keeps the old stance but loses multi-day unique visitors, replay, surveys and `identify()`. Not chosen. |
| **B. Cookies behind consent (chosen)** | Nothing loads or is stored until the visitor accepts; after that, normal persistence, so one ID spans visits and `identify()` at signup merges the blog visit into the account | Needs a consent control, a privacy-policy update and counsel's review; those who decline are invisible except through the `?src=&from=` signup link |
| C. Cloudflare Web Analytics only | Page views and referrers, no script of ours | No UTMs, no events, no funnel, no heatmaps. Not chosen. |

**What a cookie-using setup needs** (also listed in the [README](README.md#what-cookie-analytics-needs)):

1. Consent before any cookie or event, required for visitors in the EEA, UK and Switzerland. A static site cannot see the visitor's country, so show the control to everyone: default off, Accept and Decline equal in weight, and a footer link to change the choice. Use `opt_out_capturing_by_default: true` and `opt_in_capturing()` on accept; keep `cookieless_mode` off.
2. The privacy policy updated in `apps/web` (`/privacy`; the site links to it at `/app/privacy`): name PostHog (EU cloud) for the marketing site, the storage key, the data collected and not collected, retention and how to withdraw.
3. The site README's no-cookies sentence replaced by a description of the consent gate.
4. Counsel reads the wording and the control before launch. PostHog's "cookieless needs no banner" position is the vendor's view and is no longer relied on.
5. The tag never loads under `/app`; the app has its own init.

Note that the script is first-party only if events go through our own host; a subdomain pointing at PostHog's managed proxy counts as ours for ad-blocker purposes but is still a processor to list.

## 2. Project settings (once)

1. Use the existing EU project. A separate project for the marketing site is **not** needed, and one project keeps the person graph shared with the app (PostHog's EU cloud hosts in Frankfurt).
2. Settings, Web analytics: leave cookieless tracking **off** (option B, owner decision), and add a custom channel rule for any AI referrer missing from the defaults. The built-in AI channel matches referrers `chatgpt.com`, `claude.ai`, `perplexity.ai`, `gemini.google.com` and `utm_source` values `chatgpt`, `claude`, `gemini`, `perplexity`, `copilot`; whether `copilot.microsoft.com` is a default referrer is unverified, so test it. Custom rules take priority over the defaults. VERIFIED [PostHog channel types](https://posthog.com/docs/data/channel-type).
3. IP handling: EU projects default to IP capture disabled; confirm "Discard IP data" is on. GeoIP runs before the IP is dropped unless disabled.
4. Billing: add a card (pay-as-you-go) and set every product's billing limit to $0 or a small cap. Pay-as-you-go keeps the same free quotas and, with "Allow all URLs" for heatmaps, unlocks heatmaps on every page and the toolbar view at no cost, because heatmap data is free to ingest. On the free plan without a card, heatmaps cover only 3 chosen URLs and the toolbar view is off. A $0 limit stops ingestion for the rest of the month when the free quota is hit, so a small cap (for example $25) avoids losing month-end data. VERIFIED [PostHog pricing](https://posthog.com/pricing), [heatmaps](https://posthog.com/docs/toolbar/heatmaps).
5. Heatmaps: enable in project settings; capture URLs accept `*` wildcards (for example `/blog/*`); the scroll map needs `$pageleave` events and the click map needs autocapture. Heatmaps work without session replay. VERIFIED [PostHog heatmaps](https://posthog.com/docs/toolbar/heatmaps).
6. Keep session replay **off** on the marketing site at first (heatmaps and scroll maps answer most marketing-page questions), and off in the app. If replay is wanted later: URL triggers on `/`, `/pricing`, `/blog/*`, 10 to 20% sampling, minimum duration 5 to 10 seconds, within the 5,000 free recordings a month. VERIFIED [PostHog session replay](https://posthog.com/docs/session-replay/how-to-control-which-sessions-you-record).

## 3. The snippet (marketing site only)

HYPOTHESIS for exact option names marked below; check each against the installed `posthog-js` version before shipping. The full SDK is about 136 KB gzip and the experimental slim build about 58 KB (measured, OBSERVED); Lighthouse impact was not measured, but the site scores 100 today, so load PostHog on idle and re-run Lighthouse on a blog page before merging.

```js
import posthog from "posthog-js/dist/module.slim";
import { AnalyticsExtensions } from "posthog-js/dist/extension-bundles";

requestIdleCallback(() =>
  posthog.init(PUBLIC_POSTHOG_TOKEN, {
    api_host: "https://<ingest-host>",
    ui_host: "https://eu.posthog.com",
    defaults: "2026-08-30",
    person_profiles: "identified_only",
    opt_out_capturing_by_default: true,
    capture_pageview: true,
    capture_pageleave: true,
    capture_heatmaps: true,
    capture_dead_clicks: false,
    capture_copied_text: false,
    capture_performance: { web_vitals: true },
    autocapture: { url_allowlist: [/^https:\/\/<web-host>\/(?!app)/] },
    mask_all_text: true,
    disable_session_recording: true,
    disable_surveys: true,
    advanced_disable_flags: true,
    __extensionClasses: { ...AnalyticsExtensions },
  }),
);
```

Notes: `capture_performance: { web_vitals: true }` and the slim bundle's extension names are not confirmed in the docs (HYPOTHESIS); the docs confirm `capture_heatmaps` (the older `enable_heatmaps` is deprecated), `cookieless_mode`, `person_profiles`, `capture_pageleave`, `advanced_disable_flags` and the masking options. `advanced_disable_flags` turns off remote config, which is why options are set explicitly here. Use `capture_pageview: "history_change"` only if Astro's client router (view transitions) is on. `mask_all_text` hides element text in autocapture, so use explicit events for call-to-action clicks. Never turn on `capture_copied_text`. The app uses a separate init with replay off and `disable_session_recording: true` so a project toggle cannot enable it there.

**Where events go.**
- **Managed reverse proxy (recommended first):** free on PostHog Cloud (2 proxies on Free); a neutral subdomain CNAME set to **DNS only (grey cloud)** in Cloudflare; costs no Worker invocations; PostHog says proxies typically raise captured events by 10 to 30%. Avoid names containing `analytics`, `tracking`, `telemetry` or `posthog`. VERIFIED [PostHog managed proxy](https://posthog.com/docs/advanced/proxy/managed-reverse-proxy).
- **Same-origin path through our Worker:** PostHog documents its Cloudflare Worker only for a subdomain. A path such as `/_r/*` would work in principle (HYPOTHESIS), but it must be added to `assets.run_worker_first`, so each proxied request is a billed Worker invocation: roughly 3 to 5 per pageview (HYPOTHESIS), against the Free plan's 100,000 a day, with the app's own Worker traffic on top. Over the limit, requests return 429. Only choose this if the first-party path matters more than the quota.
- **CSP:** only `/app/*` carries a CSP today (`apps/edge/build.ts`), so the marketing site needs no CSP change. If one is added later it must allow the ingest host in `connect-src`, and the heatmap viewer needs `frame-ancestors` to allow `https://eu.posthog.com`. VERIFIED [PostHog CSP guide](https://posthog.com/docs/advanced/content-security-policy).

## 4. Attribution: carry the source on the signup link, and identify after consent

Visitors who accept are stitched by the persistent ID and `identify()` at signup. Visitors who decline send nothing, so the signup link still carries the source (SPECULATION, untested):

1. Every call to action to `/app` signup carries `?src=<channel>&from=<pathname>` (for example `from=/blog/find-a-saved-reel`). Compute `<channel>` client-side from the referrer and UTMs.
2. The app saves `signup_from_path` and `signup_src` once as person properties at signup (`$set_once`), and the **server** sends `signed_up` and `item_saved` (the repo already sends core events server-side, so every client counts the same way).
3. Report: blog pageview to `cta_clicked` on the site (same-day hash), and signup to first save in the app keyed by `signup_from_path`. Page-level and channel-level attribution without storing anything on the marketing site.

With consent the anonymous ID is shared across paths on one origin, `identify()` at signup merges it, and first-touch properties (`$initial_referring_domain`, `$initial_utm_*`, `$initial_pathname`) carry over (VERIFIED [PostHog identify](https://posthog.com/docs/product-analytics/identify); the same-origin sharing is standard browser behaviour but untested here).

## 5. Events and properties

| Event | When | Properties |
| --- | --- | --- |
| `$pageview`, `$pageleave` | automatic | `$pageleave` carries `$prev_pageview_max_scroll_percentage` and `$prev_pageview_duration` (read from the shipped SDK; the scale of the scroll value, 0 to 1 or 0 to 100, is unverified) |
| `cta_clicked` | a call-to-action is clicked | `cta`, `from` |
| `waitlist_submitted` | the iPhone waitlist form posts | `from` (never the email) |
| `link_copied` | "Copy link" on a post | `from` |
| `page_not_found` | the 404 page loads | `path`, `referrer` |
| `signed_up`, `item_saved` | server-side, in the app | `signup_from_path`, `signup_src` ($set_once) |
| `$web_vitals` | automatic if enabled | LCP, INP, CLS, FCP; about 30% of pageview volume; sample in `before_send` if needed |

Never send captions, transcripts, notes, search text, item URLs or email addresses in an event (the repo's existing rule for the app applies to the site).

## 6. Insights and dashboard to build

All insight definitions are HYPOTHESIS on the exact UI; the properties exist per the docs.

1. **Organic landing pages:** trend of `$pageview` filtered to session channel type Organic Search, broken down by entry pathname.
2. **AI referral sessions:** unique sessions where channel type is AI, broken down by entry referring domain, then by entry pathname.
3. **Blog 75% scroll:** `$pageleave` on `/blog/%` with max scroll at or above 75%, as a ratio to all `$pageleave` on the same path.
4. **Call-to-action click rate:** `cta_clicked` divided by `$pageview`, by pathname.
5. **Time on page:** median `$prev_pageview_duration` by path.
6. **Funnel:** `$pageview` on `/blog/%`, `cta_clicked`, `signed_up`, `item_saved` (steps 1 to 2 link within the day's hash only).
7. **Dark-AI proxy:** Direct sessions whose entry path is `/blog/%`, not the home page.
8. **Search Console join (below).**

PostHog's built-in Web Analytics dashboard already shows channels, referrers, UTMs, paths, devices, Core Web Vitals and conversion goals; set the signup goal to the server-side `signed_up` event (PostHog recommends explicit events for goals). Save the SEO and AI dashboard as a template.

**Search Console source:** PostHog has a Google Search Console data-warehouse source (daily tables by date, query, page, country, device and combinations; billed as source rows, 1M free a month). Joining `search_analytics_by_page` to `$pageview` URLs gives impressions to clicks to engagement to signups per URL (HYPOTHESIS). VERIFIED [PostHog source docs](https://posthog.com/docs/data-warehouse/sources/google-search-console).

**Bots:** PostHog's SDK drops known bots client-side, and most AI crawlers run no JavaScript anyway, so PostHog will not show AI-crawler visits. Use Cloudflare for those (next section). PostHog can classify server-side `$http_log` events, but feeding it needs a Worker or a Logpush relay, so it is optional. VERIFIED [PostHog bot detection](https://posthog.com/docs/web-analytics/bot-detection).

**Cost:** about 2.3 to 2.7 events per pageview (pageview, pageleave, some web vitals, some custom events; HYPOTHESIS). 50,000 pageviews a month is about 115,000 to 135,000 events, 150,000 about 350,000 to 400,000, 400,000 borderline at about 1M, and 500,000 about 1.15M to 1.35M, which costs about $8 to $18 over the 1M free ($0.00005 an event). The number of posts does not matter; volume follows pageviews.

## 7. Free pipeline for everything PostHog cannot see

| Need | Free method | Setup | Limits and traps |
| --- | --- | --- | --- |
| AI and search **crawler** hits | Cloudflare GraphQL `httpRequestsAdaptiveGroups` filtered by `userAgent_like` and path, pulled weekly by a cron job into the Sheet. VERIFIED [Cloudflare](https://developers.cloudflare.com/ai-crawl-control/reference/graphql-api) (2026-12-09) | 1 to 2 hours | At least 31 days kept on Free; 300 queries per 5 minutes; referrer filter and bot-detection IDs are not on Free |
| Raw per-request bot log | **Logpush** `http_requests` to R2: available on Free since 2026-09-30, first 25 GB a month included, then $0.03 a GB. VERIFIED [Cloudflare changelog](https://developers.cloudflare.com/changelog/product/logs/) (2026-09-30) | 1 hour | May need a card (HYPOTHESIS); bot score and JA3/JA4 need Bot Management; PostHog's docs still say Logpush is Enterprise-only, which is stale |
| Is the bot real? | Match the IP against each operator's published list (OpenAI `gptbot.json`, `searchbot.json`, `chatgpt-user.json`; Anthropic `claude.com/crawling/bots.json`; Perplexity `perplexitybot.json`, `perplexity-user.json`; Google and Bing lists), and classify names with the `ai-robots-txt/ai.robots.txt` (MIT) or `monperrus/crawler-user-agents` (MIT) repos | 1 hour script | User agents are trivial to spoof; the lists change, so fetch on each run. Anthropic notes IP blocking is not a reliable opt-out |
| **Do not** log crawlers from a Worker | Skip it. `run_worker_first` on HTML makes every hit a billed invocation, and on Free past 100,000 a day the site returns 429 instead of the asset | n/a | VERIFIED [Cloudflare billing](https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/) (2026-11-12) |
| Search Console archive | Daily Search Analytics API job (date by page by query by country by device, plus `scope=generativeAi`) into a Sheet, CSV or D1; one 16-month backfill now. VERIFIED [Google limits](https://developers.google.com/webmaster-tools/limits) | 2 hours | About 50,000 rows a day per search type; anonymised queries dropped; AI scope has data from 2026-05-18 and no query or position. The BigQuery sandbox expires tables after 60 days and bulk export does not backfill, so neither is an archive |
| Index state | Search Console URL Inspection API over the sitemap daily: 2,000 queries a day and 600 a minute per site. VERIFIED [Google limits](https://developers.google.com/webmaster-tools/limits) | 1 to 2 hours | Reads the indexed version only; cannot test a live URL |
| Bing and Copilot citations | The Bing Webmaster Tools AI Performance report, copied monthly | 10 minutes a month | No export or API found; no clicks |
| AI answer share | A prompt runner on official APIs (`limelit-co/open` in `api` mode, or our own script), 80 prompts, 4 runs a month. Gemini grounding: 5,000 requests a month on the **paid** tier then $14 per 1,000; Anthropic and OpenAI $10 per 1,000 searches; Perplexity Search API $5 per 1,000 | 3 to 4 hours | API answers are not the app's answers (the API plus Google reproduced 26 to 28% of the pages the ChatGPT app cited); never script the consumer interfaces (terms) |
| One-off AI snapshots | Ahrefs free AI Visibility Checker (top 5 per section), Semrush checker (3 a day) | 10 minutes a month | Snapshots, not trends |
| Mentions | F5Bot (free: Reddit, Hacker News, Lobsters by email), Google Alerts with quoted brand terms, a daily Hacker News Algolia API job (no key), a daily GitHub traffic job (GitHub keeps 14 days and the top 10 only) | 1 hour | Reddit RSS was switched off 2026-11-13 |
| Backlinks | Ahrefs Webmaster Tools; the Bing Backlinks report by hand | 30 minutes | Samples; Common Crawl's web graph is too coarse for a new site |
| Ranks | Search Console average position by query and page. Spot checks: Serper.dev's 2,500 free credits or SerpApi's 250 a month | 0 to 1 hour | An average, not a location-specific position; all Google SERP APIs scrape Google |
| Speed, links, schema | Lighthouse CI, `lychee` over `dist/`, Rich Results Test and Schema Markup Validator per template | 1 hour in CI | CrUX field data returns nothing until traffic passes an unpublished threshold; the Looker Studio CrUX dashboard was retired |
| Dashboard | **One Google Sheet** with a tab per source, appended by scheduled jobs; Looker Studio on top only if charts are wanted | 1 hour | Grafana Cloud Free keeps 14 days of metrics, too short for SEO trends |

## 8. First-week order

1. Verify Search Console and Bing Webmaster Tools; submit the sitemap; open both AI reports; submit to Brave. (30 minutes to an hour.)
2. Cloudflare: check the AI-crawler categories, Bot Fight Mode off, AI Crawl Control on ([crawler guide section 5](03-crawler-configuration-guide.md#5-cloudflare-settings-for-this-zone)).
3. Decide D-2; if yes, PostHog settings, managed proxy subdomain, the snippet, the events, and update the README and privacy policy in the same pull request.
4. Start the Search Console archive job and the one-time 16-month backfill.
5. Create the Sheet, the weekly Cloudflare pull, and the first dashboard tabs.
6. Run the manual 20-prompt panel once as a baseline; build the prompt runner afterwards.

## 9. Open items and corrections to older advice

- Unverified: the full list of AI referrer domains in PostHog's channel definitions; whether cookieless mode keeps a stable session ID (so bounce rate and session counts may differ); heatmap retention; the Lighthouse effect of the PostHog script; whether Logpush on Free needs a card; whether `VerifiedBotCategory` is exposed in GraphQL on Free (run an introspection query).
- Stale advice to ignore: "Logpush is Enterprise-only" (Free since 2026-09-30); "Gemini gives 5,000 free grounded prompts" (paid tier only); Reddit RSS monitors; Google Custom Search JSON API for rank checks (closed to new customers, ends 2027-01-01); the BigQuery sandbox as an archive.
