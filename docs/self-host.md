# Self-host Snipple

Snipple is open source under AGPL-3.0, and the whole stack runs on your own server with Docker Compose. You bring a Supabase project for the database and sign-in, and a Vercel AI Gateway key for transcripts, summaries and search. Self-hosting has no quotas; only the daily AI spend cap you set applies.

Follow the [deployment guide](architecture.md#deployment): copy `deploy/compose.yaml`, point it at your Supabase project and Gateway key, and run `snipple migrate` once per upgrade. Then set your server's address in the Android app or the extension. Phone notifications need the published app's Firebase project, so a self-hosted server sends your roundup and reminders through your own Telegram bot instead.

```mermaid
flowchart LR
  I["<b>You save</b><br/>share sheet · extension<br/>Telegram · data export"] --> S["Go API"]
  S --> W["Worker"]
  W <--> F["Fetcher<br/>yt-dlp · ffmpeg"]
  W <--> G["Vercel AI Gateway<br/>transcripts · on-screen text<br/>summaries · embeddings"]
  W --> P[("Postgres<br/>+ pgvector")]
  P --> O["<b>You find</b><br/>Find · Ask · roundup<br/>reminders · MCP"]
  classDef ink fill:#1C1B18,stroke:#1C1B18,color:#F2F0EA
  classDef paper fill:#FAF9F6,stroke:#B9B5AC,color:#1C1B18
  classDef found fill:#FFE14D,stroke:#1C1B18,color:#1C1B18
  class S,F,W,P ink
  class I,G paper
  class O found
```

| Part | Built with |
|---|---|
| Server | Go · Postgres with pgvector (Supabase) |
| AI | Vercel AI Gateway: Claude, Voyage embeddings, transcription |
| Android | Kotlin · Jetpack Compose |
| Web app | SvelteKit |
| Browser extension | WXT · Svelte |
| Also | Telegram bot · MCP server |

The full design, including every environment variable, is in [architecture.md](architecture.md).
