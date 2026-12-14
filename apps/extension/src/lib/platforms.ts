import type { Schemas } from "@snipple/api-client";

import { popupApi } from "./popup-api";
import type { ServerSettings } from "./server";

export type PlatformInfo = Schemas["PlatformInfo"];

const DAY_MS = 24 * 60 * 60 * 1000;

const cache = storage.defineItem<{
  at: number;
  baseUrl: string;
  list: PlatformInfo[];
} | null>("local:platforms", { fallback: null });

const generic = (): string => `${browser.runtime.getURL("/")}generic.svg`;

export const platformLabel = (
  slug: string,
  list: PlatformInfo[] | null,
  baseUrl: string,
): { name: string; iconUrl: string } => {
  const p = list?.find((x) => x.slug === slug);
  if (!p) return { name: slug, iconUrl: generic() };
  try {
    const icon = new URL(p.icon_url, baseUrl);
    const ok = icon.protocol === "http:" || icon.protocol === "https:";
    return { name: p.name, iconUrl: ok ? icon.href : generic() };
  } catch {
    return { name: p.name, iconUrl: generic() };
  }
};

export const loadPlatforms = async (
  s: ServerSettings,
): Promise<PlatformInfo[] | null> => {
  const hit = await cache.getValue();
  if (hit && hit.baseUrl === s.baseUrl && Date.now() - hit.at < DAY_MS) {
    return hit.list;
  }
  try {
    const { data } = await popupApi(s).GET("/v1/platforms");
    if (!data) return hit?.list ?? null;
    await cache.setValue({ at: Date.now(), baseUrl: s.baseUrl, list: data });
    return data;
  } catch {
    return null;
  }
};
