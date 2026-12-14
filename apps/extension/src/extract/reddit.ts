import type { Capture } from "../lib/messages";
import { httpUrl, meta } from "./generic";
import { isoOf, read } from "./social";

const ids = ({ hostname, pathname }: URL) => {
  if (hostname === "redd.it") return { post: /^\/(\w+)/.exec(pathname)?.[1] };
  const [post, , comment] = (
    /\/comments\/(.*)/.exec(pathname)?.[1] ?? ""
  ).split("/");
  return { post, comment };
};

export const reddit = (doc: Document, loc: URL): Capture => {
  const { post, comment } = ids(loc);
  // related posts render as shreddit-post too, so match the id from the URL
  const node = post
    ? doc.querySelector(`shreddit-post[id="t3_${post}"]`)
    : null;
  const reply = comment
    ? doc.querySelector(`shreddit-comment[thingid="t1_${comment}"]`)
    : null;
  const source = reply ?? node;
  const name = source?.getAttribute("author") ?? undefined;
  const body = read(
    reply
      ? reply.querySelector("[slot=comment]")
      : node?.querySelector("[slot=text-body]"),
  );
  return {
    url: loc.href,
    isPost: true,
    platform: "reddit",
    externalId: comment ? `t1_${comment}` : post ? `t3_${post}` : undefined,
    kind: comment ? "comment" : "post",
    title: node?.getAttribute("post-title") ?? meta(doc, "og:title"),
    text: body,
    author: name
      ? {
          name,
          handle: name,
          url: `https://www.reddit.com/user/${encodeURIComponent(name)}/`,
        }
      : undefined,
    publishedAt: isoOf(
      (reply ?? node)?.getAttribute(reply ? "created" : "created-timestamp"),
    ),
    thumbnailUrl: httpUrl(meta(doc, "og:image"), loc),
  };
};
