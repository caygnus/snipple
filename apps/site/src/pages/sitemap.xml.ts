import type { APIRoute } from "astro";
import { getCollection } from "astro:content";
import { getPosts } from "../lib/posts";

const pages = Object.keys(
  import.meta.glob(["./**/*.astro", "!./404.astro", "!./**/[[]*"]),
).map((file) => file.slice(2, -6).replace(/(^|\/)index$/, ""));
const day = (date: Date) => date.toISOString().slice(0, 10);

export const GET: APIRoute = async ({ site }) => {
  const urls = [
    ...pages.map((path) => ({ path, date: undefined })),
    ...(await getCollection("docs")).map(({ id }) => ({
      path: `docs/${id}`,
      date: undefined,
    })),
    ...(await getPosts()).map(({ id, data }) => ({
      path: `blog/${id}`,
      date: day(data.updated ?? data.date),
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
