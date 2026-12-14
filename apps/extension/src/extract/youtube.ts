import type { Capture } from "../lib/messages";
import { build, isoOf, parse, read, safe, str } from "./social";

const videoId = (loc: URL) =>
  loc.hostname === "youtu.be"
    ? /^\/([\w-]+)/.exec(loc.pathname)?.[1]
    : (loc.searchParams.get("v") ??
      /^\/(?:shorts|live)\/([\w-]+)/.exec(loc.pathname)?.[1]);

// Isolated-world scripts cannot see window.ytInitialPlayerResponse, so read the inline script text.
// Fields are matched by name, not parsed as one object, because the script is JSON in the browser and JS in our fixtures.
const player = (doc: Document, id: string) => {
  for (const s of doc.querySelectorAll("script:not([src])")) {
    const t = s.textContent;
    const from = t.indexOf("videoDetails");
    if (from < 0 || !t.includes("ytInitialPlayerResponse")) continue;
    const rest = t.slice(from);
    const field = (k: string) =>
      str(
        parse(
          new RegExp(`"?${k}"?\\s*:\\s*("(?:[^"\\\\]|\\\\.)*")`).exec(
            rest,
          )?.[1] ?? "",
        ),
      );
    if (field("videoId") === id) {
      return {
        title: field("title"),
        author: field("author"),
        description: field("shortDescription"),
        published: field("publishDate"),
      };
    }
  }
};

export const youtube = (doc: Document, loc: URL): Capture => {
  const id = videoId(loc);
  if (!id) return { url: loc.href, isPost: true, platform: "youtube" };
  const p = safe(() => player(doc, id));
  const owner = safe(() =>
    [...doc.querySelectorAll("#owner a[href]")].find((a) => read(a)),
  );
  const handle = /^\/@([^/?#]+)/.exec(owner?.getAttribute("href") ?? "")?.[1];
  return build(loc, {
    platform: "youtube",
    externalId: id,
    kind: "video",
    title:
      safe(() => read(doc.querySelector("ytd-watch-metadata h1"))) ?? p?.title,
    text:
      p?.description ??
      safe(() =>
        read(
          doc.querySelector("#description-inline-expander #expanded") ??
            doc.querySelector("#description-inline-expander"),
        ),
      ),
    author: {
      name: safe(() => read(owner)) ?? p?.author,
      handle,
      url: handle ? `https://www.youtube.com/@${handle}` : undefined,
    },
    publishedAt: isoOf(p?.published),
    thumbnailUrl: `https://i.ytimg.com/vi/${id}/maxresdefault.jpg`,
  });
};
