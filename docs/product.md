# savebench: product decisions

Direction (2026-12-12): **social memory**. Save posts from social media, keep a searchable copy (transcript, caption, text), find them by vague memory, and get reminded of them. Evidence: `docs/research/`.

Decision order: features, then clients, then tech stack, then data and AI, then deployment, then launch.

## Platform-agnostic by design

Snipple is not an Instagram tool. It is one place for anything you save from any app. The named platforms (Instagram, TikTok, YouTube, LinkedIn, X, Reddit) are the ones with their own adapters and export importers today; they are examples, not the scope.

- **Any link works.** A link from an app without an adapter is saved as a web page (a generic adapter), then read, searched and reminded about like any other save.
- **No platform is special.** The database, search, clients and API know one post shape (`SavedPost`); a platform is only a label on it (`docs/architecture.md`, "Platform-neutral data layer").
- **A new platform is an adapter, not a rewrite.** Adding one needs no migration and no client release, and anyone can write a transformer in any language.
- **Copy follows the same rule.** Examples in the product, store listing and site name several platforms, never only one. "Reel" is a figure of speech for a saved post.

## 1. Features chosen for v1

| Job | Feature | Status |
|---|---|---|
| Capture | Forward to Telegram | done |
| Capture | Save a link from any app or web page; import existing saves from official exports (today Instagram, TikTok, YouTube, LinkedIn, more as adapters are added); no logins or cookies | |
| Capture | Android share-sheet app | |
| Capture | Offline share queue, and "why I saved this" chips on the share screen (decision 48) | |
| Capture | Browser extension | |
| Understand | Transcripts, captions, page text, summaries, tags | done |
| Understand | Indian languages (Hindi, Marathi, ...) | |
| Understand | On-screen text (OCR) from reels and images | |
| Understand | Structured info (recipe ingredients, places, products) | |
| Find | Search by vague memory | done |
| Find | Filters (platform, date, creator) | |
| Find | Ask your saves (chat over saved posts, with links) | |
| Find | Search from Claude/ChatGPT (MCP) | |
| Resurface | Weekly digest and `/remind <days>` | |
| Resurface | Related older saves shown on save | |
| Resurface | Clean-up mode: swipe old saves to archive, keep, remind or move, with undo (decision 48) | |
| Organise | Folders you make yourself, plus AI auto-filing that creates folders when needed (decision 47) | |
| Organise | Folder outcomes (paid): a recipe folder becomes a shopping list, a places folder becomes Google Maps routes (decision 48) | |
| Keep | Text and transcript survive post deletion | done |
| Keep | "Original deleted" badge on saves whose source post is gone (decision 48) | |
| Keep | Export all your data | |
| Share | Public folders | |

Not in v1: WhatsApp forwarding.

Rollout: all features ship together in v1 (the user's call; staged milestones were offered and declined).

## 2. Clients

- **Android app**: the main place to browse, search and read digests, and also share-sheet capture. Native Kotlin + Jetpack Compose (Expo dropped; iOS possible later).
- **Web app**: the desktop home (search, browse, import upload, settings, tokens, billing), SvelteKit, served by the Go api.
- **Browser extension**: desktop capture (WXT + Svelte).
- **MCP**: search saves from Claude Desktop/Code, claude.ai and ChatGPT (OAuth sign-in).
- **Telegram bot**: kept as an extra capture and `/find` client.

## 3. Tech stack

`docs/architecture.md` is the source of truth for stack details; this section is the summary.

- **Server: Go.** Lean static binary, cheap to run, good for background workers. The existing Python code is rewritten; its design, research, benchmark protocol and tests serve as the spec.
- **AI: all through the user's Vercel AI Gateway, no local models.** Claude for summaries, tags, chat and OCR (frames as images); Voyage embeddings; Gateway transcription (beta; fallback: Groq Whisper directly). To check: Hindi/Marathi quality, and Claude options (structured output, refusal fallbacks) passing through the Gateway.
- **Clients:** Android in Kotlin (Jetpack Compose); web app and extension in TypeScript/Svelte.
- **Contract:** OpenAPI spec, with generated Go server stubs and a generated TS client (proposed).
- **yt-dlp/ffmpeg:** not in the main server image; an optional separate fetcher worker if server-side fetching is kept.

- **Database:** Supabase (Postgres + pgvector); tables in a private `app` schema.
- **Fetching content: server-side.** Clients send only the URL and shared text; the fetcher (yt-dlp + ffmpeg + pinned deno, separate container behind an egress proxy) does all fetching and paces per platform. No residential proxy in v1.
- **Telegram bot:** kept as an extra capture and `/find` client, talking to the Go server.

## 4. Deployment

- **Offering:** hosted (people sign up) **and** self-hostable (the repo ships Docker Compose), like Karakeep.
- **Hosted access:** free tier with monthly limits plus a paid plan (Dodo Payments, merchant of record; Stripe is invite-only in India). Prices and limits are set later. Self-host has no limits.
- **Public folders:** show the title, our summary, the owner's note and the link; never others' transcripts, captions or thumbnails.
- **Database and auth (hosted):** Supabase: Postgres + pgvector, Supabase Auth (Google sign-in, magic links), storage if needed. The Go server verifies Supabase login tokens.
- **Compute:** the user's existing VPS, deployed with Kamal (api, worker, fetcher, egress proxy); self-hosters use the same images with Docker Compose.
- **AI:** the user's Vercel AI Gateway.

### Open questions

1. **Decided:** self-hosters run the same stack against their own Supabase project (`docs/architecture.md`). Was: **Self-hosting with Supabase:** self-hosted Supabase is heavy (many containers). Proposal: the Go server accepts any standard login token (OIDC/JWT), so hosted uses Supabase, and self-hosters get plain Postgres + pgvector with a built-in simple login. That means two auth paths to keep tested.
2. **VPS capacity:** CPU, RAM, disk, and what else already runs there; the fetcher worker uses ffmpeg, which is CPU-heavy in bursts.
3. **Decided:** no residential proxy in v1; fetching is best-effort with per-platform pacing (architecture decision 25). Was: **Server-side fetching from the VPS IP:** expect YouTube and Instagram blocks; decide whether to pay for a residential proxy or keep it best-effort.
4. **Transcription via the Gateway:** check that it's enabled for your team, and its Hindi/Marathi quality.

## 5. Launch

Ship steps (store releases, hosted go-live) are in `docs/roadmap.md` Phase C and `docs/plans/phase-c-integrate-ship.md`. Launch marketing: section 6.

## 6. Positioning for the general public (draft, 2026-12-13)

Evidence: `docs/research/consumer-positioning.md`, `docs/research/consumer-growth.md`.

- **Audience:** everyday people who save reels and posts and never find them again. Not developers; open source is a trust footnote, not the pitch.
- **Promise:** no effort to save, find it by describing it, and it comes back when it matters.
- **Headline:** "Remember what they said? That's enough to find it." (the README's, platform-neutral; `docs/brand/strategy.md` has the position). The earlier draft, "Find that reel. Even if you only half remember it.", led with Instagram and is set aside. Copy names several platforms side by side and says "every app you save from"; it never implies one.
- **Hooks to test:** "Your Saved tab is a graveyard." "Find that reel by describing it."
- **Avoid:** "second brain", "knowledge base", "semantic search", AI-first wording, and downloader wording (wrong intent and Play policy risk).
- **First run:** value immediately: import your Instagram/TikTok saves, or share one post; never an empty library.
- **Pricing:** free tier with an item cap; paid around $25–50 a year, plus lifetime; a low INR price with UPI for India (check Play billing rules).
- **Channels:** faceless screen-recording videos on TikTok/Reels/Shorts (measure installs per 1,000 views); Play listing keywords around organise and find, not "download"; Product Hunt and Hacker News later, for open-source credibility.
- **Against memry** (closest pitch, iPhone-only, tiny): Android-first, Telegram, search by what was said.

## 7. Name (decided 2026-12-13)

**Snipple.** A coined word ("snip" + the "-le" of nibble/snippet): a little snip of something you saved. English-native, easy to say and spell, no fixed meaning, so the tagline carries "find": "Snipple: find that reel, even if you only half remember it."

- **Domains free on 2026-12-13 (RDAP/whois):** snipple.app, snipple.dev, snipple.ai, snipple.io, snipple.co, getsnipple.com, usesnipple.com, snippleapp.com, snipple.net, trysnipple.com. **Taken:** snipple.com (Snipple Animation).
- **GitHub:** `snipple` user is taken (empty); `snippleapp` and `getsnipple` are free.
- **Search noise:** Snipple Animation (London studio, Disney/Warner Bros. partner) ranks first; different industry. No app named Snipple on Play or the App Store; no US trademark found in web searches (not an official USPTO search).
- **Known risk:** Urban Dictionary lists "snipples" as crude slang. Obscure; accepted.
- **Rejected along the way:** Engram (crowded, trademarks), Snipmind (live competitor, SnipMind Chrome extension), Keepsie (registered trademark, baby product), Scrollnest (backup: "scroll" apps on Play are anti-doomscrolling).
- **Home:** `snipple.caygnus.com` (subdomain of the Caygnus domain, decided 2026-12-13), so no domain purchase is needed now. Android applicationId follows it: `com.caygnus.snipple`.
- **Repo:** `github.com/omkar273/snipple` (public). It moved to `caygnus/snipple` on 2026-12-13 and back to `omkar273/snipple` on 2026-12-14; the old `omkar273/savebench` and `caygnus/snipple` URLs redirect.
- **Not yet done:** claim social handles, official USPTO/Play search; optionally register snipple.app / getsnipple.com later to protect the name.
