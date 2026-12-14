import type { Capture } from "../lib/messages";
import { generic } from "./generic";
import { instagram } from "./instagram";
import { linkedin } from "./linkedin";
import { reddit } from "./reddit";
import { tiktok } from "./tiktok";
import { x } from "./x";
import { youtube } from "./youtube";

export type Platform =
  | "instagram"
  | "tiktok"
  | "youtube"
  | "linkedin"
  | "x"
  | "reddit"
  | "web";

const HOSTS: Record<string, Platform> = {
  "instagram.com": "instagram",
  "tiktok.com": "tiktok",
  "vm.tiktok.com": "tiktok",
  "vt.tiktok.com": "tiktok",
  "tiktokv.com": "tiktok",
  "youtube.com": "youtube",
  "youtu.be": "youtube",
  "music.youtube.com": "youtube",
  "linkedin.com": "linkedin",
  "x.com": "x",
  "twitter.com": "x",
  "reddit.com": "reddit",
  "old.reddit.com": "reddit",
  "redd.it": "reddit",
};

const bare = (host: string) =>
  host.toLowerCase().replace(/^(www|m|mobile)\./, "");

export const platformOf = (host: string): Platform =>
  HOSTS[bare(host)] ?? "web";

const POST: Record<
  Exclude<Platform, "web">,
  (loc: URL, host: string) => boolean
> = {
  instagram: ({ pathname }) =>
    /^\/(?:[\w.]+\/)?(?:p|reel|reels|tv)\/[\w-]+/.test(pathname),
  tiktok: ({ pathname }, host) =>
    /^\/(?:@[^/]+\/)?(?:share\/)?(?:video|photo)\/\d+/.test(pathname) ||
    (/^(?:vm|vt)\./.test(host) && /^\/[\w-]+\/?$/.test(pathname)),
  youtube: ({ pathname, searchParams }, host) =>
    host === "youtu.be"
      ? /^\/[\w-]+$/.test(pathname)
      : (pathname === "/watch" && searchParams.has("v")) ||
        /^\/(?:shorts|live)\/[\w-]+/.test(pathname),
  linkedin: ({ pathname }) =>
    /^\/posts\/[^/]+/.test(pathname) ||
    /^\/feed\/update\/urn:li:(?:activity|ugcPost|share):\d+/.test(pathname),
  x: ({ pathname }) => /^\/[^/]+\/status\/\d+/.test(pathname),
  reddit: ({ pathname }, host) =>
    host === "redd.it"
      ? /^\/\w+$/.test(pathname)
      : /^\/(?:(?:r|user)\/[^/]+\/)?comments\/\w+/.test(pathname),
};

export const isPostUrl = (loc: URL): boolean => {
  const p = platformOf(loc.hostname);
  return p === "web" || POST[p](loc, bare(loc.hostname));
};

const EXTRACTORS: Partial<
  Record<Platform, (doc: Document, loc: URL) => Capture>
> = {
  instagram,
  tiktok,
  youtube,
  linkedin,
  x,
  reddit,
};

export const extract = (doc: Document, loc: URL): Capture => {
  const url = loc.href;
  try {
    const platform = platformOf(loc.hostname);
    if (platform === "web") return generic(doc, loc);
    if (!isPostUrl(loc)) return { url, isPost: false };
    return EXTRACTORS[platform]?.(doc, loc) ?? { url, isPost: true };
  } catch {
    return { url, isPost: true };
  }
};
