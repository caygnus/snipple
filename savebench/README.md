# The research prototype

Snipple grew from this Python Telegram bot. It saves links, transcribes them and finds them by vague memory, and it's the working spec for v1's Go server. The benchmark that measures it lives in [bench/](../bench/README.md).

You'll need [uv](https://docs.astral.sh/uv/), ffmpeg, and ideally [deno](https://deno.com) (YouTube blocks some fetches without a JavaScript runtime).

1. Create a bot with [@BotFather](https://t.me/BotFather) and copy its token.
2. Set `TELEGRAM_BOT_TOKEN` and your numeric `TELEGRAM_ALLOWED_USER_ID` (a bot like @userinfobot tells you yours). The bot ignores everyone else. Maintainers keep them in Infisical (`dev`, folder `/prototype`, see [docs/secrets.md](../docs/secrets.md)) and run step 4 as `infisical run --env=dev --path=/prototype -- uv run python -m savebench.bot`. Anyone else: `cp .env.example .env` and fill it in.
3. Sign in to the Claude API with `ant auth login`, or set `ANTHROPIC_API_KEY` (in Infisical, or in `.env`).
4. From the repo root, run `uv run python -m savebench.bot`. The first run fetches the Whisper and embedding models, and saves go to `data/savebench.db`.

Forward a link and it replies with a summary. `/find <anything you remember>` returns the top three. Plain text attaches a note to your last save.

The prototype fetches Instagram, LinkedIn, X and YouTube posts with yt-dlp, transcribes videos locally with faster-whisper (up to 20 minutes), and reads other pages as text. It's single-user and handles a message's links one at a time.
