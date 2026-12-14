import type { Capture } from "../lib/messages";
import { build, epoch, get, parse, read, safe, str } from "./social";

const ID = /\/(?:video|photo)\/(\d+)/;

const itemStruct = (doc: Document, id: string) => {
  const item = get(
    parse(
      doc.getElementById("__UNIVERSAL_DATA_FOR_REHYDRATION__")?.textContent ??
        "",
    ),
    "__DEFAULT_SCOPE__",
    "webapp.video-detail",
    "itemInfo",
    "itemStruct",
  );
  return get(item, "id") === id ? item : undefined;
};

export const tiktok = (doc: Document, loc: URL): Capture => {
  const id =
    ID.exec(loc.pathname)?.[1] ??
    safe(
      () =>
        ID.exec(
          URL.parse(
            doc.querySelector('link[rel="canonical"]')?.getAttribute("href") ??
              "",
          )?.pathname ?? "",
        )?.[1],
    );
  if (!id) return { url: loc.href, isPost: true, platform: "tiktok" };
  const item = safe(() => itemStruct(doc, id));
  const link = safe(() => doc.querySelector('[data-e2e="browse-username"]'));
  const handle =
    safe(() => str(get(item, "author", "uniqueId"))) ??
    /^\/@([^/?#]+)/.exec(link?.getAttribute("href") ?? "")?.[1] ??
    /^\/@([^/?#]+)/.exec(loc.pathname)?.[1];
  return build(loc, {
    platform: "tiktok",
    externalId: id,
    kind: "video",
    text:
      safe(() => str(get(item, "desc"))) ??
      safe(() => read(doc.querySelector('[data-e2e="browse-video-desc"]'))),
    author: {
      name:
        safe(() => str(get(item, "author", "nickname"))) ??
        safe(() => read(link?.querySelectorAll("span")[1])),
      handle,
      url: handle ? `https://www.tiktok.com/@${handle}` : undefined,
    },
    publishedAt: safe(() => epoch(get(item, "createTime"))),
    thumbnailUrl: safe(() => str(get(item, "video", "cover"))),
    media: [
      ["audio", safe(() => str(get(item, "music", "playUrl")))],
      ["video", safe(() => str(get(item, "video", "playAddr")))],
    ],
  });
};
