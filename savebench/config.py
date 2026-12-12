from pathlib import Path

MODEL = "claude-opus-5-5"
EFFORT = "low"
CLAUDE_EXTRA = {"betas": ["server-side-fallback-2026-07-01"], "fallbacks": "default"}
DB_PATH = Path("data/savebench.db")
MAX_AUDIO_SECONDS = 1200
EMBED_MODEL = "BAAI/bge-small-en-v1.5"
WHISPER_MODEL = "small"
