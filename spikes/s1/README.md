Throwaway S1 spike (A-12); deleted in C-02. Results go in `docs/research/s1-results.md`.

Env: `AI_GATEWAY_API_KEY`; for `serve`: `SUPABASE_URL`, `SUPABASE_ANON_KEY`, `PUBLIC_URL`.

- `go run . understand <model> <caption> <transcript> <frame.jpg>...` (AI 1/2; try the Gateway ids for Haiku and Sonnet)
- `go run . embed` (AI 3)
- `go run . transcribe <audio.mp3>` (AI 4)
- `go run . serve` (OAuth 1/2: stub `/mcp`, protected-resource metadata and `/oauth/consent` on :8099 behind Caddy)

`serve` prints the token claims it sees; the client-id claim name is a guess (`client_id`), so check the printed claims.
