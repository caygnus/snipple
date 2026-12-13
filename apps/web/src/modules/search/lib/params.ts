import type { components } from "@snipple/api-client";
import { PLATFORM_SLUG } from "#lib/platforms.ts";

export type SearchMode = components["schemas"]["SearchResponse"]["mode_used"];

export interface SearchState {
  q: string;
  mode?: SearchMode;
  platforms: string[];
  author?: string;
  tag?: string;
  from?: string;
  to?: string;
}

export const SEARCH_MODES: { value: SearchMode | undefined; label: string }[] =
  [
    { value: undefined, label: "Default" },
    { value: "keyword", label: "Exact words" },
    { value: "embedding", label: "Meaning" },
    { value: "hybrid", label: "Words + meaning" },
    { value: "rerank", label: "Best match (slower)" },
  ];

export const PAGE_SIZE = 30;

const DAY = /^(\d{4})-(\d{2})-(\d{2})$/;

const localDay = (s: string): Date | undefined => {
  const m = DAY.exec(s);
  if (!m) return undefined;
  const [y, mo, d] = [Number(m[1]), Number(m[2]), Number(m[3])];
  const date = new Date(y, mo - 1, d);
  return date.getFullYear() === y &&
    date.getMonth() === mo - 1 &&
    date.getDate() === d
    ? date
    : undefined;
};

export const text = (v: string | null): string | undefined => {
  const t = v?.trim();
  return t === "" ? undefined : t;
};
const day = (v: string | null): string | undefined => {
  const s = text(v);
  return s && localDay(s) ? s : undefined;
};

export const parseSearch = (
  p: Pick<URLSearchParams, "get" | "getAll">,
): SearchState => {
  const mode = SEARCH_MODES.find((m) => m.value && m.value === p.get("mode"));
  return {
    q: (p.get("q") ?? "").trim().slice(0, 500),
    mode: mode?.value,
    platforms: [...new Set(p.getAll("platform"))].filter((s) =>
      PLATFORM_SLUG.test(s),
    ),
    author: text(p.get("author")),
    tag: text(p.get("tag")),
    from: day(p.get("from")),
    to: day(p.get("to")),
  };
};

export const searchHref = (s: SearchState): string => {
  const p = new URLSearchParams();
  if (s.q) p.set("q", s.q);
  if (s.mode) p.set("mode", s.mode);
  for (const slug of s.platforms) p.append("platform", slug);
  if (s.author) p.set("author", s.author);
  if (s.tag) p.set("tag", s.tag);
  if (s.from) p.set("from", s.from);
  if (s.to) p.set("to", s.to);
  const qs = p.toString();
  return qs ? `/?${qs}` : "/";
};

export const toFilterQuery = (
  s: SearchState,
): {
  platform?: string[];
  author?: string;
  tag?: string;
  from?: string;
  to?: string;
} => {
  const from = s.from ? localDay(s.from) : undefined;
  const to = s.to ? localDay(s.to) : undefined;
  to?.setHours(23, 59, 59, 999);
  return {
    platform: s.platforms.length > 0 ? s.platforms : undefined,
    author: s.author,
    tag: s.tag,
    from: from?.toISOString(),
    to: to?.toISOString(),
  };
};

export const emptyKind = (s: SearchState): "no_saves" | "no_results" =>
  s.q === "" &&
  s.platforms.length === 0 &&
  !s.author &&
  !s.tag &&
  !s.from &&
  !s.to
    ? "no_saves"
    : "no_results";
