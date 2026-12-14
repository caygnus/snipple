export const LIMITS = {
  url: 2048,
  title: 500,
  text: 200000,
  summary: 2000,
  siteName: 200,
  language: 35,
  thumbnailUrl: 2048,
  note: 5000,
  mediaHints: 5,
  externalId: 200,
  authorName: 300,
  authorHandle: 100,
  audioBytes: 26214400,
  frameBytes: 5242880,
} as const;

export const clip = (
  s: string | null | undefined,
  max: number,
): string | undefined => {
  const t = s?.trim() ?? "";
  if (t.length <= max) return t || undefined;
  const head = t.slice(0, max);
  const last = head.charCodeAt(max - 1);
  const cut = last >= 0xd800 && last <= 0xdbff ? head.slice(0, -1) : head;
  return cut.trimEnd() || undefined;
};

export const fitUrl = (url: string): string => {
  if (url.length <= LIMITS.url) return url;
  const u = new URL(url);
  const bare = u.origin + u.pathname;
  if (bare.length > LIMITS.url) throw new Error("url too long");
  return bare;
};
