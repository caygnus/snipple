import type { Capture } from "../lib/messages";
import { meta } from "./generic";
import { build, epoch, find, get, parse, read, safe, str } from "./social";

const PATH = /^\/(?:([\w.]+)\/)?(p|reel|reels|tv)\/([\w-]+)/;
const NOT_HANDLES = /^(?:p|reel|reels|tv|explore|accounts|direct|stories)$/;
const OG_TITLE = /^(.*?) on Instagram: ["“]([\s\S]*)["”]$/;

const embedded = (doc: Document, id: string) => {
  for (const s of doc.querySelectorAll("script[data-sjs]")) {
    const t = s.textContent;
    if (!t.includes(id)) continue;
    const hit = find(
      parse(t),
      (o) =>
        Reflect.get(o, "code") === id &&
        ("caption" in o || "user" in o || "video_versions" in o),
    );
    if (hit) return hit;
  }
};

const audioUrl = (manifest: unknown) =>
  safe(() =>
    str(manifest)
      ?.split("<AdaptationSet")
      .find((s) => s.includes('contentType="audio"'))
      ?.match(/<BaseURL>([^<]+)<\/BaseURL>/)?.[1]
      ?.replaceAll("&amp;", "&"),
  );

const domHandle = (doc: Document) => {
  for (const a of doc.querySelectorAll("main a[href]")) {
    const h = /^\/([\w.]+)\/$/.exec(a.getAttribute("href") ?? "")?.[1];
    if (h && !NOT_HANDLES.test(h)) return h;
  }
};

const domCaption = (doc: Document) =>
  read(doc.querySelector("main h1, article h1")) ??
  read(
    [...doc.querySelectorAll("main span")].find(
      (s) => !s.closest("a") && read(s),
    ),
  );

export const instagram = (doc: Document, loc: URL): Capture => {
  const m = PATH.exec(loc.pathname);
  const id = m?.[3];
  if (!id) return { url: loc.href, isPost: true, platform: "instagram" };
  const json = safe(() => embedded(doc, id));
  const ogFresh = safe(
    () =>
      PATH.exec(URL.parse(meta(doc, "og:url") ?? "")?.pathname ?? "")?.[3] ===
      id,
  );
  const og = ogFresh
    ? safe(() => OG_TITLE.exec(meta(doc, "og:title") ?? ""))
    : null;
  const handle =
    safe(() => str(get(json, "user", "username"))) ??
    safe(() => domHandle(doc)) ??
    m[1];
  return build(loc, {
    platform: "instagram",
    externalId: id,
    kind: m[2] === "p" ? "post" : "video",
    text:
      safe(() => str(get(json, "caption", "text"))) ??
      og?.[2] ??
      safe(() => domCaption(doc)),
    author: {
      name: safe(() => str(get(json, "user", "full_name"))) ?? og?.[1],
      handle,
      url: handle ? `https://www.instagram.com/${handle}/` : undefined,
    },
    publishedAt:
      safe(() => epoch(get(json, "taken_at"))) ??
      safe(() =>
        doc.querySelector("time[datetime]")?.getAttribute("datetime"),
      ) ??
      undefined,
    thumbnailUrl:
      safe(() => str(get(json, "display_uri"))) ??
      (ogFresh ? safe(() => meta(doc, "og:image")) : undefined),
    media: [
      ["audio", audioUrl(get(json, "video_dash_manifest"))],
      ["video", safe(() => str(get(json, "video_versions", "0", "url")))],
    ],
  });
};
