interface Env {
  ASSETS: Fetcher;
  API_ORIGIN: string;
}

const API_PREFIXES = ["/c/", "/platform-icons/"];

export default {
  async fetch(request, env): Promise<Response> {
    const url = new URL(request.url);
    if (API_PREFIXES.some((p) => url.pathname.startsWith(p))) {
      const target = new URL(url.pathname + url.search, env.API_ORIGIN);
      return fetch(new Request(target.href, request));
    }
    const asset = await env.ASSETS.fetch(request);
    const spaRoute =
      url.pathname.startsWith("/app/") && !/\.[^/]*$/.test(url.pathname);
    if (asset.status !== 404 || !spaRoute) return asset;
    const shell = await env.ASSETS.fetch(new URL("/app/", url));
    return new Response(shell.body, { status: 200, headers: shell.headers });
  },
} satisfies ExportedHandler<Env>;
