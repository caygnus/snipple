import { LIMITS, clip } from "../lib/limits";
import type { Capture } from "../lib/messages";
import { httpUrl } from "./generic";

type Media = NonNullable<Capture["media"]>;

export const safe = <T>(f: () => T): T | undefined => {
  try {
    return f();
  } catch {
    return undefined;
  }
};

export const parse = (s: string): unknown =>
  safe(() => JSON.parse(s) as unknown);

export const get = (n: unknown, ...path: string[]): unknown =>
  path.reduce(
    (x: unknown, k) =>
      x && typeof x === "object" ? Reflect.get(x, k) : undefined,
    n,
  );

export const str = (n: unknown) => (typeof n === "string" && n ? n : undefined);

export const find = (
  n: unknown,
  pred: (o: object) => boolean,
): object | undefined => {
  if (!n || typeof n !== "object") return undefined;
  if (pred(n)) return n;
  for (const v of Object.values(n)) {
    const hit = find(v, pred);
    if (hit) return hit;
  }
};

export const read = (el: Element | null | undefined) => {
  if (!el) return;
  const raw = (el instanceof HTMLElement ? el.innerText : "") || el.textContent;
  return (
    raw
      .replace(/[^\S\n]+/g, " ")
      .replace(/ ?\n ?/g, "\n")
      .replace(/\n{3,}/g, "\n\n")
      .trim() || undefined
  );
};

const isoOf = (raw: string | null | undefined) => {
  const ms = raw ? Date.parse(raw) : Number.NaN;
  return Number.isNaN(ms) ? undefined : new Date(ms).toISOString();
};

export const epoch = (sec: unknown) =>
  isoOf(safe(() => new Date(Number(sec) * 1000).toISOString()));

export { isoOf };

export interface Post {
  platform: string;
  externalId?: string;
  kind: string;
  title?: string;
  text?: string;
  author?: { name?: string; handle?: string; url?: string };
  publishedAt?: string;
  thumbnailUrl?: string;
  media?: [Media[number]["kind"], string | undefined][];
}

export const build = (loc: URL, p: Post): Capture => {
  const c: Capture = { url: loc.href, isPost: true, platform: p.platform };
  const set = <K extends keyof Capture>(k: K, v: Capture[K] | undefined) => {
    if (v !== undefined) c[k] = v;
  };
  const thumb = httpUrl(p.thumbnailUrl, loc);
  const seen = new Set<string>();
  const media: Media = [];
  for (const [kind, v] of p.media ?? []) {
    const url = httpUrl(v, loc);
    if (url && !seen.has(url)) {
      seen.add(url);
      media.push({ kind, url });
    }
  }
  const name = clip(p.author?.name, LIMITS.authorName);
  const handle = clip(p.author?.handle, LIMITS.authorHandle);
  const authorUrl = httpUrl(p.author?.url, loc);
  set("externalId", clip(p.externalId, LIMITS.externalId));
  set("kind", p.kind);
  set("title", clip(p.title, LIMITS.title));
  set("text", clip(p.text, LIMITS.text));
  set(
    "author",
    name || handle || authorUrl
      ? {
          ...(name && { name }),
          ...(handle && { handle }),
          ...(authorUrl && { url: authorUrl }),
        }
      : undefined,
  );
  set("publishedAt", isoOf(p.publishedAt));
  set(
    "thumbnailUrl",
    thumb && thumb.length <= LIMITS.thumbnailUrl ? thumb : undefined,
  );
  set("media", media.length ? media.slice(0, LIMITS.mediaHints) : undefined);
  return c;
};
