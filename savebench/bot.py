import logging
import os
import re
import sys
import time
from pathlib import Path

import httpx

from savebench.config import DB_PATH
from savebench.ingest import ingest
from savebench.search import hybrid
from savebench.store import Store

log = logging.getLogger("savebench.bot")

URL_RE = re.compile(r"https?://\S+")
HELP = "Forward me a post or send a link and I will save it.\nPlain text adds a note to the last save.\n/find <query> searches your saves."
MAX_REPLY = 4000


def handle_message(store: Store, user_id: int, text: str, allowed_user_id: int, ingest_fn=ingest) -> str | None:
    if user_id != allowed_user_id:
        return None
    text = text.strip()
    if text.startswith("/"):  # a command never becomes a note
        cmd, query = (text.split(maxsplit=1) + [""])[:2]
        if cmd.split("@")[0] != "/find":  # /find@botname in groups
            return HELP
        if not query:
            return "Usage: /find <what you remember>"
        posts = [store.get(i) for i in hybrid(store, query, 3)]
        return "\n".join(f"{n}. {p.title}\n{p.url}" for n, p in enumerate(posts, 1)) or "Nothing found"
    urls = dict.fromkeys(u.rstrip(".,);]>'\"") for u in URL_RE.findall(text))  # ordered, no repeats
    if urls:
        replies = []
        for url in urls:
            try:
                replies.append(ingest_fn(store, url).message)
            except Exception:  # one bad link must not lose the rest
                log.exception("saving a link failed")
                replies.append(f"Something went wrong saving {url}, try again")
        return "\n\n".join(replies)
    last = store.last_id()
    if last is None:
        return "No saves yet. Send me a link first."
    store.add_note(last, text)
    return f"Note added to: {store.get(last).title}"


def load_env(path: Path = Path(".env")) -> None:
    if not path.exists():
        return
    for line in path.read_text().splitlines():
        line = line.strip()
        if line and not line.startswith("#") and "=" in line:
            k, v = line.split("=", 1)
            os.environ.setdefault(k.strip(), v.strip().strip("\"'"))


def message_text(msg: dict) -> str:
    text = msg.get("text") or msg.get("caption") or ""
    ents = msg.get("entities") or msg.get("caption_entities") or []
    links = [e["url"] for e in ents if e.get("type") == "text_link" and e.get("url")]
    return " ".join([text, *links]).strip()


class _Redact(logging.Filter):
    """httpx errors embed the request URL, which holds the bot token."""

    def __init__(self, token: str):
        super().__init__()
        self.token = token

    def filter(self, record: logging.LogRecord) -> bool:
        msg = record.getMessage()
        if record.exc_info:
            msg += "\n" + logging.Formatter().formatException(record.exc_info)
            record.exc_info = record.exc_text = None
        record.msg, record.args = msg.replace(self.token, "<token>"), None
        return True


def run(http: httpx.Client, token: str, store: Store, allowed_id: int, sleep=time.sleep, stop=lambda: False) -> None:
    api = f"https://api.telegram.org/bot{token}"
    flt = _Redact(token)
    log.addFilter(flt)
    try:
        _loop(http, api, store, allowed_id, sleep, stop)
    finally:
        log.removeFilter(flt)


def _loop(http, api, store, allowed_id, sleep, stop) -> None:
    def send(chat_id: int, text: str) -> None:
        http.post(f"{api}/sendMessage", json={"chat_id": chat_id, "text": text[:MAX_REPLY]}).raise_for_status()

    offset, delay = 0, 0
    while not stop():
        try:
            r = http.get(f"{api}/getUpdates", params={"offset": offset, "timeout": 30})
            r.raise_for_status()
            updates = r.json()["result"]
            delay = 0
        except Exception as e:
            log.error("getUpdates failed: %s: %s", type(e).__name__, e)
            delay = min(delay * 2, 60) if delay else 2
            sleep(delay)
            continue
        for u in updates:
            offset = u["update_id"] + 1
            chat = None
            try:
                msg = u.get("message") or {}
                text = message_text(msg)
                if not text:
                    continue
                uid = msg["from"]["id"]
                chat = msg["chat"]["id"] if uid == allowed_id else None  # never reply to strangers
                if chat is not None and URL_RE.search(text) and not text.startswith("/"):
                    try:
                        send(chat, "Saving...")
                    except Exception:  # the save matters more than the progress note
                        log.exception("update %s: could not send progress note", u.get("update_id"))
                reply = handle_message(store, uid, text, allowed_id)
                if reply:
                    send(chat, reply)
            except Exception:
                log.exception("update %s failed", u.get("update_id"))
                if chat is not None:
                    try:
                        send(chat, "Something went wrong saving that, try again")
                    except Exception:
                        log.exception("update %s: could not send error reply", u.get("update_id"))


def main() -> None:
    logging.basicConfig(stream=sys.stderr, level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")
    load_env()
    token = os.environ.get("TELEGRAM_BOT_TOKEN")
    allowed = os.environ.get("TELEGRAM_ALLOWED_USER_ID", "")
    if not token or not allowed.isdigit():
        sys.exit("Set TELEGRAM_BOT_TOKEN and TELEGRAM_ALLOWED_USER_ID (numeric) in the environment or .env")
    # httpx logs full request URLs, which contain the token
    logging.getLogger("httpx").setLevel(logging.WARNING)
    store = Store(DB_PATH)
    log.info("bot started")
    with httpx.Client(timeout=40) as http:
        run(http, token, store, int(allowed))


if __name__ == "__main__":
    main()
