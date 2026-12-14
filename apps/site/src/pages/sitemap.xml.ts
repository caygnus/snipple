import type { APIRoute } from "astro";
import { docIds, posts } from "../lib/posts";

const pages = ["", "pricing", "docs", "blog"];
const day = (date: Date) => date.toISOString().slice(0, 10);

export const GET: APIRoute = ({ site }) => {
  const urls = [
    ...pages.map((path) => ({ path, date: undefined })),
    ...docIds.map((id) => ({ path: `docs/${id}`, date: undefined })),
    ...posts.map(({ id, date, updated }) => ({
      path: `blog/${id}`,
      date: day(updated ?? date),
    })),
  ];
  const body = urls
    .map(
      ({ path, date }) =>
        `<url><loc>${new URL(path, site).href}</loc>${date ? `<lastmod>${date}</lastmod>` : ""}</url>`,
    )
    .join("");
  return new Response(
    `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">${body}</urlset>`,
    { headers: { "Content-Type": "application/xml" } },
  );
};
