import rss from "@astrojs/rss";
import type { APIRoute } from "astro";
import { getPosts } from "../../lib/posts";

export const GET: APIRoute = async ({ site }) =>
  rss({
    title: "Snipple blog",
    description: "Notes from the people building Snipple.",
    site: new URL("blog", site),
    trailingSlash: false,
    items: (await getPosts()).map(({ id, data }) => ({
      title: data.title,
      description: data.description,
      pubDate: data.date,
      link: new URL(`blog/${id}`, site).href,
    })),
    xmlns: { atom: "http://www.w3.org/2005/Atom" },
    customData: `<language>en</language><atom:link href="${new URL("blog/rss.xml", site).href}" rel="self" type="application/rss+xml"/>`,
  });
