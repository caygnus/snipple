import type { Capture } from "../lib/messages";
import { LIMITS } from "../lib/limits";

type Media = NonNullable<Capture["media"]>;

const LANG = /^[A-Za-z]{2,3}(-[A-Za-z0-9]{1,8})*$/;
const SEPARATORS = [" | ", " - ", " – ", " — ", " · "];

export const httpUrl = (v: string | null | undefined, base: URL) => {
  const u = v ? URL.parse(v, base) : null;
  return u && /^https?:$/.test(u.protocol) ? u.href : undefined;
};

export const nodeText = (el: Element | null | undefined) => {
  const t = el?.textContent.trim();
  return t === "" ? undefined : t;
};

export const meta = (doc: Document, ...keys: string[]) => {
  for (const k of keys) {
    const v = doc
      .querySelector(`meta[property="${k}"],meta[name="${k}"]`)
      ?.getAttribute("content")
      ?.trim();
    if (v) return v;
  }
};

const text = (doc: Document) => {
  const el =
    doc.querySelector("article") ??
    doc.querySelector("main") ??
    doc.querySelector("[role=main]") ??
    doc.body;
  return el.innerText.replace(/\n{3,}/g, "\n\n").trim() || undefined;
};

const findDate = (n: unknown): string | undefined => {
  if (Array.isArray(n)) return n.map(findDate).find(Boolean);
  if (!n || typeof n !== "object") return undefined;
  // oxlint-disable-next-line typescript/no-unsafe-assignment -- JSON-LD is arbitrary JSON, narrowed by the typeof check below
  const d = Reflect.get(n, "datePublished");
  return typeof d === "string" ? d : findDate(Reflect.get(n, "@graph"));
};

const jsonLdDate = (doc: Document) => {
  for (const s of doc.querySelectorAll('script[type="application/ld+json"]')) {
    try {
      const d = findDate(JSON.parse(s.textContent));
      if (d) return d;
    } catch {
      continue;
    }
  }
};

export const iso = (raw: string | null | undefined) => {
  const ms = raw ? Date.parse(raw) : Number.NaN;
  return Number.isNaN(ms) ? undefined : new Date(ms).toISOString();
};

const published = (doc: Document) =>
  iso(
    meta(doc, "article:published_time") ??
      jsonLdDate(doc) ??
      doc.querySelector("time[datetime]")?.getAttribute("datetime"),
  );

export const mediaHints = (
  doc: Document,
  base: URL,
  root: ParentNode = doc,
): Media => {
  const srcs = (kind: Media[number]["kind"]) =>
    [...root.querySelectorAll(`${kind}[src],${kind} source[src]`)].map(
      (e): [Media[number]["kind"], string | null] => [
        kind,
        e.getAttribute("src"),
      ],
    );
  const found: [Media[number]["kind"], string | null | undefined][] = [
    ...srcs("video"),
    ...srcs("audio"),
    ["video", meta(doc, "og:video:secure_url", "og:video:url", "og:video")],
    ["audio", meta(doc, "og:audio:secure_url", "og:audio")],
  ];
  const seen = new Set<string>();
  const out: Media = [];
  for (const [kind, v] of found) {
    const url = httpUrl(v, base);
    if (url && !seen.has(url)) {
      seen.add(url);
      out.push({ kind, url });
    }
  }
  return out.slice(0, LIMITS.mediaHints);
};

export const generic = (doc: Document, loc: URL): Capture => {
  const siteName = meta(doc, "og:site_name");
  const ogTitle = meta(doc, "og:title");
  const title =
    ogTitle &&
    siteName &&
    SEPARATORS.some((s) => ogTitle.endsWith(s + siteName))
      ? undefined
      : ogTitle;
  const summary = meta(doc, "og:description", "description");
  const body = text(doc);
  const lang = doc.documentElement.getAttribute("lang")?.trim();
  const byline = meta(doc, "author");
  const articleAuthor = meta(doc, "article:author");
  const authorUrl = httpUrl(articleAuthor, loc);
  const authorName = byline ?? (authorUrl ? undefined : articleAuthor);
  const media = mediaHints(doc, loc);

  const c: Capture = { url: loc.href, isPost: true };
  const set = <K extends keyof Capture>(k: K, v: Capture[K] | undefined) => {
    if (v !== undefined) c[k] = v;
  };
  set("title", title);
  set("kind", meta(doc, "og:type") === "article" ? "article" : undefined);
  set("text", body ?? summary);
  set("textPartial", !body && summary ? true : undefined);
  set("summary", summary);
  set("siteName", siteName);
  set("language", lang && LANG.test(lang) ? lang : undefined);
  set(
    "author",
    authorName || authorUrl
      ? {
          ...(authorName && { name: authorName }),
          ...(authorUrl && { url: authorUrl }),
        }
      : undefined,
  );
  set("publishedAt", published(doc));
  set("thumbnailUrl", httpUrl(meta(doc, "og:image"), loc));
  set("media", media.length ? media : undefined);
  return c;
};
