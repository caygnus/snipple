---
id: L4B-12
title: "API tokens page (only if S1 is no-go)"
lane: lane-4b-web
size_h: 1.0
waits_for: [L4B-04, L6-10]
blocks: [L4B-13]
features: [F12]
---

# L4B-12: API tokens page (only if S1 is no-go)

## Why

If spike S1 finds Supabase's OAuth server unusable, AI apps connect to Snipple with a per-user API token instead. This page lets people create, copy and revoke those tokens. Run it only when `docs/research/s1-results.md` says OAuth is a no-go.

## What it must do

- Route `/tokens` inside the `(shell)` layout; add "AI apps" to `app-bar.svelte`.
- List tokens (name, created) with "Revoke". Revoke asks first (decision 50): "Revoke <name>? Apps using it stop working." with "Revoke" (danger) and "Cancel".
- "New token" takes a name of 1 to 100 characters, then shows the token once with a copy button and the config from `mcpConfigSnippet(config.mcp_url, token)` under "For Claude Code (`.mcp.json`) and other apps that take a URL and headers", then "You won't see this token again."
- `mcpConfigSnippet` returns Claude Code's remote-server JSON: `{"mcpServers":{"snipple":{"type":"http","url":mcpUrl,"headers":{"Authorization":"Bearer "+token}}}}`. Not Claude Desktop: its `claude_desktop_config.json` takes `command`/`args` (stdio) only.

## Gives

- `modules/tokens/lib/tokens.ts`: `mcpConfigSnippet`.
- `modules/tokens/tokens-page.svelte`, route `routes/(app)/(shell)/tokens/+page.svelte`.

## Uses

- The `(shell)` layout and `app-bar.svelte` from L4B-04; `getRuntime` (`config.mcp_url`) from L4B-03.
- `listTokens`, `createToken`, `revokeToken` in `@snipple/api-client` from L6-10 (Lane 6's fallback contract change).
- Components from L5-11.

## Out of scope

- The OAuth consent page (when S1 is go): L4B-11.
- Token storage and checks on the server: L6-10.

## Done when

`bun run --cwd apps/web test -- tokens && bun run --cwd apps/web check-types` passes (L6-10's contract change gives the `listTokens`, `createToken`, `revokeToken` types).

## Read first

- Lane overview: [docs/plans/lane-4b-web.md](../../plans/lane-4b-web.md)
- Plan: [plan.md](plan.md)
- [docs/architecture.md](../../architecture.md): "Auth", "Spikes (compressed into the first hours of the build; see roadmap)"; decision 3 (per-user API tokens as the fallback), decision 13.
- [docs/brand/voice.md](../../brand/voice.md) "Tone rules".
