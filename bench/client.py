"""A small client for the hosted Snipple API: save, wait, search, usage, items, config."""
import time
from dataclasses import dataclass

import httpx

TERMINAL = {"ready", "failed", "blocked", "over_quota", "needs_retry"}


@dataclass
class SaveResult:
    item_id: str
    canonical_url: str
    duplicate: bool


@dataclass
class SearchOutcome:
    ids: list[str]
    mode_used: str
    fell_back_to_keyword: bool


def fell_back(requested: str, out: SearchOutcome) -> bool:
    return out.mode_used != requested or out.fell_back_to_keyword


class Client:
    def __init__(self, base_url: str, email: str, password: str, http: httpx.Client | None = None):
        self.base_url = base_url.rstrip("/")
        self.email, self.password = email, password
        self.http = http or httpx.Client(timeout=60)
        self.token = ""

    def sign_in(self) -> None:
        cfg = self.config()
        r = self.http.post(f"{cfg['supabase_url'].rstrip('/')}/auth/v1/token", params={"grant_type": "password"},
                           headers={"apikey": cfg["supabase_anon_key"]},
                           json={"email": self.email, "password": self.password})
        r.raise_for_status()
        self.token = r.json()["access_token"]

    def _request(self, method: str, path: str, **kw) -> httpx.Response:
        if not self.token:
            self.sign_in()
        for attempt in (0, 1):
            r = self.http.request(method, self.base_url + path, headers={"Authorization": f"Bearer {self.token}"}, **kw)
            if r.status_code == 401 and attempt == 0:
                self.sign_in()
                continue
            r.raise_for_status()
            return r
        raise AssertionError("unreachable")

    def config(self) -> dict:
        r = self.http.get(f"{self.base_url}/v1/config")
        r.raise_for_status()
        return r.json()

    def save(self, url: str) -> SaveResult:
        body = self._request("POST", "/v1/items", json={"url": url, "source": "app"}).json()
        return SaveResult(body["item"]["id"], body["item"]["url"], body["duplicate"])

    def item(self, item_id: str) -> dict:
        return self._request("GET", f"/v1/items/{item_id}").json()

    def wait(self, item_id: str, timeout_s: float = 600, poll_s: float = 2.0) -> dict:
        deadline = time.monotonic() + timeout_s
        while True:
            item = self.item(item_id)
            if item["status"] in TERMINAL:
                return item
            if time.monotonic() >= deadline:
                return {"id": item_id, "status": "timeout"}
            time.sleep(poll_s)

    def search(self, q: str, mode: str, k: int = 10) -> SearchOutcome:
        body = self._request("GET", "/v1/search", params={"q": q, "mode": mode, "limit": k}).json()
        return SearchOutcome([r["item"]["id"] for r in body["results"]], body["mode_used"], body["fell_back_to_keyword"])

    def usage(self) -> dict:
        return self._request("GET", "/v1/me").json()["usage"]

    def items(self) -> list[dict]:
        out, cursor = [], ""
        while True:
            body = self._request("GET", "/v1/items", params={"limit": 100, **({"cursor": cursor} if cursor else {})}).json()
            out += body["items"]
            cursor = body.get("next_cursor", "")
            if not cursor:
                return out


def client_from_env() -> Client:
    import os

    missing = [k for k in ("SNIPPLE_URL", "SNIPPLE_EMAIL", "SNIPPLE_PASSWORD") if not os.environ.get(k)]
    if missing:
        raise SystemExit(f"Set {', '.join(missing)}; run through `infisical run --env=prod --path=/bench -- ...` (see PROTOCOL.md).")
    return Client(os.environ["SNIPPLE_URL"], os.environ["SNIPPLE_EMAIL"], os.environ["SNIPPLE_PASSWORD"])
