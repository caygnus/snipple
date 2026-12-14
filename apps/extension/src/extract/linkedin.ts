import type { Capture } from "../lib/messages";
import { httpUrl, mediaHints, meta } from "./generic";
import { isoOf, read } from "./social";

const LOCKUP = "[data-test-id=main-feed-activity-card__entity-lockup]";

const urlId = ({ pathname }: URL) => {
  const feed = /urn:li:(?:activity|ugcPost|share):\d+/.exec(pathname)?.[0];
  const slug = /-(activity|ugcPost|share)-(\d+)-/.exec(pathname);
  return feed ?? (slug ? `urn:li:${slug[1]}:${slug[2]}` : undefined);
};

// JSON-LD stays on the page after in-site navigation, so trust it only for this post's id
const jsonLdDate = (doc: Document, id: string | undefined) => {
  const num = id?.split(":").pop();
  for (const s of doc.querySelectorAll('script[type="application/ld+json"]')) {
    try {
      const j: unknown = JSON.parse(s.textContent);
      const at: unknown = Reflect.get(Object(j), "@id");
      const date: unknown = Reflect.get(Object(j), "datePublished");
      if (num && typeof at === "string" && at.includes(num)) {
        return typeof date === "string" ? date : undefined;
      }
    } catch {
      continue;
    }
  }
};

const author = (doc: Document, loc: URL): Capture["author"] => {
  const link = doc.querySelector(
    `${LOCKUP} a[href*="/in/"],${LOCKUP} a[href*="/company/"]`,
  );
  const profile = URL.parse(link?.getAttribute("href") ?? "", loc);
  if (profile) {
    profile.search = "";
    profile.hash = "";
  }
  if (!link) return undefined;
  return {
    name: read(link),
    handle: /\/(?:in|company)\/([^/]+)/.exec(profile?.pathname ?? "")?.[1],
    url: httpUrl(profile?.href, loc),
  };
};

export const linkedin = (doc: Document, loc: URL): Capture => {
  const card = doc.querySelector("article[data-activity-urn]");
  const id = urlId(loc) ?? card?.getAttribute("data-activity-urn") ?? undefined;
  const body = read(
    doc.querySelector("[data-test-id=main-feed-activity-card__commentary]"),
  );
  const og = meta(doc, "og:description");
  const media = mediaHints(doc, loc, card ?? doc);
  return {
    url: loc.href,
    isPost: true,
    platform: "linkedin",
    externalId: id,
    kind: "post",
    text: body ?? og,
    textPartial: body === undefined && og ? true : undefined,
    author: author(doc, loc),
    publishedAt: isoOf(
      jsonLdDate(doc, id) ??
        card?.querySelector("time[datetime]")?.getAttribute("datetime"),
    ),
    thumbnailUrl: httpUrl(meta(doc, "og:image"), loc),
    media: media.length ? media : undefined,
  };
};
