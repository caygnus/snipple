# A-12: S1 spike: AI Gateway and Supabase OAuth Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** S1 spike: AI Gateway and Supabase OAuth

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md) ("Global Constraints" apply to this ticket).

---

### A-12: S1 spike: AI Gateway and Supabase OAuth

Depends on: accounts (roadmap "Before hour 0") · Blocks: A-14 · Parallel with: A-01 … A-11 · Size: 3 h

Throwaway code in `spikes/s1/` (deleted in C-02); results in `docs/research/s1-results.md`.

- [ ] **AI 1 (understand):** `anthropic-sdk-go/v2` with `option.WithBaseURL("https://ai-gateway.vercel.sh")` and the Gateway key: one call with 3 JPEG frames + caption + transcript, JSON-schema structured output (the architecture's understand schema: title, summary, summary_original, key_points, tags, language, content_type, ocr_text, structured). Record: structured output passes through; `stop_reason: "refusal"` passes through; the exact Gateway model ids for `claude-haiku-5-5` and `claude-sonnet-5-5`.
- [ ] **AI 2 (confirm Haiku for understand):** run Haiku 5.5 on 20 real posts including Hindi/Marathi and posts with on-screen text (team supplies the URLs; frames and transcripts captured by hand with yt-dlp on a laptop); score title/summary/tags/OCR/structured by eye on a 1-3 scale; record cost from returned usage. If Haiku falls short, the fix is `MODEL_UNDERSTAND=claude-sonnet-5-5`, no code change (decision 17); record the call. Haiku 5.5 has no server-side refusal fallback: confirm a refusal arrives as `stop_reason: "refusal"` (Lane 1 maps it to `needs_retry`).
- [ ] **AI 3 (embeddings):** plain `net/http` `POST https://ai-gateway.vercel.sh/v1/embeddings` with model `voyage/voyage-4` (the Voyage key added in the Gateway's settings): confirm 1024 dims (`dimensions` field if needed), whether `input_type` (query/document) passes through, and the usage field for cost. Record the exact request and response JSON.
- [ ] **AI 4 (transcription):** plain `net/http` `POST https://ai-gateway.vercel.sh/v4/ai/transcription-model` with headers `ai-model-id: openai/gpt-transcribe` and `ai-transcription-model-specification-version: 4`, audio base64 in JSON (not OpenAI-compatible; beta), on 5 Hindi/Marathi reels + 2 English; compare with MAI-Transcribe and Gemini Transcribe; record the exact request/response JSON, the returned language and duration fields, size limits, and the per-second price.
- [ ] **OAuth 1:** in the hosted Supabase project enable the OAuth 2.1 server, dynamic client registration on, authorization URL `https://<domain>/app/oauth/consent`. Serve a stub consent page (static HTML using supabase-js from a CDN, calling the OAuth server's get-details / approve / deny methods) and a stub `/mcp` (go-sdk, one `echo` tool, JWT check) from the VPS behind Caddy.
- [ ] **OAuth 2:** add the connector in claude.ai and in ChatGPT (developer mode); complete sign-in; call `echo`. Record: token `iss`, `aud`, the client-id claim name, lifetime, refresh behaviour, and the exact supabase-js method names the consent page used.
- [ ] **Decision:** write `docs/research/s1-results.md` with the Gateway model ids (embed and transcribe become `config.yaml` defaults), prices for `internal/service/ai`'s price table, the client-id claim name, and **OAuth: go / no-go**. No-go means Lane 6 runs its API-token fallback ticket and claude.ai/ChatGPT move to post-v1 (architecture "MCP endpoint").

**Done when:** `docs/research/s1-results.md` exists with every field above filled and a go/no-go line.
