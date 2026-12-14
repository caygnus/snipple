import type { APIRoute } from "astro";
import { posts } from "../../lib/posts";

const esc = (text: string) =>
  text.replace(/[&<>"']/g, (c) => `&#${c.charCodeAt(0)};`);

export const GET: APIRoute = ({ site }) => {
  const items = posts
    .map(({ id, title, description, date }) => {
      const link = new URL(`blog/${id}`, site).href;
      return `<item><title>${esc(title)}</title><link>${link}</link><guid>${link}</guid><pubDate>${date.toUTCString()}</pubDate><description>${esc(description)}</description></item>`;
    })
    .join("");
  return new Response(
    `<?xml version="1.0" encoding="UTF-8"?><rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom"><channel><title>Snipple blog</title><link>${new URL("blog", site).href}</link><description>Notes from the people building Snipple.</description><language>en</language><atom:link href="${new URL("blog/rss.xml", site).href}" rel="self" type="application/rss+xml"/>${items}</channel></rss>`,
    { headers: { "Content-Type": "application/rss+xml; charset=utf-8" } },
  );
};
