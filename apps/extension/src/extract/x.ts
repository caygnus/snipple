import type { Capture } from "../lib/messages";
import { httpUrl, mediaHints, meta } from "./generic";
import { isoOf, read } from "./social";

export const x = (doc: Document, loc: URL): Capture => {
  const id = /\/status\/(\d+)/.exec(loc.pathname)?.[1];
  // a status page also renders replies, so pick the tweet whose own time link carries this id
  const tweet = [...doc.querySelectorAll("article[data-testid=tweet]")].find(
    (a) => a.querySelector(`a[href$="/status/${id}"] time`),
  );
  const who = tweet?.querySelector("[data-testid=User-Name] a[href]");
  const profile = URL.parse(who?.getAttribute("href") ?? "", loc);
  const media = tweet ? mediaHints(doc, loc, tweet) : [];
  return {
    url: loc.href,
    isPost: true,
    platform: "x",
    externalId: id,
    kind: "post",
    text: read(tweet?.querySelector("[data-testid=tweetText]")),
    author: who
      ? {
          name: read(who),
          handle: profile?.pathname.split("/")[1],
          url: httpUrl(profile?.href, loc),
        }
      : undefined,
    publishedAt: isoOf(
      tweet
        ?.querySelector(`a[href$="/status/${id}"] time`)
        ?.getAttribute("datetime"),
    ),
    thumbnailUrl: httpUrl(meta(doc, "og:image"), loc),
    media: media.length ? media : undefined,
  };
};
