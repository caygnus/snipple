import type { components } from "@snipple/api-client";

import { MAX_AUDIO_BYTES } from "./audio";
import { clip, fitUrl, LIMITS } from "./limits";
import type { Capture, SaveErrorCode } from "./messages";

type Req = components["schemas"]["CreateItemRequest"];

export type SavePlan =
  | { kind: "create"; body: Req }
  | { kind: "upload"; meta: Req; audio: Blob; frames: Blob[] };

const MAX_URL = 2048;

const fits = (s: string | undefined, max: number): string | undefined =>
  s && s.length <= max ? s : undefined;

const author = (a: Capture["author"]): Req["author"] => {
  const out = {
    name: clip(a?.name, LIMITS.authorName),
    handle: clip(a?.handle, LIMITS.authorHandle),
    url: fits(a?.url, MAX_URL),
  };
  return (out.name ?? out.handle ?? out.url) ? out : undefined;
};

const strip = (r: Record<string, unknown>): Req => {
  const kept = Object.fromEntries(
    Object.entries(r).filter(([, v]) => v !== undefined && v !== ""),
  );
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- only fields of Req went in, minus the empty ones
  return kept as Req;
};

export const planSave = (
  c: Capture,
  audio: Blob | null,
  frames: Blob[],
  extra: { note?: string; collectionId?: string },
): SavePlan => {
  const text = clip(c.text, LIMITS.text);
  const media = (c.media ?? [])
    .filter((m) => m.url.length <= MAX_URL)
    .slice(0, LIMITS.mediaHints);
  const body = strip({
    url: fitUrl(c.url),
    source: "extension",
    platform: c.platform,
    external_id: fits(c.externalId, LIMITS.externalId),
    kind: c.kind,
    title: clip(c.title, LIMITS.title),
    text,
    text_partial: text && c.textPartial ? true : undefined,
    summary: clip(c.summary, LIMITS.summary),
    site_name: clip(c.siteName, LIMITS.siteName),
    language: fits(c.language, LIMITS.language),
    author: author(c.author),
    published_at: c.publishedAt,
    thumbnail_url: fits(c.thumbnailUrl, LIMITS.thumbnailUrl),
    media: media.length ? media : undefined,
    note: clip(extra.note, LIMITS.note),
    collection_id: extra.collectionId,
  });
  if (!audio || audio.size > MAX_AUDIO_BYTES) return { kind: "create", body };
  return {
    kind: "upload",
    meta: body,
    audio,
    frames: frames.filter((f) => f.size <= LIMITS.frameBytes).slice(0, 3),
  };
};

export const toSaveError = (status: number | "network"): SaveErrorCode =>
  status === "network"
    ? "server_unreachable"
    : status === 401
      ? "signed_out"
      : status === 429
        ? "rate_limited"
        : status >= 500
          ? "server_error"
          : "rejected";
