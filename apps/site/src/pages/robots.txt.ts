import type { APIRoute } from "astro";

const searchAndRetrieval = [
  "Googlebot",
  "Bingbot",
  "OAI-SearchBot",
  "ChatGPT-User",
  "Claude-SearchBot",
  "Claude-User",
  "PerplexityBot",
  "Perplexity-User",
  "Applebot",
  "Amzn-SearchBot",
  "DuckAssistBot",
  "meta-webindexer",
];

const training = [
  "GPTBot",
  "ClaudeBot",
  "Google-Extended",
  "Applebot-Extended",
  "Amazonbot",
  "meta-externalagent",
  "CCBot",
  "Bytespider",
  "__usage_ai-training",
];

const group = (agents: string[], rules: string[]): string =>
  [...agents.map((agent) => `User-agent: ${agent}`), ...rules].join("\n");

export const GET: APIRoute = ({ site }) => {
  const body = [
    group(searchAndRetrieval, ["Allow: /", "Disallow: /app/"]),
    group(training, ["Disallow: /"]),
    group(["*"], ["Allow: /", "Disallow: /app/"]),
    `Sitemap: ${new URL("sitemap.xml", site).href}`,
  ].join("\n\n");
  return new Response(`${body}\n`, {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
