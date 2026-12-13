---
id: A-12
title: "S1 spike: AI Gateway and Supabase OAuth"
lane: phase-a-foundation
size_h: 3.0
waits_for: []
blocks: [A-14]
features: []
---

# A-12: S1 spike: AI Gateway and Supabase OAuth

## Why

Two outside services are unproven: the Vercel AI Gateway (understand, embeddings, transcription) and Supabase's beta OAuth 2.1 server for MCP. This time-boxed spike answers whether they work, and pins the model ids, prices and token claim name that Phase B builds on.

## What it must do

- Throwaway code only, in `spikes/s1/`. Results go in `docs/research/s1-results.md`.
- AI 1 (understand): `anthropic-sdk-go/v2` through `https://ai-gateway.vercel.sh`, one call with 3 JPEG frames, caption and transcript, and the understand JSON schema. Record:
  - whether structured output passes through;
  - whether `stop_reason: "refusal"` passes through;
  - the exact Gateway ids for `claude-haiku-5-5` and `claude-sonnet-5-5`.
- AI 2: Haiku 5.5 on 20 real posts (including Hindi/Marathi and on-screen text), each scored 1-3 by eye, with cost from usage.
  - If Haiku falls short, record the fix `MODEL_UNDERSTAND=claude-sonnet-5-5`.
  - Confirm that a refusal arrives as `stop_reason: "refusal"`.
- AI 3 (embeddings): `POST https://ai-gateway.vercel.sh/v1/embeddings` with `voyage/voyage-4`. Confirm 1024 dims and whether `input_type` passes through, and find the usage field. Record the exact request and response JSON.
- AI 4 (transcription): `POST https://ai-gateway.vercel.sh/v4/ai/transcription-model` with `ai-model-id: openai/gpt-transcribe`, on 5 Hindi/Marathi reels and 2 English.
  - Compare with MAI-Transcribe and Gemini Transcribe.
  - Record the exact JSON, the language and duration fields, size limits and the per-second price.
- OAuth 1: enable the OAuth 2.1 server and dynamic client registration in hosted Supabase. Serve a stub consent page and a stub `/mcp` with one `echo` tool from the VPS.
- OAuth 2: connect from claude.ai and ChatGPT and call `echo`. Record token `iss`, `aud`, the client-id claim name, lifetime, refresh behaviour, and the supabase-js method names.
- Write the decision, including a line **OAuth: go / no-go**.

## Gives

- `docs/research/s1-results.md` with:
  - Gateway model ids (embed and transcribe become `config.yaml` defaults);
  - prices for `internal/service/ai`'s price table;
  - the client-id claim name (confirms or corrects `auth.ClientIDClaim`);
  - the OAuth go/no-go.

## Uses

- Accounts only the user can create (roadmap "Before hour 0"). Nothing from other tickets.

## Out of scope

- The real AI client: L1-03, L1-04.
- The MCP endpoint: L6-05, L6-06. The consent page: L4B-11.
- The API-token fallback on no-go: L6-10, L4B-12.
- Deleting `spikes/s1/`: C-02.

## Done when

`docs/research/s1-results.md` exists with every field above filled and a go/no-go line.

## Read first

- Lane overview: [docs/plans/phase-a-foundation.md](../../plans/phase-a-foundation.md)
- Plan: [plan.md](plan.md)
- Architecture: [docs/architecture.md](../../architecture.md) sections "Spikes (compressed into the first hours of the build; see roadmap)", "AI (all through the Vercel AI Gateway, one key)", "AI failure handling", "API server (`server/`, mode `api`)" (MCP endpoint), "Auth"; decisions 3, 17, 22.
- Roadmap: [docs/roadmap.md](../../roadmap.md) "Before hour 0".
