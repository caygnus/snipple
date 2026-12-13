import type { CreateQueryOptions } from "@tanstack/svelte-query";
import type { components } from "@snipple/api-client";
import { unwrap } from "./api-error";
import { safeHref } from "./safe-href";
import type { Runtime } from "./runtime";

type PlatformInfo = components["schemas"]["PlatformInfo"];
type Author = components["schemas"]["Author"];

export const PLATFORM_SLUG = /^[a-z0-9][a-z0-9-]{0,39}$/;

export const platformsQuery = (
  rt: Runtime,
): CreateQueryOptions<PlatformInfo[]> => ({
  queryKey: ["platforms"],
  queryFn: async () => (await unwrap(rt.api.GET("/v1/platforms"))) ?? [],
  staleTime: Infinity,
});

export const platformInfo = (
  list: PlatformInfo[] | undefined,
  slug: string,
  serverUrl: string,
): { slug: string; name: string; iconUrl?: string } => {
  const p = list?.find((x) => x.slug === slug);
  if (!p) return { slug, name: slug, iconUrl: undefined };
  return {
    slug,
    name: p.name,
    iconUrl: safeHref(URL.parse(p.icon_url, serverUrl)?.href),
  };
};

export const authorLabel = (a: Author | undefined): string | undefined => {
  const handle = a?.handle ? `@${a.handle}` : undefined;
  if (a?.name) return handle ? `${a.name} (${handle})` : a.name;
  return handle;
};
