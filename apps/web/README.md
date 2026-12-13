# web

SvelteKit app for Snipple, built to a static bundle (`adapter-static`, `index.html` fallback for SPA routes). Routes under `src/routes/(public)` are prerendered; everything else is client-rendered.

## Use it

```bash
bun run --cwd apps/web dev          # http://localhost:5173, /v1 and /healthz proxied to SNIPPLE_API (default http://localhost:8080)
eval "$(supabase status -o env)" && SNIPPLE_DEV_CONFIG=1 bun run --cwd apps/web dev   # answers /v1/config itself until the server does (temporary, removed in L4B-13); SNIPPLE_DEV_TELEGRAM_BOT shows the Telegram card
bun run --cwd apps/web check-types
bun run --cwd apps/web test
bun run --cwd apps/web build        # writes apps/web/build/
```

## Decisions

- The bundle is not copied into the server. Hosted, `apps/edge` serves `apps/web/build/` under `/app` on the web host with an `index.html` fallback for SPA routes (decision 63); the Go `api` neither embeds nor serves it (decision 60).
- `PUBLIC_API_URL` sets the API origin (unset: the page's own origin) and `PUBLIC_BASE_PATH` the base path (hosted `/app`, unset: the host root). Every in-app link and redirect goes through `#lib/base.ts`.
- No `{@html` in any `.svelte` file of `apps/web` or `packages/ui`: `src/no-html.test.ts` fails the build if one appears.
