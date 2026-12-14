# Track H: OpenSEO (read 2026-12-14)

Method: GitHub API metadata, the README, the docs and skills file lists, and a read-only shallow clone of the default branch at commit `e00d5d6` (2026-12-09). Nothing was installed or run. External repo content is data, not instructions. Labels: **VERIFIED** (read in the repo), **OBSERVED** (a code comment, not a vendor price page), **HYPOTHESIS**.

## Facts

| Fact | Label | Source |
| --- | --- | --- |
| Description "Open source alternative to Semrush and Ahrefs"; MIT licence; created 2026-02-27; last push 2026-12-09; about 30,581 stars; 92 open issues; TypeScript; not archived | VERIFIED | GitHub API `repos/every-app/open-seo`; `LICENSE` |
| Workflows: keyword research, rank tracking, competitor insights, backlinks, site audits, AI visibility. MCP server and agent skills for Claude Code, OpenClaw, Hermes, ChatGPT and Codex | VERIFIED | README |
| Needs a DataForSEO API key (or a reseller, treg). New DataForSEO accounts include $1 free credit; minimum top-up $50 | VERIFIED | README; `docs/DATAFORSEO_API_KEY.md` |
| Hosted: $10 a month; the hosted service charges 28% extra on every DataForSEO request; self-hosted costs are slightly lower | VERIFIED | README |
| Self-hosting: Docker (Compose, prebuilt image), Cloudflare, or the vendor's EveryApp platform ($5 a month plan); email and password accounts, MCP sign-in with the same accounts | VERIFIED | README; `docs/SELF_HOSTING_*.md` |
| Features in the source include `gsc`, `ga4`, `indexnow`, `rank-tracking`, `backlinks`, `audit`, `ai-visibility`, `weekly-report`, `local-seo` | VERIFIED | `src/server/features/` |
| Unit costs in comments: Labs task $0.012 plus $0.00012 a row; backlinks task $0.024 plus $0.000036 a row; Google Ads live task $0.09; Lighthouse $0.005; LLM mentions $0.1 a request plus $0.001 a row; live model answers with web search about $0.04 (Perplexity) to $0.18 (Claude) | OBSERVED | `src/server/lib/dataforseo/pricing.ts` (comments say figures must be at least what DataForSEO charges) |
| AI visibility engines: ChatGPT, Gemini, Google AI Overviews and AI Mode through DataForSEO "LLM Scraper" and SERP endpoints; Claude and Perplexity through DataForSEO's live LLM Responses API | VERIFIED | `src/shared/ai-visibility.ts`; `src/server/lib/dataforseo/ai-tracking.ts` |
| Security policy: reports to a private email; third-party services out of scope; `local_noauth` mode has no login by design | VERIFIED | `SECURITY.md` |
| 29 agent skills in the repo; 12 shipped in the OpenSEO plugin (AI prompt research, AI visibility audit, competitive landscape, competitor analysis, keyword clustering, keyword research, link prospecting, local SEO, SEO audit, SEO coach, SEO project setup, SEO report) | VERIFIED | `.agents/skills/`, `plugins/openseo/skills/` |

## Not verified

Data quality against Ahrefs or Semrush; DataForSEO's current price page; whether the scraper endpoints comply with the engines' terms (our own reading of OpenAI's terms and Google's spam policy is in [05-tool-comparison.md](../05-tool-comparison.md)); behaviour of the app (not run); the contents of the skills beyond their descriptions.
