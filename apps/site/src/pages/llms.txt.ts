import type { APIRoute } from "astro";
import { getCollection } from "astro:content";

export const GET: APIRoute = async ({ site }) => {
  const docs = (await getCollection("docs")).sort(
    (a, b) => a.data.order - b.data.order,
  );
  const lines = docs.map(
    ({ id, data }) =>
      `- [${data.title}](${new URL(`docs/${id}.md`, site).href}): ${data.description}`,
  );
  return new Response(
    `# Snipple\n\n> Snipple saves the reels, videos and posts you share to it, then finds them again from what you remember.\n\n## Docs\n\n${lines.join("\n")}\n`,
    { headers: { "Content-Type": "text/plain; charset=utf-8" } },
  );
};
