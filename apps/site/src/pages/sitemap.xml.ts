import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import type { APIRoute } from "astro";

const content = join(process.cwd(), "src", "content");
const pages = ["", "pricing", "docs", "blog"];

const entries = (collection: string) =>
  readdirSync(join(content, collection))
    .filter((file) => file.endsWith(".md"))
    .map((file) => {
      const text = readFileSync(join(content, collection, file), "utf8");
      return {
        path: `${collection}/${file.slice(0, -3)}`,
        date: /^date:\s*(\d{4}-\d{2}-\d{2})/m.exec(text)?.[1],
      };
    });

export const GET: APIRoute = ({ site }) => {
  const urls = [
    ...pages.map((path) => ({ path, date: undefined })),
    ...entries("docs"),
    ...entries("blog"),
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
