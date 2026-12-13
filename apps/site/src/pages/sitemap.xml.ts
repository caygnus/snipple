import type { APIRoute } from "astro";
import { getCollection } from "astro:content";

const pages = ["", "pricing", "docs", "blog"];

export const GET: APIRoute = async ({ site }) => {
  const docs = await getCollection("docs");
  const posts = await getCollection("blog");
  const urls = [
    ...pages.map((path) => ({ path, date: undefined as Date | undefined })),
    ...docs.map((entry) => ({ path: `docs/${entry.id}`, date: undefined })),
    ...posts.map((entry) => ({
      path: `blog/${entry.id}`,
      date: entry.data.date,
    })),
  ];
  const body = urls
    .map(({ path, date }) => {
      const lastmod = date
        ? `<lastmod>${date.toISOString().slice(0, 10)}</lastmod>`
        : "";
      return `<url><loc>${new URL(path, site).href}</loc>${lastmod}</url>`;
    })
    .join("");
  return new Response(
    `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">${body}</urlset>`,
    { headers: { "Content-Type": "application/xml" } },
  );
};
